package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestPlaceFieldRequiresFarmRangeAndStartsInitial(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	if farmID == 0 {
		t.Fatal("missing farm")
	}

	fieldID := gs.PlaceBuilding(core.Field, 8, 5)
	if fieldID == 0 {
		t.Fatal("field in farm range was not placed")
	}
	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("missing FieldComp")
	}
	if field.FarmID != farmID || field.State != FieldInitial || field.Stage != 0 {
		t.Fatalf("field state = %+v, want farm link, initial state, stage 0", *field)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
	if !ok {
		t.Fatal("missing field visual")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("new field animation frame = %d, want 0", vis.AnimationFrame)
	}
	if outside := gs.PlaceBuilding(core.Field, 11, 11); outside != 0 {
		t.Fatalf("field outside farm range placed as %d, want 0", outside)
	}
}

func TestFieldGrowthAdvancesAnimationFrameToMax(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
	gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)

	gs.UpdateFields(2)
	field, _ := ecs.GetComponent[FieldComp](gs.World, fieldID)
	vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
	if field.Stage != 1 || vis.AnimationFrame != 1 || field.State != FieldGrowing {
		t.Fatalf("after first growth = field %+v visual %+v, want stage/frame 1 growing", *field, *vis)
	}

	gs.UpdateFields(4)
	field, _ = ecs.GetComponent[FieldComp](gs.World, fieldID)
	vis, _ = ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
	if field.Stage != field.MaxStage || vis.AnimationFrame != field.MaxStage || field.State != FieldReady {
		t.Fatalf("after final growth = field %+v visual %+v, want ready at max frame", *field, *vis)
	}
}

func TestTreeGrowthUsesCatalogTotalIntervalAcrossFrames(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{
		FarmType:           core.Farm,
		TreeResource:       "Tree",
		TreeOutput:         "Wood",
		TreeMaxStage:       4,
		TreeGrowthDuration: 225,
		HarvestDuration:    1,
	})
	gs.PlaceBuilding(core.Woodcutter, 4, 4)
	treeID := gs.PlaceBuilding(core.Tree, 7, 5)

	gs.AdvanceFieldGrowth(224)
	tree, _ := ecs.GetComponent[FieldComp](gs.World, treeID)
	if tree.Stage != 0 {
		t.Fatalf("tree stage after 224s = %d, want 0", tree.Stage)
	}

	gs.AdvanceFieldGrowth(1)
	tree, _ = ecs.GetComponent[FieldComp](gs.World, treeID)
	if tree.Stage != 1 {
		t.Fatalf("tree stage after 225s = %d, want 1", tree.Stage)
	}

	gs.AdvanceFieldGrowth(675)
	tree, _ = ecs.GetComponent[FieldComp](gs.World, treeID)
	if tree.Stage != 4 || tree.State != FieldReady {
		t.Fatalf("tree after 900s = %+v, want fully grown stage 4", *tree)
	}
}

func TestSaveLoadPreservesFieldStateAndAnimationFrame(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 1})
	gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)
	field, _ := ecs.GetComponent[FieldComp](gs.World, fieldID)
	field.State = FieldReady
	field.Stage = 3
	ecs.SetComponent(gs.World, fieldID, *field)
	vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
	vis.AnimationFrame = 3
	ecs.SetComponent(gs.World, fieldID, *vis)

	path := filepath.Join(t.TempDir(), "game.json")
	if err := gs.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadTestGame(path)
	if err != nil {
		t.Fatal(err)
	}
	loadedField, ok := ecs.GetComponent[FieldComp](loaded.World, fieldID)
	if !ok {
		t.Fatal("missing loaded field")
	}
	loadedVis, ok := ecs.GetComponent[BuildingVisualComp](loaded.World, fieldID)
	if !ok {
		t.Fatal("missing loaded field visual")
	}
	if loadedField.State != FieldReady || loadedField.Stage != 3 || loadedVis.AnimationFrame != 3 {
		t.Fatalf("loaded field = %+v visual %+v, want saved state/frame", *loadedField, *loadedVis)
	}
}

