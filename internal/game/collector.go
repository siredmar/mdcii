package game

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// defaultProducerRadius bounds how far a producer's own collector cart will
// travel to fetch inputs when the decoded haeuser.cod radius is unset (0).
const defaultProducerRadius = 16.0

// ensureProducerCollectors guarantees that every producing building which
// consumes inputs owns exactly one collector cart (a yellow dot). Collectors
// fetch required inputs from in-radius, road-connected source buildings into
// the producer's own inbox. Idempotent; safe to call every tick.
func (gs *GameState) ensureProducerCollectors() {
	// Which producers already have a collector.
	haveCollector := make(map[ecs.EntityID]bool)
	for _, cid := range gs.World.Query("game.CartComp") {
		c, ok := ecs.GetComponent[CartComp](gs.World, cid)
		if !ok || c.Kind != CartProducerCollector {
			continue
		}
		// Drop orphaned collectors whose owner no longer exists.
		if !gs.World.Alive(c.OwnerID) {
			gs.World.Despawn(cid)
			continue
		}
		haveCollector[c.OwnerID] = true
	}

	for _, id := range gs.World.Query("game.OriginalProductionComp", "game.BuildingResourceComp", "game.PositionComp") {
		if haveCollector[id] {
			continue
		}
		prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
		if !ok || len(prod.Inputs) == 0 {
			continue
		}
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok {
			continue
		}
		gs.World.Spawn(
			WorldPosComp{X: float64(pos.X), Y: float64(pos.Y)},
			PositionComp{X: pos.X, Y: pos.Y},
			CartComp{
				Kind:    CartProducerCollector,
				OwnerID: id,
				State:   CartIdle,
				Speed:   2.0,
			},
		)
	}
	gs.producerCollectorsDirty = false
}

// producerRadius returns the reach radius for a producer, falling back to a
// default when the decoded value is unset.
func producerRadius(prod *OriginalProductionComp) float64 {
	if prod.Radius > 0 {
		return prod.Radius
	}
	return defaultProducerRadius
}

// buildingsWithinRadius reports whether building b is within radius tiles of
// building a, measured between their nearest footprint tiles (Chebyshev-ish via
// Euclidean on closest tiles). Uses origin positions when footprints are 1x1.
func (gs *GameState) buildingWithinRadius(aID, bID ecs.EntityID, radius float64) bool {
	ap, ok := ecs.GetComponent[PositionComp](gs.World, aID)
	if !ok {
		return false
	}
	bp, ok := ecs.GetComponent[PositionComp](gs.World, bID)
	if !ok {
		return false
	}
	dx := float64(ap.X - bp.X)
	dy := float64(ap.Y - bp.Y)
	return math.Hypot(dx, dy) <= radius
}

// hubReaches reports whether a marketplace/harbor hub can service the target
// building. Two independent conditions must both hold:
//
//  1. Coverage: the target's footprint lies within the hub's coverage radius
//     (its Einzugsbereich). A market only collects from — and delivers to —
//     buildings inside its radius; out-of-range buildings are ignored even if a
//     road happens to connect them (see hubCoversBuilding).
//  2. Road connectivity: carts travel on roads, so the target must have a road
//     tile adjacent to its footprint that is reachable, over the road network,
//     from the hub.
func (gs *GameState) hubReaches(hubID, targetID ecs.EntityID) bool {
	if !gs.hubCoversBuilding(hubID, targetID) {
		return false
	}
	reachable := gs.hubReachableRoadTiles(hubID)
	if len(reachable) == 0 {
		return false
	}
	for _, t := range gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(targetID)) {
		if reachable[t] {
			return true
		}
	}
	return false
}

// hubCoversBuilding reports whether the target building's footprint lies within
// the hub's coverage radius. The radius is taken from the hub's per-entity
// BuildRangeComp (its real cod radius), falling back to the hub type's default.
// Distance is measured from the nearest footprint tiles of hub and target
// (edge-to-edge), so an adjacent building is at distance ~0 and a radius of N
// reaches N tiles around the hub — matching the click overlay's model.
func (gs *GameState) hubCoversBuilding(hubID, targetID ecs.EntityID) bool {
	radius := gs.hubCoverageRadius(hubID)
	if radius <= 0 {
		return false
	}
	hub := gs.buildingFootprint(hubID)
	target := gs.buildingFootprint(targetID)
	if len(hub) == 0 || len(target) == 0 {
		return false
	}
	r2 := radius * radius
	for _, a := range hub {
		for _, b := range target {
			dx := float64(a.X - b.X)
			dy := float64(a.Y - b.Y)
			if dx*dx+dy*dy <= r2 {
				return true
			}
		}
	}
	return false
}

