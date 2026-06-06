package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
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
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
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

func TestUpdateProductionControlsPlacedProducerAnimation(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 10, CenterX: 2, CenterY: 2})
	id := gs.PlaceBuilding(core.Woodcutter, 2, 2)

	if _, ok := ecs.GetComponent[ProducerComp](gs.World, id); ok {
		t.Fatal("placed woodcutter should use original COD production, not legacy ProducerComp")
	}
	prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
	if !ok {
		t.Fatal("placed woodcutter missing original production")
	}
	if prod.Produces != "Wood" || prod.Interval != 8 || prod.ProduceAmount != 1 {
		t.Fatalf("placed woodcutter production = %+v, want COD wood every 8", *prod)
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("placed woodcutter missing building resources")
	}
	if res.Capacity != 10 {
		t.Fatalf("placed woodcutter capacity = %.0f, want COD cap 10", res.Capacity)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("placed woodcutter missing visual")
	}
	if vis.AnimationFrameDuration != 2 {
		t.Fatalf("placed woodcutter animation frame duration = %.1f, want 2s from COD interval/frames", vis.AnimationFrameDuration)
	}
	if prod.AnimationMode != AnimationOnProduce {
		t.Fatalf("placed woodcutter animation mode = %v, want on-produce", prod.AnimationMode)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("on-produce producer should never carry BuildingAnimationComp")
	}

	gs.UpdateProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("on-produce producer should never carry BuildingAnimationComp")
	}
	if vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, id); vis.AnimationFrame != 0 {
		t.Fatalf("on-produce frame before first unit = %d, want 0", vis.AnimationFrame)
	}

	gs.UpdateProduction(7)
	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("placed woodcutter missing building resources after tick")
	}
	if got := res.Wares["Wood"]; got != 1 {
		t.Fatalf("wood after one COD interval = %.0f, want 1", got)
	}
	if vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, id); vis.AnimationFrame != 1 {
		t.Fatalf("on-produce frame after first unit = %d, want 1", vis.AnimationFrame)
	}

	gs.UpdateProduction(72)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("on-produce producer should never carry BuildingAnimationComp")
	}
	res, _ = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if got := res.Wares["Wood"]; got != 10 {
		t.Fatalf("wood at capacity = %.0f, want 10", got)
	}
	if vis, _ := ecs.GetComponent[BuildingVisualComp](gs.World, id); vis.AnimationFrame != 10 {
		t.Fatalf("on-produce frame at capacity = %d, want one per produced unit (10)", vis.AnimationFrame)
	}
}

func TestLoadBuildingVisualCatalogOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "building-visuals.json")
	if err := os.WriteFile(path, []byte(`{"woodcutter":{"atlas_id":529}}`), 0644); err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadBuildingVisualCatalog(path)
	if err != nil {
		t.Fatal(err)
	}

	gs := NewGameState(testMap(6, 6, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 10, CenterX: 2, CenterY: 2})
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
		btype core.BuildingType
		w     int
		h     int
	}{
		{btype: core.Harbor, w: 2, h: 3},
		{btype: core.Marketplace, w: 4, h: 3},
		{btype: core.House, w: 2, h: 2},
		{btype: core.FisherHut, w: 1, h: 1},
		{btype: core.Woodcutter, w: 2, h: 2},
	}
	for _, tt := range tests {
		def := core.BuildingDefs[tt.btype]
		if def.Width != tt.w || def.Height != tt.h {
			t.Fatalf("%s footprint = %dx%d, want %dx%d", def.Name, def.Width, def.Height, tt.w, tt.h)
		}
	}
}

func TestAtlasBuildingAnchorOffsetsStayInsideRotatedFootprints(t *testing.T) {
	for _, btype := range []core.BuildingType{core.Harbor, core.Marketplace, core.House, core.FisherHut, core.Woodcutter} {
		def := core.BuildingDefs[btype]
		for rot := 0; rot < 4; rot++ {
			w, h := RotatedFootprint(def.Width, def.Height, rot)
			offX, offY := AtlasBuildingAnchorTileOffset(btype, rot)
			if offX < 0 || offX >= w || offY < 0 || offY >= h {
				t.Fatalf("%s rot %d anchor offset = %d,%d outside footprint %dx%d", def.Name, rot, offX, offY, w, h)
			}
		}
	}
}

func TestCanPlaceBuildingAllowsReplacingTreesOnly(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 10, CenterX: 4, CenterY: 4})
	treeID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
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

