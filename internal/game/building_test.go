package game

import (
	"math"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func testMap(w, h int, fill mapgen.TileType) *mapgen.GameMap {
	m := &mapgen.GameMap{Width: w, Height: h, Seed: 1}
	m.Tiles = make([][]mapgen.TileType, h)
	for y := range m.Tiles {
		m.Tiles[y] = make([]mapgen.TileType, w)
		for x := range m.Tiles[y] {
			m.Tiles[y][x] = fill
		}
	}
	return m
}

func TestPlaceBuildingRotatedStoresFootprintAndVisual(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	id := gs.PlaceBuildingRotated(core.Harbor, 2, 2, 1)

	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildingComp")
	}
	if bc.Width != 3 || bc.Height != 2 || bc.Rotation != 1 {
		t.Fatalf("building footprint = %dx%d rot %d, want 3x2 rot 1", bc.Width, bc.Height, bc.Rotation)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildingVisualComp")
	}
	if vis.AtlasID != 2101 {
		t.Fatalf("atlas id = %d, want 2101", vis.AtlasID)
	}
	br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildRangeComp")
	}
	if br.CenterX != 3 || br.CenterY != 3 {
		t.Fatalf("build range center = %d,%d, want 3,3", br.CenterX, br.CenterY)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("placed harbor should not animate without production")
	}
}

func TestPlacedProductionPreservesCatalogBehavior(t *testing.T) {
	buildingID := core.NewBuildingID("test", 777)
	gs := newTestGameStateWithDefinitions(testMap(10, 10, mapgen.TileGrass), []building.Definition{{
		ID:             buildingID,
		Name:           "Mill",
		Archetype:      "Mill",
		Kind:           building.KindBuilding,
		Width:          1,
		Height:         1,
		VisualID:       777,
		ResidenceGroup: 4,
		GrowthDuration: 12,
		Production: building.Production{
			Kind:          building.ProductionProducer,
			Produces:      "Flour",
			ProduceAmount: 1,
			Interval:      3,
		},
		Animation: building.Animation{Mode: building.AnimationDuringProduction, Steps: 5},
	}})

	id := gs.PlaceBuilding(buildingID, 2, 2)
	behavior, ok := ecs.GetComponent[BuildingBehaviorComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildingBehaviorComp")
	}
	if behavior.VisualID != 777 || behavior.Archetype != "Mill" || behavior.BuildingGroup != 4 || behavior.GrowthDuration != 12 || behavior.AnimationSteps != 5 {
		t.Fatalf("catalog behavior was overwritten: %+v", behavior)
	}
	if _, ok := ecs.GetComponent[ProductionComp](gs.World, id); !ok {
		t.Fatal("missing ProductionComp")
	}
}

func TestPlacedBuildingsCarryTypeCoverageRadius(t *testing.T) {
	for _, btype := range []core.BuildingID{core.Woodcutter, core.House, core.FisherHut} {
		gs := newTestGameState(testMap(20, 20, mapgen.TileGrass))
		id := gs.PlaceBuilding(btype, 5, 5)
		br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
		definition, exists := gs.BuildingDefinition(btype)
		if !exists {
			t.Fatalf("missing definition %q", btype)
		}
		if !ok {
			t.Fatalf("%s missing BuildRangeComp", definition.Name)
		}
		if want := definition.Production.Radius; br.Range != want {
			t.Fatalf("%s build range = %d, want %d", definition.Name, br.Range, want)
		}
	}
}

func TestPlacedWoodcutterDoesNotProduceWithoutFieldWorker(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	id := gs.PlaceBuilding(core.Woodcutter, 2, 2)

	if _, ok := ecs.GetComponent[ProducerComp](gs.World, id); ok {
		t.Fatal("placed woodcutter should not use legacy ProducerComp")
	}
	if _, ok := ecs.GetComponent[ProductionComp](gs.World, id); ok {
		t.Fatal("placed woodcutter should not passively produce via ProductionComp")
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("placed woodcutter missing building resources")
	}
	if res.Capacity != 4 {
		t.Fatalf("placed woodcutter capacity = %.0f, want 4", res.Capacity)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("field-backed woodcutter should not animate as a passive producer")
	}

	gs.UpdateProduction(80)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("field-backed woodcutter should not animate as a passive producer")
	}
	res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if got := res.Outbox["Wood"]; got != 0 {
		t.Fatalf("wood after passive production ticks = %.0f, want 0", got)
	}
}

func TestResourceStockAnimationTracksOutboxCollection(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	ownerID := gs.World.Spawn(IslandComp{IslandID: 1})
	gs.World.Spawn(IslandResourceComp{
		IslandID:  1,
		Wares:     map[string]float64{"Wood": 47},
		Capacity:  50,
		Providers: 1,
	})
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 5},
		ProductionComp{
			Produces:       "Wood",
			ProduceAmount:  1,
			Interval:       8,
			AnimationMode:  AnimationByResourceStock,
			AnimationSteps: 5,
		},
	)

	prod, _ := ecs.GetComponent[ProductionComp](gs.World, id)
	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	gs.syncProductionAnimationFrame(id, prod, res)

	cart := &CartComp{OwnerID: ownerID, TargetID: id, Amount: 3}
	gs.cartPickupProducedGoods(cart)

	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources after collection")
	}
	if got := res.Outbox["Wood"]; got != 2 {
		t.Fatalf("wood outbox after collection = %.0f, want 2", got)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing building visual after collection")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("resource-stock frame after collection = %d, want 2", vis.AnimationFrame)
	}
}

func TestFieldWorkerDeliveryAdvancesResourceStockAnimation(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 2001},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
		ProductionComp{
			Produces:       "Wood",
			AnimationMode:  AnimationByResourceStock,
			AnimationSteps: 4,
		},
	)

	gs.depositFieldWorkerResource(&FieldWorkerComp{FarmID: id, CarryingResource: "Wood", Amount: 1})

	visual, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing building visual after field-worker delivery")
	}
	if visual.AnimationFrame != 1 {
		t.Fatalf("resource-stock frame after field-worker delivery = %d, want 1", visual.AnimationFrame)
	}
}

func TestBuildingVisualCatalogOverridesDefaults(t *testing.T) {
	catalog := BuildingVisualCatalog{core.Woodcutter: {AtlasID: 529}}
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	gs.SetBuildingVisualCatalog(catalog)
	id := gs.PlaceBuilding(core.Woodcutter, 2, 2)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AtlasID != 529 {
		t.Fatalf("atlas id = %d, want 529", vis.AtlasID)
	}
}

