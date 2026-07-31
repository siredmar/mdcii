package anno1602

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/chunks"
	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	"github.com/siredmar/mdcii-engine/internal/anno1602/gam"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildingdata "github.com/siredmar/mdcii-engine/internal/game/building"
	buildinganimation "github.com/siredmar/mdcii-engine/internal/game/building/animation"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

func TestGameStateFromParserImportsIslandTilesAndAtlasVisuals(t *testing.T) {
	island := &chunks.Island5{}
	island.Width = 4
	island.Height = 3
	island.Posx = 3
	island.Posy = 4
	fields := make([]chunks.Field, island.Width*island.Height)
	for i := range fields {
		fields[i] = chunks.Field{Id: 0xFFFF}
	}
	fields[0] = chunks.Field{Id: 166, Posx: 0, Posy: 0}
	fields[1] = chunks.Field{Id: 606, Posx: 1, Posy: 0, Orientation: 1, AnimationCount: 2}
	fields[2] = chunks.Field{Id: 700, Posx: 2, Posy: 0}
	fields[4] = chunks.Field{Id: 166, Posx: 0, Posy: 1}
	fields[5] = chunks.Field{Id: 166, Posx: 1, Posy: 1}
	fields[6] = chunks.Field{Id: 2101, Posx: 2, Posy: 1}
	fields[8] = chunks.Field{Id: 166, Posx: 0, Posy: 2}
	fields[9] = chunks.Field{Id: 166, Posx: 1, Posy: 2}
	fields[10] = chunks.Field{Id: 809, Posx: 2, Posy: 2}
	fields[11] = chunks.Field{Id: 501, Posx: 3, Posy: 2, AnimationCount: 4}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 4, Height: 3},
		Fields: fields,
	}

	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			166:  {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			606:  {Id: 606, Kind: buildingscod.KindBuilding, PositionOffset: 20, AnimationTime: 130, AnimationAmount: 3, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			700:  {Id: 700, Kind: buildingscod.KindForrest, PositionOffset: 20, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			2101: {Id: 2101, Kind: buildingscod.KindHeadquarters, BuildSample: buildingscod.BuildSampleWarehouse, Size: buildingscod.BuildingSize{W: 1, H: 1}, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypWarehouse, Radius: 16, Figuranz: 2}},
			809:  {Id: 809, Kind: buildingscod.KindBuilding, AnimationTime: -1, AnimationAmount: 3, Size: buildingscod.BuildingSize{W: 1, H: 1}, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypMarket, Figuranz: 1}},
			501: {
				Id: 501, Kind: buildingscod.KindBuilding, BuildSample: buildingscod.BuildSampleMill, AnimationTime: 90, AnimationAmount: 5, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{
					Ware:       buildingscod.WareFlour,
					Rohstoff:   buildingscod.RawMaterialGrain,
					Rohmenge:   2,
					Prodmenge:  1,
					Maxlager:   6,
					Interval:   18,
					Anicontflg: 1,
				},
			},
		},
	}
	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	if state.Map.Width != 7 || state.Map.Height != 7 {
		t.Fatalf("map size = %dx%d, want 7x7", state.Map.Width, state.Map.Height)
	}
	if got := state.Map.GetTile(3, 4); got != mapgen.TileGrass {
		t.Fatalf("ground tile = %v, want grass", got)
	}
	if got := state.Map.GetTile(5, 4); got != mapgen.TileForest {
		t.Fatalf("building tile = %v, want forest", got)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) != 10 {
		t.Fatalf("visual entity count = %d, want 10", len(ids))
	}
	vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, ids[1])
	if !ok {
		t.Fatal("missing visual component")
	}
	if vis.AtlasID != 606 || vis.AnimationFrame != 2 || vis.DrawOffsetY != 0 || !vis.HasAnchorOffset {
		t.Fatalf("visual = %+v, want atlas 606 frame 2, explicit anchor, and no draw offset", *vis)
	}
	groundVis := visualForAtlasID(t, state, 166)
	if groundVis.DrawOffsetY != 20 {
		t.Fatalf("ground draw offset = %d, want 20", groundVis.DrawOffsetY)
	}
	if millVis := visualForAtlasID(t, state, 501); millVis.AnimationFrame != 0 {
		t.Fatalf("always-running mill base frame = %d, want 0", millVis.AnimationFrame)
	}
	animated := state.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp")
	if len(animated) != 2 {
		t.Fatalf("animated imported visual count = %d, want mill and marketplace", len(animated))
	}
	millID := entityForOriginalVisualID(t, state, 501)
	animatedVisual, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, millID)
	if !ok || animatedVisual.AtlasID != 501 {
		t.Fatalf("always-running visual = %+v found=%v, want mill atlas 501", animatedVisual, ok)
	}
	animation, ok := ecs.GetComponent[game.BuildingAnimationComp](state.World, millID)
	if !ok {
		t.Fatal("missing animation component")
	}
	if animation.TimerID != 90 {
		t.Fatalf("imported mill animation timer = %d, want 90", animation.TimerID)
	}
	state.AdvanceAnimationTimers(0.09)
	timerTick, _ := state.AnimationTimerTick(animation.TimerID)
	if frame := buildinganimation.FrameAt(timerTick, *animatedVisual, *animation); frame != 1 {
		t.Fatalf("imported mill animation frame after 0.09s = %d, want 1", frame)
	}
	state.AdvanceAnimationTimers(0.09)
	timerTick, _ = state.AnimationTimerTick(animation.TimerID)
	if frame := buildinganimation.FrameAt(timerTick, *animatedVisual, *animation); frame != 2 {
		t.Fatalf("imported mill animation frame after 0.18s = %d, want 2", frame)
	}

	if generatedTrees := countBuildingID(state, core.Tree); generatedTrees != 0 {
		t.Fatalf("generated tree entities = %d, want 0", generatedTrees)
	}
	if !state.CanPlaceBuilding(buildingID(501), 3, 5) {
		t.Fatal("catalog building should be placeable over non-blocking imported ground visuals")
	}
	if state.CanPlaceBuilding(buildingID(501), 4, 4) {
		t.Fatal("catalog building should not be placeable over imported building visuals")
	}
	resourceIDs := state.World.Query("game.IslandResourceComp")
	if len(resourceIDs) != 1 {
		t.Fatalf("island resource count = %d, want 1", len(resourceIDs))
	}
	islandRes, ok := ecs.GetComponent[game.IslandResourceComp](state.World, resourceIDs[0])
	if !ok {
		t.Fatal("missing island resource component")
	}
	if islandRes.Capacity != 100 || islandRes.Providers != 2 {
		t.Fatalf("island capacity = %v providers = %d, want 100 and 2", islandRes.Capacity, islandRes.Providers)
	}
	warehouseID := entityForOriginalVisualID(t, state, 2101)
	assertImportedCODBuildingID(t, state, warehouseID, 2101)
	assertImportedCapacityProvider(t, state, warehouseID, 1, true)
	marketID := entityForOriginalVisualID(t, state, 809)
	assertImportedCODBuildingID(t, state, marketID, 809)
	assertImportedCapacityProvider(t, state, marketID, 1, false)
	marketAnimation, ok := ecs.GetComponent[game.BuildingAnimationComp](state.World, marketID)
	if !ok {
		t.Fatal("animated marketplace is missing animation component")
	}
	if duration, ok := state.AnimationTimerDuration(marketAnimation.TimerID); !ok || duration != 45 {
		t.Fatalf("marketplace animation timer duration = %v found=%v, want 45 seconds", duration, ok)
	}

	producerID := entityForOriginalVisualID(t, state, 501)
	assertImportedCODBuildingID(t, state, producerID, 501)
	prod, ok := ecs.GetComponent[game.ProductionComp](state.World, producerID)
	if !ok {
		t.Fatal("missing original production component")
	}
	if prod.Produces != "Flour" || prod.Inputs["Grain"] != 2 || prod.ProduceAmount != 1 || prod.Interval != 18 {
		t.Fatalf("production = %+v, want flour from 2 grain every 18", *prod)
	}
	buildingRes, ok := ecs.GetComponent[game.BuildingResourceComp](state.World, producerID)
	if !ok {
		t.Fatal("missing building resource component")
	}
	if buildingRes.Capacity != 6 {
		t.Fatalf("producer capacity = %v, want 6", buildingRes.Capacity)
	}
}

