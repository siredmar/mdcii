package game

import (
	"sort"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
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

// AllWareNames returns every distinct resource that exists in the game economy:
// the union of every producer's output and inputs, plus any ware already held
// in island storage. Sorted alphabetically.
func (gs *GameState) AllWareNames() []string {
	set := make(map[string]struct{})
	for _, id := range gs.World.Query("game.OriginalProductionComp") {
		prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
		if !ok {
			continue
		}
		if prod.Produces != "" {
			set[prod.Produces] = struct{}{}
		}
		for ware := range prod.Inputs {
			if ware != "" {
				set[ware] = struct{}{}
			}
		}
	}
	for _, id := range gs.World.Query("game.IslandResourceComp") {
		res, ok := ecs.GetComponent[IslandResourceComp](gs.World, id)
		if !ok {
			continue
		}
		for ware := range res.Wares {
			if ware != "" {
				set[ware] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(set))
	for ware := range set {
		out = append(out, ware)
	}
	sort.Strings(out)
	return out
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
	return gs.AddIslandWareName(islandID, core.WareNames[ware], amount)
}

func (gs *GameState) AddIslandWareName(islandID int, ware string, amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return 0
	}
	if ware == "" {
		return 0
	}
	space := res.Capacity - res.Wares[ware]
	if space <= 0 {
		return 0
	}
	if amount > space {
		amount = space
	}
	res.Wares[ware] += amount
	ecs.SetComponent(gs.World, id, *res)
	return amount
}

func (gs *GameState) RemoveIslandWare(islandID int, ware core.WareType, amount float64) float64 {
	return gs.RemoveIslandWareName(islandID, core.WareNames[ware], amount)
}

func (gs *GameState) RemoveIslandWareName(islandID int, ware string, amount float64) float64 {
	if amount <= 0 {
		return 0
	}
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return 0
	}
	if ware == "" {
		return 0
	}
	available := res.Wares[ware]
	if amount > available {
		amount = available
	}
	res.Wares[ware] -= amount
	ecs.SetComponent(gs.World, id, *res)
	return amount
}