func TestBuildingVisualCatalogValidatesAtlasIDs(t *testing.T) {
	catalog := BuildingVisualCatalog{
		core.House: {AtlasID: 606},
	}

	if err := catalog.ValidateAtlasIDs(func(id int) bool { return id == 606 }); err != nil {
		t.Fatalf("valid catalog failed: %v", err)
	}
	if err := catalog.ValidateAtlasIDs(func(id int) bool { return false }); err == nil {
		t.Fatal("missing atlas id was accepted")
	}
}

func TestCuratedBuildingFootprintsMatchCODVisuals(t *testing.T) {
	tests := []struct {
		btype core.BuildingID
		w     int
		h     int
	}{
		{btype: core.Harbor, w: 2, h: 3},
		{btype: core.Marketplace, w: 4, h: 3},
		{btype: core.House, w: 2, h: 2},
		{btype: core.FisherHut, w: 1, h: 1},
		{btype: core.Woodcutter, w: 2, h: 2},
	}
	state := newTestGameState(testMap(1, 1, mapgen.TileGrass))
	for _, tt := range tests {
		def, _ := state.BuildingDefinition(tt.btype)
		if def.Width != tt.w || def.Height != tt.h {
			t.Fatalf("%s footprint = %dx%d, want %dx%d", def.Name, def.Width, def.Height, tt.w, tt.h)
		}
	}
}

func TestAtlasBuildingAnchorOffsetsStayInsideRotatedFootprints(t *testing.T) {
	state := newTestGameState(testMap(1, 1, mapgen.TileGrass))
	for _, btype := range []core.BuildingID{core.Harbor, core.Marketplace, core.House, core.FisherHut, core.Woodcutter} {
		def, _ := state.BuildingDefinition(btype)
		for rot := 0; rot < 4; rot++ {
			w, h := RotatedFootprint(def.Width, def.Height, rot)
			offX, offY := layout.AnchorTileOffset(def.Width, def.Height, rot)
			if offX < 0 || offX >= w || offY < 0 || offY >= h {
				t.Fatalf("%s rot %d anchor offset = %d,%d outside footprint %dx%d", def.Name, rot, offX, offY, w, h)
			}
		}
	}
}

func TestCanPlaceBuildingAllowsReplacingTreesOnly(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	gs.PlaceBuilding(core.Marketplace, 0, 0)
	treeID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	gs.RebuildBuildingOccupancy()
	if !gs.CanPlaceBuilding(core.Woodcutter, 4, 4) {
		t.Fatal("woodcutter should be placeable over a tree")
	}

	id := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	if gs.World.Alive(treeID) {
		t.Fatal("tree was not removed")
	}
	if gs.Map.GetTile(4, 4) != mapgen.TileGrass {
		t.Fatal("tree tile was not restored to grass")
	}
	if _, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); !ok {
		t.Fatal("woodcutter missing atlas visual")
	}

	if gs.CanPlaceBuilding(core.House, 4, 4) {
		t.Fatal("house should not be placeable over an existing building")
	}
}

func TestCanPlaceBuildingRequiresEntireFootprintInsideCombinedHubRanges(t *testing.T) {
	gs := newTestGameState(testMap(20, 8, mapgen.TileGrass))
	spawnBuildAreaHub(gs, 2, 2, 2)
	spawnBuildAreaHub(gs, 12, 2, 2)

	if !gs.CanPlaceBuilding(core.House, 3, 2) {
		t.Fatal("house fully inside the first hub range should be placeable")
	}
	if !gs.CanPlaceBuilding(core.House, 11, 2) {
		t.Fatal("house fully inside the second hub range should be placeable")
	}
	if gs.CanPlaceBuilding(core.House, 4, 2) {
		t.Fatal("house with part of its footprint outside all hub ranges should not be placeable")
	}
	if gs.CanPlaceBuilding(core.House, 7, 2) {
		t.Fatal("house between the two hub ranges should not be placeable")
	}
}

func TestBuildAreaDoesNotCrossIslandBoundary(t *testing.T) {
	gameMap := testMap(11, 5, mapgen.TileGrass)
	for y := 0; y < gameMap.Height; y++ {
		gameMap.SetTile(5, y, mapgen.TileWater)
	}
	gs := newTestGameState(gameMap)
	spawnBuildAreaHub(gs, 4, 2, 10)

	if !gs.BuildAreaContainsTile(4, 2) {
		t.Fatal("hub island tile should be inside the build area")
	}
	if gs.BuildAreaContainsTile(6, 2) {
		t.Fatal("nearby island borrowed the first island's build area")
	}
}

func TestHarborCanBootstrapOutsideExistingBuildArea(t *testing.T) {
	gameMap := testMap(8, 8, mapgen.TileGrass)
	for x := 0; x < gameMap.Width; x++ {
		gameMap.SetTile(x, 0, mapgen.TileWater)
	}
	gs := newTestGameState(gameMap)

	if !gs.CanPlaceBuilding(core.Harbor, 2, 1) {
		t.Fatal("harbor should establish the first build area")
	}
	if gs.CanPlaceBuilding(core.House, 4, 4) {
		t.Fatal("non-harbor building should require an existing build area")
	}
}

func TestCanPlaceRoadRequiresBuildArea(t *testing.T) {
	gs := newTestGameState(testMap(12, 6, mapgen.TileGrass))
	spawnBuildAreaHub(gs, 2, 2, 2)

	if !gs.CanPlaceRoad(3, 2) {
		t.Fatal("road inside a hub range should be placeable")
	}
	if gs.CanPlaceRoad(8, 2) {
		t.Fatal("road outside all hub ranges should not be placeable")
	}
}

func spawnBuildAreaHub(gs *GameState, x, y, radius int) ecs.EntityID {
	return gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{Type: core.Marketplace, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: gs.IslandIDAtTile(x, y)},
		BuildRangeComp{Range: radius, CenterX: x, CenterY: y},
	)
}