func TestReadyFieldDispatchesWorkerHarvestsAndResets(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 2, GrowthDuration: 1, HarvestDuration: 0.5})
	gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)
	gs.UpdateFields(2)

	gs.UpdateFields(0.1)
	if workers := gs.World.Query("game.FieldWorkerComp"); len(workers) != 1 {
		t.Fatalf("worker count = %d, want 1", len(workers))
	}
	field, _ := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !field.Harvesting {
		t.Fatal("ready field not locked for harvesting")
	}
	gs.UpdateFields(0.1)
	if workers := gs.World.Query("game.FieldWorkerComp"); len(workers) != 1 {
		t.Fatalf("worker count during lock = %d, want 1", len(workers))
	}

	reset := false
	for i := 0; i < 80; i++ {
		gs.UpdateFields(0.25)
		field, _ = ecs.GetComponent[FieldComp](gs.World, fieldID)
		vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
		if field.State == FieldInitial && field.Stage == 0 && !field.Harvesting && vis.AnimationFrame == 0 {
			reset = true
			break
		}
	}
	field, _ = ecs.GetComponent[FieldComp](gs.World, fieldID)
	vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, fieldID)
	if !reset {
		t.Fatalf("harvested field = %+v visual %+v, want reset", *field, *vis)
	}
}

// TestReadyFieldsAreHarvestedInRotationNotStarved verifies that when several
// fields are ready at once the worker rotates through all of them (queue order)
// instead of repeatedly harvesting whichever tile sorts first. Applies equally
// to woodcutters/forest, which share this dispatch path.
func TestReadyFieldsAreHarvestedInRotationNotStarved(t *testing.T) {
	gs := newTestGameState(testMap(16, 16, mapgen.TileGrass))
	// Fast regrowth is what exposes starvation: a harvested tile ripens again
	// before the worker can service the others. A naive "always take the first
	// ready target" dispatcher keeps grabbing the same tile; the ready queue
	// pushes the just-harvested tile to the back so the rest get their turn.
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 1, GrowthDuration: 0.05, HarvestDuration: 0.25})
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	if farmID == 0 {
		t.Fatal("farm not placed")
	}
	fieldCells := [][2]int{{8, 3}, {8, 4}, {8, 5}, {7, 6}}
	fields := make([]ecs.EntityID, 0, len(fieldCells))
	for _, c := range fieldCells {
		id := gs.PlaceBuilding(core.Field, c[0], c[1])
		if id == 0 {
			t.Fatalf("field at %v not placed (out of farm range?)", c)
		}
		fields = append(fields, id)
	}

	// Grow every field to ready.
	gs.UpdateFields(1)
	for _, id := range fields {
		f, _ := ecs.GetComponent[FieldComp](gs.World, id)
		if f.State != FieldReady {
			t.Fatalf("field %d state = %v, want ready before harvest", id, f.State)
		}
	}

	// Run cycles and record every distinct field a worker locks onto. A fair
	// dispatcher reaches all of them; a starving one keeps revisiting the first.
	harvested := make(map[ecs.EntityID]int)
	for i := 0; i < 6000 && len(harvested) < len(fields); i++ {
		for _, wid := range gs.World.Query("game.FieldWorkerComp") {
			w, ok := ecs.GetComponent[FieldWorkerComp](gs.World, wid)
			if ok && w.FieldID != 0 {
				harvested[w.FieldID]++
			}
		}
		gs.UpdateFields(0.25)
	}

	if len(harvested) != len(fields) {
		t.Fatalf("distinct fields harvested = %d, want all %d — some fields starved (counts %v)", len(harvested), len(fields), harvested)
	}
}