func TestGameStateFromParserAnimatesAmbientWaterVisuals(t *testing.T) {
	const (
		seaID   = 12_001
		riverID = 12_002
	)
	size := chunks.IslandDimensions{Width: 2, Height: 1}
	fields := chunks.NewEmptyIslandHouse(size)
	fields.Fields[0] = chunks.Field{Id: seaID, Posx: 0, Posy: 0, AnimationCount: 4}
	fields.Fields[1] = chunks.Field{Id: riverID, Posx: 1, Posy: 0, AnimationCount: 4}
	island := &chunks.Island5{}
	island.Width = size.Width
	island.Height = size.Height
	island.Layers.Top = fields

	catalog := &buildingscod.Buildings{Buildings: map[int]*buildingscod.Building{
		seaID: {
			Id:              seaID,
			Kind:            buildingscod.KindSea,
			AnimationTime:   130,
			AnimationAmount: 6,
			Size:            buildingscod.BuildingSize{W: 1, H: 1},
			HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypUnused},
		},
		riverID: {
			Id:              riverID,
			Kind:            buildingscod.KindRiver,
			AnimationTime:   150,
			AnimationAmount: 6,
			Size:            buildingscod.BuildingSize{W: 1, H: 1},
			HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypUnused},
		},
	}}
	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	for _, test := range []struct {
		codID   int
		timerID game.AnimationTimerID
	}{
		{codID: seaID, timerID: 130},
		{codID: riverID, timerID: 150},
	} {
		id := entityForOriginalVisualID(t, state, test.codID)
		visual, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			t.Fatalf("ambient water COD %d missing visual", test.codID)
		}
		if visual.AnimationFrame != 0 {
			t.Fatalf("ambient water COD %d base frame = %d, want 0", test.codID, visual.AnimationFrame)
		}
		animation, ok := ecs.GetComponent[game.BuildingAnimationComp](state.World, id)
		if !ok {
			t.Fatalf("ambient water COD %d missing animation marker", test.codID)
		}
		if animation.TimerID != test.timerID {
			t.Fatalf("ambient water COD %d timer = %d, want %d", test.codID, animation.TimerID, test.timerID)
		}
	}

	state.AdvanceAnimationTimers(0.15)
	for _, codID := range []int{seaID, riverID} {
		id := entityForOriginalVisualID(t, state, codID)
		visual, _ := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		animation, _ := ecs.GetComponent[game.BuildingAnimationComp](state.World, id)
		timerTick, _ := state.AnimationTimerTick(animation.TimerID)
		if frame := buildinganimation.FrameAt(timerTick, *visual, *animation); frame != 1 {
			t.Fatalf("ambient water COD %d frame after 150ms = %d, want 1", codID, frame)
		}
	}
}