func TestGetBuildingAtTileReturnsUniqueEntityForFullFootprint(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 20, CenterX: 5, CenterY: 5})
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
	if got, found := gs.GetBuildingAtTile(0, 0); found {
		t.Fatalf("non-blocking visual %d selected as building %d", visualID, got)
	}
}

func TestUpdateBuildingAnimationsAdvancesFrame(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501}, BuildingAnimationComp{})

	gs.UpdateBuildingAnimations(0.18)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("animation frame = %d, want 2", vis.AnimationFrame)
	}
}

func TestUpdateBuildingAnimationsSkipsUnmarkedVisuals(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501})

	gs.UpdateBuildingAnimations(0.18)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("animation frame = %d, want 0", vis.AnimationFrame)
	}
}

func TestUpdateBuildingAnimationsUsesPerVisualFrameDuration(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501, AnimationFrameDuration: 0.13}, BuildingAnimationComp{})

	gs.UpdateBuildingAnimations(0.12)
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("animation frame after 120ms = %d, want 0", vis.AnimationFrame)
	}

	gs.UpdateBuildingAnimations(0.01)
	vis, ok = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 1 {
		t.Fatalf("animation frame after 130ms = %d, want 1", vis.AnimationFrame)
	}
}

func TestUpdateOriginalProductionContinuousModeAnimatesOverTime(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 501, AnimationFrameDuration: 0.1},
		BuildingResourceComp{Wares: map[string]float64{"Grain": 10}, Capacity: 5},
		OriginalProductionComp{
			Produces:      "Flour",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"Grain": 1},
			Interval:      2,
			AnimationMode: AnimationContinuous,
		},
	)

	gs.UpdateOriginalProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); !ok {
		t.Fatal("continuous producer should carry BuildingAnimationComp while producing")
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("continuous producer frame after production tick = %d, want 0 (frames driven by time-based updater)", vis.AnimationFrame)
	}

	gs.UpdateBuildingAnimations(0.25)
	vis, ok = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp after animation update")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("continuous producer frame after 0.25s = %d, want 2", vis.AnimationFrame)
	}
}

func TestUpdateOriginalProductionOnProduceStepsFramePerUnit(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521, AnimationFrameDuration: 0.1},
		BuildingResourceComp{Wares: map[string]float64{"IronOre": 5, "Wood": 5}, Capacity: 10},
		OriginalProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
			AnimationMode: AnimationOnProduce,
		},
	)

	// 5s at 2s interval -> 2 completed production cycles.
	gs.UpdateOriginalProduction(5)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("on-produce producer must not carry BuildingAnimationComp")
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("on-produce frame after 2 cycles = %d, want 2", vis.AnimationFrame)
	}

	// Time-based updater must not touch a producer without BuildingAnimationComp.
	gs.UpdateBuildingAnimations(1)
	vis, ok = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp after animation update")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("on-produce frame after time-based update = %d, want unchanged 2", vis.AnimationFrame)
	}
}

func TestUpdateOriginalProductionConsumesInputsAndControlsAnimation(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Wares: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		OriginalProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
		},
	)

	gs.UpdateOriginalProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); !ok {
		t.Fatal("producer should animate while production is in progress")
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Wares["Iron"] != 0 {
		t.Fatalf("iron after 1s = %v, want 0", res.Wares["Iron"])
	}

	gs.UpdateOriginalProduction(1)
	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Wares["Iron"] != 1 || res.Wares["IronOre"] != 0 || res.Wares["Wood"] != 0 {
		t.Fatalf("wares after production = %+v, want iron=1 ore=0 wood=0", res.Wares)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("producer should stop animating when inputs are exhausted")
	}
}

func TestUpdateOriginalProductionStopsAtLocalCapacity(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingResourceComp{Wares: map[string]float64{"Wood": 4}, Capacity: 5},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 1},
	)

	gs.UpdateOriginalProduction(1.5)

	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if res.Wares["Wood"] != 5 {
		t.Fatalf("wood stock = %v, want capped at 5", res.Wares["Wood"])
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("producer should stop animating at local capacity")
	}
	prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
	if !ok {
		t.Fatal("missing production component")
	}
	if prod.Elapsed != 0 || prod.Active {
		t.Fatalf("production state at capacity = elapsed %.1f active %v, want reset inactive", prod.Elapsed, prod.Active)
	}
}