func TestFarmProductionIsCreditedOnlyWhenWorkerReturns(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 1, GrowthDuration: 100, HarvestDuration: 0.25})
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)
	field, _ := ecs.GetComponent[FieldComp](gs.World, fieldID)
	field.State = FieldReady
	field.Stage = field.MaxStage
	ecs.SetComponent(gs.World, fieldID, *field)
	gs.setFieldAnimationFrame(fieldID, field.MaxStage)

	gs.UpdateProduction(100)
	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
	if got := res.Outbox["Grain"]; got != 0 {
		t.Fatalf("farm passive grain = %.0f, want 0", got)
	}

	gs.UpdateFields(0.1)
	res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
	if got := res.Outbox["Grain"]; got != 0 {
		t.Fatalf("grain before worker return = %.0f, want 0", got)
	}

	returned := false
	for i := 0; i < 120; i++ {
		gs.UpdateFields(0.25)
		res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		if len(gs.World.Query("game.FieldWorkerComp")) == 0 && res.Outbox["Grain"] == 1 {
			returned = true
			break
		}
	}
	if !returned {
		res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		t.Fatalf("grain after worker cycle = %.0f workers=%d, want 1 and no worker", res.Outbox["Grain"], len(gs.World.Query("game.FieldWorkerComp")))
	}
}

func TestPlaceCultivatedTreeRequiresWoodcutterRange(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	if woodcutterID == 0 {
		t.Fatal("missing woodcutter")
	}

	treeID := gs.PlaceBuilding(core.Tree, 7, 5)
	if treeID == 0 {
		t.Fatal("tree in woodcutter range was not placed")
	}
	tree, ok := ecs.GetComponent[FieldComp](gs.World, treeID)
	if !ok {
		t.Fatal("cultivated tree missing FieldComp")
	}
	if tree.FarmID != woodcutterID || tree.Resource != "Tree" || tree.State != FieldInitial || tree.Stage != 0 {
		t.Fatalf("tree field = %+v, want linked initial tree", *tree)
	}
	if outside := gs.PlaceBuilding(core.Tree, 11, 11); outside != 0 {
		t.Fatalf("tree outside woodcutter range placed as %d, want 0", outside)
	}
}

func TestWoodcutterProductionIsCreditedOnlyWhenWorkerReturnsFromTree(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 1, GrowthDuration: 100, HarvestDuration: 0.25})
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	treeID := gs.PlaceBuilding(core.Tree, 7, 5)
	tree, _ := ecs.GetComponent[FieldComp](gs.World, treeID)
	tree.State = FieldReady
	tree.Stage = tree.MaxStage
	ecs.SetComponent(gs.World, treeID, *tree)
	gs.setFieldAnimationFrame(treeID, tree.MaxStage)

	gs.UpdateProduction(100)
	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, woodcutterID)
	if got := res.Outbox["Wood"]; got != 0 {
		t.Fatalf("woodcutter passive wood = %.0f, want 0", got)
	}

	returned := false
	for i := 0; i < 120; i++ {
		gs.UpdateFields(0.25)
		res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, woodcutterID)
		if len(gs.World.Query("game.FieldWorkerComp")) == 0 && res.Outbox["Wood"] == 1 {
			returned = true
			break
		}
	}
	if !returned {
		res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, woodcutterID)
		t.Fatalf("wood after worker cycle = %.0f workers=%d, want 1 and no worker", res.Outbox["Wood"], len(gs.World.Query("game.FieldWorkerComp")))
	}
}

func TestImportedFieldBackedProducersDoNotProducePassively(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	for _, original := range []BuildingBehaviorComp{
		{VisualID: 2001, ProductionKind: "Plantation", RawMaterial: "Tree", Produces: "Wood"},
		{VisualID: 3000, ProductionKind: "Plantation", RawMaterial: "Grain", Produces: "Grain"},
	} {
		id := gs.World.Spawn(
			original,
			BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
			ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 1},
		)
		gs.UpdateProduction(10)
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, id)
		if got := res.Outbox["Wood"]; got != 0 {
			t.Fatalf("imported field-backed producer %+v passive output = %.0f, want 0", original, got)
		}
	}
}

