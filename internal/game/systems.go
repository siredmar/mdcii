package game

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/iso"
)

// UpdateProduction updates all producer buildings, increasing stock over time.
func (gs *GameState) UpdateProduction(dt float64) {
	ids := gs.World.Query("game.ProducerComp")
	for _, id := range ids {
		p, ok := ecs.GetComponent[ProducerComp](gs.World, id)
		if !ok {
			continue
		}
		if p.Stock < p.MaxStock {
			gs.World.Set(id, BuildingAnimationComp{})
		} else {
			gs.World.Remove(id, "game.BuildingAnimationComp")
		}
		p.Stock += p.Rate * dt
		if p.Stock > p.MaxStock {
			p.Stock = p.MaxStock
		}
		if p.Stock >= p.MaxStock {
			gs.World.Remove(id, "game.BuildingAnimationComp")
		}
		ecs.SetComponent(gs.World, id, *p)
	}
	gs.UpdateOriginalProduction(dt)
}

// UpdateOriginalProduction advances decoded haeuser.cod producers.
func (gs *GameState) UpdateOriginalProduction(dt float64) {
	ids := gs.World.Query("game.OriginalProductionComp", "game.BuildingResourceComp")
	for _, id := range ids {
		prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
		if !ok {
			continue
		}
		res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
		if !ok {
			continue
		}
		islandRes, islandResID, _ := gs.originalProductionIslandResources(id)

		canProduce := originalCanProduce(prod, res, islandRes)
		prod.Active = canProduce
		gs.setOriginalProductionAnimation(id, prod, canProduce)
		if !canProduce || prod.Interval <= 0 {
			prod.Elapsed = 0
			ecs.SetComponent(gs.World, id, *prod)
			ecs.SetComponent(gs.World, id, *res)
			if islandRes != nil && islandResID != 0 {
				ecs.SetComponent(gs.World, islandResID, *islandRes)
			}
			continue
		}

		prod.Elapsed += dt
		for prod.Elapsed >= prod.Interval && originalCanProduce(prod, res, islandRes) {
			prod.Elapsed -= prod.Interval
			consumeOriginalInputs(prod, res, islandRes)
			consumeOriginalDeposit(prod)
			if res.Wares == nil {
				res.Wares = make(map[string]float64)
			}
			res.Wares[prod.Produces] += prod.ProduceAmount
			if res.Capacity > 0 && res.Wares[prod.Produces] > res.Capacity {
				res.Wares[prod.Produces] = res.Capacity
			}
			if prod.AnimationMode == AnimationOnProduce {
				if vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok {
					vis.AnimationFrame++
					ecs.SetComponent(gs.World, id, *vis)
				}
			}
		}
		prod.Active = originalCanProduce(prod, res, islandRes)
		if !prod.Active {
			prod.Elapsed = 0
		}
		gs.setOriginalProductionAnimation(id, prod, prod.Active)
		ecs.SetComponent(gs.World, id, *prod)
		ecs.SetComponent(gs.World, id, *res)
		if islandRes != nil && islandResID != 0 {
			ecs.SetComponent(gs.World, islandResID, *islandRes)
		}
	}
}

func (gs *GameState) originalProductionIslandResources(id ecs.EntityID) (*IslandResourceComp, ecs.EntityID, bool) {
	ic, ok := ecs.GetComponent[IslandComp](gs.World, id)
	if !ok {
		return nil, 0, false
	}
	return gs.IslandResources(ic.IslandID)
}

func originalCanProduce(prod *OriginalProductionComp, res *BuildingResourceComp, islandRes *IslandResourceComp) bool {
	if prod.Produces == "" || prod.ProduceAmount <= 0 {
		return false
	}
	if res.Wares == nil {
		res.Wares = make(map[string]float64)
	}
	if res.Capacity > 0 && res.Wares[prod.Produces]+prod.ProduceAmount > res.Capacity {
		return false
	}
	if prod.DepositResource != "" && prod.DepositRemaining < prod.ProduceAmount {
		return false
	}
	for ware, amount := range prod.Inputs {
		if amount <= 0 {
			continue
		}
		available := res.Wares[ware]
		if islandRes != nil {
			if islandRes.Wares == nil {
				islandRes.Wares = make(map[string]float64)
			}
			available += islandRes.Wares[ware]
		}
		if available < amount {
			return false
		}
	}
	return true
}

