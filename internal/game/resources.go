package game

import (
	"sort"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/storage/ledger"
)

// WarehouseStock is a format-neutral snapshot of one island's shared stock.
// Map membership records an available ware even when its amount is zero.
type WarehouseStock map[core.Ware]float64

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
		Wares:     make(map[core.Ware]float64),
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
	for _, id := range ecs.Query1[IslandResourceComp](gs.World) {
		res, ok := ecs.GetComponent[IslandResourceComp](gs.World, id)
		if ok && res.IslandID == islandID {
			if res.Wares == nil {
				res.Wares = make(map[core.Ware]float64)
			}
			return res, id, true
		}
	}
	return nil, 0, false
}

// SetIslandWarehouseStock replaces an island's shared stock from a neutral
// snapshot. Values are limited to the island's per-ware capacity.
func (gs *GameState) SetIslandWarehouseStock(islandID int, stock WarehouseStock) bool {
	res, id, ok := gs.IslandResources(islandID)
	if !ok {
		return false
	}
	wares := make(map[core.Ware]float64, len(stock))
	for ware, amount := range stock {
		if ware == "" || amount < 0 {
			continue
		}
		wares[ware] = min(amount, res.Capacity)
	}
	res.Wares = wares
	ecs.SetComponent(gs.World, id, *res)
	return true
}

// IslandWares returns only the ware slots registered for one island, sorted
// alphabetically. Zero-stock slots are included.
func (gs *GameState) IslandWares(islandID int) []core.Ware {
	res, _, ok := gs.IslandResources(islandID)
	if !ok {
		return nil
	}
	wares := make([]core.Ware, 0, len(res.Wares))
	for ware := range res.Wares {
		if ware != "" {
			wares = append(wares, ware)
		}
	}
	sort.Strings(wares)
	return wares
}

func (gs *GameState) AddIslandWare(islandID int, ware core.Ware, amount float64) float64 {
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
	amount = ledger.Add(res.Wares, res.Capacity, ware, amount)
	if amount <= 0 {
		return 0
	}
	ecs.SetComponent(gs.World, id, *res)
	return amount
}

func (gs *GameState) RemoveIslandWare(islandID int, ware core.Ware, amount float64) float64 {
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
	amount = ledger.Remove(res.Wares, ware, amount)
	if amount <= 0 {
		return 0
	}
	ecs.SetComponent(gs.World, id, *res)
	return amount
}