func TestNaturalTreeNearWoodcutterIsGatheredByWorker(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	treeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)

	gs.UpdateFields(0.1)

	tree, ok := ecs.GetComponent[FieldComp](gs.World, treeID)
	if !ok {
		t.Fatal("natural tree near woodcutter was not converted to a gatherable field")
	}
	if tree.FarmID != woodcutterID || tree.Resource != "Tree" || tree.State != FieldReady || !tree.Harvesting {
		t.Fatalf("tree field = %+v, want ready wood target locked by worker", *tree)
	}
	if workers := gs.World.Query("game.FieldWorkerComp"); len(workers) != 1 {
		t.Fatalf("worker count = %d, want 1", len(workers))
	}
}

func TestImportedOriginalWoodcutterGathersImportedForest(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 2001, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "Tree", Produces: "Wood"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	treeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 700},
		BuildingBehaviorComp{VisualID: 700, Kind: "Forrest"},
	)

	gs.UpdateFields(0.1)

	if !gs.IsFieldBackedProducer(woodcutterID) {
		t.Fatal("imported original woodcutter was not recognized as a field-backed producer")
	}
	tree, ok := ecs.GetComponent[FieldComp](gs.World, treeID)
	if !ok {
		t.Fatal("imported forest near original woodcutter was not converted to a gatherable field")
	}
	if tree.FarmID != woodcutterID || tree.Resource != "Tree" || tree.State != FieldReady || !tree.Harvesting {
		t.Fatalf("imported tree field = %+v, want ready wood target locked by worker", *tree)
	}
}

func TestImportedOriginalFarmLinksImportedFieldAndRestoresFrame(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FarmVisualID: 3000, FieldVisualID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant", Produces: "Tobacco"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 3},
		BuildingBehaviorComp{VisualID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 5},
	)

	gs.UpdateFields(0)

	if !gs.IsFieldBackedProducer(farmID) {
		t.Fatal("imported original plantation was not recognized as a field-backed producer")
	}
	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("imported field was not linked to original plantation")
	}
	if field.Resource != "TobaccoPlant" || field.Stage != 3 || field.State != FieldGrowing {
		t.Fatalf("imported field = %+v, want growing tobacco field with restored frame stage", *field)
	}
	if !gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("plantation cannot target matching imported field in range")
	}
}

func TestImportedOriginalFarmLinksAnyRawGrowthFieldInRange(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FarmVisualID: 3000, FieldVisualID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 0.25})
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "SugarCane", Produces: "Sugar"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 3},
		BuildingBehaviorComp{VisualID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)

	gs.UpdateFields(0.1)

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("raw growth field with non-config VisualID was not linked to original plantation")
	}
	// AnimationSteps 4 => frames 0..3, so MaxStage is 3 (the mature frame) and a
	// ready field renders frame 3 rather than wrapping back to bare frame 0.
	if field.Resource != "SugarCane" || field.Stage != 3 || field.MaxStage != 3 || field.State != FieldReady || !field.Harvesting {
		t.Fatalf("raw growth field = %+v, want ready SugarCane target locked by worker", *field)
	}

	returned := false
	for i := 0; i < 120; i++ {
		gs.UpdateFields(0.25)
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		if len(gs.World.Query("game.FieldWorkerComp")) == 0 && res.Outbox["Sugar"] == 1 {
			returned = true
			break
		}
	}
	if !returned {
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		t.Fatalf("Sugar after worker cycle = %.0f workers=%d, want 1 and no worker", res.Outbox["Sugar"], len(gs.World.Query("game.FieldWorkerComp")))
	}
}

func TestImportedOriginalFarmRecognizedByProductionKind(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 2, Y: 2},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 3, CenterY: 3},
		BuildingBehaviorComp{VisualID: 3300, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant", Produces: "Tobacco"},
	)

	if !gs.IsFieldBackedProducer(farmID) {
		t.Fatal("imported plantation with HAUS_PRODTYP Kind=Plantation was not recognized as farm")
	}
	if got := gs.FieldBackedProducerName(farmID); got != "Farm" {
		t.Fatalf("producer name = %q, want farm", got)
	}
}

func TestArchetypeDoesNotMakeBuildingAFieldBackedFarm(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", Archetype: "Plantation"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	if gs.IsFieldBackedProducer(farmID) {
		t.Fatal("archetype must not mark a building as field-backed farm")
	}
	if gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("archetype-only building must not target farm fields")
	}
}