func TestDeletingImportedBuildingsRevealsNaturalTerrainWithoutRestoringTrees(t *testing.T) {
	size := chunks.IslandDimensions{Width: 5, Height: 1}
	base := chunks.NewEmptyIslandHouse(size)
	base.Fields[0] = chunks.Field{Id: 166, Posx: 0, Posy: 0}
	base.Fields[2] = chunks.Field{Id: 170, Posx: 2, Posy: 0}
	base.Fields[3] = chunks.Field{Id: 180, Posx: 3, Posy: 0}
	base.Fields[4] = chunks.Field{Id: 700, Posx: 4, Posy: 0}
	overlay := chunks.NewEmptyIslandHouse(size)
	overlay.Fields[0] = chunks.Field{Id: 606, Posx: 0, Posy: 0}
	overlay.Fields[2] = chunks.Field{Id: 1075, Posx: 2, Posy: 0}
	overlay.Fields[3] = chunks.Field{Id: 2401, Posx: 3, Posy: 0}
	overlay.Fields[4] = chunks.Field{Id: 607, Posx: 4, Posy: 0}

	island := &chunks.Island5{}
	island.Width = size.Width
	island.Height = size.Height
	island.Layers.Final = []*chunks.IslandHouse{base, overlay}
	catalog := &buildingscod.Buildings{Buildings: map[int]*buildingscod.Building{
		0:    {Id: 0, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		166:  {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		170:  {Id: 170, Kind: buildingscod.KindBeach, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		180:  {Id: 180, Kind: buildingscod.KindRock, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		700:  {Id: 700, Kind: buildingscod.KindForrest, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		606:  {Id: 606, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 2, H: 1}},
		607:  {Id: 607, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		1075: {Id: 1075, Kind: buildingscod.KindBeachHouse, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		2401: {Id: 2401, Kind: buildingscod.KindMine, Size: buildingscod.BuildingSize{W: 1, H: 1}},
	}}

	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)
	for x, want := range []mapgen.TileType{mapgen.TileGrass, mapgen.TileGrass, mapgen.TileSand, mapgen.TileGrass, mapgen.TileGrass} {
		if got := state.Map.GetTile(x, 0); got != want {
			t.Fatalf("terrain at x=%d = %v, want %v", x, got, want)
		}
	}
	for _, atlasID := range []int{166, 170, 180} {
		id := entityForOriginalVisualID(t, state, atlasID)
		if _, ok := ecs.GetComponent[game.NonBlockingComp](state.World, id); !ok {
			t.Fatalf("natural visual %d should be non-blocking", atlasID)
		}
	}
	for _, id := range state.World.Query("game.BuildingVisualComp") {
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if ok && vis.AtlasID == 700 {
			t.Fatal("tree hidden by an imported building must not be retained")
		}
	}
	if got := countVisualsForAtlasID(state, implicitGrassVisualID); got != 2 {
		t.Fatalf("implicit grass visual count = %d, want 2 beneath empty/tree-covered footprint tiles", got)
	}

	for _, codID := range []int{606, 1075, 2401, 607} {
		state.DeleteBuilding(entityForOriginalVisualID(t, state, codID))
	}

	for x, want := range []mapgen.TileType{mapgen.TileGrass, mapgen.TileGrass, mapgen.TileSand, mapgen.TileGrass, mapgen.TileGrass} {
		if got := state.Map.GetTile(x, 0); got != want {
			t.Fatalf("terrain after demolition at x=%d = %v, want %v", x, got, want)
		}
	}
	for _, atlasID := range []int{166, 170, 180} {
		if id := entityForOriginalVisualID(t, state, atlasID); !state.World.Alive(id) {
			t.Fatalf("natural visual %d was removed with the building", atlasID)
		}
	}
	for _, id := range state.World.Query("game.BuildingVisualComp") {
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if ok && vis.AtlasID == 700 {
			t.Fatal("original tree reappeared after demolition")
		}
	}
}

func TestImplicitIslandGrassSurvivesRotatedBuildingDemolition(t *testing.T) {
	for rot := 0; rot < 4; rot++ {
		t.Run(rotation.IntToRotation(rot).String(), func(t *testing.T) {
			size := chunks.IslandDimensions{Width: 5, Height: 5}
			base := chunks.NewEmptyIslandHouse(size)
			overlay := chunks.NewEmptyIslandHouse(size)
			overlay.Fields[1*size.Width+1] = chunks.Field{Id: 606, Posx: 1, Posy: 1, Orientation: rot}

			island := &chunks.Island5{}
			island.Width = size.Width
			island.Height = size.Height
			island.Layers.Final = []*chunks.IslandHouse{base, overlay}
			catalog := &buildingscod.Buildings{Buildings: map[int]*buildingscod.Building{
				0:   {Id: 0, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
				606: {Id: 606, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 2, H: 1}},
			}}

			state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)
			id := entityForOriginalVisualID(t, state, 606)
			state.DeleteBuilding(id)
			if got := countVisualsForAtlasID(state, implicitGrassVisualID); got != 2 {
				t.Fatalf("implicit grass visual count after rotation %d demolition = %d, want 2", rot, got)
			}

			for y := 0; y < size.Height; y++ {
				for x := 0; x < size.Width; x++ {
					if got := state.Map.GetTile(x, y); got != mapgen.TileGrass {
						t.Fatalf("implicit terrain at (%d,%d) after rotation %d demolition = %v, want grass", x, y, rot, got)
					}
				}
			}
		})
	}
}

func countVisualsForAtlasID(state *game.GameState, atlasID int) int {
	count := 0
	for _, id := range state.World.Query("game.BuildingVisualComp") {
		visual, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if ok && visual.AtlasID == atlasID {
			count++
		}
	}
	return count
}

func TestGameDataCatalogCreatesNeutralDefinitionPerVisualID(t *testing.T) {
	catalog := &buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{
			{Id: 1302, Kind: buildingscod.KindForrest, Size: buildingscod.BuildingSize{W: 1, H: 1}, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypRawMaterial, Ware: buildingscod.WareGrain}},
			{Id: 1517, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 2, H: 2}, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypPlantation, Radius: 2}},
		},
	}

	gameData, err := GameDataCatalogFromDecoded(catalog)
	if err != nil {
		t.Fatal(err)
	}

	grainType := buildingID(1302)
	if got, ok := gameData.Definition(grainType); !ok || got.ID != grainType || got.Width != 1 || got.Height != 1 {
		t.Fatalf("grain building definition = %+v ok=%v, want neutral 1x1 type", got, ok)
	}
	vineyardType := buildingID(1517)
	if got, ok := gameData.Definition(vineyardType); !ok || got.ID != vineyardType || got.Width != 2 || got.Height != 2 || got.Production.Radius != 2 {
		t.Fatalf("vineyard building definition = %+v ok=%v, want neutral 2x2 radius 2 type", got, ok)
	}
}

func TestImportedCapacityProviderServesIslandResourcesAfterSaveLoad(t *testing.T) {
	island := &chunks.Island5{}
	island.Width = 2
	island.Height = 1
	fields := []chunks.Field{
		{Id: 2101, Posx: 0, Posy: 0},
		{Id: 166, Posx: 1, Posy: 0},
	}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 2, Height: 1},
		Fields: fields,
	}
	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			166:  {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			2101: {Id: 2101, Kind: buildingscod.KindHeadquarters, BuildSample: buildingscod.BuildSampleWarehouse, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		},
	}
	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)
	warehouseID := entityForOriginalVisualID(t, state, 2101)
	shipID := state.World.Spawn(game.StorageComp{
		Wares:    map[core.Ware]float64{core.Wood: 10},
		Capacity: 50,
	})

	path := filepath.Join(t.TempDir(), "game.json")
	if err := state.SaveGame(path); err != nil {
		t.Fatal(err)
	}
	store := buildingdata.NewStore(filepath.Join(t.TempDir(), "catalogs"))
	if err := store.Save(state.Buildings); err != nil {
		t.Fatal(err)
	}
	loaded, err := game.LoadGameWithCatalogs(path, store, nil)
	if err != nil {
		t.Fatal(err)
	}

	loaded.TransferWaresToHarbor(shipID, warehouseID, core.Wood, 10)
	islandRes, _, ok := loaded.IslandResources(1)
	if !ok {
		t.Fatal("missing loaded island resources")
	}
	if got := islandRes.Wares["Wood"]; got != 10 {
		t.Fatalf("loaded island wood after imported warehouse unload = %.0f, want 10", got)
	}
	warehouseStore, ok := ecs.GetComponent[game.StorageComp](loaded.World, warehouseID)
	if !ok {
		t.Fatal("missing loaded warehouse storage")
	}
	if got := warehouseStore.Wares[core.Wood]; got != 10 {
		t.Fatalf("loaded warehouse mirror wood = %.0f, want 10", got)
	}
}