func consumeOriginalInputs(prod *OriginalProductionComp, res *BuildingResourceComp, islandRes *IslandResourceComp) {
	if res.Wares == nil {
		res.Wares = make(map[string]float64)
	}
	if islandRes != nil && islandRes.Wares == nil {
		islandRes.Wares = make(map[string]float64)
	}
	for ware, amount := range prod.Inputs {
		if amount <= 0 {
			continue
		}
		fromLocal := math.Min(res.Wares[ware], amount)
		res.Wares[ware] -= fromLocal
		remaining := amount - fromLocal
		if islandRes != nil && remaining > 0 {
			islandRes.Wares[ware] -= remaining
			if islandRes.Wares[ware] < 0 {
				islandRes.Wares[ware] = 0
			}
		}
	}
}

func consumeOriginalDeposit(prod *OriginalProductionComp) {
	if prod.DepositResource == "" {
		return
	}
	prod.DepositRemaining -= prod.ProduceAmount
	if prod.DepositRemaining < 0 {
		prod.DepositRemaining = 0
	}
}

func (gs *GameState) setOriginalProductionAnimation(id ecs.EntityID, prod *OriginalProductionComp, active bool) {
	// Good-based producers advance one frame per unit produced (see
	// UpdateOriginalProduction), so they must never carry BuildingAnimationComp
	// or the time-based updater would drive their frames too.
	if prod.AnimationMode == AnimationOnProduce {
		gs.World.Remove(id, "game.BuildingAnimationComp")
		return
	}
	if active {
		gs.World.Set(id, BuildingAnimationComp{})
		return
	}
	gs.World.Remove(id, "game.BuildingAnimationComp")
}

func (gs *GameState) UpdateBuildingAnimations(dt float64) {
	ids := gs.World.Query("game.BuildingAnimationComp", "game.BuildingVisualComp")
	for _, id := range ids {
		vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
		if !ok {
			continue
		}
		vis.AnimationElapsed += dt
		frameDuration := vis.AnimationFrameDuration
		if frameDuration <= 0 {
			frameDuration = defaultBuildingAnimationFrameDuration
		}
		for vis.AnimationElapsed >= frameDuration {
			vis.AnimationElapsed -= frameDuration
			vis.AnimationFrame++
		}
		gs.World.Set(id, *vis)
	}
}

const defaultBuildingAnimationFrameDuration = 0.085

// UpdateCarts moves carts along roads between producers and their home buildings.
func (gs *GameState) UpdateCarts(dt float64) {
	ids := gs.World.Query("game.CartComp")
	for _, id := range ids {
		cart, ok := ecs.GetComponent[CartComp](gs.World, id)
		if !ok {
			continue
		}

		switch cart.State {
		case CartIdle:
			gs.cartFindProducer(id, cart)
		case CartGoingToProducer:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				gs.cartPickupGoods(cart)
			}
		case CartReturning:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				gs.cartDepositGoods(cart)
			}
		}
		ecs.SetComponent(gs.World, id, *cart)
	}
}