func TestRawMaterialFieldWithProducesOnlyIsFarmField(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 1517, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "Grapes", Produces: "Alcohol"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 1344, AnimationFrame: 2},
		BuildingBehaviorComp{VisualID: 1344, Kind: "Building", ProductionKind: "RawMaterial", Produces: "Grapes", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok || field.Resource != "Grapes" {
		t.Fatalf("raw material field = %+v ok=%v, want Grapes FieldComp", field, ok)
	}
	if !gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("grapes plantation cannot target grapes field")
	}
}

func TestOriginalForrestPlantResourceIsFarmFieldNotWood(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 1517, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "Grapes", Produces: "Alcohol"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 1, 1)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 1344, AnimationFrame: 2},
		BuildingBehaviorComp{VisualID: 1344, Kind: "Forrest", ProductionKind: "RawMaterial", Produces: "Grapes", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok || field.Resource != "Grapes" {
		t.Fatalf("forrest plant field = %+v ok=%v, want Grapes FieldComp", field, ok)
	}
	if !gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("grapes plantation cannot target forrest-kind grapes field")
	}
	if gs.CanProducerHarvestField(woodcutterID, fieldID) {
		t.Fatal("woodcutter must not target forrest-kind farm plant")
	}
}

func TestOriginalForrestGrainResourceIsFarmFieldNotWood(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 1503, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "Grain", Produces: "Grain"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 1, 1)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 1302, AnimationFrame: 0},
		BuildingBehaviorComp{VisualID: 1302, Kind: "Forrest", ProductionKind: "RawMaterial", Produces: "Grain", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok || field.Resource != "Grain" {
		t.Fatalf("forrest grain field = %+v ok=%v, want Grain FieldComp", field, ok)
	}
	if !gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("grain plantation cannot target forrest-kind grain field")
	}
	if gs.CanProducerHarvestField(woodcutterID, fieldID) {
		t.Fatal("woodcutter must not target forrest-kind grain field")
	}
}

func TestImportedOriginalFarmLinksFieldsByResourceWhenFarmTypesOverlap(t *testing.T) {
	gs := newTestGameState(testMap(14, 14, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 3100, Resource: "TobaccoPlant", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 0.25})
	tobaccoFarmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 6, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	sugarFarmID := gs.World.Spawn(
		PositionComp{X: 5, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 6, CenterX: 6, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3001, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "SugarCane"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	tobaccoFieldID := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)
	sugarFieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)

	gs.UpdateFields(0.1)

	tobaccoField, ok := ecs.GetComponent[FieldComp](gs.World, tobaccoFieldID)
	if !ok {
		t.Fatal("missing tobacco field component")
	}
	sugarField, ok := ecs.GetComponent[FieldComp](gs.World, sugarFieldID)
	if !ok {
		t.Fatal("missing sugar field component")
	}
	if tobaccoField.Resource != "TobaccoPlant" || !tobaccoField.Harvesting {
		t.Fatalf("tobacco field = %+v, want tobacco field locked by worker", *tobaccoField)
	}
	if sugarField.Resource != "SugarCane" || !sugarField.Harvesting {
		t.Fatalf("sugar field = %+v, want sugar field locked by worker", *sugarField)
	}
	if !gs.CanProducerHarvestField(tobaccoFarmID, tobaccoFieldID) || gs.CanProducerHarvestField(tobaccoFarmID, sugarFieldID) {
		t.Fatal("tobacco farm targeting does not respect resource")
	}
	if !gs.CanProducerHarvestField(sugarFarmID, sugarFieldID) || gs.CanProducerHarvestField(sugarFarmID, tobaccoFieldID) {
		t.Fatal("sugar farm targeting does not respect resource")
	}
}