func TestGameStateFromParserImportsKontor2Stock(t *testing.T) {
	island := &chunks.Island5{}
	island.IslandNumber = 16
	island.Width = 2
	island.Height = 1
	fields := []chunks.Field{
		{Id: 2101, Posx: 0, Posy: 0},
		{Id: 166, Posx: 1, Posy: 0},
	}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 2, Height: 1},
		Fields: fields,
	}
	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			166:  {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			2101: {Id: 2101, Kind: buildingscod.KindHeadquarters, BuildSample: buildingscod.BuildSampleWarehouse, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		},
	}
	parser := &gam.GamParser{
		Islands5: []*chunks.Island5{island},
		Kontor2: &chunks.Kontor2{
			Entries: []chunks.Kontor2Entry{{
				IslandNumber: 16,
				LocalX:       0,
				LocalY:       0,
				Variant:      0,
				StockSlots: []chunks.Kontor2StockSlot{
					{WareCode: wareCodeFood, RawAmount: 352},
					{WareCode: wareCodeTool, RawAmount: 800},
					{WareCode: wareCodeStones, RawAmount: 32},
					{WareCode: wareCodeSugarCane, RawAmount: 0},
				},
			}},
		},
	}
	state := GameStateFromParser(parser, catalog)

	islandRes, _, ok := state.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if islandRes.Wares[core.WareFood] != 22 {
		t.Fatalf("food stock = %.0f, want 22", islandRes.Wares[core.WareFood])
	}
	if islandRes.Wares[core.WareTool] != 50 {
		t.Fatalf("tool stock = %.0f, want 50", islandRes.Wares[core.WareTool])
	}
	if islandRes.Wares[core.WareStones] != 2 {
		t.Fatalf("stone stock = %.0f, want 2", islandRes.Wares[core.WareStones])
	}
	if amount, exists := islandRes.Wares[core.WareSugarCane]; !exists || amount != 0 {
		t.Fatalf("zero-stock sugar cane slot = %.0f, exists %v", amount, exists)
	}
	wares := state.IslandWares(1)
	wantWares := []core.Ware{core.WareFood, core.WareStones, core.WareSugarCane, core.WareTool}
	if !slices.Equal(wares, wantWares) {
		t.Fatalf("island ware slots = %v, want %v", wares, wantWares)
	}
}

func TestImportedWareCodes(t *testing.T) {
	tests := []struct {
		code uint16
		ware core.Ware
	}{
		{wareCodeIronOre, core.WareIronOre},
		{wareCodeGold, core.WareGold},
		{wareCodeWool, core.WareWool},
		{wareCodeSugarCane, core.WareSugarCane},
		{wareCodeTobacco, core.WareTobacco},
		{wareCodeMeat, core.WareMeat},
		{wareCodeGrain, core.WareGrain},
		{wareCodeFlour, core.WareFlour},
		{wareCodeIron, core.WareIron},
		{wareCodeSwords, core.WareSwords},
		{wareCodeMusket, core.WareMusket},
		{wareCodeCannons, core.WareCannons},
		{wareCodeFood, core.WareFood},
		{wareCodeTobaccoGoods, core.WareTobaccoGoods},
		{wareCodeSpices, core.WareSpices},
		{wareCodeCocoa, core.WareCocoa},
		{wareCodeAlcohol, core.WareAlcohol},
		{wareCodeCloth, core.WareCloth},
		{wareCodeClothing, core.WareClothing},
		{wareCodeJewelry, core.WareJewelry},
		{wareCodeTool, core.WareTool},
		{wareCodeWood, core.WareWood},
		{wareCodeStones, core.WareStones},
	}
	for _, test := range tests {
		if got := importedWare(test.code); got != test.ware {
			t.Errorf("ware code %#04x = %q, want %q", test.code, got, test.ware)
		}
	}
	if got := importedWare(0xffff); got != "" {
		t.Fatalf("unknown ware code = %q, want empty", got)
	}
}

func assertImportedCapacityProvider(t *testing.T, state *game.GameState, id ecs.EntityID, islandID int, warehouse bool) {
	t.Helper()

	storage, ok := ecs.GetComponent[game.StorageComp](state.World, id)
	if !ok {
		t.Fatalf("imported provider %d missing storage", id)
	}
	if storage.Capacity != 50 {
		t.Fatalf("imported provider %d storage capacity = %.0f, want 50", id, storage.Capacity)
	}
	if _, ok := ecs.GetComponent[game.BuildRangeComp](state.World, id); !ok {
		t.Fatalf("imported provider %d missing build range", id)
	}
	harbor, ok := ecs.GetComponent[game.HarborComp](state.World, id)
	if !ok {
		t.Fatalf("imported provider %d missing harbor/cart component", id)
	}
	// Harbors/warehouses operate 2 carts; marketplaces operate 1.
	wantCarts := 2
	if !warehouse {
		wantCarts = 1
	}
	if harbor.MaxCarts != wantCarts || len(harbor.CartIDs) != wantCarts {
		t.Fatalf("imported provider %d carts = max %d ids %v, want %d carts", id, harbor.MaxCarts, harbor.CartIDs, wantCarts)
	}
	for _, cartID := range harbor.CartIDs {
		cart, ok := ecs.GetComponent[game.CartComp](state.World, cartID)
		if !ok {
			t.Fatalf("imported provider cart %d missing cart component", cartID)
		}
		if cart.OwnerID != id {
			t.Fatalf("imported provider cart %d owner = %d, want %d", cartID, cart.OwnerID, id)
		}
	}
	if warehouse {
		info, ok := state.Islands[islandID]
		if !ok || !info.HasHarbor || info.HarborID != id {
			t.Fatalf("imported warehouse harbor info = %+v ok=%v, want harbor id %d", info, ok, id)
		}
	}
}

func countBuildingID(state *game.GameState, btype core.BuildingID) int {
	count := 0
	for _, id := range state.World.Query("game.BuildingComp") {
		bc, ok := ecs.GetComponent[game.BuildingComp](state.World, id)
		if ok && bc.Type == btype {
			count++
		}
	}
	return count
}

func assertImportedCODBuildingID(t *testing.T, state *game.GameState, id ecs.EntityID, codID int) {
	t.Helper()
	bc, ok := ecs.GetComponent[game.BuildingComp](state.World, id)
	if !ok {
		t.Fatalf("entity %d missing BuildingComp", id)
	}
	if want := buildingID(codID); bc.Type != want {
		t.Fatalf("entity %d building ID = %q, want %q for COD id %d", id, bc.Type, want, codID)
	}
	if _, ok := state.BuildingDefinition(buildingID(codID)); !ok {
		t.Fatalf("missing neutral building definition for imported id %d", codID)
	}
}

func visualForAtlasID(t *testing.T, state *game.GameState, atlasID int) *game.BuildingVisualComp {
	t.Helper()
	for _, id := range state.World.Query("game.BuildingVisualComp") {
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if ok && vis.AtlasID == atlasID {
			return vis
		}
	}
	t.Fatalf("missing visual for atlas id %d", atlasID)
	return nil
}

func entityForOriginalVisualID(t *testing.T, state *game.GameState, codID int) ecs.EntityID {
	t.Helper()
	for _, id := range state.World.Query("game.BuildingBehaviorComp") {
		orig, ok := ecs.GetComponent[game.BuildingBehaviorComp](state.World, id)
		if ok && orig.VisualID == codID {
			return id
		}
	}
	t.Fatalf("missing original building for COD id %d", codID)
	return 0
}