func TestOriginalProductionUsesIslandStorage(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	gs.AddIslandCapacityProvider(1)
	resComp, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources")
	}
	resComp.Wares["IronOre"] = 1
	resComp.Wares["Wood"] = 1
	ecs.SetComponent(gs.World, resID, *resComp)

	id := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 501},
		BuildingResourceComp{Wares: map[string]float64{}, Capacity: 5},
		OriginalProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      1,
		},
	)

	gs.UpdateOriginalProduction(1)

	resComp, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after production")
	}
	if got := resComp.Wares["IronOre"]; got != 0 {
		t.Fatalf("expected iron ore consumed from island, got %.0f", got)
	}
	if got := resComp.Wares["Wood"]; got != 0 {
		t.Fatalf("expected wood consumed from island, got %.0f", got)
	}
	if got := resComp.Wares["Iron"]; got != 0 {
		t.Fatalf("expected iron to stay local until carried, got island iron %.0f", got)
	}

	local, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources")
	}
	if got := local.Wares["Iron"]; got != 1 {
		t.Fatalf("expected produced iron in building storage, got %.0f", got)
	}
}

func TestOriginalProductionRequiresAllInputs(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	gs.AddIslandCapacityProvider(1)
	resComp, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources")
	}
	resComp.Wares["IronOre"] = 1
	ecs.SetComponent(gs.World, resID, *resComp)

	id := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Wares: map[string]float64{}, Capacity: 5},
		OriginalProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      1,
		},
	)

	gs.UpdateOriginalProduction(1)
	if _, ok := ecs.GetComponent[BuildingAnimationComp](gs.World, id); ok {
		t.Fatal("smelter should not animate without wood")
	}
	resComp, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after blocked production")
	}
	if resComp.Wares["Iron"] != 0 || resComp.Wares["IronOre"] != 1 {
		t.Fatalf("blocked smelter changed island wares: %+v", resComp.Wares)
	}

	resComp.Wares["Wood"] = 1
	ecs.SetComponent(gs.World, resID, *resComp)
	gs.UpdateOriginalProduction(1)
	resComp, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("expected island resources after production")
	}
	if resComp.Wares["Iron"] != 0 || resComp.Wares["IronOre"] != 0 || resComp.Wares["Wood"] != 0 {
		t.Fatalf("smelter island wares after providing wood = %+v, want iron=0 ore=0 wood=0", resComp.Wares)
	}
	local, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing smelter resources")
	}
	if local.Wares["Iron"] != 1 {
		t.Fatalf("smelter local iron = %.0f, want 1", local.Wares["Iron"])
	}
}

func TestOriginalProductionResetsElapsedWhenInactive(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(
		BuildingVisualComp{AtlasID: 521},
		BuildingResourceComp{Wares: map[string]float64{"IronOre": 1, "Wood": 1}, Capacity: 5},
		OriginalProductionComp{
			Produces:      "Iron",
			ProduceAmount: 1,
			Inputs:        map[string]float64{"IronOre": 1, "Wood": 1},
			Interval:      2,
		},
	)

	gs.UpdateOriginalProduction(1)
	prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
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
	res.Wares["Wood"] = 0
	ecs.SetComponent(gs.World, id, *res)

	gs.UpdateOriginalProduction(1)
	prod, ok = ecs.GetComponent[OriginalProductionComp](gs.World, id)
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
	res.Wares["Wood"] = 1
	ecs.SetComponent(gs.World, id, *res)
	gs.UpdateOriginalProduction(1)
	res, ok = ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		t.Fatal("missing building resources after restart")
	}
	if res.Wares["Iron"] != 0 {
		t.Fatalf("iron after resumed half interval = %.0f, want 0", res.Wares["Iron"])
	}
}

