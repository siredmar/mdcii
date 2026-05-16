package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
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

func TestSaveLoadPreservesBuildingAnimationState(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(
		BuildingVisualComp{
			AtlasID:                2001,
			AnimationFrame:         3,
			AnimationElapsed:       0.42,
			AnimationFrameDuration: 0.13,
			AnchorOffsetX:          1,
			AnchorOffsetY:          2,
			DrawOffsetY:            -4,
			HasAnchorOffset:        true,
		},
		BuildingAnimationComp{},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGame(path)
	if err != nil {
		t.Fatal(err)
	}

	ids := loaded.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp")
	if len(ids) != 1 {
		t.Fatalf("loaded animated visual count = %d, want 1", len(ids))
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](loaded.World, ids[0])
	if !ok {
		t.Fatal("missing visual component")
	}
	if vis.AtlasID != 2001 || vis.AnimationFrame != 3 || vis.AnimationElapsed != 0.42 || vis.AnimationFrameDuration != 0.13 || vis.AnchorOffsetX != 1 || vis.AnchorOffsetY != 2 || vis.DrawOffsetY != -4 || !vis.HasAnchorOffset {
		t.Fatalf("loaded visual = %+v, want saved animation state", *vis)
	}
}

func TestSaveLoadPreservesCartOriginalWareState(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(
		CartComp{
			State:        CartReturning,
			OwnerID:      7,
			TargetID:     9,
			Path:         []core.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
			PathIdx:      1,
			Progress:     0.5,
			Speed:        2,
			CarryingWare: "Iron",
			Amount:       5,
		},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGame(path)
	if err != nil {
		t.Fatal(err)
	}

	ids := loaded.World.Query("game.CartComp")
	if len(ids) != 1 {
		t.Fatalf("loaded cart count = %d, want 1", len(ids))
	}
	cart, ok := ecs.GetComponent[CartComp](loaded.World, ids[0])
	if !ok {
		t.Fatal("missing cart component")
	}
	if cart.State != CartReturning || cart.OwnerID != 7 || cart.TargetID != 9 || cart.PathIdx != 1 || cart.Progress != 0.5 || cart.Speed != 2 || cart.CarryingWare != "Iron" || cart.Amount != 5 {
		t.Fatalf("loaded cart = %+v, want saved original ware state", *cart)
	}
	if len(cart.Path) != 2 || cart.Path[0] != (core.TileCoord{X: 1, Y: 1}) || cart.Path[1] != (core.TileCoord{X: 2, Y: 1}) {
		t.Fatalf("loaded cart path = %+v, want saved path", cart.Path)
	}
}

func TestSaveLoadPreservesMapTiles(t *testing.T) {
	m := testMap(3, 2, mapgen.TileWater)
	m.SetTile(0, 0, mapgen.TileGrass)
	m.SetTile(1, 0, mapgen.TileSand)
	m.SetTile(2, 0, mapgen.TileForest)
	m.SetTile(0, 1, mapgen.TileWater)
	m.SetTile(1, 1, mapgen.TileGrass)
	m.SetTile(2, 1, mapgen.TileSand)
	gs := NewGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGame(path)
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			if got, want := loaded.Map.GetTile(x, y), m.GetTile(x, y); got != want {
				t.Fatalf("tile %d,%d = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestLoadGameDoesNotBootstrapDuplicateForestTrees(t *testing.T) {
	gs := NewGameState(testMap(2, 2, mapgen.TileForest))
	if got := countTreeEntities(gs); got != 4 {
		t.Fatalf("initial tree entities = %d, want 4", got)
	}

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGame(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := countTreeEntities(loaded); got != 4 {
		t.Fatalf("loaded tree entities = %d, want saved 4 without duplicates", got)
	}
}

func countTreeEntities(gs *GameState) int {
	count := 0
	for _, id := range gs.World.Query("game.BuildingComp") {
		bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
		if ok && bc.Type == core.Tree {
			count++
		}
	}
	return count
}
