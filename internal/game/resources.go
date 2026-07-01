package game

import (
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
)

// AddIslandCapacityProvider increases the per-resource storage capacity for an island.
func (gs *GameState) AddIslandCapacityProvider(islandID int) {
	res, id, ok := gs.IslandResources(islandID)
	if ok {
		res.Providers++
		res.Capacity += 50
		ecs.SetComponent(gs.World, id, *res)
		return
	}
	gs.World.Spawn(IslandResourceComp{
		IslandID:  islandID,
		Wares:     make(map[string]float64),
		Capacity:  50,
		Providers: 1,
	})
}

// RemoveIslandCapacityProvider decreases the per-resource storage capacity for an island.
func (gs *GameState) RemoveIslandCapacityProvider(islandID int) {
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return
	}
	res.Providers--
	if res.Providers <= 0 {
		res.Providers = 0
		res.Capacity = 0
		ecs.SetComponent(gs.World, id, *res)
		return
	}
	res.Capacity -= 50
	if res.Capacity < 0 {
		res.Capacity = 0
	}
	ecs.SetComponent(gs.World, id, *res)
}

// IslandResources returns the shared resource storage for an island.
func (gs *GameState) IslandResources(islandID int) (*IslandResourceComp, ecs.EntityID, bool) {
	for _, id := range gs.World.Query("game.IslandResourceComp") {
		res, ok := ecs.GetComponent[IslandResourceComp](gs.World, id)
		if ok && res.IslandID == islandID {
			if res.Wares == nil {
				res.Wares = make(map[string]float64)
			}
			return res, id, true
		}
	}
	return nil, 0, false
}

func (gs *GameState) AddIslandWare(islandID int, ware core.WareType, amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return 0
	}
	name := core.WareNames[ware]
	if name == "" {
		return 0
	}
	space := res.Capacity - res.Wares[name]
	if space <= 0 {
		return 0
	}
	if amount > space {
		amount = space
	}
	res.Wares[name] += amount
	ecs.SetComponent(gs.World, id, *res)
	return amount
}

func (gs *GameState) RemoveIslandWare(islandID int, ware core.WareType, amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return 0
	}
	name := core.WareNames[ware]
	if name == "" {
		return 0
	}
	available := res.Wares[name]
	if amount > available {
		amount = available
	}
	res.Wares[name] -= amount
	ecs.SetComponent(gs.World, id, *res)
	return amount
}