// cartFindProducer searches for a producer with stock and a valid road path.
func (gs *GameState) cartFindProducer(cartID ecs.EntityID, cart *CartComp) {
	homePos, ok := ecs.GetComponent[PositionComp](gs.World, cart.OwnerID)
	if !ok {
		return
	}
	homeTile := core.TileCoord{X: homePos.X, Y: homePos.Y}

	prodIDs := gs.World.Query("game.OriginalProductionComp", "game.BuildingResourceComp", "game.PositionComp")
	for _, pid := range prodIDs {
		prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, pid)
		if !ok {
			continue
		}
		if gs.cartDepositSpace(cart.OwnerID, prod.Produces) < 1.0 {
			continue
		}
		res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, pid)
		if !ok || res.Wares[prod.Produces] < 1.0 {
			continue
		}
		pos, ok := ecs.GetComponent[PositionComp](gs.World, pid)
		if !ok {
			continue
		}
		target := core.TileCoord{X: pos.X, Y: pos.Y}
		path := gs.FindPath(homeTile, target)
		if path != nil {
			cart.State = CartGoingToProducer
			cart.TargetID = pid
			cart.Path = path
			cart.PathIdx = 0
			cart.Progress = 0
			return
		}
	}

	prodIDs = gs.World.Query("game.ProducerComp", "game.PositionComp")
	for _, pid := range prodIDs {
		p, ok := ecs.GetComponent[ProducerComp](gs.World, pid)
		if !ok || p.Stock < 1.0 {
			continue
		}
		if gs.cartDepositSpace(cart.OwnerID, core.WareNames[p.Produces]) < 1.0 {
			continue
		}
		pos, ok := ecs.GetComponent[PositionComp](gs.World, pid)
		if !ok {
			continue
		}
		target := core.TileCoord{X: pos.X, Y: pos.Y}
		path := gs.FindPath(homeTile, target)
		if path != nil {
			cart.State = CartGoingToProducer
			cart.TargetID = pid
			cart.Path = path
			cart.PathIdx = 0
			cart.Progress = 0
			return
		}
	}
}

// cartMoveAlongPath advances a cart along its path by dt seconds.
func (gs *GameState) cartMoveAlongPath(cartID ecs.EntityID, cart *CartComp, dt float64) {
	if len(cart.Path) == 0 || cart.PathIdx >= len(cart.Path) {
		return
	}

	cart.Progress += cart.Speed * dt
	for cart.Progress >= 1.0 && cart.PathIdx < len(cart.Path)-1 {
		cart.Progress -= 1.0
		cart.PathIdx++
	}

	if cart.PathIdx >= len(cart.Path)-1 {
		cart.PathIdx = len(cart.Path) - 1
		cart.Progress = 0
	}

	cur := cart.Path[cart.PathIdx]
	sx, sy := iso.TileToScreen(cur.X, cur.Y, gs.Rotation)

	if cart.PathIdx < len(cart.Path)-1 {
		next := cart.Path[cart.PathIdx+1]
		nx, ny := iso.TileToScreen(next.X, next.Y, gs.Rotation)
		t := cart.Progress
		sx = sx + (nx-sx)*t
		sy = sy + (ny-sy)*t
	}

	wp, ok := ecs.GetComponent[WorldPosComp](gs.World, cartID)
	if ok {
		wp.X = sx
		wp.Y = sy
		ecs.SetComponent(gs.World, cartID, *wp)
	}

	if cart.PathIdx >= len(cart.Path)-1 {
		cart.PathIdx = len(cart.Path)
	}
}

// cartPickupGoods picks up goods from the target producer.
func (gs *GameState) cartPickupGoods(cart *CartComp) {
	p, ok := ecs.GetComponent[ProducerComp](gs.World, cart.TargetID)
	if !ok {
		gs.cartPickupOriginalGoods(cart)
		return
	}

	amount := p.Stock
	if amount > 5.0 {
		amount = 5.0
	}
	if space := gs.cartDepositSpace(cart.OwnerID, core.WareNames[p.Produces]); amount > space {
		amount = space
	}
	if amount <= 0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	p.Stock -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *p)

	cart.Carrying = p.Produces
	cart.CarryingWare = core.WareNames[p.Produces]
	cart.Amount = amount

	reversed := make([]core.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturning
}

