package game

import (
	"testing"

	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestIslandWaresUsesOnlyWarehouseStock(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	gs.World.Spawn(
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 10},
		ProductionComp{
			Produces: "Iron",
			Inputs:   map[string]float64{"IronOre": 1},
			Interval: 2,
		},
	)
	gs.AddIslandCapacityProvider(1)
	gs.SetIslandWarehouseStock(1, WarehouseStock{"Grain": 0, "Food": 5})
	gs.AddIslandCapacityProvider(2)
	gs.SetIslandWarehouseStock(2, WarehouseStock{"Wood": 2})

	wares := gs.IslandWares(1)
	if len(wares) != 2 || wares[0] != "Food" || wares[1] != "Grain" {
		t.Fatalf("island wares = %v, want only sorted Food and Grain slots", wares)
	}
	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if amount, exists := res.Wares["Grain"]; !exists || amount != 0 {
		t.Fatalf("zero-stock Grain slot = %.0f, exists %v", amount, exists)
	}
}

func TestSetIslandWarehouseStockCopiesAndClampsSnapshot(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	gs.AddIslandCapacityProvider(1)
	stock := WarehouseStock{"Food": 80, "Grain": 0, "": 3, "Wood": -1}
	if !gs.SetIslandWarehouseStock(1, stock) {
		t.Fatal("setting stock failed")
	}
	stock["Food"] = 1

	resources, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := resources.Wares["Food"]; got != 50 {
		t.Fatalf("food stock = %.0f, want capacity-clamped 50", got)
	}
	if amount, exists := resources.Wares["Grain"]; !exists || amount != 0 {
		t.Fatalf("zero-stock Grain slot = %.0f, exists %v", amount, exists)
	}
	if _, exists := resources.Wares[""]; exists {
		t.Fatal("empty ware was retained")
	}
	if _, exists := resources.Wares["Wood"]; exists {
		t.Fatal("negative stock was retained")
	}
}

func TestIslandIDAtTileBoundsAndWater(t *testing.T) {
	// A 6x6 grass map is a single island; surround-free so every tile is land.
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))

	id := gs.IslandIDAtTile(2, 2)
	if id == 0 {
		t.Fatal("expected a non-zero island id on land")
	}
	// Out-of-bounds tiles report 0 (no island).
	if got := gs.IslandIDAtTile(-1, 2); got != 0 {
		t.Fatalf("out-of-bounds x = %d, want 0", got)
	}
	if got := gs.IslandIDAtTile(2, 99); got != 0 {
		t.Fatalf("out-of-bounds y = %d, want 0", got)
	}
}

func TestIslandIDAtTileWaterIsZero(t *testing.T) {
	// Water map: no land, so no island ids.
	gs := newTestGameState(testMap(5, 5, mapgen.TileWater))
	if got := gs.IslandIDAtTile(2, 2); got != 0 {
		t.Fatalf("water tile island id = %d, want 0", got)
	}
}

func TestIslandNameKnownAndUnknown(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	id := gs.IslandIDAtTile(3, 3)
	if id == 0 {
		t.Fatal("expected a detected island")
	}
	if name := gs.IslandName(id); name == "" {
		t.Fatalf("island %d has empty name, want a detected name", id)
	}
	if name := gs.IslandName(9999); name != "" {
		t.Fatalf("unknown island name = %q, want empty", name)
	}
}