func TestGetBuildingAtTileReturnsUniqueEntityForFullFootprint(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	id := gs.PlaceBuildingRotated(core.Marketplace, 2, 3, 0)

	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		t.Fatal("missing building comp")
	}
	for dy := 0; dy < bc.Height; dy++ {
		for dx := 0; dx < bc.Width; dx++ {
			got, found := gs.GetBuildingAtTile(2+dx, 3+dy)
			if !found || got != id {
				t.Fatalf("building at footprint tile %d,%d = %d found=%v, want %d", 2+dx, 3+dy, got, found, id)
			}
		}
	}

	visualID := gs.World.Spawn(
		PositionComp{X: 0, Y: 0},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		NonBlockingComp{},
	)
	gs.RebuildBuildingOccupancy()
	if got, found := gs.GetBuildingAtTile(0, 0); found {
		t.Fatalf("non-blocking visual %d selected as building %d", visualID, got)
	}

	gs.DeleteBuilding(id)
	for dy := 0; dy < bc.Height; dy++ {
		for dx := 0; dx < bc.Width; dx++ {
			if got, found := gs.GetBuildingAtTile(2+dx, 3+dy); found {
				t.Fatalf("deleted building remains at footprint tile %d,%d as %d", 2+dx, 3+dy, got)
			}
		}
	}
}

func TestRebuildBuildingOccupancyIndexesDirectSpawnsWithStableOverlap(t *testing.T) {
	gs := newTestGameStateWithOptions(testMap(4, 4, mapgen.TileGrass), GameStateOptions{SpawnForestTrees: false})
	nonBlockingID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		NonBlockingComp{},
	)
	firstBlockingID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
	)
	secondBlockingID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)

	gs.RebuildBuildingOccupancy()
	got, found := gs.GetBuildingAtTile(1, 1)
	if !found || got != firstBlockingID {
		t.Fatalf("overlap lookup = %d found=%v, want lowest blocking entity %d (non-blocking %d excluded, later blocking %d)", got, found, firstBlockingID, nonBlockingID, secondBlockingID)
	}
}

func TestUpdateCatalogProductionContinuousModeStartsIndependentPhase(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 100},
	}))
	gs.AdvanceAnimationTimers(0.2)
	id := gs.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Inbox: map[string]float64{"Grain": 10}, Capacity: 5},
		ProductionComp{
			Produces:      "Flour",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"Grain": 1},
			Interval:      2,
			AnimationMode: AnimationDuringProduction,
		},
	)

	gs.UpdateCatalogProduction(1)
	animation, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if !ok {
		t.Fatal("active production animation should carry BuildingAnimationComp")
	}
	if animation.TimerID != 100 || animation.StartedTick != 2 {
		t.Fatalf("animation = %+v, want timer 100 started at tick 2", *animation)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("production animation frame after production tick = %d, want 0 (frames driven by time-based updater)", vis.AnimationFrame)
	}

	gs.AdvanceAnimationTimers(0.25)
	gs.UpdateCatalogProduction(0)
	animation, _ = ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if animation.StartedTick != 2 {
		t.Fatalf("active producer start changed to %v, want 2", animation.StartedTick)
	}
}

func TestContinuousAnimationStopsAtIdleAndRestartsFromBeginning(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 100},
	}))
	id := gs.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 501, AnimationFrame: 7},
	)
	gs.AdvanceAnimationTimers(0.2)

	gs.setBuildingAnimationActive(id, true)
	animation, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if !ok || animation.StartedTick != 2 {
		t.Fatalf("first start = %+v found=%v, want StartedTick 2", animation, ok)
	}
	visual, _ := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if visual.AnimationFrame != 0 {
		t.Fatalf("frame at first start = %d, want idle 0", visual.AnimationFrame)
	}

	gs.AdvanceAnimationTimers(1)
	gs.setBuildingAnimationActive(id, true)
	animation, _ = ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if animation.StartedTick != 2 {
		t.Fatalf("active start changed to %v, want 2", animation.StartedTick)
	}

	gs.setBuildingAnimationActive(id, false)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("stopped animation still has BuildingAnimationComp")
	}
	visual, _ = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if visual.AnimationFrame != 0 {
		t.Fatalf("stopped frame = %d, want idle 0", visual.AnimationFrame)
	}

	gs.AdvanceAnimationTimers(0.3)
	gs.setBuildingAnimationActive(id, true)
	animation, _ = ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if animation.StartedTick != 15 {
		t.Fatalf("restart tick = %v, want 15", animation.StartedTick)
	}
}

func TestUpdateCatalogProductionOnProduceStepsFramePerUnit(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 5, "Wood": 5}, Capacity: 10},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
			AnimationMode: AnimationByResourceStock,
		},
	)

	// 5s at 2s interval -> 2 completed production cycles.
	gs.UpdateCatalogProduction(5)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("resource-stock producer must not carry BuildingAnimationComp")
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("resource-stock frame after 2 cycles = %d, want 2", vis.AnimationFrame)
	}

	// The shared clock must not touch a producer without BuildingAnimationComp.
	gs.AdvanceAnimationTimers(1)
	vis, ok = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp after animation update")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("resource-stock frame after time-based update = %d, want unchanged 2", vis.AnimationFrame)
	}
}

func TestDebugInfiniteResourcesKeepsProducersRunningWithoutInputs(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.DebugInfiniteResources = true
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 90},
	}))

	continuousID := gs.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Wares: map[string]float64{}, Capacity: 5},
		ProductionComp{
			Produces:      "Flour",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"Grain": 2},
			Interval:      2,
			AnimationMode: AnimationDuringProduction,
		},
	)
	onProduceID := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Wares: map[string]float64{}, Capacity: 3},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
			AnimationMode: AnimationByResourceStock,
		},
	)

	// 5s at 2s interval -> 2 completed cycles for each, despite no inputs stocked.
	gs.UpdateCatalogProduction(5)

	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, continuousID); !ok {
		t.Fatal("continuous debug producer should animate while producing")
	}
	prod, _ := ecs.GetComponent[ProductionComp](gs.World, continuousID)
	if !prod.Active {
		t.Fatal("continuous debug producer should stay active with infinite resources")
	}

	vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, onProduceID)
	if vis.AnimationFrame != 2 {
		t.Fatalf("resource-stock debug frame after 2 cycles = %d, want 2", vis.AnimationFrame)
	}
	prod, _ = ecs.GetComponent[ProductionComp](gs.World, onProduceID)
	if !prod.Active {
		t.Fatal("resource-stock debug producer should stay active with infinite resources")
	}
}

