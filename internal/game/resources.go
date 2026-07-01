package game

import "github.com/siredmar/mdcii-engine/internal/ecs"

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
		gs.World.Despawn(id)
		return
	}
	res.Capacity -= 50
	if res.Capacity < 0 {
		res.Capacity = 0
	}
	for ware, amount := range res.Wares {
		if amount > res.Capacity {
			res.Wares[ware] = res.Capacity
		}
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
