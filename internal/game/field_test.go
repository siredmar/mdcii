package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

func TestPlaceFieldRequiresFarmRangeAndStartsInitial(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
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
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 3, GrowthDuration: 2, HarvestDuration: 1})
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

func TestSaveLoadPreservesFieldStateAndAnimationFrame(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 1})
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
	loaded, err := LoadGame(path)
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
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 2, GrowthDuration: 1, HarvestDuration: 0.5})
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

func TestFarmProductionIsCreditedOnlyWhenWorkerReturns(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 1, GrowthDuration: 100, HarvestDuration: 0.25})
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
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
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
	if tree.FarmID != woodcutterID || tree.Resource != "Wood" || tree.State != FieldInitial || tree.Stage != 0 {
		t.Fatalf("tree field = %+v, want linked initial tree", *tree)
	}
	if outside := gs.PlaceBuilding(core.Tree, 11, 11); outside != 0 {
		t.Fatalf("tree outside woodcutter range placed as %d, want 0", outside)
	}
}

func TestWoodcutterProductionIsCreditedOnlyWhenWorkerReturnsFromTree(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 901, Resource: "Grain", MaxStage: 1, GrowthDuration: 100, HarvestDuration: 0.25})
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	for _, original := range []OriginalBuildingComp{
		{CODID: 2001, BuildSample: "Standard"},
		{CODID: 3000, BuildSample: "Plantation"},
	} {
		id := gs.World.Spawn(
			original,
			BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
			OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 1},
		)
		gs.UpdateProduction(10)
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, id)
		if got := res.Outbox["Wood"]; got != 0 {
			t.Fatalf("imported field-backed producer %+v passive output = %.0f, want 0", original, got)
		}
	}
}

func TestNaturalTreeNearWoodcutterIsGatheredByWorker(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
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
	if tree.FarmID != woodcutterID || tree.Resource != "Wood" || tree.State != FieldReady || !tree.Harvesting {
		t.Fatalf("tree field = %+v, want ready wood target locked by worker", *tree)
	}
	if workers := gs.World.Query("game.FieldWorkerComp"); len(workers) != 1 {
		t.Fatalf("worker count = %d, want 1", len(workers))
	}
}

func TestImportedOriginalWoodcutterGathersImportedForest(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	woodcutterID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		OriginalBuildingComp{CODID: 2001, Kind: "Building", BuildSample: "Standard"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	treeID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 700},
		OriginalBuildingComp{CODID: 700, Kind: "Forrest"},
	)

	gs.UpdateFields(0.1)

	if !gs.IsFieldBackedProducer(woodcutterID) {
		t.Fatal("imported original woodcutter was not recognized as a field-backed producer")
	}
	tree, ok := ecs.GetComponent[FieldComp](gs.World, treeID)
	if !ok {
		t.Fatal("imported forest near original woodcutter was not converted to a gatherable field")
	}
	if tree.FarmID != woodcutterID || tree.Resource != "Wood" || tree.State != FieldReady || !tree.Harvesting {
		t.Fatalf("imported tree field = %+v, want ready wood target locked by worker", *tree)
	}
}

func TestImportedOriginalFarmLinksImportedFieldAndRestoresFrame(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FarmCODID: 3000, FieldCODID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		OriginalBuildingComp{CODID: 3000, Kind: "Building", BuildSample: "Plantation"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 3},
		OriginalBuildingComp{CODID: 3100, Kind: "Building"},
	)

	gs.UpdateFields(0)

	if !gs.IsFieldBackedProducer(farmID) {
		t.Fatal("imported original plantation was not recognized as a field-backed producer")
	}
	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("imported field was not linked to original plantation")
	}
	if field.FarmID != 0 || field.Resource != "TobaccoPlant" || field.Stage != 3 || field.State != FieldGrowing {
		t.Fatalf("imported field = %+v, want unowned growing field with restored frame stage", *field)
	}
	if !gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("plantation cannot target matching imported field in range")
	}
}

func TestImportedOriginalFarmLinksAnyRawGrowthFieldInRange(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FarmCODID: 3000, FieldCODID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 0.25})
	farmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		OriginalBuildingComp{CODID: 3000, Kind: "Building", BuildSample: "Plantation"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 4, AnimationFrameDuration: 0.5},
		OriginalBuildingComp{CODID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)

	gs.UpdateFields(0.1)

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("raw growth field with non-config CODID was not linked to original plantation")
	}
	if field.FarmID != 0 || field.Resource != "SugarCane" || field.Stage != 4 || field.MaxStage != 4 || field.State != FieldReady || !field.Harvesting {
		t.Fatalf("raw growth field = %+v, want ready SugarCane target locked by worker", *field)
	}

	returned := false
	for i := 0; i < 120; i++ {
		gs.UpdateFields(0.25)
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		if len(gs.World.Query("game.FieldWorkerComp")) == 0 && res.Outbox["SugarCane"] == 1 {
			returned = true
			break
		}
	}
	if !returned {
		res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farmID)
		t.Fatalf("SugarCane after worker cycle = %.0f workers=%d, want 1 and no worker", res.Outbox["SugarCane"], len(gs.World.Query("game.FieldWorkerComp")))
	}
}