func TestUpdateCatalogProductionConsumesInputsAndControlsAnimation(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 90},
	}))
	id := gs.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
		},
	)

	gs.UpdateCatalogProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); !ok {
		t.Fatal("producer should animate while production is in progress")
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Outbox["Iron"] != 0 {
		t.Fatalf("iron after 1s = %v, want 0", res.Outbox["Iron"])
	}

	gs.UpdateCatalogProduction(1)
	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Outbox["Iron"] != 1 || res.Inbox["IronOre"] != 0 || res.Inbox["Wood"] != 0 {
		t.Fatalf("wares after production = inbox %+v outbox %+v, want iron=1 ore=0 wood=0", res.Inbox, res.Outbox)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("producer should stop animating when inputs are exhausted")
	}
}

func TestUpdateCatalogProductionStopsAtLocalCapacity(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 4}, Capacity: 5},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 1},
	)

	gs.UpdateCatalogProduction(1.5)

	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Outbox["Wood"] != 5 {
		t.Fatalf("wood stock = %v, want capped at 5", res.Outbox["Wood"])
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("producer should stop animating at local capacity")
	}
	prod, ok := ecs.GetComponent[ProductionComp](gs.World, id)
	if !ok {
		t.Fatal("missing production component")
	}
	if prod.Elapsed != 0 || prod.Active {
		t.Fatalf("production state at capacity = elapsed %.1f active %v, want reset inactive", prod.Elapsed, prod.Active)
	}
}

func TestProductionStartsWithMinimumOnePerInput(t *testing.T) {
	// Recipe needs 3 IronOre + 2 Wood per cycle, but the building only holds
	// 1 of each. Production must still run once (min 1 per good satisfied),
	// consuming what's available without going negative.
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingResourceComp{
			Inbox:    map[string]float64{"IronOre": 1, "Wood": 1},
			Outbox:   map[string]float64{},
			Capacity: 5,
		},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 3, "Wood": 2},
			Interval:      1,
		},
	)

	gs.UpdateCatalogProduction(1)

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if res.Outbox["Iron"] != 1 {
		t.Fatalf("iron produced with partial inputs = %.0f, want 1", res.Outbox["Iron"])
	}
	if res.Inbox["IronOre"] != 0 || res.Inbox["Wood"] != 0 {
		t.Fatalf("inbox after partial consume = %+v, want both drained to 0 (not negative)", res.Inbox)
	}

	// With inbox empty, no further production.
	gs.UpdateCatalogProduction(1)
	res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if res.Outbox["Iron"] != 1 {
		t.Fatalf("iron after empty inbox = %.0f, want still 1", res.Outbox["Iron"])
	}
}

func TestProductionStopsWhenOutboxFull(t *testing.T) {
	// Outbox already at capacity: production must not run even with inputs.
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingResourceComp{
			Inbox:    map[string]float64{"Grain": 10},
			Outbox:   map[string]float64{"Flour": 5},
			Capacity: 5,
		},
		ProductionComp{
			Produces:      "Flour",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"Grain": 1},
			Interval:      1,
		},
	)

	gs.UpdateCatalogProduction(3)

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if res.Outbox["Flour"] != 5 {
		t.Fatalf("flour = %.0f, want stay at full capacity 5", res.Outbox["Flour"])
	}
	if res.Inbox["Grain"] != 10 {
		t.Fatalf("grain consumed while outbox full = %.0f, want untouched 10", res.Inbox["Grain"])
	}
	prod, _ := ecs.GetComponent[ProductionComp](gs.World, id)
	if prod.Active {
		t.Fatal("producer should be inactive while outbox is full")
	}
}

func TestCatalogProductionConsumesInboxNotIslandStorage(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.AddIslandCapacityProvider(1)
	resComp, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources")
	}
	// Island stock must not be consumed directly by production; only delivered
	// Inbox inputs are. Transport (carts) is responsible for moving island
	// stock into the producer Inbox.
	resComp.Wares["IronOre"] = 5
	resComp.Wares["Wood"] = 5
	ecs.SetComponent(gs.World, resID, *resComp)

	id := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      1,
		},
	)

	gs.UpdateCatalogProduction(1)

	resComp, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after production")
	}
	if got := resComp.Wares["IronOre"]; got != 5 {
		t.Fatalf("island iron ore should be untouched by production, got %.0f", got)
	}
	if got := resComp.Wares["Wood"]; got != 5 {
		t.Fatalf("island wood should be untouched by production, got %.0f", got)
	}

	local, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if got := local.Inbox["IronOre"]; got != 0 {
		t.Fatalf("expected inbox iron ore consumed, got %.0f", got)
	}
	if got := local.Inbox["Wood"]; got != 0 {
		t.Fatalf("expected inbox wood consumed, got %.0f", got)
	}
	if got := local.Outbox["Iron"]; got != 1 {
		t.Fatalf("expected produced iron in outbox, got %.0f", got)
	}
}

func TestCatalogProductionRequiresAllInputs(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))

	id := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      1,
		},
	)

	gs.UpdateCatalogProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("smelter should not animate without wood")
	}
	local, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing smelter resources")
	}
	if local.Outbox["Iron"] != 0 || local.Inbox["IronOre"] != 1 {
		t.Fatalf("blocked smelter changed wares: inbox %+v outbox %+v", local.Inbox, local.Outbox)
	}

	local.Inbox["Wood"] = 1
	ecs.SetComponent(gs.World, id, *local)
	gs.UpdateCatalogProduction(1)
	local, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing smelter resources after providing wood")
	}
	if local.Inbox["IronOre"] != 0 || local.Inbox["Wood"] != 0 {
		t.Fatalf("smelter inbox after producing = %+v, want ore=0 wood=0", local.Inbox)
	}
	if local.Outbox["Iron"] != 1 {
		t.Fatalf("smelter outbox iron = %.0f, want 1", local.Outbox["Iron"])
	}
}

func TestCatalogProductionResetsElapsedWhenInactive(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
		},
	)

	gs.UpdateCatalogProduction(1)
	prod, ok := ecs.GetComponent[ProductionComp](gs.World, id)
	if !ok {
		t.Fatal("missing production component")
	}
	if prod.Elapsed != 1 {
		t.Fatalf("elapsed while active = %.0f, want 1", prod.Elapsed)
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	res.Inbox["Wood"] = 0
	ecs.SetComponent(gs.World, id, *res)

	gs.UpdateCatalogProduction(1)
	prod, ok = ecs.GetComponent[ProductionComp](gs.World, id)
	if !ok {
		t.Fatal("missing production component after inactive tick")
	}
	if prod.Elapsed != 0 || prod.Active {
		t.Fatalf("inactive production state = elapsed %.0f active %v, want reset inactive", prod.Elapsed, prod.Active)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("producer should not animate while inactive")
	}

	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources after inactive tick")
	}
	res.Inbox["Wood"] = 1
	ecs.SetComponent(gs.World, id, *res)
	gs.UpdateCatalogProduction(1)
	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources after restart")
	}
	if res.Outbox["Iron"] != 0 {
		t.Fatalf("iron after resumed half interval = %.0f, want 0", res.Outbox["Iron"])
	}
}