// hubCoverageRadius returns the coverage radius (in tiles) for a hub: its
// per-entity BuildRangeComp range when set, else its building type's radius
// from core.BuildingDefs.
func (gs *GameState) hubCoverageRadius(hubID ecs.EntityID) float64 {
	if br, ok := ecs.GetComponent[BuildRangeComp](gs.World, hubID); ok && br.Range > 0 {
		return float64(br.Range)
	}
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, hubID); ok {
		if def, ok := core.BuildingDefs[bc.Type]; ok {
			return float64(def.Production.Radius)
		}
	}
	return 0
}

// hubReachableRoadTiles returns the set of road tiles reachable from the hub's
// footprint via a flood over connected road tiles. The result is cached per hub
// and invalidated whenever the road network changes (see invalidateHubReach).
func (gs *GameState) hubReachableRoadTiles(hubID ecs.EntityID) map[mapgen.TileCoord]bool {
	if gs.hubReach == nil {
		gs.hubReach = make(map[ecs.EntityID]map[mapgen.TileCoord]bool)
	}
	if set, ok := gs.hubReach[hubID]; ok {
		return set
	}

	set := make(map[mapgen.TileCoord]bool)
	queue := make([]mapgen.TileCoord, 0)
	for _, o := range gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(hubID)) {
		if !set[o] {
			set[o] = true
			queue = append(queue, o)
		}
	}
	dirs := [4]mapgen.TileCoord{{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0}}
	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		for _, d := range dirs {
			n := mapgen.TileCoord{X: cur.X + d.X, Y: cur.Y + d.Y}
			if set[n] || !gs.Map.InBounds(n.X, n.Y) || !gs.HasRoad(n.X, n.Y) {
				continue
			}
			set[n] = true
			queue = append(queue, n)
		}
	}
	gs.hubReach[hubID] = set
	return set
}

// invalidateHubReach clears the cached per-hub road-reachability sets. Called
// whenever the road network changes.
func (gs *GameState) invalidateHubReach() {
	gs.hubReach = nil
}

// updateProducerCollector drives one producer-owned collector cart: when idle,
// it looks for an input its owner needs and a reachable source; then it walks
// to the source, picks up the ware, returns, and deposits into the owner inbox.
func (gs *GameState) updateProducerCollector(cartID ecs.EntityID, cart *CartComp, dt float64) {
	gs.updateProducerCollectorWithClaims(cartID, cart, dt, gs.claimedCartTargets(cartID))
}

func (gs *GameState) updateProducerCollectorWithClaims(cartID ecs.EntityID, cart *CartComp, dt float64, claimed map[ecs.EntityID]bool) {
	switch cart.State {
	case CartIdle:
		gs.collectorFindSourceWithClaims(cart, claimed)
	case CartFetchingInput:
		gs.cartMoveAlongPath(cartID, cart, dt)
		if cart.PathIdx >= len(cart.Path) {
			gs.collectorPickup(cart)
		}
	case CartReturningWithInput:
		gs.cartMoveAlongPath(cartID, cart, dt)
		if cart.PathIdx >= len(cart.Path) {
			gs.collectorDeposit(cart)
		}
	}
}

// collectorFindSource picks a needed input ware and a road-connected, in-radius
// source building that can supply it, then dispatches the collector.
func (gs *GameState) collectorFindSource(cartID ecs.EntityID, cart *CartComp) {
	gs.collectorFindSourceWithClaims(cart, gs.claimedCartTargets(cartID))
}

func (gs *GameState) collectorFindSourceWithClaims(cart *CartComp, claimed map[ecs.EntityID]bool) {
	ownerProd, ok := ecs.GetComponent[OriginalProductionComp](gs.World, cart.OwnerID)
	if !ok || len(ownerProd.Inputs) == 0 {
		return
	}
	ownerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.OwnerID)
	if !ok {
		return
	}
	if !gs.IsBuildingRoadConnected(cart.OwnerID) {
		return
	}
	radius := producerRadius(ownerProd)

	// Which inputs are short (inbox below one production cycle's worth).
	for ware, need := range ownerProd.Inputs {
		if need <= 0 {
			continue
		}
		if ownerRes.Inbox[ware] >= need {
			continue
		}
		// Find a source building producing this ware, within radius and road
		// reachable, with something in its outbox.
		sourceID, path := gs.findInputSource(cart.OwnerID, ware, radius, claimed)
		if sourceID == 0 || path == nil {
			continue
		}
		cart.State = CartFetchingInput
		cart.TargetID = sourceID
		cart.CarryingWare = ware // remember which ware we're after
		cart.Path = path
		cart.PathIdx = 0
		cart.Progress = 0
		return
	}
}

