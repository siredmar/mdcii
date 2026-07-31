package game

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestSaveLoadPreservesOriginalResourceComponents(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(
		BuildingBehaviorComp{VisualID: 501, Kind: "Building", Archetype: "Mill"},
		IslandResourceComp{IslandID: 1, Wares: map[string]float64{"Wood": 2}, Capacity: 100, Providers: 2},
		BuildingResourceComp{Wares: map[string]float64{"Flour": 3}, Capacity: 6},
		ProductionComp{Produces: "Flour", ProduceAmount: 1, Inputs: map[string]float64{"Grain": 2}, DepositResource: "IronOre", DepositRemaining: 9, Interval: 18, Elapsed: 4, Active: true},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	ids := loaded.World.Query("game.BuildingBehaviorComp", "game.IslandResourceComp", "game.BuildingResourceComp", "game.ProductionComp")
	if len(ids) != 1 {
		t.Fatalf("loaded resource entity count = %d, want 1", len(ids))
	}
	prod, ok := ecs.GetComponent[ProductionComp](loaded.World, ids[0])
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

func TestUnmarshalLegacyCatalogComponents(t *testing.T) {
	component, err := unmarshalComponent("game.OriginalBuildingComp", json.RawMessage(`{
		"CODID": 501,
		"Kind": "Building",
		"BuildSample": "Mill",
		"ProductionKind": "Production"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	behavior := component.(BuildingBehaviorComp)
	if behavior.VisualID != 501 || behavior.Archetype != "Mill" || behavior.Kind != "Building" || behavior.ProductionKind != "Production" {
		t.Fatalf("legacy building behavior = %+v", behavior)
	}

	component, err = unmarshalComponent("game.FieldComp", json.RawMessage(`{
		"SourceCODID": 1302,
		"FarmCODID": 1301,
		"Resource": "Grain"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	field := component.(FieldComp)
	if field.SourceVisualID != 1302 || field.FarmVisualID != 1301 || field.Resource != "Grain" {
		t.Fatalf("legacy field = %+v", field)
	}

	if _, err := unmarshalComponent("game.OriginalProductionComp", json.RawMessage(`{"Produces":"Flour","Interval":18}`)); err != nil {
		t.Fatal(err)
	}
}

func TestSaveLoadContinuesCatalogProduction(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	producerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 521},
		BuildingAnimationComp{},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
			Elapsed:       1,
			Active:        true,
		},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	loaded.UpdateCatalogProduction(1)

	prod, ok := ecs.GetComponent[ProductionComp](loaded.World, producerID)
	if !ok {
		t.Fatal("missing loaded production component")
	}
	if prod.Elapsed != 0 || prod.Active {
		t.Fatalf("loaded production state after completion = elapsed %.1f active %v, want inactive reset", prod.Elapsed, prod.Active)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](loaded.World, producerID); ok {
		t.Fatal("loaded producer should stop animating after inputs are consumed")
	}
	local, ok := ecs.GetComponent[BuildingResourceComp](loaded.World, producerID)
	if !ok {
		t.Fatal("missing loaded building resources")
	}
	if local.Outbox["Iron"] != 1 {
		t.Fatalf("loaded producer outbox iron = %.0f, want 1", local.Outbox["Iron"])
	}
	if local.Inbox["IronOre"] != 0 || local.Inbox["Wood"] != 0 {
		t.Fatalf("loaded producer inbox after production = %+v, want consumed inputs", local.Inbox)
	}
}

func TestSaveLoadPreservesProductionAnimationMode(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	producerID := gs.World.Spawn(
		BuildingResourceComp{Wares: map[string]float64{}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
			AnimationMode: AnimationByResourceStock,
		},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	prod, ok := ecs.GetComponent[ProductionComp](loaded.World, producerID)
	if !ok {
		t.Fatal("missing loaded production component")
	}
	if prod.AnimationMode != AnimationByResourceStock {
		t.Fatalf("loaded animation mode = %v, want resource-stock", prod.AnimationMode)
	}
}

func TestSaveLoadPreservesBuildingAnimationState(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 130},
	}))
	gs.AdvanceAnimationTimers(0.4)
	gs.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{
			AtlasID:         2001,
			AnimationFrame:  3,
			AnchorOffsetX:   1,
			AnchorOffsetY:   2,
			DrawOffsetY:     -4,
			HasAnchorOffset: true,
		},
		BuildingAnimationComp{TimerID: 130, StartedTick: 1},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	ids := loaded.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp")
	if len(ids) != 1 {
		t.Fatalf("loaded animated visual count = %d, want 1", len(ids))
	}
	if tick, ok := loaded.AnimationTimerTick(130); !ok || tick != 3 {
		t.Fatalf("loaded timer 130 tick = %d found=%v, want 3", tick, ok)
	}
	animation, ok := ecs.GetComponent[BuildingAnimationComp](loaded.World, ids[0])
	if !ok || animation.TimerID != 130 || animation.StartedTick != 1 {
		t.Fatalf("loaded animation = %+v found=%v, want timer 130 started at tick 1", animation, ok)
	}
	loaded.AdvanceAnimationTimers(0.12)
	if tick, _ := loaded.AnimationTimerTick(130); tick != 4 {
		t.Fatalf("loaded timer tick after preserved 10ms remainder + 120ms = %d, want 4", tick)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](loaded.World, ids[0])
	if !ok {
		t.Fatal("missing visual component")
	}
	if vis.AtlasID != 2001 || vis.AnimationFrame != 3 || vis.AnchorOffsetX != 1 || vis.AnchorOffsetY != 2 || vis.DrawOffsetY != -4 || !vis.HasAnchorOffset {
		t.Fatalf("loaded visual = %+v, want saved animation state", *vis)
	}
}

