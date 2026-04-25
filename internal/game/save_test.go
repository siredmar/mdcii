package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

func TestSaveLoadPreservesOriginalResourceComponents(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(
		OriginalBuildingComp{CODID: 501, Kind: "Building", BuildSample: "Mill"},
		IslandResourceComp{IslandID: 1, Wares: map[string]float64{"Wood": 2}, Capacity: 100, Providers: 2},
		BuildingResourceComp{Wares: map[string]float64{"Flour": 3}, Capacity: 6},
		OriginalProductionComp{Produces: "Flour", ProduceAmount: 1, Inputs: map[string]float64{"Grain": 2}, DepositResource: "IronOre", DepositRemaining: 9, Interval: 18, Elapsed: 4, Active: true},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGame(path)
	if err != nil {
		t.Fatal(err)
	}

	ids := loaded.World.Query("game.OriginalBuildingComp", "game.IslandResourceComp", "game.BuildingResourceComp", "game.OriginalProductionComp")
	if len(ids) != 1 {
		t.Fatalf("loaded resource entity count = %d, want 1", len(ids))
	}
	prod, ok := ecs.GetComponent[OriginalProductionComp](loaded.World, ids[0])
	if !ok {
		t.Fatal("missing production component")
	}
	if prod.Produces != "Flour" || prod.Inputs["Grain"] != 2 || prod.DepositResource != "IronOre" || prod.DepositRemaining != 9 || prod.Elapsed != 4 || !prod.Active {
		t.Fatalf("loaded production = %+v, want saved values", *prod)
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](loaded.World, ids[0])
	if !ok {
		t.Fatal("missing building resource component")
	}
	if res.Wares["Flour"] != 3 || res.Capacity != 6 {
		t.Fatalf("loaded building resources = %+v, want saved values", *res)
	}
}