func TestOverlappingMatchingFarmsCanTargetSameUnownedField(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 3100, Resource: "TobaccoPlant", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 0.25})
	farmA := gs.World.Spawn(
		PositionComp{X: 3, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 4, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	farmB := gs.World.Spawn(
		PositionComp{X: 5, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 6, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3001, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	if _, ok := ecs.GetComponent[FieldComp](gs.World, fieldID); !ok {
		t.Fatal("missing shared field component")
	}
	if !gs.CanProducerHarvestField(farmA, fieldID) || !gs.CanProducerHarvestField(farmB, fieldID) {
		t.Fatal("overlapping matching farms cannot both target same unowned field")
	}
}

func TestNonFarmProducerCannotTargetFarmland(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	millID := gs.World.Spawn(
		PositionComp{X: 3, Y: 3},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 4, CenterY: 4},
		BuildingBehaviorComp{VisualID: 500, Kind: "Building", ProductionKind: "Craftsmanship", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 6, Y: 4},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	if gs.CanProducerHarvestField(millID, fieldID) {
		t.Fatal("non-farm building can target farmland")
	}
	gs.UpdateFields(0.1)
	if workers := gs.World.Query("game.FieldWorkerComp"); len(workers) != 0 {
		t.Fatalf("worker count = %d, want no non-farm field worker", len(workers))
	}
}

func TestProducerTargetabilityIncludesReadyAndGrowingMatchingFieldsOnly(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 5, CenterY: 5},
		BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	readyID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)
	growingID := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 2},
		BuildingBehaviorComp{VisualID: 3101, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)
	wrongResourceID := gs.World.Spawn(
		PositionComp{X: 6, Y: 6},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 4},
		BuildingBehaviorComp{VisualID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	if !gs.CanProducerHarvestField(farmID, readyID) {
		t.Fatal("ready matching field should be potentially targetable")
	}
	if !gs.CanProducerHarvestField(farmID, growingID) {
		t.Fatal("growing matching field should be potentially targetable for overlay")
	}
	if gs.CanProducerHarvestField(farmID, wrongResourceID) {
		t.Fatal("wrong resource field should not be potentially targetable")
	}
}

func TestFieldTargetIndexRegistersMatchingFieldsAndUpdatesOnChanges(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)

	targets := gs.FieldTargetsForProducer(farmID)
	if len(targets) != 1 || targets[0] != fieldID {
		t.Fatalf("initial farm targets = %v, want [%d]", targets, fieldID)
	}

	field2ID := gs.PlaceBuilding(core.Field, 7, 6)
	targets = gs.FieldTargetsForProducer(farmID)
	if !containsEntity(targets, fieldID) || !containsEntity(targets, field2ID) {
		t.Fatalf("targets after field placement = %v, want %d and %d", targets, fieldID, field2ID)
	}

	gs.DeleteBuilding(fieldID)
	if gs.fieldTargetIndexDirty {
		t.Fatal("deleting field dirtied index instead of removing target incrementally")
	}
	targets = gs.FieldTargetsForProducer(farmID)
	if containsEntity(targets, fieldID) || !containsEntity(targets, field2ID) {
		t.Fatalf("targets after field delete = %v, want only %d", targets, field2ID)
	}
}

func TestProducerTargetsUseVisualFootprintRadius(t *testing.T) {
	gs := newTestGameState(testMap(14, 14, mapgen.TileGrass))
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 3)

	if !gs.ProducerTileInRange(farmID, 8, 3) {
		t.Fatal("field should be in visual footprint radius")
	}
	targets := gs.FieldTargetsForProducer(farmID)
	if !containsEntity(targets, fieldID) {
		t.Fatalf("targets = %v, want visual-radius field %d", targets, fieldID)
	}
}

func TestDeletingUnrelatedBuildingKeepsFieldTargetIndexValid(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldVisualID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.PlaceBuilding(core.Farm, 4, 4)
	fieldID := gs.PlaceBuilding(core.Field, 8, 5)
	houseID := gs.PlaceBuilding(core.House, 1, 1)

	gs.EnsureFieldTargetIndex()
	if gs.fieldTargetIndexDirty {
		t.Fatal("field target index remains dirty after rebuild")
	}

	gs.DeleteBuilding(houseID)
	if gs.fieldTargetIndexDirty {
		t.Fatal("deleting unrelated building invalidated field target index")
	}
	if targets := gs.FieldTargetsForProducer(farmID); len(targets) != 1 || targets[0] != fieldID {
		t.Fatalf("targets after unrelated delete = %v, want [%d]", targets, fieldID)
	}

	gs.DeleteBuilding(farmID)
	if gs.fieldTargetIndexDirty {
		t.Fatal("deleting field-backed producer invalidated field target index")
	}
}