func TestOriginalResourceComponentsClassifiesStoredAndNaturalInputs(t *testing.T) {
	woodcutter := &buildingscod.Building{
		HouseProduction: buildingscod.HouseProductionType{
			Kind:      buildingscod.ProdtypRawMaterial,
			Ware:      buildingscod.WareWood,
			Rohstoff:  buildingscod.RawMaterialTree,
			Rohmenge:  1,
			Prodmenge: 1,
			Maxlager:  10,
			Interval:  8,
		},
	}
	res, prod := originalResourceComponents(woodcutter)
	if res != nil || prod != nil {
		t.Fatalf("raw source production = resources %+v production %+v, want skipped", res, prod)
	}

	woodcutter = &buildingscod.Building{
		HouseProduction: buildingscod.HouseProductionType{
			Kind:      buildingscod.ProdtypCraftsmanship,
			Ware:      buildingscod.WareWood,
			Rohstoff:  buildingscod.RawMaterialTree,
			Rohmenge:  1,
			Prodmenge: 1,
			Maxlager:  10,
			Interval:  8,
		},
	}
	res, prod = originalResourceComponents(woodcutter)
	if res == nil || prod == nil {
		t.Fatal("woodcutter should become a producer")
	}
	if prod.Produces != "Wood" || prod.Interval != 8 || res.Capacity != 10 {
		t.Fatalf("woodcutter production = %+v resources = %+v", *prod, *res)
	}
	if len(prod.Inputs) != 0 {
		t.Fatalf("woodcutter inputs = %+v, want no stored input for trees", prod.Inputs)
	}

	smelter := &buildingscod.Building{
		HouseProduction: buildingscod.HouseProductionType{
			Ware:      buildingscod.WareIron,
			Rohstoff:  buildingscod.RawMaterialIronOre,
			Rohmenge:  1,
			Workstoff: buildingscod.MaterialWood,
			Workmenge: 1,
			Prodmenge: 1,
			Maxlager:  5,
			Interval:  29,
		},
	}
	res, prod = originalResourceComponents(smelter)
	if res == nil || prod == nil {
		t.Fatal("smelter should become a producer")
	}
	if prod.Inputs["IronOre"] != 1 || prod.Inputs["Wood"] != 1 {
		t.Fatalf("smelter inputs = %+v, want iron ore and wood", prod.Inputs)
	}
}

func TestOriginalResourceComponentsMapsAnimationModeFromCatalogFlags(t *testing.T) {
	mill := &buildingscod.Building{
		AnimationTime:   90,
		AnimationAmount: 16,
		HouseProduction: buildingscod.HouseProductionType{
			Kind:       buildingscod.ProdtypCraftsmanship,
			Ware:       buildingscod.WareFlour,
			Rohstoff:   buildingscod.RawMaterialGrain,
			Rohmenge:   2,
			Prodmenge:  1,
			Maxlager:   6,
			Interval:   18,
			Anicontflg: 1,
		},
	}
	if _, prod := originalResourceComponents(mill); prod == nil {
		t.Fatal("mill should become a producer")
	} else if prod.AnimationMode != game.AnimationAlways {
		t.Fatalf("mill animation mode = %v, want always for Anicontflg==1", prod.AnimationMode)
	}

	timedSmelter := &buildingscod.Building{
		AnimationTime:   90,
		AnimationAmount: 5,
		HouseProduction: buildingscod.HouseProductionType{
			Ware:       buildingscod.WareIron,
			Rohstoff:   buildingscod.RawMaterialIronOre,
			Rohmenge:   1,
			Workstoff:  buildingscod.MaterialWood,
			Workmenge:  1,
			Prodmenge:  1,
			Maxlager:   5,
			Interval:   29,
			Anicontflg: 0,
		},
	}
	if _, prod := originalResourceComponents(timedSmelter); prod == nil {
		t.Fatal("timed smelter should become a producer")
	} else if prod.AnimationMode != game.AnimationDuringProduction {
		t.Fatalf("timed smelter animation mode = %v, want during-production", prod.AnimationMode)
	}

	untimedSmelter := *timedSmelter
	untimedSmelter.AnimationTime = buildingscod.TIMENEVER
	if _, prod := originalResourceComponents(&untimedSmelter); prod == nil {
		t.Fatal("smelter should become a producer")
	} else if prod.AnimationMode != game.AnimationAlways {
		t.Fatalf("untimed smelter animation mode = %v, want always", prod.AnimationMode)
	}

	resourceAnimated := *timedSmelter
	resourceAnimated.HouseProduction.LagAniFlg = 1
	if _, prod := originalResourceComponents(&resourceAnimated); prod == nil {
		t.Fatal("resource-animated smelter should become a producer")
	} else if prod.AnimationMode != game.AnimationByResourceStock {
		t.Fatalf("resource-animated smelter mode = %v, want resource-stock", prod.AnimationMode)
	}

	static := *timedSmelter
	static.AnimationAmount = 0
	if _, prod := originalResourceComponents(&static); prod == nil {
		t.Fatal("static smelter should become a producer")
	} else if prod.AnimationMode != game.AnimationNone {
		t.Fatalf("static smelter animation mode = %v, want none", prod.AnimationMode)
	}

	forestGrowth := &buildingscod.Building{
		Kind:            buildingscod.KindForrest,
		AnimationTime:   buildingscod.TIMENEVER,
		AnimationAmount: 5,
		HouseProduction: buildingscod.HouseProductionType{
			Kind:     buildingscod.ProdtypRawGrowth,
			Interval: 900,
		},
	}
	if mode := originalAnimationMode(forestGrowth); mode != game.AnimationNone {
		t.Fatalf("forest growth animation mode = %v, want field-driven none", mode)
	}
}

func TestOriginalAnimationModeLoopsAmbientWaterKinds(t *testing.T) {
	for _, kind := range []buildingscod.Kind{
		buildingscod.KindSea,
		buildingscod.KindSurf,
		buildingscod.KindBurnCorner,
		buildingscod.KindEstuary,
		buildingscod.KindSlopeSpring,
		buildingscod.KindBeachMouth,
		buildingscod.KindRiver,
		buildingscod.KindRiverCorner,
	} {
		building := &buildingscod.Building{
			Kind:            kind,
			AnimationTime:   150,
			AnimationAmount: 6,
			HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypUnused},
		}
		if mode := originalAnimationMode(building); mode != game.AnimationAlways {
			t.Errorf("%s animation mode = %v, want always", kind, mode)
		}
	}
}