// findInputSource returns a building (and the road path to it) that can supply
// the given ware, is within radius of the owner and road-connected to it.
// Preference order: another producer with the ware in its outbox, then a
// marketplace/harbor hub holding the ware in island stock. Returns 0/nil if
// none.
func (gs *GameState) findInputSource(ownerID ecs.EntityID, ware string, radius float64, claimed map[ecs.EntityID]bool) (ecs.EntityID, []mapgen.TileCoord) {
	// First choice: a producing building with the ware ready in its outbox.
	for _, sid := range gs.World.Query("game.OriginalProductionComp", "game.BuildingResourceComp", "game.PositionComp") {
		if sid == ownerID || claimed[sid] {
			continue
		}
		sprod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, sid)
		if !ok || sprod.Produces != ware {
			continue
		}
		sres, ok := ecs.GetComponent[BuildingResourceComp](gs.World, sid)
		if !ok || sres.Outbox[ware] < 1.0 {
			continue
		}
		if !gs.buildingWithinRadius(ownerID, sid, radius) {
			continue
		}
		path := gs.FindRoadPathBetweenBuildings(ownerID, sid)
		if path == nil {
			continue
		}
		return sid, path
	}

	// Fallback: a marketplace/harbor holding the ware in island stock.
	ownerIsland, ok := ecs.GetComponent[IslandComp](gs.World, ownerID)
	if !ok {
		return 0, nil
	}
	islandRes, _, ok := gs.IslandResources(ownerIsland.IslandID)
	if !ok || islandRes.Wares[ware] < 1.0 {
		return 0, nil
	}
	for _, hid := range gs.World.Query("game.HarborComp", "game.PositionComp") {
		if hid == ownerID || claimed[hid] {
			continue
		}
		if !gs.buildingWithinRadius(ownerID, hid, radius) {
			continue
		}
		path := gs.FindRoadPathBetweenBuildings(ownerID, hid)
		if path == nil {
			continue
		}
		return hid, path
	}
	return 0, nil
}

// collectorPickup loads up to cartMaxLoad of the wanted ware from the source,
// then heads home. The source is either another producer's outbox or, when the
// target is a marketplace/harbor hub, the shared island stock.
func (gs *GameState) collectorPickup(cart *CartComp) {
	ware := cart.CarryingWare
	if ware == "" {
		cart.State = CartIdle
		cart.Path = nil
		return
	}

	var amount float64
	if _, isHub := ecs.GetComponent[HarborComp](gs.World, cart.TargetID); isHub {
		// Pull from island stock via the hub.
		if ic, ok := ecs.GetComponent[IslandComp](gs.World, cart.OwnerID); ok {
			amount = gs.RemoveIslandWareName(ic.IslandID, ware, cartMaxLoad)
		}
		if amount <= 0 {
			cart.State = CartIdle
			cart.Path = nil
			cart.CarryingWare = ""
			return
		}
	} else {
		res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.TargetID)
		if !ok || res.Outbox[ware] < 1.0 {
			cart.State = CartIdle
			cart.Path = nil
			cart.CarryingWare = ""
			return
		}
		amount = res.Outbox[ware]
		if amount > cartMaxLoad {
			amount = cartMaxLoad
		}
		res.Outbox[ware] -= amount
		ecs.SetComponent(gs.World, cart.TargetID, *res)
	}

	cart.Amount = amount
	if wt, ok := originalCartWareType(ware); ok {
		cart.Carrying = wt
	} else {
		cart.Carrying = 0
	}

	reversed := make([]mapgen.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturningWithInput
}

// collectorDeposit drops the carried input into the owning producer's inbox.
func (gs *GameState) collectorDeposit(cart *CartComp) {
	ware := cart.CarryingWare
	if ware != "" && cart.Amount > 0 {
		if res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.OwnerID); ok {
			if res.Inbox == nil {
				res.Inbox = make(map[string]float64)
			}
			res.Inbox[ware] += cart.Amount
			ecs.SetComponent(gs.World, cart.OwnerID, *res)
		}
	}
	cart.Amount = 0
	cart.Carrying = 0
	cart.CarryingWare = ""
	cart.Path = nil
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartIdle
}