func (gs *GameState) cartPickupOriginalGoods(cart *CartComp) {
	prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, cart.TargetID)
	if !ok {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.TargetID)
	if !ok || res.Wares[prod.Produces] < 1.0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}

	amount := res.Wares[prod.Produces]
	if amount > 5.0 {
		amount = 5.0
	}
	if space := gs.cartDepositSpace(cart.OwnerID, prod.Produces); amount > space {
		amount = space
	}
	if amount <= 0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	res.Wares[prod.Produces] -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *res)

	cart.Carrying = 0
	if wareType, ok := originalCartWareType(prod.Produces); ok {
		cart.Carrying = wareType
	}
	cart.CarryingWare = prod.Produces
	cart.Amount = amount
	reversed := make([]core.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturning
}

func originalCartWareType(ware string) (core.WareType, bool) {
	switch ware {
	case "Tool", "Tools":
		return core.Tools, true
	case "Wood":
		return core.Wood, true
	case "Food":
		return core.Food, true
	case "Stones", "Stone":
		return core.Stone, true
	default:
		return 0, false
	}
}

func cartWareName(cart *CartComp) string {
	if cart.CarryingWare != "" {
		return cart.CarryingWare
	}
	return core.WareNames[cart.Carrying]
}

func (gs *GameState) cartDepositSpace(ownerID ecs.EntityID, ware string) float64 {
	if ware == "" {
		return 0
	}
	ic, ok := ecs.GetComponent[IslandComp](gs.World, ownerID)
	if !ok {
		return math.Inf(1)
	}
	res, _, ok := gs.IslandResources(ic.IslandID)
	if !ok {
		return 0
	}
	space := res.Capacity - res.Wares[ware]
	if space < 0 {
		return 0
	}
	return space
}

// cartDepositGoods deposits carried goods into the home building's storage.
func (gs *GameState) cartDepositGoods(cart *CartComp) {
	wareName := cartWareName(cart)
	storageWare, canStoreLegacy := originalCartWareType(wareName)
	if wareName == core.WareNames[cart.Carrying] && wareName != "" {
		storageWare = cart.Carrying
		canStoreLegacy = true
	}
	deposited := cart.Amount
	if ic, ok := ecs.GetComponent[IslandComp](gs.World, cart.OwnerID); ok {
		deposited = gs.AddIslandWareName(ic.IslandID, wareName, cart.Amount)
	}

	st, ok := ecs.GetComponent[StorageComp](gs.World, cart.OwnerID)
	if ok && canStoreLegacy {
		if st.Wares == nil {
			st.Wares = make(map[core.WareType]float64)
		}
		st.Wares[storageWare] += deposited
		if st.Capacity > 0 && st.Wares[storageWare] > st.Capacity {
			st.Wares[storageWare] = st.Capacity
		}
		ecs.SetComponent(gs.World, cart.OwnerID, *st)
	}

	cart.Carrying = 0
	cart.CarryingWare = ""
	cart.Amount = 0
	cart.Path = nil
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartIdle
}

// UpdateShips handles ship movement toward their target positions.
func (gs *GameState) UpdateShips(dt float64) {
	ids := gs.World.Query("game.ShipComp", "game.WorldPosComp")
	for _, id := range ids {
		ship, ok := ecs.GetComponent[ShipComp](gs.World, id)
		if !ok || !ship.Moving {
			continue
		}

		wp, ok := ecs.GetComponent[WorldPosComp](gs.World, id)
		if !ok {
			continue
		}

		dx := ship.TargetX - wp.X
		dy := ship.TargetY - wp.Y
		dist := math.Sqrt(dx*dx + dy*dy)

		if dist < 1.0 {
			wp.X = ship.TargetX
			wp.Y = ship.TargetY
			ship.Moving = false
		} else {
			move := ship.Speed * dt
			if move >= dist {
				wp.X = ship.TargetX
				wp.Y = ship.TargetY
				ship.Moving = false
			} else {
				wp.X += (dx / dist) * move
				wp.Y += (dy / dist) * move
			}
		}

		ecs.SetComponent(gs.World, id, *wp)
		ecs.SetComponent(gs.World, id, *ship)
	}
}