func TestFieldTargetIndexRegistersNaturalTreesForWoodcutter(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	treeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targets := gs.FieldTargetsForProducer(woodcutterID)
	if len(targets) != 1 || targets[0] != treeID {
		t.Fatalf("woodcutter targets = %v, want natural tree %d", targets, treeID)
	}
	if _, ok := ecs.GetComponent[FieldComp](gs.World, treeID); !ok {
		t.Fatal("natural tree was not normalized to FieldComp")
	}
}

func TestFieldTargetIndexRegistersMapForestTilesForWoodcutter(t *testing.T) {
	m := testMap(14, 14, mapgen.TileGrass)
	m.SetTile(7, 5, mapgen.TileForest)
	m.SetTile(8, 5, mapgen.TileForest)
	m.SetTile(13, 13, mapgen.TileForest)
	gs := newTestGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)

	targets := gs.FieldTargetsForProducer(woodcutterID)
	if len(targets) != 2 {
		t.Fatalf("woodcutter targets = %v, want two in-range forest tiles", targets)
	}
	for _, pos := range []PositionComp{{X: 7, Y: 5}, {X: 8, Y: 5}} {
		fieldID := fieldTargetAtPosition(t, gs, targets, pos.X, pos.Y)
		field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
		if !ok || field.Resource != "Tree" || field.State != FieldReady {
			t.Fatalf("forest tile field at %d,%d = %+v ok=%v, want ready wood", pos.X, pos.Y, field, ok)
		}
	}
	if id := fieldTargetAtPositionOrZero(gs, targets, 13, 13); id != 0 {
		t.Fatalf("outside forest tile target = %d, want none", id)
	}
}

func TestFieldTargetIndexRegistersUnknownOriginalEntityOnForestTile(t *testing.T) {
	m := testMap(12, 12, mapgen.TileGrass)
	m.SetTile(7, 5, mapgen.TileForest)
	gs := newTestGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	forestVisualID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 7100, Kind: "Decoration"},
	)
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targets := gs.FieldTargetsForProducer(woodcutterID)
	if !containsEntity(targets, forestVisualID) {
		t.Fatalf("woodcutter targets = %v, want original forest visual %d", targets, forestVisualID)
	}
	field, ok := ecs.GetComponent[FieldComp](gs.World, forestVisualID)
	if !ok || field.Resource != "Tree" {
		t.Fatalf("original forest visual field = %+v ok=%v, want tree FieldComp", field, ok)
	}
}

func TestFieldTargetIndexDoesNotRegisterRealBuildingOnForestTile(t *testing.T) {
	m := testMap(12, 12, mapgen.TileGrass)
	m.SetTile(7, 5, mapgen.TileForest)
	gs := newTestGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	houseID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
	)
	gs.RebuildBuildingOccupancy()
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targets := gs.FieldTargetsForProducer(woodcutterID)
	if containsEntity(targets, houseID) || fieldTargetAtPositionOrZero(gs, targets, 7, 5) != 0 {
		t.Fatalf("woodcutter targets = %v, want real building ignored", targets)
	}
}

func TestDeletedMapForestTreeDoesNotRespawnAsWoodcutterTarget(t *testing.T) {
	m := testMap(12, 12, mapgen.TileGrass)
	m.SetTile(7, 5, mapgen.TileForest)
	gs := newTestGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false})
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)

	targets := gs.FieldTargetsForProducer(woodcutterID)
	treeID := fieldTargetAtPosition(t, gs, targets, 7, 5)
	gs.DeleteBuilding(treeID)
	if gs.fieldTargetIndexDirty {
		t.Fatal("deleting tree dirtied index instead of removing target incrementally")
	}

	targets = gs.FieldTargetsForProducer(woodcutterID)
	if containsEntity(targets, treeID) || fieldTargetAtPositionOrZero(gs, targets, 7, 5) != 0 {
		t.Fatalf("targets after deleting forest tree = %v, want no respawned target", targets)
	}
	if got := m.GetTile(7, 5); got != mapgen.TileGrass {
		t.Fatalf("tile after deleting forest tree = %v, want grass", got)
	}
}