func TestIslandCapacityProvidersFollowPlacedBuildings(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))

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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	warehouseID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		OriginalBuildingComp{CODID: 2101, Kind: "Headquarters", BuildSample: "Warehouse"},
	)
	marketID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		OriginalBuildingComp{CODID: 2103, Kind: "Building", BuildSample: "Market"},
	)
	gs.ConfigureCapacityProviderBuilding(warehouseID, 1, 1, 1, 1, 1, core.Harbor)
	gs.ConfigureCapacityProviderBuilding(marketID, 1, 2, 1, 1, 1, core.Marketplace)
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	gs.World.Spawn(SettlementComp{IslandID: 1, Population: 20})
	marketID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		OriginalBuildingComp{CODID: 2103, Kind: "Building", BuildSample: "Market"},
	)
	residenceID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		OriginalBuildingComp{CODID: 606, Kind: "Building", BuildSample: "ResidentialHouse"},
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)

	cart := &CartComp{OwnerID: ownerID, Carrying: core.Wood, Amount: 30}
	gs.cartDepositGoods(cart)

	res, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := res.Wares["Wood"]; got != 30 {
		t.Fatalf("island wood after cart deposit = %.0f, want 30", got)
	}
	if cart.Amount != 0 || cart.Carrying != 0 || cart.State != CartIdle {
		t.Fatalf("cart was not reset after deposit: %+v", *cart)
	}

	cart = &CartComp{OwnerID: ownerID, Carrying: core.Wood, Amount: 40}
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	gs.AddIslandCapacityProvider(1)

	cart := &CartComp{OwnerID: ownerID, Carrying: core.Wood, Amount: 80}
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

func TestAddIslandWareRequiresCapacity(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Wares: map[string]float64{"Wood": 8}, Capacity: 10},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []core.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 2}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.Carrying != core.Wood || cart.Amount != 5 {
		t.Fatalf("cart after pickup = %+v, want returning with 5 wood", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Wares["Wood"]; got != 3 {
		t.Fatalf("producer wood after pickup = %.0f, want 3", got)
	}

	gs.cartDepositGoods(cart)
	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := islandRes.Wares["Wood"]; got != 5 {
		t.Fatalf("island wood after original pickup deposit = %.0f, want 5", got)
	}
}

func TestCartPickupOriginalGoodsRespectsIslandCapacity(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	islandRes, resID, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	islandRes.Wares["Iron"] = 48
	ecs.SetComponent(gs.World, resID, *islandRes)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Wares: map[string]float64{"Iron": 6}, Capacity: 10},
		OriginalProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []core.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.CarryingWare != "Iron" || cart.Amount != 2 {
		t.Fatalf("cart after capped pickup = %+v, want returning with 2 iron", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Wares["Iron"]; got != 4 {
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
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
		BuildingResourceComp{Wares: map[string]float64{"Iron": 6}, Capacity: 10},
		OriginalProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{OwnerID: ownerID, TargetID: targetID, Path: []core.TileCoord{{X: 1, Y: 1}, {X: 3, Y: 1}}}
	gs.cartPickupGoods(cart)

	if cart.State != CartIdle || cart.Amount != 0 || cart.CarryingWare != "" {
		t.Fatalf("cart after full-storage pickup = %+v, want idle empty", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Wares["Iron"]; got != 6 {
		t.Fatalf("producer iron after refused pickup = %.0f, want 6", got)
	}
}

func TestCartMovesNonLegacyOriginalGoodsToIslandResources(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		BuildingResourceComp{Wares: map[string]float64{"Iron": 6}, Capacity: 10},
		OriginalProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)

	cart := &CartComp{
		OwnerID:  ownerID,
		TargetID: targetID,
		Path:     []core.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}},
	}
	gs.cartPickupGoods(cart)

	if cart.State != CartReturning || cart.Carrying != 0 || cart.CarryingWare != "Iron" || cart.Amount != 5 {
		t.Fatalf("cart after iron pickup = %+v, want returning with 5 iron", *cart)
	}
	producerRes, ok := ecs.GetComponent[BuildingResourceComp](gs.World, targetID)
	if !ok {
		t.Fatal("missing producer resources")
	}
	if got := producerRes.Wares["Iron"]; got != 1 {
		t.Fatalf("producer iron after pickup = %.0f, want 1", got)
	}

	gs.cartDepositGoods(cart)
	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := islandRes.Wares["Iron"]; got != 5 {
		t.Fatalf("island iron after original pickup deposit = %.0f, want 5", got)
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
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
	)
	gs.AddIslandCapacityProvider(1)
	targetID := gs.World.Spawn(
		PositionComp{X: 3, Y: 1},
		BuildingResourceComp{Wares: map[string]float64{"Iron": 1}, Capacity: 10},
		OriginalProductionComp{Produces: "Iron", ProduceAmount: 1, Interval: 8},
	)
	gs.PlaceRoad(2, 1)

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)
	gs.cartFindProducer(cartID, cart)

	if cart.State != CartGoingToProducer || cart.TargetID != targetID || len(cart.Path) == 0 {
		t.Fatalf("cart did not target iron producer: %+v", *cart)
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
