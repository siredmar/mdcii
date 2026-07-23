package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	roadpath "github.com/siredmar/mdcii-engine/internal/game/road/path"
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
	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		haveCollector := make(map[ecs.EntityID]bool)
		for _, cid := range ecs.Query1In[CartComp](scope) {
			cart, ok := ecs.GetComponent[CartComp](gs.World, cid)
			if !ok || cart.Kind != CartProducerCollector {
				continue
			}
			if !gs.World.Alive(cart.OwnerID) {
				gs.World.Despawn(cid)
				continue
			}
			haveCollector[cart.OwnerID] = true
		}

		for _, id := range ecs.Query3In[OriginalProductionComp, BuildingResourceComp, PositionComp](scope) {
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
				IslandComp{IslandID: islandID},
			)
		}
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

// buildingWithinRadius preserves the producer collector's origin-to-origin
// distance policy. Hub coverage uses footprint distance below.
func (gs *GameState) buildingWithinRadius(aID, bID ecs.EntityID, radius float64) bool {
	if !gs.entitiesShareIsland(aID, bID) {
		return false
	}
	ap, ok := ecs.GetComponent[PositionComp](gs.World, aID)
	if !ok {
		return false
	}
	bp, ok := ecs.GetComponent[PositionComp](gs.World, bID)
	if !ok {
		return false
	}
	circle, ok := buildingradius.NewCircle(
		buildingradius.Point{X: float64(ap.X), Y: float64(ap.Y)},
		radius,
	)
	return ok && circle.Contains(buildingradius.Point{X: float64(bp.X), Y: float64(bp.Y)})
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
	if !gs.entitiesShareIsland(hubID, targetID) {
		return false
	}
	if provider, providerOK := ecs.GetComponent[ServiceProviderComp](gs.World, hubID); providerOK && provider.Provides.Has(requirements.ServiceGoodsTransport) {
		if _, targetOK := ecs.GetComponent[BuildingRequirementsComp](gs.World, targetID); targetOK {
			return gs.ProviderCanServe(hubID, targetID, requirements.ServiceGoodsTransport)
		}
	}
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
	coverage, ok := gs.hubBuildingCoverage(hubID)
	if !ok {
		return false
	}
	target, ok := gs.buildingRadiusFootprint(targetID)
	if !ok {
		return false
	}
	return coverage.Reaches(target, 0)
}

// hubReachableRoadTiles returns the set of road tiles reachable from the hub's
// footprint via a flood over connected road tiles. The result is cached per hub
// and invalidated whenever the road network changes (see invalidateHubReach).
func (gs *GameState) hubReachableRoadTiles(hubID ecs.EntityID) map[mapgen.TileCoord]bool {
	if _, ok := gs.entityIslandScope(hubID); !ok {
		return nil
	}
	if gs.hubReach == nil {
		gs.hubReach = make(map[ecs.EntityID]map[mapgen.TileCoord]bool)
	}
	if set, ok := gs.hubReach[hubID]; ok {
		return set
	}

	reachable := roadpath.ReachableConnected(
		gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(hubID)),
		gs.roadTilesConnected,
	)
	set := make(map[mapgen.TileCoord]bool, len(reachable))
	for tile := range reachable {
		set[tile] = true
	}
	gs.hubReach[hubID] = set
	return set
}

// invalidateHubReach clears cached hubs from one island. Island ID zero is the
// bulk-rebuild path and clears every cached hub.
func (gs *GameState) invalidateHubReach(islandID int) {
	if islandID <= 0 {
		gs.hubReach = nil
		return
	}
	scope := gs.IslandScope(islandID)
	for hubID := range gs.hubReach {
		if scope.Contains(hubID) {
			delete(gs.hubReach, hubID)
		}
	}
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
	scope, ok := gs.entityIslandScope(ownerID)
	if !ok {
		return 0, nil
	}
	// First choice: a producing building with the ware ready in its outbox.
	for _, sid := range ecs.Query3In[OriginalProductionComp, BuildingResourceComp, PositionComp](scope) {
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
	for _, hid := range ecs.Query2In[HarborComp, PositionComp](scope) {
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