func TestFieldConfigFromCatalogUsesPlantationAndRawGrowthData(t *testing.T) {
	catalog := &buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{
			{
				Id: 2001,
				HouseProduction: buildingscod.HouseProductionType{
					Kind:     buildingscod.ProdtypPlantation,
					Ware:     buildingscod.WareWood,
					Rohstoff: buildingscod.RawMaterialTree,
				},
			},
			{
				Id:              1303,
				Kind:            buildingscod.KindForrest,
				AnimationAmount: 5,
				HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypRawGrowth, Interval: 900},
			},
			{
				Id:              1304,
				Kind:            buildingscod.KindForrest,
				AnimationAmount: 5,
				HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypRawMaterial, Ware: buildingscod.WareTree},
			},
			{
				Id:              3000,
				AnimationAmount: 2,
				HouseProduction: buildingscod.HouseProductionType{
					Kind:       buildingscod.ProdtypPlantation,
					Ware:       buildingscod.WareTobacco,
					Rohstoff:   buildingscod.RawMaterialTobaccoPlant,
					Interval:   12,
					Radius:     7,
					Figurnr:    buildingscod.FigureHarvester,
					Anicontflg: 1,
				},
			},
			{
				Id:              3100,
				Kind:            buildingscod.KindForrest,
				AnimationAmount: 5,
				HouseProduction: buildingscod.HouseProductionType{
					Kind:     buildingscod.ProdtypRawGrowth,
					Ware:     buildingscod.WareTobaccoPlant,
					Interval: 20,
				},
			},
		},
	}

	cfg := FieldConfigFromCatalog(catalog)
	// AnimationAmount 5 => MaxStage 4 (last frame index), so a ready field
	// renders the final mature frame instead of wrapping to the bare frame 0.
	if cfg.FarmVisualID != 3000 || cfg.FieldVisualID != 3100 || cfg.Resource != "TobaccoPlant" || cfg.MaxStage != 4 {
		t.Fatalf("field config = %+v, want plantation/raw growth ids, resource, max stage from cod", cfg)
	}
	if cfg.GrowthDuration != 5 {
		t.Fatalf("growth duration = %.2f, want 5s per frame from 20s total growth", cfg.GrowthDuration)
	}
	if cfg.TreeMaxStage != 4 || cfg.TreeGrowthDuration != 225 {
		t.Fatalf("tree growth config = stage %d duration %.2f, want stage 4 and 225s per frame", cfg.TreeMaxStage, cfg.TreeGrowthDuration)
	}
	if cfg.FarmType != buildingID(3000) {
		t.Fatalf("farm ID = %q, want COD-backed ID", cfg.FarmType)
	}
	gameData, err := GameDataCatalogFromDecoded(catalog)
	if err != nil {
		t.Fatal(err)
	}
	definition, ok := gameData.Definition(cfg.FarmType)
	if !ok {
		t.Fatalf("missing farm definition %q", cfg.FarmType)
	}
	if got := definition.Production.Radius; got != 7 {
		t.Fatalf("farm radius = %d, want cod radius 7", got)
	}
}

func TestFieldConfigFromCatalogRejectsForestGrowthWithoutAnimationFrames(t *testing.T) {
	catalog := &buildingscod.Buildings{BuildingsVector: []*buildingscod.Building{
		{
			Id:   1303,
			Kind: buildingscod.KindForrest,
			HouseProduction: buildingscod.HouseProductionType{
				Kind:     buildingscod.ProdtypRawGrowth,
				Interval: 900,
			},
		},
	}}

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("forest growth without animation frames did not panic")
		}
	}()
	FieldConfigFromCatalog(catalog)
}

func TestImportedBuildingIsClickableAcrossFullFootprint(t *testing.T) {
	island := &chunks.Island5{}
	island.Width = 4
	island.Height = 4
	island.Posx = 2
	island.Posy = 3
	fields := make([]chunks.Field, island.Width*island.Height)
	for i := range fields {
		fields[i] = chunks.Field{Id: 0xFFFF}
	}
	fields[5] = chunks.Field{Id: 900, Posx: 1, Posy: 1}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 4, Height: 4},
		Fields: fields,
	}
	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			900: {Id: 900, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 2, H: 3}},
		},
	}

	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)
	id, found := state.GetBuildingAtTile(3, 4)
	if !found {
		t.Fatal("missing imported building at origin")
	}

	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 2; dx++ {
			got, found := state.GetBuildingAtTile(3+dx, 4+dy)
			if !found || got != id {
				t.Fatalf("imported building at footprint tile %d,%d = %d found=%v, want %d", 3+dx, 4+dy, got, found, id)
			}
		}
	}
	if got, found := state.GetBuildingAtTile(5, 4); found {
		t.Fatalf("tile outside imported footprint returned %d", got)
	}
}

func TestImportedBuildingsCarryOwnCoverageRadius(t *testing.T) {
	// Imported buildings keep their own COD radius as a per-entity BuildRangeComp.
	// Two residences with different COD radii, plus a radius-0 decorative building.
	island := &chunks.Island5{}
	island.Width = 3
	island.Height = 1
	fields := []chunks.Field{
		{Id: 605, Posx: 0, Posy: 0},
		{Id: 617, Posx: 1, Posy: 0},
		{Id: 901, Posx: 2, Posy: 0},
	}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 3, Height: 1},
		Fields: fields,
	}
	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			605: {Id: 605, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{Radius: 6}},
			617: {Id: 617, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{Radius: 12}},
			901: {Id: 901, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{Radius: 0}},
		},
	}

	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	house6 := entityForOriginalVisualID(t, state, 605)
	if br, ok := ecs.GetComponent[game.BuildRangeComp](state.World, house6); !ok || br.Range != 6 {
		t.Fatalf("cod 605 build range = %+v ok=%v, want range 6", br, ok)
	}
	house12 := entityForOriginalVisualID(t, state, 617)
	br, ok := ecs.GetComponent[game.BuildRangeComp](state.World, house12)
	if !ok || br.Range != 12 {
		t.Fatalf("cod 617 build range = %+v ok=%v, want range 12", br, ok)
	}
	if br.CenterX != 1 || br.CenterY != 0 {
		t.Fatalf("cod 617 build range center = %d,%d, want 1,0", br.CenterX, br.CenterY)
	}
	// A radius-0 building must not carry a BuildRangeComp (its coverage is 0).
	decorative := entityForOriginalVisualID(t, state, 901)
	if _, ok := ecs.GetComponent[game.BuildRangeComp](state.World, decorative); ok {
		t.Fatal("radius-0 imported building should not carry a BuildRangeComp")
	}
}