func TestImportedOriginalFarmRecognizedByProductionKind(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	farmID := gs.World.Spawn(
		PositionComp{X: 2, Y: 2},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 4, CenterX: 3, CenterY: 3},
		OriginalBuildingComp{CODID: 3300, Kind: "Building", ProductionKind: "Plantation"},
	)

	if !gs.IsFieldBackedProducer(farmID) {
		t.Fatal("imported plantation with HAUS_PRODTYP Kind=Plantation was not recognized as farm")
	}
	if got := gs.FieldBackedProducerName(farmID); got != core.BuildingDefs[core.Farm].Name {
		t.Fatalf("producer name = %q, want farm", got)
	}
}

func TestImportedOriginalFarmLinksFieldsByResourceWhenFarmTypesOverlap(t *testing.T) {
	gs := NewGameState(testMap(14, 14, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 3100, Resource: "TobaccoPlant", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 0.25})
	tobaccoFarmID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 6, CenterX: 5, CenterY: 5},
		OriginalBuildingComp{CODID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	sugarFarmID := gs.World.Spawn(
		PositionComp{X: 5, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 6, CenterX: 6, CenterY: 5},
		OriginalBuildingComp{CODID: 3001, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "SugarCane"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	tobaccoFieldID := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		OriginalBuildingComp{CODID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)
	sugarFieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 4100, AnimationFrame: 4},
		OriginalBuildingComp{CODID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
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
	if tobaccoField.FarmID != 0 || tobaccoField.Resource != "TobaccoPlant" || !tobaccoField.Harvesting {
		t.Fatalf("tobacco field = %+v, want unowned tobacco field locked by worker", *tobaccoField)
	}
	if sugarField.FarmID != 0 || sugarField.Resource != "SugarCane" || !sugarField.Harvesting {
		t.Fatalf("sugar field = %+v, want unowned sugar field locked by worker", *sugarField)
	}
	if !gs.CanProducerHarvestField(tobaccoFarmID, tobaccoFieldID) || gs.CanProducerHarvestField(tobaccoFarmID, sugarFieldID) {
		t.Fatal("tobacco farm targeting does not respect resource")
	}
	if !gs.CanProducerHarvestField(sugarFarmID, sugarFieldID) || gs.CanProducerHarvestField(sugarFarmID, tobaccoFieldID) {
		t.Fatal("sugar farm targeting does not respect resource")
	}
}

func TestOverlappingMatchingFarmsCanTargetSameUnownedField(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(FieldConfig{FarmType: core.Farm, FieldCODID: 3100, Resource: "TobaccoPlant", MaxStage: 4, GrowthDuration: 2, HarvestDuration: 0.25})
	farmA := gs.World.Spawn(
		PositionComp{X: 3, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 4, CenterY: 5},
		OriginalBuildingComp{CODID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	farmB := gs.World.Spawn(
		PositionComp{X: 5, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 6, CenterY: 5},
		OriginalBuildingComp{CODID: 3001, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 7, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		OriginalBuildingComp{CODID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
	)

	gs.EnsureFieldBackedTiles()

	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		t.Fatal("missing shared field component")
	}
	if field.FarmID != 0 {
		t.Fatalf("shared field owner = %d, want no owner", field.FarmID)
	}
	if !gs.CanProducerHarvestField(farmA, fieldID) || !gs.CanProducerHarvestField(farmB, fieldID) {
		t.Fatal("overlapping matching farms cannot both target same unowned field")
	}
}

func TestNonFarmProducerCannotTargetFarmland(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	millID := gs.World.Spawn(
		PositionComp{X: 3, Y: 3},
		BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		BuildRangeComp{Range: 5, CenterX: 4, CenterY: 4},
		OriginalBuildingComp{CODID: 500, Kind: "Building", ProductionKind: "Craftsmanship", RawMaterial: "TobaccoPlant"},
		BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 6, Y: 4},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AtlasID: 3100, AnimationFrame: 4},
		OriginalBuildingComp{CODID: 3100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "TobaccoPlant", AnimationSteps: 4},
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