func TestFieldTargetIndexRegistersAllTreeKindsInWoodcutterRange(t *testing.T) {
	gs := newTestGameState(testMap(14, 14, mapgen.TileGrass))
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	coreTreeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	forrestID := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 700, Kind: "Forrest"},
	)
	forestID := gs.World.Spawn(
		PositionComp{X: 7, Y: 6},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 701, Kind: "Forest"},
	)
	waldID := gs.World.Spawn(
		PositionComp{X: 6, Y: 7},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingBehaviorComp{VisualID: 702, Kind: "Wald"},
	)
	outsideID := gs.World.Spawn(
		PositionComp{X: 13, Y: 13},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targets := gs.FieldTargetsForProducer(woodcutterID)
	for _, want := range []ecs.EntityID{coreTreeID, forrestID, forestID, waldID} {
		if !containsEntity(targets, want) {
			t.Fatalf("woodcutter targets = %v, missing tree %d", targets, want)
		}
		field, ok := ecs.GetComponent[FieldComp](gs.World, want)
		if !ok || field.Resource != "Tree" {
			t.Fatalf("tree %d field = %+v ok=%v, want tree FieldComp", want, field, ok)
		}
	}
	if containsEntity(targets, outsideID) {
		t.Fatalf("woodcutter targets = %v, outside tree %d must not be registered", targets, outsideID)
	}
}

func TestOriginalForrestRawGrowthIsWoodNotFarmField(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	forestID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		// Growing wood: its ripe partner (VisualID+1) is Tree, so the importer
		// stamps no crop identity and the tile carries an empty resource.
		BuildingBehaviorComp{VisualID: 2821, Kind: "Forrest", Archetype: "Standard", ProductionKind: "RawGrowth"},
	)
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targets := gs.FieldTargetsForProducer(woodcutterID)
	if !containsEntity(targets, forestID) {
		t.Fatalf("woodcutter targets = %v, missing original forrest %d", targets, forestID)
	}
	field, ok := ecs.GetComponent[FieldComp](gs.World, forestID)
	if !ok || field.Resource != "Tree" {
		t.Fatalf("original forrest field = %+v ok=%v, want tree FieldComp", field, ok)
	}
}

func TestOverlappingWoodcuttersBothRegisterTreeInRange(t *testing.T) {
	gs := newTestGameState(testMap(14, 14, mapgen.TileGrass))
	woodcutterA := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	woodcutterB := gs.PlaceBuilding(core.Woodcutter, 6, 4)
	treeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()

	targetsA := gs.FieldTargetsForProducer(woodcutterA)
	targetsB := gs.FieldTargetsForProducer(woodcutterB)
	if !containsEntity(targetsA, treeID) || !containsEntity(targetsB, treeID) {
		t.Fatalf("overlapping woodcutters targets A=%v B=%v, both must include tree %d", targetsA, targetsB, treeID)
	}
}

func containsEntity(ids []ecs.EntityID, want ecs.EntityID) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func fieldTargetAtPosition(t *testing.T, gs *GameState, ids []ecs.EntityID, x, y int) ecs.EntityID {
	t.Helper()
	if id := fieldTargetAtPositionOrZero(gs, ids, x, y); id != 0 {
		return id
	}
	t.Fatalf("targets = %v, missing field at %d,%d", ids, x, y)
	return 0
}

func fieldTargetAtPositionOrZero(gs *GameState, ids []ecs.EntityID, x, y int) ecs.EntityID {
	for _, id := range ids {
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if ok && pos.X == x && pos.Y == y {
			return id
		}
	}
	return 0
}