func TestImportedStreetsBehaveAsRoads(t *testing.T) {
	// Island layout (local coords): a producer at (0,0), then a row of streets
	// at (1,0),(2,0),(3,0) reaching a warehouse hub at (4,0).
	island := &chunks.Island5{}
	island.Width = 5
	island.Height = 2
	island.Posx = 1
	island.Posy = 1
	fields := make([]chunks.Field, island.Width*island.Height)
	for i := range fields {
		fields[i] = chunks.Field{Id: 0xFFFF}
	}
	fields[0] = chunks.Field{Id: 501, Posx: 0, Posy: 0}  // producer (mill)
	fields[1] = chunks.Field{Id: 300, Posx: 1, Posy: 0}  // street
	fields[2] = chunks.Field{Id: 300, Posx: 2, Posy: 0}  // street
	fields[3] = chunks.Field{Id: 300, Posx: 3, Posy: 0}  // street
	fields[4] = chunks.Field{Id: 2101, Posx: 4, Posy: 0} // warehouse hub
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 5, Height: 2},
		Fields: fields,
	}
	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			300:  {Id: 300, Kind: buildingscod.KindStreet, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			2101: {Id: 2101, Kind: buildingscod.KindHeadquarters, BuildSample: buildingscod.BuildSampleWarehouse, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			501: {
				Id: 501, Kind: buildingscod.KindBuilding, BuildSample: buildingscod.BuildSampleMill, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{
					Ware:      buildingscod.WareFlour,
					Rohstoff:  buildingscod.RawMaterialGrain,
					Rohmenge:  2,
					Prodmenge: 1,
					Maxlager:  6,
					Interval:  18,
				},
			},
		},
	}

	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	// The three street tiles must be recognized as roads by pathfinding.
	for x := 2; x <= 4; x++ { // world coords = local + Posx(1)
		if !state.HasRoad(x, 1) {
			t.Fatalf("imported street at (%d,1) is not treated as a road", x)
		}
	}

	// The producer (world (1,1)) and the warehouse hub (world (5,1)) must both
	// be road-connected, and a path must exist between them over the streets.
	producerID := entityForOriginalVisualID(t, state, 501)
	hubID := entityForOriginalVisualID(t, state, 2101)
	if !state.IsBuildingRoadConnected(producerID) {
		t.Fatal("imported producer should be road-connected via adjacent street")
	}
	if !state.IsBuildingRoadConnected(hubID) {
		t.Fatal("imported warehouse hub should be road-connected via adjacent street")
	}
	path := state.FindRoadPathBetweenBuildings(hubID, producerID)
	if path == nil {
		t.Fatal("expected a road path over imported streets between hub and producer")
	}
}

func TestGameStateFromParserImportsMineDepositStock(t *testing.T) {
	island := &chunks.Island5{}
	island.Width = 1
	island.Height = 1
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 1, Height: 1},
		Fields: []chunks.Field{{Id: 2401}},
	}
	island.Eisenberg[0] = chunks.OreMountainData{Posx: 0, Posy: 0, Stock: 2560}

	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			2401: {
				Id: 2401, Kind: buildingscod.KindMine, BuildSample: buildingscod.BuildSampleMine, Size: buildingscod.BuildingSize{W: 1, H: 1},
				HouseProduction: buildingscod.HouseProductionType{
					Ware:      buildingscod.WareIronOre,
					Prodmenge: 1,
					Maxlager:  5,
					Interval:  40,
					Erzbergnr: buildingscod.OreMountainSmallMine,
				},
			},
		},
	}

	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)
	mineID := entityForOriginalVisualID(t, state, 2401)
	prod, ok := ecs.GetComponent[game.ProductionComp](state.World, mineID)
	if !ok {
		t.Fatal("missing mine production")
	}
	if prod.DepositResource != "IronOre" || prod.DepositRemaining != 10 {
		t.Fatalf("mine deposit = %s %.0f, want IronOre 10", prod.DepositResource, prod.DepositRemaining)
	}

	state.UpdateCatalogProduction(40)
	prod, ok = ecs.GetComponent[game.ProductionComp](state.World, mineID)
	if !ok {
		t.Fatal("missing mine production after tick")
	}
	if prod.DepositRemaining != 9 {
		t.Fatalf("deposit after one production = %.0f, want 9", prod.DepositRemaining)
	}
	res, ok := ecs.GetComponent[game.BuildingResourceComp](state.World, mineID)
	if !ok {
		t.Fatal("missing mine resources")
	}
	if res.Outbox["IronOre"] != 1 {
		t.Fatalf("mine outbox stock = %.0f, want 1 iron ore", res.Outbox["IronOre"])
	}
}

func TestLoadGameStateFromInstalledAnnoSavegame(t *testing.T) {
	gameDir := "/home/armin/games/anno1602"
	if _, err := os.Stat(filepath.Join(gameDir, "HAEUSER.COD")); err != nil {
		t.Skipf("original Anno install not available: %v", err)
	}
	savePaths, err := filepath.Glob(filepath.Join(gameDir, "SAVEGAME", "*.gam"))
	if err != nil {
		t.Fatalf("find original savegames: %v", err)
	}
	if len(savePaths) == 0 {
		t.Skip("original savegames not available")
	}
	atlasObj := testsupport.LoadGfxAtlas(t, gameDir)

	for _, savePath := range savePaths {
		t.Run(filepath.Base(savePath), func(t *testing.T) {
			state, err := LoadGameState(Options{GameDir: gameDir, GamPath: savePath})
			if err != nil {
				t.Fatalf("load original savegame: %v", err)
			}
			assertImportedSavegameState(t, state, atlasObj)
		})
	}
}

func TestInstalledGame01NormalBuildingFootprintsAreLand(t *testing.T) {
	const gameDir = "/home/armin/games/anno1602"
	gamPath := filepath.Join(gameDir, "SAVEGAME", "game01.gam")
	if _, err := os.Stat(gamPath); err != nil {
		t.Skipf("game01.gam not available: %v", err)
	}
	state, err := LoadGameState(Options{GameDir: gameDir, GamPath: gamPath})
	if err != nil {
		t.Fatalf("load game01.gam: %v", err)
	}

	type sample struct {
		codID, rotation, x, y int
	}
	water := make([]sample, 0)
	for _, id := range state.World.Query("game.PositionComp", "game.BuildingComp", "game.BuildingBehaviorComp") {
		orig, _ := ecs.GetComponent[game.BuildingBehaviorComp](state.World, id)
		if orig.Kind != buildingscod.KindBuilding.String() {
			continue
		}
		pos, _ := ecs.GetComponent[game.PositionComp](state.World, id)
		building, _ := ecs.GetComponent[game.BuildingComp](state.World, id)
		for dy := 0; dy < building.Height; dy++ {
			for dx := 0; dx < building.Width; dx++ {
				x, y := pos.X+dx, pos.Y+dy
				if state.Map.GetTile(x, y) == mapgen.TileWater {
					water = append(water, sample{codID: orig.VisualID, rotation: building.Rotation, x: x, y: y})
				}
			}
		}
	}
	if len(water) != 0 {
		limit := min(len(water), 20)
		t.Fatalf("normal building footprints contain %d water tiles; first %d: %+v", len(water), limit, water[:limit])
	}
}

func assertImportedSavegameState(t *testing.T, state *game.GameState, atlasObj *atlas.TextureAtlas) {
	t.Helper()

	if state.Map.Width <= 1 || state.Map.Height <= 1 {
		t.Fatalf("map size = %dx%d, want imported island extents", state.Map.Width, state.Map.Height)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) == 0 {
		t.Fatal("no imported atlas visuals")
	}
	animatedIDs := state.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp")
	if len(animatedIDs) == 0 {
		t.Fatal("no animated imported atlas visuals")
	}
	if len(animatedIDs) >= len(ids) {
		t.Fatalf("animated imported visual count = %d, want fewer than all %d visuals", len(animatedIDs), len(ids))
	}
	for _, id := range animatedIDs {
		animation, ok := ecs.GetComponent[game.BuildingAnimationComp](state.World, id)
		if !ok {
			t.Fatalf("animated entity %d missing animation", id)
		}
		if animation.TimerID <= 0 {
			t.Fatalf("animated entity %d timer = %d, want decoded positive timer", id, animation.TimerID)
		}
		if _, ok := state.AnimationTimerTick(animation.TimerID); !ok {
			t.Fatalf("animated entity %d references missing timer %d", id, animation.TimerID)
		}
	}
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			t.Fatalf("entity %d missing position", id)
		}
		if !state.Map.InBounds(pos.X, pos.Y) {
			t.Fatalf("entity %d position = (%d,%d), outside %dx%d map", id, pos.X, pos.Y, state.Map.Width, state.Map.Height)
		}
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			t.Fatalf("entity %d missing visual", id)
		}
		assertVisualHasAtlasFrames(t, id, vis, atlasObj)
	}
	assertNoBlockingFootprintOverlap(t, state)
}