func TestIslandCapacityProvidersFollowPlacedBuildings(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))

	harborID := gs.PlaceBuildingRotated(core.Harbor, 1, 1, 0)
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 3, 1, 0)

	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources")
	}
	if res.Providers != 2 || res.Capacity != 100 {
		t.Fatalf("expected two providers with 100 capacity, got providers=%d capacity=%.0f", res.Providers, res.Capacity)
	}
	res.Wares["Wood"] = 80

	gs.DeleteBuilding(marketID)
	res, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after deleting market")
	}
	if res.Providers != 1 || res.Capacity != 50 {
		t.Fatalf("expected one provider with 50 capacity, got providers=%d capacity=%.0f", res.Providers, res.Capacity)
	}
	if res.Wares["Wood"] != 80 {
		t.Fatalf("stored wood changed after capacity decrease: %.0f, want 80", res.Wares["Wood"])
	}

	gs.DeleteBuilding(harborID)
	res, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources to remain after deleting last provider")
	}
	if res.Providers != 0 || res.Capacity != 0 {
		t.Fatalf("expected no providers with 0 capacity, got providers=%d capacity=%.0f", res.Providers, res.Capacity)
	}
	if res.Wares["Wood"] != 80 {
		t.Fatalf("stored wood changed after last provider deletion: %.0f, want 80", res.Wares["Wood"])
	}
}

func TestDeleteImportedCapacityProviders(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	warehouseID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 2101, Kind: "Headquarters", Archetype: "Warehouse"},
	)
	marketID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 809, Kind: "Building", Archetype: "Market"},
	)
	gs.ConfigureCapacityProviderBuilding(warehouseID, 1, 1, 1, 1, 1, core.Harbor, 10)
	gs.ConfigureCapacityProviderBuilding(marketID, 1, 2, 1, 1, 1, core.Marketplace, 8)
	warehouseHarbor, ok := ecs.GetComponent[HarborComp](gs.World, warehouseID)
	if !ok {
		t.Fatal("expected imported warehouse harbor component")
	}
	if info, ok := gs.Islands[1]; !ok || !info.HasHarbor || info.HarborID != warehouseID {
		t.Fatalf("imported warehouse harbor info = %+v ok=%v, want %d", info, ok, warehouseID)
	}
	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources")
	}
	res.Wares["Wood"] = 80

	gs.DeleteBuilding(marketID)
	res, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after imported market delete")
	}
	if res.Providers != 1 || res.Capacity != 50 {
		t.Fatalf("after imported market delete providers=%d capacity=%.0f, want 1/50", res.Providers, res.Capacity)
	}
	if res.Wares["Wood"] != 80 {
		t.Fatalf("stored wood changed after imported market delete: %.0f, want 80", res.Wares["Wood"])
	}

	gs.DeleteBuilding(warehouseID)
	res, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after imported warehouse delete")
	}
	if res.Providers != 0 || res.Capacity != 0 {
		t.Fatalf("after imported warehouse delete providers=%d capacity=%.0f, want 0/0", res.Providers, res.Capacity)
	}
	if res.Wares["Wood"] != 80 {
		t.Fatalf("stored wood changed after imported warehouse delete: %.0f, want 80", res.Wares["Wood"])
	}
	if info, ok := gs.Islands[1]; !ok || info.HasHarbor || info.HarborID != 0 {
		t.Fatalf("imported warehouse delete left harbor info = %+v ok=%v", info, ok)
	}
	for _, cartID := range warehouseHarbor.CartIDs {
		if gs.World.Alive(cartID) {
			t.Fatalf("imported warehouse delete left cart %d alive", cartID)
		}
	}
}

func TestDeleteImportedBuildingPopulationSideEffects(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	gs.World.Spawn(SettlementComp{IslandID: 1, Population: 20})
	marketID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 809, Kind: "Building", Archetype: "Market"},
	)
	residenceID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 606, Kind: "Building", ProductionKind: "Residence"},
	)

	gs.DeleteBuilding(marketID)
	settlement := settlementForIsland(t, gs, 1)
	if settlement.Population != 20 {
		t.Fatalf("population after imported market delete = %d, want 20", settlement.Population)
	}

	gs.DeleteBuilding(residenceID)
	settlement = settlementForIsland(t, gs, 1)
	if settlement.Population != 15 {
		t.Fatalf("population after imported residence delete = %d, want 15", settlement.Population)
	}
}

func settlementForIsland(t *testing.T, gs *GameState, islandID int) *SettlementComp {
	t.Helper()
	for _, id := range gs.World.Query("game.SettlementComp") {
		settlement, ok := ecs.GetComponent[SettlementComp](gs.World, id)
		if ok && settlement.IslandID == islandID {
			return settlement
		}
	}
	t.Fatalf("missing settlement for island %d", islandID)
	return nil
}

func TestCartDepositAddsLegacyGoodsToIslandResources(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)

	cart := &CartComp{OwnerID: ownerID, CarryingWare: core.Wood, Amount: 30}
	gs.cartDepositGoods(cart)

	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := res.Wares["Wood"]; got != 30 {
		t.Fatalf("island wood after cart deposit = %.0f, want 30", got)
	}
	if cart.Amount != 0 || cart.CarryingWare != "" || cart.State != CartIdle {
		t.Fatalf("cart was not reset after deposit: %+v", *cart)
	}

	cart = &CartComp{OwnerID: ownerID, CarryingWare: core.Wood, Amount: 40}
	gs.cartDepositGoods(cart)
	res, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources after second deposit")
	}
	if got := res.Wares["Wood"]; got != 50 {
		t.Fatalf("island wood should cap at 50, got %.0f", got)
	}
}

