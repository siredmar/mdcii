package game

import (
	"testing"

	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestAllWareNamesUnionsProducersAndIslandStock(t *testing.T) {
	gs := NewGameState(testMap(6, 6, mapgen.TileGrass))

	// A producer that consumes IronOre+Wood and produces Iron.
	gs.World.Spawn(
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 10},
		OriginalProductionComp{
			Produces: "Iron",
			Inputs:   map[string]float64{"IronOre": 1, "Wood": 1},
			Interval: 2,
		},
	)
	// Island storage that already holds a ware no producer touches.
	gs.World.Spawn(IslandResourceComp{
		IslandID: 1,
		Wares:    map[string]float64{"Grain": 3},
		Capacity: 50,
	})

	names := gs.AllWareNames()
	want := map[string]bool{"Iron": false, "IronOre": false, "Wood": false, "Grain": false}
	for _, n := range names {
		if _, ok := want[n]; ok {
			want[n] = true
		}
	}
	for ware, seen := range want {
		if !seen {
			t.Fatalf("AllWareNames missing %q; got %v", ware, names)
		}
	}
	// Sorted ascending.
	for i := 1; i < len(names); i++ {
		if names[i-1] > names[i] {
			t.Fatalf("AllWareNames not sorted: %v", names)
		}
	}
}

func TestIslandIDAtTileBoundsAndWater(t *testing.T) {
	// A 6x6 grass map is a single island; surround-free so every tile is land.
	gs := NewGameState(testMap(6, 6, mapgen.TileGrass))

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
	gs := NewGameState(testMap(5, 5, mapgen.TileWater))
	if got := gs.IslandIDAtTile(2, 2); got != 0 {
		t.Fatalf("water tile island id = %d, want 0", got)
	}
}

func TestIslandNameKnownAndUnknown(t *testing.T) {
	gs := NewGameState(testMap(6, 6, mapgen.TileGrass))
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
