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
		p.Stock += p.Rate * dt
		if p.Stock > p.MaxStock {
			p.Stock = p.MaxStock
		}
		ecs.SetComponent(gs.World, id, *p)
	}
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

	prodIDs := gs.World.Query("game.ProducerComp", "game.PositionComp")
	for _, pid := range prodIDs {
		p, ok := ecs.GetComponent[ProducerComp](gs.World, pid)
		if !ok || p.Stock < 1.0 {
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
		cart.State = CartIdle
		cart.Path = nil
		return
	}

	amount := p.Stock
	if amount > 5.0 {
		amount = 5.0
	}
	p.Stock -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *p)

	cart.Carrying = p.Produces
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

// cartDepositGoods deposits carried goods into the home building's storage.
func (gs *GameState) cartDepositGoods(cart *CartComp) {
	st, ok := ecs.GetComponent[StorageComp](gs.World, cart.OwnerID)
	if ok {
		if st.Wares == nil {
			st.Wares = make(map[core.WareType]float64)
		}
		st.Wares[cart.Carrying] += cart.Amount
		if st.Capacity > 0 && st.Wares[cart.Carrying] > st.Capacity {
			st.Wares[cart.Carrying] = st.Capacity
		}
		ecs.SetComponent(gs.World, cart.OwnerID, *st)
	}

	cart.Carrying = 0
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