func TestCartDepositUsesIslandCapacityBeyondLegacyStorage(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	gs.AddIslandCapacityProvider(1)

	cart := &CartComp{OwnerID: ownerID, CarryingWare: core.Wood, Amount: 80}
	gs.cartDepositGoods(cart)

	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := res.Wares["Wood"]; got != 80 {
		t.Fatalf("island wood after cart deposit = %.0f, want 80", got)
	}
	storage, ok := ecs.GetComponent[StorageComp](gs.World, ownerID)
	if !ok {
		t.Fatal("missing storage")
	}
	if got := storage.Wares[core.Wood]; got != 50 {
		t.Fatalf("legacy storage wood = %.0f, want local mirror capped at 50", got)
	}
}

func TestCartDepositCapacityPolicies(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))

	legacyOwner := gs.World.Spawn(
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 0},
	)
	if space := gs.cartDepositSpace(legacyOwner, "Wood"); !math.IsInf(space, 1) {
		t.Fatalf("legacy zero-capacity space = %v, want unlimited", space)
	}
	legacyCart := &CartComp{OwnerID: legacyOwner, CarryingWare: core.Wood, Amount: 80}
	gs.cartDepositGoods(legacyCart)
	legacyStorage, _ := ecs.GetComponent[StorageComp](gs.World, legacyOwner)
	if got := legacyStorage.Wares[core.Wood]; got != 80 {
		t.Fatalf("legacy zero-capacity mirror = %.0f, want 80", got)
	}

	islandOwner := gs.World.Spawn(IslandComp{IslandID: 99})
	resourcesID := gs.World.Spawn(IslandResourceComp{
		IslandID: 99,
		Wares:    map[string]float64{"Wood": 4},
		Capacity: 0,
	})
	if space := gs.cartDepositSpace(islandOwner, "Wood"); space != 0 {
		t.Fatalf("island zero-capacity space = %v, want 0", space)
	}

	resources, _ := ecs.GetComponent[IslandResourceComp](gs.World, resourcesID)
	resources.Capacity = 10
	ecs.SetComponent(gs.World, resourcesID, *resources)
	if space := gs.cartDepositSpace(islandOwner, "Wood"); space != 6 {
		t.Fatalf("bounded island space = %v, want 6", space)
	}

	resources.Wares["Wood"] = 12
	ecs.SetComponent(gs.World, resourcesID, *resources)
	if space := gs.cartDepositSpace(islandOwner, "Wood"); space != 0 {
		t.Fatalf("overfull island space = %v, want 0", space)
	}
}

func TestAddIslandWareRequiresCapacity(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	gs.World.Spawn(IslandResourceComp{
		IslandID: 1,
		Wares:    map[string]float64{"Wood": 12},
	})

	if added := gs.AddIslandWare(1, core.Wood, 5); added != 0 {
		t.Fatalf("added with zero capacity = %.0f, want 0", added)
	}
	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if res.Wares["Wood"] != 12 {
		t.Fatalf("wood changed with zero capacity: %.0f, want 12", res.Wares["Wood"])
	}
}

func TestCartPickupOriginalGoodsMovesLocalStockToIslandResources(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 13}, Capacity: 20},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 2}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.CarryingWare != core.Wood || cart.Amount != 10 {
		t.Fatalf("cart after pickup = %+v, want returning with 10 wood", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Outbox["Wood"]; got != 3 {
		t.Fatalf("producer wood after pickup = %.0f, want 3", got)
	}

	gs.cartDepositGoods(cart)
	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := islandRes.Wares["Wood"]; got != 10 {
		t.Fatalf("island wood after original pickup deposit = %.0f, want 10", got)
	}
}

func TestCartPickupOriginalGoodsRespectsIslandCapacity(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	islandRes, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	islandRes.Wares["Iron"] = 48
	ecs.SetComponent(gs.World, resID, *islandRes)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Outbox: map[string]float64{"Iron": 6}, Capacity: 10},
		ProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.CarryingWare != "Iron" || cart.Amount != 2 {
		t.Fatalf("cart after capped pickup = %+v, want returning with 2 iron", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Outbox["Iron"]; got != 4 {
		t.Fatalf("producer iron after capped pickup = %.0f, want 4", got)
	}

	gs.cartDepositGoods(cart)
	islandRes, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources after deposit")
	}
	if got := islandRes.Wares["Iron"]; got != 50 {
		t.Fatalf("island iron after capped deposit = %.0f, want 50", got)
	}
}

func TestCartDoesNotPickupOriginalGoodsWhenIslandStorageFull(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(IslandComp{IslandID: 1})
	gs.AddIslandCapacityProvider(1)
	islandRes, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	islandRes.Wares["Iron"] = 50
	ecs.SetComponent(gs.World, resID, *islandRes)
	targetID := gs.World.Spawn(
		PositionComp{X: 3, Y: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Iron": 6}, Capacity: 10},
		ProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{OwnerID: ownerID, TargetID: targetID, Path: []mapgen.TileCoord{{X: 1, Y: 1}, {X: 3, Y: 1}}}
	gs.cartPickupGoods(cart)

	if cart.State != CartIdle || cart.Amount != 0 || cart.CarryingWare != "" {
		t.Fatalf("cart after full-storage pickup = %+v, want idle empty", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Outbox["Iron"]; got != 6 {
		t.Fatalf("producer iron after refused pickup = %.0f, want 6", got)
	}
}

func TestCartMovesNonLegacyOriginalGoodsToIslandResources(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.Ware]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Outbox: map[string]float64{"Iron": 6}, Capacity: 10},
		ProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.CarryingWare != "Iron" || cart.Amount != 6 {
		t.Fatalf("cart after iron pickup = %+v, want returning with 6 iron", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Outbox["Iron"]; got != 0 {
		t.Fatalf("producer iron after pickup = %.0f, want 0", got)
	}

	gs.cartDepositGoods(cart)
	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := islandRes.Wares["Iron"]; got != 6 {
		t.Fatalf("island iron after original pickup deposit = %.0f, want 6", got)
	}
	storage, ok := ecs.GetComponent[StorageComp](gs.World, ownerID)
	if !ok {
		t.Fatal("missing storage")
	}
	if got := storage.Wares[core.Tools]; got != 0 {
		t.Fatalf("non-legacy iron leaked into legacy storage as tools: %.0f", got)
	}
}

func TestCartFindProducerIncludesNonLegacyOriginalGoods(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
		BuildRangeComp{Range: 8, CenterX: 1, CenterY: 1},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		PositionComp{X: 3, Y: 1},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Iron": 1}, Capacity: 10},
		ProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)
	gs.PlaceRoad(2, 1)

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)
	gs.cartFindProducer(cartID, cart)

	if cart.State != CartGoingToProducer || cart.TargetID != targetID || len(cart.Path) == 0 {
		t.Fatalf("cart did not target iron producer: %+v", *cart)
	}
}

func TestCartDeliversInputToStarvedConnectedProducer(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
		BuildRangeComp{Range: 8, CenterX: 1, CenterY: 1},
	)
	gs.AddIslandCapacityProvider(1)
	// Island holds an input the producer needs.
	gs.AddIslandWare(1, "IronOre", 25)
	targetID := gs.World.Spawn(
		PositionComp{X: 3, Y: 1},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 20},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1},
			Interval:      8,
		},
	)
	gs.PlaceRoad(2, 1)

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)

	if !gs.cartFindDelivery(cartID, cart) {
		t.Fatal("expected a delivery job to the starved producer")
	}
	if cart.State != CartDeliveringToProducer || cart.TargetID != targetID {
		t.Fatalf("cart delivery job = %+v, want delivering to %d", *cart, targetID)
	}
	if cart.DeliverWare != "IronOre" {
		t.Fatalf("delivery ware = %q, want IronOre", cart.DeliverWare)
	}
	if cart.DeliverAmount != cartMaxLoad {
		t.Fatalf("delivery amount = %.0f, want capped at %.0f", cart.DeliverAmount, cartMaxLoad)
	}
	// Island stock was reserved (debited) when the cart loaded.
	islandRes, _, _ := gs.IslandResources(1)
	if got := islandRes.Wares["IronOre"]; got != 15 {
		t.Fatalf("island ore after reservation = %.0f, want 15", got)
	}

	// Arrive and deposit into the producer's Inbox.
	gs.cartDeliverToProducer(cart)
	if cart.State != CartReturningEmpty {
		t.Fatalf("cart after delivery = %v, want returning empty", cart.State)
	}
	if cart.DeliverWare != "" || cart.DeliverAmount != 0 {
		t.Fatalf("cart delivery fields not cleared: %+v", *cart)
	}
	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if got := res.Inbox["IronOre"]; got != 10 {
		t.Fatalf("producer inbox ore after delivery = %.0f, want 10", got)
	}
}