func TestSaveLoadPreservesNamespacedBuildingID(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	want := core.NewBuildingID("test-source", 4201)
	id := gs.World.Spawn(BuildingComp{Type: want, Width: 2, Height: 3, Built: true})

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	building, ok := ecs.GetComponent[BuildingComp](loaded.World, id)
	if !ok {
		t.Fatal("missing loaded building component")
	}
	if building.Type != want {
		t.Fatalf("loaded building ID = %q, want %q", building.Type, want)
	}
}

func TestSaveLoadPreservesCartOriginalWareState(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(
		CartComp{
			State:        CartReturning,
			OwnerID:      7,
			TargetID:     9,
			Path:         []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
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
	loaded, err := loadTestGame(path)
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
	if len(cart.Path) != 2 || cart.Path[0] != (mapgen.TileCoord{X: 1, Y: 1}) || cart.Path[1] != (mapgen.TileCoord{X: 2, Y: 1}) {
		t.Fatalf("loaded cart path = %+v, want saved path", cart.Path)
	}
}

func TestSaveLoadPreservesInboxOutbox(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	producerID := gs.World.Spawn(
		BuildingResourceComp{
			Wares:    map[string]float64{"Iron": 1},
			Inbox:    map[string]float64{"IronOre": 3, "Wood": 2},
			Outbox:   map[string]float64{"Iron": 4},
			Capacity: 10,
		},
		ProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 2},
	)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	res, ok := ecs.GetComponent[BuildingResourceComp](loaded.World, producerID)
	if !ok {
		t.Fatal("missing loaded building resources")
	}
	if res.Inbox["IronOre"] != 3 || res.Inbox["Wood"] != 2 {
		t.Fatalf("loaded inbox = %+v, want IronOre=3 Wood=2", res.Inbox)
	}
	if res.Outbox["Iron"] != 4 {
		t.Fatalf("loaded outbox = %+v, want Iron=4", res.Outbox)
	}
}

func TestLoadGameRebuildsRoadIndex(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	gs.PlaceRoad(2, 2)
	gs.PlaceRoad(3, 2)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	if !loaded.HasRoad(2, 2) || !loaded.HasRoad(3, 2) {
		t.Fatal("loaded game should rebuild the road index for placed roads")
	}
	path2 := loaded.FindPath(mapgen.TileCoord{X: 2, Y: 2}, mapgen.TileCoord{X: 3, Y: 2})
	if len(path2) != 2 {
		t.Fatalf("loaded road path = %v, want 2 tiles", path2)
	}
}

func TestLoadGameRebuildsBuildingOccupancy(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	id := gs.PlaceBuilding(core.House, 2, 2)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}

	for y := 2; y < 4; y++ {
		for x := 2; x < 4; x++ {
			got, found := loaded.GetBuildingAtTile(x, y)
			if !found || got != id {
				t.Fatalf("loaded building at %d,%d = %d found=%v, want %d", x, y, got, found, id)
			}
		}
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
	gs := newTestGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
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
	gs := newTestGameState(testMap(2, 2, mapgen.TileForest))
	if got := countTreeEntities(gs); got != 4 {
		t.Fatalf("initial tree entities = %d, want 4", got)
	}

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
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