func assertNoBlockingFootprintOverlap(t *testing.T, state *game.GameState) {
	t.Helper()

	occupied := make(map[mapgen.TileCoord]ecs.EntityID)
	for _, id := range state.World.Query("game.PositionComp", "game.BuildingComp") {
		if _, nonBlocking := ecs.GetComponent[game.NonBlockingComp](state.World, id); nonBlocking {
			continue
		}
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			t.Fatalf("blocking entity %d missing position", id)
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](state.World, id)
		if !ok {
			t.Fatalf("blocking entity %d missing building", id)
		}
		for dy := 0; dy < bc.Height; dy++ {
			for dx := 0; dx < bc.Width; dx++ {
				tile := mapgen.TileCoord{X: pos.X + dx, Y: pos.Y + dy}
				if other, exists := occupied[tile]; exists {
					t.Fatalf("blocking footprints overlap at %v: entities %d and %d", tile, other, id)
				}
				occupied[tile] = id
			}
		}
	}
}

func assertVisualHasAtlasFrames(t *testing.T, id ecs.EntityID, vis *game.BuildingVisualComp, atlasObj *atlas.TextureAtlas) {
	t.Helper()

	if vis.AtlasID < 0 {
		t.Fatalf("entity %d atlas id = %d, want non-negative original haeuser.cod tile id", id, vis.AtlasID)
	}
	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		t.Fatalf("entity %d atlas id = %d, missing from bundled texture atlas", id, vis.AtlasID)
	}
	for rot := 0; rot < 4; rot++ {
		anim := atlasImage.Animations[rotation.Rotation(rot)]
		if anim == nil || len(anim.Images) == 0 {
			t.Fatalf("entity %d atlas id = %d rotation %d has no texture frames", id, vis.AtlasID, rot)
		}
		frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
		if frame.Sprite == nil {
			t.Fatalf("entity %d atlas id = %d rotation %d frame has no sprite", id, vis.AtlasID, rot)
		}
		if frame.Sprite.Bounds().Empty() {
			t.Fatalf("entity %d atlas id = %d rotation %d frame has empty sprite bounds", id, vis.AtlasID, rot)
		}
	}
}

// growingCropCatalog builds a minimal catalog with a growing/ripe crop pair
// (1301 -> ripe Grain 1302) and a growing/ripe tree pair (1303 -> ripe Tree
// 1304). The two growing stages are byte-identical raw-growth Forrest records
// carrying no crop identity, matching the layout in haeuser.cod.
func growingCropCatalog() (cat *buildingscod.Buildings, grainGrowing, treeGrowing *buildingscod.Building) {
	growing := func(id int) *buildingscod.Building {
		return &buildingscod.Building{
			Id:   id,
			Kind: buildingscod.KindForrest,
			HouseProduction: buildingscod.HouseProductionType{
				Kind:     buildingscod.ProdtypRawGrowth,
				Ware:     buildingscod.WareNoWare,
				Rohstoff: buildingscod.RawMaterialNoWare,
			},
		}
	}
	grainGrowing = growing(1301)
	grainRipe := &buildingscod.Building{
		Id:   1302,
		Kind: buildingscod.KindForrest,
		HouseProduction: buildingscod.HouseProductionType{
			Kind:     buildingscod.ProdtypRawMaterial,
			Ware:     buildingscod.WareGrain,
			Rohstoff: buildingscod.RawMaterialGrain,
		},
	}
	treeGrowing = growing(1303)
	treeRipe := &buildingscod.Building{
		Id:   1304,
		Kind: buildingscod.KindForrest,
		HouseProduction: buildingscod.HouseProductionType{
			Kind:     buildingscod.ProdtypRawMaterial,
			Ware:     buildingscod.WareTree,
			Rohstoff: buildingscod.RawMaterialTree,
		},
	}
	cat = &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			grainGrowing.Id: grainGrowing,
			grainRipe.Id:    grainRipe,
			treeGrowing.Id:  treeGrowing,
			treeRipe.Id:     treeRipe,
		},
	}
	return cat, grainGrowing, treeGrowing
}

func TestResolveGrowingCropCODBuilding(t *testing.T) {
	cat, grainGrowing, treeGrowing := growingCropCatalog()

	ripe := resolveGrowingCropCODBuilding(cat, grainGrowing)
	if ripe == nil {
		t.Fatalf("growing crop %d resolver = nil, want ripe partner 1302", grainGrowing.Id)
	}
	if ripe.Id != 1302 {
		t.Fatalf("growing crop resolver = %d, want 1302", ripe.Id)
	}

	if ripe := resolveGrowingCropCODBuilding(cat, treeGrowing); ripe != nil {
		t.Fatalf("growing tree %d resolver = %d, want nil (wood stays forest)", treeGrowing.Id, ripe.Id)
	}
}

// TestResolveGrowingCropStampsCropIdentity mirrors the spawn-loop override: the
// growing crop tile adopts the ripe crop ware while the growing tree tile keeps
// its empty crop identity.
func TestResolveGrowingCropStampsCropIdentity(t *testing.T) {
	cat, grainGrowing, treeGrowing := growingCropCatalog()

	stamp := func(b *buildingscod.Building) (produces, rawMaterial string) {
		produces = originalWareName(b.HouseProduction.Ware)
		rawMaterial = originalRawMaterialName(b.HouseProduction.Rohstoff)
		if ripe := resolveGrowingCropCODBuilding(cat, b); ripe != nil {
			if r := originalRawMaterialName(ripe.HouseProduction.Rohstoff); r != "" {
				rawMaterial = r
			}
			if w := originalWareName(ripe.HouseProduction.Ware); w != "" {
				produces = w
				if rawMaterial == "" {
					rawMaterial = w
				}
			}
		}
		return produces, rawMaterial
	}

	if produces, rawMaterial := stamp(grainGrowing); produces != "Grain" || rawMaterial != "Grain" {
		t.Fatalf("grain growing stamp = (%q,%q), want (Grain,Grain)", produces, rawMaterial)
	}
	if produces, rawMaterial := stamp(treeGrowing); produces != "" || rawMaterial != "" {
		t.Fatalf("tree growing stamp = (%q,%q), want empty crop identity", produces, rawMaterial)
	}
}