func TestCartDeliveryIgnoresDisconnectedProducer(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
	)
	gs.AddIslandCapacityProvider(1)
	gs.AddIslandWare(1, "IronOre", 25)
	// Producer far away, no road connecting it to the hub.
	gs.World.Spawn(
		PositionComp{X: 6, Y: 6},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Capacity: 20},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1},
			Interval:      8,
		},
	)

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)

	if gs.cartFindDelivery(cartID, cart) {
		t.Fatalf("expected no delivery to disconnected producer, got %+v", *cart)
	}
	// Island stock untouched.
	islandRes, _, _ := gs.IslandResources(1)
	if got := islandRes.Wares["IronOre"]; got != 25 {
		t.Fatalf("island ore after refused delivery = %.0f, want 25", got)
	}
}

func TestCartDeliveryStopsWhenInboxSatisfied(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
	)
	gs.AddIslandCapacityProvider(1)
	gs.AddIslandWare(1, "IronOre", 25)
	// Inbox already holds one full cycle's worth of input; no delivery needed.
	gs.World.Spawn(
		PositionComp{X: 3, Y: 1},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{"IronOre": 1}, Capacity: 20},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1},
			Interval:      8,
		},
	)
	gs.PlaceRoad(2, 1)

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)

	if gs.cartFindDelivery(cartID, cart) {
		t.Fatalf("expected no delivery when inbox already satisfied, got %+v", *cart)
	}
}

func TestCartDeliveryReturnsReservedLoadWhenTargetGone(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
	)
	gs.AddIslandCapacityProvider(1)
	// Island holds 15; the cart's 10-ton load was already debited on loading.
	gs.AddIslandWare(1, "IronOre", 15)

	// Cart mid-delivery whose target no longer exists.
	cart := &CartComp{
		OwnerID:       ownerID,
		TargetID:      99999,
		DeliverWare:   "IronOre",
		DeliverAmount: 10,
		Path:          []mapgen.TileCoord{{X: 1, Y: 1}, {X: 3, Y: 1}},
		State:         CartDeliveringToProducer,
	}
	gs.cartDeliverToProducer(cart)

	if cart.State != CartReturningEmpty {
		t.Fatalf("cart state = %v, want returning empty", cart.State)
	}
	islandRes, _, _ := gs.IslandResources(1)
	if got := islandRes.Wares["IronOre"]; got != 25 {
		t.Fatalf("island ore after returning reserved load = %.0f, want 25 restored", got)
	}
}

func TestTransportSustainsProductionWithoutDebugInfinite(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Marketplace with carts as the transport hub.
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 1, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Seed the island with an input the smelter consumes.
	gs.AddIslandWare(1, "IronOre", 40)

	// A smelter that turns IronOre into Iron, placed a few tiles away.
	smelterID := gs.World.Spawn(
		PositionComp{X: 6, Y: 1},
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 20},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1},
			Interval:      2,
		},
	)

	// Connect the market to the smelter with a straight road.
	for x := marketPos.X; x <= 6; x++ {
		gs.PlaceRoad(x, 1)
	}

	// Run the simulation: carts deliver ore, producer runs, carts collect iron.
	for i := 0; i < 400; i++ {
		gs.UpdateCarts(0.5)
		gs.UpdateCatalogProduction(0.5)
	}

	// The smelter must have received ore and produced iron.
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, smelterID)
	if !ok {
		t.Fatal("missing smelter resources")
	}
	islandRes, _, _ := gs.IslandResources(1)

	// Either iron is sitting in the island store (collected) or in the outbox,
	// and island ore has been drawn down by deliveries — production ran purely
	// on transport, with no DebugInfiniteResources.
	producedIron := islandRes.Wares["Iron"] + res.Outbox["Iron"]
	if producedIron <= 0 {
		t.Fatalf("expected iron produced via transport, got island=%.0f outbox=%.0f",
			islandRes.Wares["Iron"], res.Outbox["Iron"])
	}
	if islandRes.Wares["IronOre"] >= 40 {
		t.Fatalf("expected island ore consumed by deliveries, still have %.0f", islandRes.Wares["IronOre"])
	}
}

func TestTransportStartsFullProductionChainFromScratch(t *testing.T) {
	gs := newTestGameState(testMap(16, 8, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Transport hub with carts.
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 1, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Stage 1: a mine that produces IronOre from nothing (raw source).
	mineID := gs.World.Spawn(
		PositionComp{X: 6, Y: 1},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 20},
		ProductionComp{
			Produces:      "IronOre",
			ProduceAmount: 1,
			Interval:      2,
		},
	)

	// Stage 2: a smelter that consumes IronOre and produces Iron.
	smelterID := gs.World.Spawn(
		PositionComp{X: 10, Y: 1},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 20},
		ProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1},
			Interval:      2,
		},
	)

	// One connected road spine linking the hub to both producers.
	for x := marketPos.X; x <= 10; x++ {
		gs.PlaceRoad(x, 1)
	}

	// Nothing is pre-seeded: the mine must produce ore, carts move it to the
	// island, carts deliver it into the smelter's inbox, and the smelter must
	// then produce iron — the whole chain bootstrapped by transport alone.
	for i := 0; i < 2000; i++ {
		gs.UpdateCatalogProduction(0.5)
		gs.UpdateCarts(0.5)
	}

	mineRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, mineID)
	smelterRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, smelterID)
	islandRes, _, _ := gs.IslandResources(1)

	oreProduced := islandRes.Wares["IronOre"] + mineRes.Outbox["IronOre"] + smelterRes.Inbox["IronOre"]
	if oreProduced <= 0 {
		t.Fatalf("stage 1 failed: no ore produced/moved (island=%.0f mineOut=%.0f smelterIn=%.0f)",
			islandRes.Wares["IronOre"], mineRes.Outbox["IronOre"], smelterRes.Inbox["IronOre"])
	}

	ironProduced := islandRes.Wares["Iron"] + smelterRes.Outbox["Iron"]
	if ironProduced <= 0 {
		t.Fatalf("stage 2 failed: smelter never produced iron (island=%.0f smelterOut=%.0f); "+
			"chain did not fully start", islandRes.Wares["Iron"], smelterRes.Outbox["Iron"])
	}
}

func TestPlacedProducerAndMarketAutoTransportOverRoad(t *testing.T) {
	// Mirrors the app: place a marketplace (spawns carts), a woodcutter, and a
	// cultivated tree via the same placement API mouse clicks use. The tree is
	// harvested by the woodcutter worker first; only then can marketplace carts
	// collect the produced wood.
	gs := newTestGameState(testMap(20, 12, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	marketID := gs.PlaceBuildingRotated(core.Marketplace, 2, 2, 0)
	if marketID == 0 {
		t.Fatal("failed to place marketplace")
	}
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Woodcutter within the marketplace build range, a few tiles east.
	woodcutterX, woodcutterY := 9, 3
	wcID := gs.PlaceBuilding(core.Woodcutter, woodcutterX, woodcutterY)
	if wcID == 0 {
		t.Fatal("failed to place woodcutter")
	}
	treeID := gs.PlaceBuilding(core.Tree, woodcutterX+3, woodcutterY+1)
	if treeID == 0 {
		t.Fatal("failed to place cultivated tree")
	}

	// Road spine from the marketplace tile to the woodcutter.
	roadY := marketPos.Y
	for x := marketPos.X; x <= woodcutterX; x++ {
		gs.PlaceRoad(x, roadY)
	}
	gs.PlaceRoad(woodcutterX, roadY+1) // step onto the woodcutter's row

	// Drive the app's real system order for a while.
	for i := 0; i < 2000; i++ {
		gs.UpdateProduction(0.5)
		gs.UpdateFields(0.5)
		gs.UpdateCarts(0.5)
	}

	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	wcRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, wcID)

	// The woodcutter worker gathered wood from a tree into its outbox and carts
	// moved it to the island store.
	if islandRes.Wares["Wood"] <= 0 {
		t.Fatalf("expected wood collected to island store, got island=%.0f outbox=%.0f",
			islandRes.Wares["Wood"], wcRes.Outbox["Wood"])
	}
}

func TestBuildingDrawDepthUsesFullFootprint(t *testing.T) {
	pos := PositionComp{X: 4, Y: 4}

	originDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.House,
		Width:  1,
		Height: 1,
	}, 20, 20, 0)
	footprintDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.Marketplace,
		Width:  4,
		Height: 5,
	}, 20, 20, 0)

	if footprintDepth <= originDepth {
		t.Fatalf("footprint depth = %v, want greater than origin depth %v", footprintDepth, originDepth)
	}
}

func TestFieldOrForestTileEntityAtUsesHalfOpenFootprint(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	fieldID := gs.World.Spawn(
		PositionComp{X: 3, Y: 5},
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.Field, Width: 2, Height: 3, Built: true},
		FieldComp{},
	)
	oneByOneID := gs.World.Spawn(
		PositionComp{X: 9, Y: 9},
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.Field, Width: 1, Height: 1, Built: true},
		FieldComp{},
	)

	for _, tile := range []mapgen.TileCoord{{X: 3, Y: 5}, {X: 4, Y: 5}, {X: 3, Y: 7}, {X: 4, Y: 7}} {
		if got := gs.fieldOrForestTileEntityAt(tile.X, tile.Y); got != fieldID {
			t.Fatalf("field at %v = %d, want %d", tile, got, fieldID)
		}
	}
	for _, tile := range []mapgen.TileCoord{{X: 2, Y: 5}, {X: 5, Y: 5}, {X: 3, Y: 8}} {
		if got := gs.fieldOrForestTileEntityAt(tile.X, tile.Y); got != 0 {
			t.Fatalf("field outside half-open footprint at %v = %d, want 0", tile, got)
		}
	}
	if got := gs.fieldOrForestTileEntityAt(9, 9); got != oneByOneID {
		t.Fatalf("1x1 field at origin = %d, want %d", got, oneByOneID)
	}
}

func TestBuildingDrawDepthUsesRotatedViewFootprint(t *testing.T) {
	pos := PositionComp{X: 4, Y: 4}

	originDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.House,
		Width:  1,
		Height: 1,
	}, 20, 20, 1)
	footprintDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.Harbor,
		Width:  3,
		Height: 2,
	}, 20, 20, 1)

	if footprintDepth <= originDepth {
		t.Fatalf("rotated footprint depth = %v, want greater than origin depth %v", footprintDepth, originDepth)
	}
}
