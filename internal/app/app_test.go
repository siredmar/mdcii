package app

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildingdata "github.com/siredmar/mdcii-engine/internal/game/building"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/localization"
	"github.com/siredmar/mdcii-engine/internal/render"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

func TestUpdateConsumesRendererNeutralInput(t *testing.T) {
	application := testApp(30, 30)
	start := application.Camera()

	application.Update(0.1, Input{
		WheelY: 1, PanX: 1, PanY: -1, RotateRight: true,
		SelectBuild: true, BuildType: core.House,
	})

	if application.Zoom() != 1.1 {
		t.Fatalf("zoom = %v, want 1.1", application.Zoom())
	}
	if application.state.Rotation != 1 {
		t.Fatalf("view rotation = %d, want 1", application.state.Rotation)
	}
	if application.state.Mode != game.ModeBuild || application.state.SelectedBuildingID != core.House {
		t.Fatalf("mode/type = %v/%v, want build/house", application.state.Mode, application.state.SelectedBuildingID)
	}
	if application.camX <= start.X || application.camY >= start.Y {
		t.Fatalf("camera did not consume pan input: before=(%v,%v) after=(%v,%v)", start.X, start.Y, application.camX, application.camY)
	}
}

func TestZoomKeepsWorldPositionUnderMousePointer(t *testing.T) {
	for _, test := range []struct {
		name        string
		wheelY      float64
		deviceScale float64
	}{
		{name: "zoom in", wheelY: 1, deviceScale: 1},
		{name: "zoom out", wheelY: -1, deviceScale: 1},
		{name: "scaled render target", wheelY: 1, deviceScale: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			application := testApp(30, 30)
			application.Resize(1000, 600, test.deviceScale)
			cursorX, cursorY := 173.0, 419.0
			before := application.Camera()
			worldX := before.X + cursorX/before.Zoom
			worldY := before.Y + cursorY/before.Zoom

			application.Update(0, Input{CursorX: cursorX, CursorY: cursorY, WheelY: test.wheelY})

			after := application.Camera()
			if got := after.X + cursorX/after.Zoom; !near(got, worldX) {
				t.Fatalf("world x under cursor moved from %v to %v", worldX, got)
			}
			if got := after.Y + cursorY/after.Zoom; !near(got, worldY) {
				t.Fatalf("world y under cursor moved from %v to %v", worldY, got)
			}
		})
	}
}

func TestWheelOverUICannotZoomWorld(t *testing.T) {
	application := testApp(30, 30)
	before := application.Camera()

	application.Update(0, Input{CursorX: 100, CursorY: 200, CursorOnUI: true, WheelY: 1})

	after := application.Camera()
	if after != before {
		t.Fatalf("camera changed while wheel was captured by UI: before=%+v after=%+v", before, after)
	}
}

func TestUpdateAdvancesGlobalAnimationTimersOnce(t *testing.T) {
	application := testApp(30, 30)
	application.state.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House:     {AnimationTime: 90},
		core.FisherHut: {AnimationTime: 130},
	}))

	application.Update(0.05, Input{})
	application.Update(0.2, Input{}) // App.Update clamps long frames to 100 ms.
	application.Update(-1, Input{})

	if got, _ := application.state.AnimationTimerTick(90); got != 1 {
		t.Fatalf("90 ms timer tick = %d, want 1", got)
	}
	if got, _ := application.state.AnimationTimerTick(130); got != 1 {
		t.Fatalf("130 ms timer tick = %d, want 1", got)
	}
}

func TestUpdateBuildsAtCursorAndHonorsUICapture(t *testing.T) {
	application := testApp(30, 30)
	application.Update(0, Input{SelectBuild: true, BuildType: core.House})
	cursorX, cursorY := application.screenPointForTile(12, 12)

	application.Update(0, Input{CursorX: cursorX, CursorY: cursorY, PrimaryPressed: true, CursorOnUI: true})
	if _, found := application.state.GetBuildingAtTile(12, 12); found {
		t.Fatal("click captured by UI placed a building")
	}
	if application.terrainRevision != 0 {
		t.Fatalf("captured click changed terrain revision to %d", application.terrainRevision)
	}

	application.Update(0, Input{CursorX: cursorX, CursorY: cursorY, PrimaryPressed: true})
	if _, found := application.state.GetBuildingAtTile(12, 12); !found {
		t.Fatal("world click did not place building")
	}
	if application.terrainRevision != 1 {
		t.Fatalf("world edit terrain revision = %d, want 1", application.terrainRevision)
	}
}

func TestWorldClickSelectsTileOnlyWithDebugOverlay(t *testing.T) {
	application := testApp(30, 30)
	cursorX, cursorY := application.screenPointForTile(12, 12)

	application.Update(0, Input{CursorX: cursorX, CursorY: cursorY, PrimaryPressed: true})
	overlay := application.overlay(application.Camera())
	if len(overlay.TileDiamonds) != 0 {
		t.Fatalf("normal world click rendered tile selection: %+v", overlay.TileDiamonds)
	}
	for _, text := range overlay.Text {
		if strings.Contains(text.Text, "selected tile") {
			t.Fatalf("normal world click rendered tile selection text %q", text.Text)
		}
	}

	application.Update(0, Input{ToggleDebug: true})
	application.Update(0, Input{CursorX: cursorX, CursorY: cursorY, PrimaryPressed: true})
	if !application.debugSelectedTile || application.debugSelectedTileX != 12 || application.debugSelectedTileY != 12 {
		t.Fatalf("debug tile selection = active:%v tile:(%d,%d), want active at (12,12)", application.debugSelectedTile, application.debugSelectedTileX, application.debugSelectedTileY)
	}
	overlay = application.overlay(application.Camera())
	if !containsTileDiamond(overlay.TileDiamonds, 12, 12) {
		t.Fatalf("debug tile selection is not rendered: %+v", overlay.TileDiamonds)
	}
}

func TestBuildMenuSelectionPlacesRepeatedlyUntilRightClick(t *testing.T) {
	application := testApp(30, 30)
	application.Update(0, Input{ToggleBuildMenu: true})
	application.Update(0, Input{SelectCategory: true, CategoryID: buildingcatalog.CategoryPublic})
	application.Update(0, Input{SelectBuilding: true, BuildingID: buildingcatalog.BuildingResidence})
	selected := application.BuildMenuState()
	if !selected.Active || selected.Category != buildingcatalog.CategoryPublic || selected.SelectedBuilding != buildingcatalog.BuildingResidence {
		t.Fatalf("selected menu state = %+v", selected)
	}
	if application.CanRightDragCamera() {
		t.Fatal("right-drag camera pan is enabled during building placement")
	}
	firstX, firstY := application.screenPointForTile(12, 12)
	application.Update(0, Input{CursorX: firstX, CursorY: firstY, PrimaryPressed: true})
	secondX, secondY := application.screenPointForTile(14, 12)
	application.Update(0, Input{CursorX: secondX, CursorY: secondY, PrimaryPressed: true})
	if _, found := application.state.GetBuildingAtTile(12, 12); !found {
		t.Fatal("first repeated placement is missing")
	}
	if _, found := application.state.GetBuildingAtTile(14, 12); !found {
		t.Fatal("second repeated placement is missing")
	}
	if got := application.BuildMenuState(); got != selected {
		t.Fatalf("placement changed menu state: got %+v want %+v", got, selected)
	}
	application.Update(0, Input{SecondaryPressed: true})
	got := application.BuildMenuState()
	if !got.Active || got.Category != buildingcatalog.CategoryPublic || got.SelectedBuilding != "" {
		t.Fatalf("right click closed build category or retained building: %+v", got)
	}
	if application.state.Mode != game.ModeNormal {
		t.Fatalf("right click left game mode at %v, want normal", application.state.Mode)
	}
	if !application.CanRightDragCamera() {
		t.Fatal("right-drag camera pan stayed disabled after building was unselected")
	}
}

func TestResidencePlacementRandomizesDerivedBarracksVariants(t *testing.T) {
	application := testApp(40, 30)
	application.Update(0, Input{ToggleBuildMenu: true})
	application.Update(0, Input{SelectCategory: true, CategoryID: buildingcatalog.CategoryPublic})
	application.Update(0, Input{SelectBuilding: true, BuildingID: buildingcatalog.BuildingResidence})

	residence, ok := application.buildingCatalog.Building(buildingcatalog.BuildingResidence)
	if !ok {
		t.Fatal("residence catalog entry is missing")
	}
	allowed := make(map[core.BuildingID]int)
	for _, variant := range residence.PlacementVariants() {
		allowed[variant.Placement.BuildingID] = variant.Graphic.AtlasID
	}
	seen := make(map[core.BuildingID]bool)
	for i := 0; i < 12; i++ {
		previewType := application.state.SelectedBuildingID
		tileX, tileY := 4+i*2, 12
		x, y := application.screenPointForTile(tileX, tileY)
		application.Update(0, Input{CursorX: x, CursorY: y, PrimaryPressed: true})

		entityID, found := application.state.GetBuildingAtTile(tileX, tileY)
		if !found {
			t.Fatalf("barracks %d was not placed", i)
		}
		building, ok := ecs.GetComponent[game.BuildingComp](application.state.World, entityID)
		if !ok {
			t.Fatalf("placed entity %d has no building component", entityID)
		}
		if building.Type != previewType {
			t.Fatalf("placed ID = %q, preview ID = %q", building.Type, previewType)
		}
		atlasID, ok := allowed[building.Type]
		if !ok {
			t.Fatalf("placed barracks ID = %q, want one of %v", building.Type, allowed)
		}
		visual, ok := ecs.GetComponent[game.BuildingVisualComp](application.state.World, entityID)
		if !ok || visual.AtlasID != atlasID {
			t.Fatalf("placed barracks visual = %+v, want atlas ID %d", visual, atlasID)
		}
		seen[building.Type] = true
	}
	if len(seen) != len(allowed) {
		t.Fatalf("placed barracks variants = %v, want all of %v", seen, allowed)
	}
}

func TestEveryCatalogBuildingCanEnterPlacementAndBePlaced(t *testing.T) {
	for _, category := range testBuildingCatalog().OrderedCategories() {
		for _, building := range category.Buildings {
			t.Run(string(building.ID), func(t *testing.T) {
				application := testApp(20, 20)
				application.Update(0, Input{ToggleBuildMenu: true})
				application.Update(0, Input{SelectCategory: true, CategoryID: category.ID})
				application.Update(0, Input{SelectBuilding: true, BuildingID: building.ID})
				wantMode := game.ModeBuild
				if building.Placement.Kind == buildingcatalog.PlacementRoad {
					wantMode = game.ModeRoad
				}
				if application.state.Mode != wantMode || !hasPlacementType(building, application.state.SelectedBuildingID) {
					t.Fatalf("mode/type = %v/%v", application.state.Mode, application.state.SelectedBuildingID)
				}
				x, y := application.screenPointForTile(10, 10)
				application.Update(0, Input{CursorX: x, CursorY: y, PrimaryPressed: true})
				if _, found := application.state.GetBuildingAtTile(10, 10); !found {
					t.Fatal("selected catalog building was not placed")
				}
				if wantMode == game.ModeRoad && !application.state.HasRoad(10, 10) {
					t.Fatal("selected road catalog entry did not join the road network")
				}
			})
		}
	}
}

func TestDemolitionRemovesCatalogRoadThroughRoadNetwork(t *testing.T) {
	application := testApp(20, 20)
	roadType := core.NewBuildingID("test", 411)
	center := application.state.PlaceRoadType(roadType, 10, 10)
	application.state.PlaceRoadType(roadType, 11, 10)
	application.state.PlaceRoadType(roadType, 10, 9)

	application.state.Mode = game.ModeDelete
	x, y := application.screenPointForTile(10, 9)
	application.Update(0, Input{CursorX: x, CursorY: y, PrimaryPressed: true})
	if application.state.HasRoad(10, 9) {
		t.Fatal("demolition left catalog road in road index")
	}
	road, ok := ecs.GetComponent[game.RoadComp](application.state.World, center)
	if !ok || road.Connections != game.ConnE {
		t.Fatalf("center road after demolition = %+v ok=%v, want east-only", road, ok)
	}
}

func TestBuildMenuEscapeCollapsesPaletteBeforeClosingContext(t *testing.T) {
	application := testApp(20, 20)
	application.Update(0, Input{ToggleBuildMenu: true})
	application.Update(0, Input{SelectCategory: true, CategoryID: buildingcatalog.CategoryHarbor})
	application.Update(0, Input{Cancel: true})
	if state := application.BuildMenuState(); !state.Active || state.Category != "" {
		t.Fatalf("first escape state = %+v", state)
	}
	application.Update(0, Input{Cancel: true})
	if application.BuildMenuActive() {
		t.Fatal("second escape did not close build context")
	}
}

func TestNewRejectsUnsupportedLanguageBeforeLoadingAssets(t *testing.T) {
	if _, err := New(Options{Language: "fr"}); err == nil {
		t.Fatal("unsupported language should fail")
	}
}

func TestDragUsesPhysicalRenderPixelsAtHiDPI(t *testing.T) {
	application := testApp(30, 30)
	application.Resize(1920, 1080, 2)
	before := application.camX
	application.Update(0, Input{DragX: 20})
	if got, want := application.camX, before-10; !near(got, want) {
		t.Fatalf("HiDPI drag camera X = %v, want %v", got, want)
	}
}

func TestResizePreservesVisibleWorldCenter(t *testing.T) {
	application := testApp(30, 30)
	before := application.Camera()
	centerX := before.X + float64(before.ScreenW)/2/before.Zoom
	centerY := before.Y + float64(before.ScreenH)/2/before.Zoom

	application.Resize(1920, 1080, 1.5)
	after := application.Camera()
	gotX := after.X + float64(after.ScreenW)/2/after.Zoom
	gotY := after.Y + float64(after.ScreenH)/2/after.Zoom

	if !near(gotX, centerX) || !near(gotY, centerY) {
		t.Fatalf("visible center changed: before=(%v,%v) after=(%v,%v)", centerX, centerY, gotX, gotY)
	}
	if after.Zoom != 1.5 || after.ScreenW != 1920 || after.ScreenH != 1080 {
		t.Fatalf("camera after resize = %+v", after)
	}
}

func TestBuildFrameAndRendererAbstraction(t *testing.T) {
	application := testApp(20, 20)
	var captured Frame
	renderer := rendererFunc(func(frame Frame) error {
		captured = frame
		return nil
	})

	if err := application.Render(renderer); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if captured.Camera != application.Camera() {
		t.Fatalf("frame camera = %+v, want %+v", captured.Camera, application.Camera())
	}
	if captured.Scene == nil || captured.Overlay == nil {
		t.Fatalf("frame missing scene or overlay: %+v", captured)
	}
	if captured.Scene.Camera != captured.Camera || captured.Overlay.Camera != captured.Camera {
		t.Fatal("frame products do not share the same camera")
	}
	if !captured.DrawTerrain {
		t.Fatal("generated world should request terrain drawing")
	}
	if captured.Map != application.state.Map || captured.TerrainRevision != application.terrainRevision {
		t.Fatal("frame did not carry terrain state")
	}
}

func TestFrameScalesOverlayForPhysicalTarget(t *testing.T) {
	application := testApp(20, 20)
	application.Resize(2000, 1000, 2)
	application.Update(0, Input{FPS: 60})
	frame := application.BuildFrame()
	if len(frame.Overlay.Text) == 0 {
		t.Fatal("frame has no overlay text")
	}
	fps := frame.Overlay.Text[0]
	if fps.X != 1856 || fps.Y != 956 || fps.Size != 24 {
		t.Fatalf("scaled FPS overlay = %+v", fps)
	}
}

func TestIslandResourcesOverlayUsesSelectedIslandWareSlots(t *testing.T) {
	application := testApp(10, 10)
	islandID := application.state.IslandIDAtTile(0, 0)
	application.state.AddIslandCapacityProvider(islandID)
	application.state.SetIslandWarehouseStock(islandID, game.WarehouseStock{
		core.WareGrain: 0,
		core.WareFood:  5,
	})
	application.state.SelectedBuilding = application.state.World.Spawn(game.IslandComp{IslandID: islandID})
	application.showResources = true

	overlay := &render.Overlay{}
	application.appendIslandResourcesOverlay(overlay, application.Camera())
	lines := make([]string, 0, len(overlay.Text))
	for _, item := range overlay.Text {
		lines = append(lines, item.Text)
	}
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "Food: 5") || !strings.Contains(text, "Grain: 0") {
		t.Fatalf("island resource overlay = %q, want selected island stock slots", text)
	}
	if strings.Contains(text, "Iron:") {
		t.Fatalf("island resource overlay includes unrelated catalog ware: %q", text)
	}
}

func TestBuildPreviewCarriesValidAndInvalidGhostTint(t *testing.T) {
	application := testApp(30, 30)
	application.Update(0, Input{SelectBuild: true, BuildType: core.House})
	cursorX, cursorY := application.screenPointForTile(12, 12)
	application.input = Input{CursorX: cursorX, CursorY: cursorY}
	valid, ok := application.buildPreviewItem(application.Camera())
	if !ok || valid.TintR != 0xFF || valid.TintG != 0xFF || valid.TintA != 0xFF {
		t.Fatalf("valid preview tint = %+v ok=%v", valid, ok)
	}
	application.state.PlaceBuilding(core.House, 12, 12)
	invalid, ok := application.buildPreviewItem(application.Camera())
	if !ok || invalid.TintR != 0xFF || invalid.TintG != 0x60 || invalid.TintB != 0x60 || invalid.TintA != 0xFF {
		t.Fatalf("invalid preview tint = %+v ok=%v", invalid, ok)
	}
}

func TestBuildPreviewUsesInitialAnimationFrame(t *testing.T) {
	application := testApp(30, 30)
	application.Update(0, Input{SelectBuild: true, BuildType: core.House})
	cursorX, cursorY := application.screenPointForTile(12, 12)
	application.input = Input{CursorX: cursorX, CursorY: cursorY}

	preview, ok := application.buildPreviewItem(application.Camera())
	if !ok {
		t.Fatal("build preview is missing")
	}
	if preview.Frame != 0 {
		t.Fatalf("build preview frame = %d, want initial frame 0", preview.Frame)
	}
}

func TestValidBuildPreviewOmitsFootprintDiamonds(t *testing.T) {
	application := testApp(30, 30)
	application.state.Mode = game.ModeBuild
	application.state.SelectedBuildingID = core.House
	cursorX, cursorY := application.screenPointForTile(10, 10)
	application.input = Input{CursorX: cursorX, CursorY: cursorY}

	overlay := &render.Overlay{}
	application.appendEditPreview(overlay)
	if len(overlay.TileDiamonds) != 0 {
		t.Fatalf("valid building preview rendered footprint diamonds: %+v", overlay.TileDiamonds)
	}
}

func TestBuildModeShadowsOutsideCombinedHarborAndMarketplaceRanges(t *testing.T) {
	application := testApp(30, 30)
	for _, id := range ecs.Query1[game.BuildRangeComp](application.state.World) {
		application.state.World.Despawn(id)
	}
	spawnAppBuildAreaHub(application, core.Harbor, 5, 5, 3)
	spawnAppBuildAreaHub(application, core.Marketplace, 20, 20, 3)
	application.state.Mode = game.ModeBuild
	application.buildAreas = application.state.BuildAreas()

	if application.BuildingShadowed(5, 5) {
		t.Fatal("harbor range was shaded")
	}
	if application.BuildingShadowed(20, 20) {
		t.Fatal("marketplace range was shaded")
	}
	if !application.BuildingShadowed(12, 12) {
		t.Fatal("world outside the combined hub ranges was not shaded")
	}
}

func TestBuildModeDrawsSelectedBuildingRadiusAsYellowBoundary(t *testing.T) {
	application := testApp(30, 30)
	application.state.Mode = game.ModeBuild
	application.state.SelectedBuildingID = core.House
	cursorX, cursorY := application.screenPointForTile(12, 12)
	application.input = Input{CursorX: cursorX, CursorY: cursorY}

	overlay := &render.Overlay{}
	application.appendRadiusOverlay(overlay, application.Camera())
	if len(overlay.TileEdges) == 0 {
		t.Fatal("selected building radius has no boundary")
	}
	for _, edge := range overlay.TileEdges {
		if edge.R != 0xFF || edge.G != 0xD0 || edge.B != 0x20 || edge.A != 0xFF {
			t.Fatalf("radius edge color = (%d,%d,%d,%d), want yellow", edge.R, edge.G, edge.B, edge.A)
		}
	}
}

func TestSelectedMarketplaceHighlightsOnlyItsOwnRadius(t *testing.T) {
	application := testApp(30, 30)
	marketplace := spawnAppRangedBuilding(application, core.Marketplace, 5, 5, 3)
	application.state.Mode = game.ModeNormal
	application.state.SelectedBuilding = marketplace
	frame := application.BuildFrame()

	if application.BuildingShadowed(5, 5) {
		t.Fatal("selected marketplace radius was shaded")
	}
	if !application.BuildingShadowed(12, 12) {
		t.Fatal("world outside the selected marketplace radius was not shaded")
	}
	if len(frame.Overlay.TileEdges) != 0 {
		t.Fatalf("selected existing marketplace rendered %d yellow radius edges", len(frame.Overlay.TileEdges))
	}
}

func TestSelectedBuildingHighlightsItsOwnRadius(t *testing.T) {
	application := testApp(30, 30)
	house := spawnAppRangedBuilding(application, core.House, 10, 10, 2)
	application.state.Mode = game.ModeNormal
	application.state.SelectedBuilding = house
	application.BuildFrame()

	if application.BuildingShadowed(10, 10) {
		t.Fatal("selected building radius was shaded")
	}
	if !application.BuildingShadowed(16, 10) {
		t.Fatal("world outside the selected building radius was not shaded")
	}
}

func TestSelectedBuildingWithoutRadiusDoesNotShadeWorld(t *testing.T) {
	application := testApp(30, 30)
	building := application.state.World.Spawn(
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.BuildingBehaviorComp{VisualID: 9999, Kind: "Decoration"},
	)
	application.state.Mode = game.ModeNormal
	application.state.SelectedBuilding = building
	application.BuildFrame()

	if application.BuildingShadowed(20, 20) {
		t.Fatal("selected radius-zero building shaded the world")
	}
}

func TestInvalidBuildPreviewFootprintTilesRemainRowMajor(t *testing.T) {
	application := testApp(30, 30)
	application.state.Mode = game.ModeBuild
	application.state.SelectedBuildingID = core.Marketplace
	application.state.BuildRotation = 1
	application.state.PlaceBuilding(core.House, 10, 10)
	cursorX, cursorY := application.screenPointForTile(10, 10)
	application.input = Input{CursorX: cursorX, CursorY: cursorY}

	overlay := &render.Overlay{}
	application.appendEditPreview(overlay)

	want := [][2]int{
		{10, 10}, {11, 10}, {12, 10},
		{10, 11}, {11, 11}, {12, 11},
		{10, 12}, {11, 12}, {12, 12},
		{10, 13}, {11, 13}, {12, 13},
	}
	if len(overlay.TileDiamonds) != len(want) {
		t.Fatalf("preview tiles = %d, want %d", len(overlay.TileDiamonds), len(want))
	}
	for i, tile := range overlay.TileDiamonds {
		if tile.TileX != want[i][0] || tile.TileY != want[i][1] {
			t.Fatalf("preview tile %d = (%d,%d), want (%d,%d)", i, tile.TileX, tile.TileY, want[i][0], want[i][1])
		}
		if tile.R != 0xFF || tile.G != 0x20 || tile.B != 0x20 {
			t.Fatalf("invalid preview tile %d color = (%d,%d,%d), want red", i, tile.R, tile.G, tile.B)
		}
	}
}

func TestResetAndMinimapWarpUseSharedCamera(t *testing.T) {
	application := testApp(40, 40)
	application.camX, application.camY = 1234, 5678
	application.ResetCamera()
	center := application.Camera()

	viewX, viewY := isometric.RotateTile(20, 20, 40, 40, 0)
	wantX, wantY := application.projection.Project(viewX, viewY, 0)
	wantY += float64(center.TileHeight) / 2
	gotX := center.X + float64(center.ScreenW)/2/center.Zoom
	gotY := center.Y + float64(center.ScreenH)/2/center.Zoom
	if !near(gotX, wantX) || !near(gotY, wantY) {
		t.Fatalf("reset center=(%v,%v), want=(%v,%v)", gotX, gotY, wantX, wantY)
	}

	application.WarpToMinimap(0, 0)
	warped := application.Camera()
	if near(warped.X, center.X) && near(warped.Y, center.Y) {
		t.Fatal("minimap warp did not move camera")
	}
}

func TestPointerCapturedLeavesShellOwnershipToHost(t *testing.T) {
	application := testApp(30, 30)
	if application.PointerCaptured(16, 16) || application.PointerCaptured(500, 500) {
		t.Fatal("game core captured pointer owned by the shell presenter")
	}
}

func TestOriginalSaveBuildsRendererNeutralFrame(t *testing.T) {
	gameDir := os.Getenv("MDCII_TEST_ANNO_DIR")
	save := os.Getenv("MDCII_TEST_GAM")
	if gameDir == "" || save == "" {
		t.Skip("set MDCII_TEST_ANNO_DIR and MDCII_TEST_GAM for original-save integration")
	}
	application, err := New(Options{OriginalGameDir: gameDir, OriginalSave: save})
	if err != nil {
		t.Fatalf("load original save: %v", err)
	}
	application.Update(1.0/60.0, Input{CursorX: 640, CursorY: 360, FPS: 60})
	frame := application.BuildFrame()
	if frame.Scene == nil || len(frame.Scene.Items) == 0 {
		t.Fatal("shared frame has no scene items")
	}
	if frame.Overlay == nil || frame.Camera.ScreenW <= 0 || frame.Camera.ScreenH <= 0 {
		t.Fatalf("incomplete shared frame: %+v", frame.Camera)
	}
}

func TestDebugOverlayFindsImportedFarmAndFieldByFootprint(t *testing.T) {
	application := testApp(12, 12)
	state := application.state
	state.SetFieldConfig(game.FieldConfig{FarmType: core.Farm, FarmVisualID: 3000, FieldVisualID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 1})
	farmID := state.World.Spawn(
		game.PositionComp{X: 4, Y: 4},
		game.BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		game.BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		game.BuildingBehaviorComp{VisualID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		game.BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := state.World.Spawn(
		game.PositionComp{X: 7, Y: 5},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.BuildingVisualComp{AtlasID: 4100, AnimationFrame: 3},
		game.BuildingBehaviorComp{VisualID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)
	state.EnsureFieldBackedTiles()

	gotFarm, ok := application.debugProducerAtTile(5, 5)
	if !ok || gotFarm != farmID {
		t.Fatalf("debug farm at footprint = %d ok=%v, want %d", gotFarm, ok, farmID)
	}
	gotField, ok := application.debugFieldAtTile(7, 5)
	if !ok || gotField != fieldID {
		t.Fatalf("debug field at tile = %d ok=%v, want %d", gotField, ok, fieldID)
	}
	field, _ := ecs.GetComponent[game.FieldComp](state.World, gotField)
	if field.Resource != "SugarCane" || field.Stage != 3 {
		t.Fatalf("debug field state = %+v, want SugarCane stage 3", *field)
	}
}

func TestDebugOverlayFindsRawGrowthVisualWithoutProducer(t *testing.T) {
	application := testApp(8, 8)
	state := application.state
	treeID := state.World.Spawn(
		game.PositionComp{X: 3, Y: 3},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.BuildingVisualComp{AtlasID: 700, AnimationFrame: 2},
		game.BuildingBehaviorComp{VisualID: 700, Kind: "Forrest"},
	)

	got, ok := application.debugGrowthAtTile(3, 3)
	if !ok || got != treeID {
		t.Fatalf("debug raw growth at tile = %d ok=%v, want %d", got, ok, treeID)
	}
	lines := application.debugFieldLines(got)
	if len(lines) < 2 || lines[1] != "kind=Forrest visual-only frame=2" {
		t.Fatalf("debug raw growth lines = %#v, want visual frame line", lines)
	}
}

type rendererFunc func(Frame) error

func (function rendererFunc) Render(frame Frame) error { return function(frame) }

func testApp(width, height int) *App {
	gameMap := &world.GameMap{Width: width, Height: height, Seed: 1}
	gameMap.Tiles = make([][]world.TileType, height)
	for y := range gameMap.Tiles {
		gameMap.Tiles[y] = make([]world.TileType, width)
		for x := range gameMap.Tiles[y] {
			gameMap.Tiles[y][x] = world.TileGrass
		}
	}
	buildings := testBuildingCatalog()
	definitions := make([]buildingdata.Definition, 0)
	seen := make(map[core.BuildingID]bool)
	for _, category := range buildings.OrderedCategories() {
		for _, menuBuilding := range category.Buildings {
			variants := menuBuilding.PlacementVariants()
			roadVariants := [4]core.BuildingID{}
			if len(variants) == len(roadVariants) && variants[0].Placement.Kind == buildingcatalog.PlacementRoad {
				for index := range roadVariants {
					roadVariants[index] = variants[index].Placement.BuildingID
				}
			}
			for _, variant := range variants {
				id := variant.Placement.BuildingID
				if seen[id] {
					continue
				}
				seen[id] = true
				kind := buildingdata.KindBuilding
				switch variant.Placement.Kind {
				case buildingcatalog.PlacementRoad:
					kind = buildingdata.KindRoad
				case buildingcatalog.PlacementBridge:
					kind = buildingdata.KindBridge
				case buildingcatalog.PlacementWall:
					kind = buildingdata.KindWall
				case buildingcatalog.PlacementField:
					kind = buildingdata.KindField
				}
				definitions = append(definitions, buildingdata.Definition{ID: id, Name: string(menuBuilding.ID), Kind: kind, Width: 1, Height: 1, VisualID: variant.Graphic.AtlasID, RoadVariants: roadVariants})
			}
		}
	}
	state := newTestGameStateWithDefinitions(gameMap, definitions)
	state.World.Spawn(
		game.PositionComp{X: 0, Y: 0},
		game.BuildingComp{Type: core.Harbor, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: state.IslandIDAtTile(0, 0)},
		game.BuildRangeComp{Range: width + height, CenterX: 0, CenterY: 0},
	)
	if err := configureBuildingVisuals(state, buildings, func(int) bool { return true }); err != nil {
		panic(err)
	}
	texts, err := localization.Load("en")
	if err != nil {
		panic(err)
	}
	return newApp(state, nil, buildings, texts, Options{})
}

func spawnAppBuildAreaHub(application *App, buildingType core.BuildingID, x, y, radius int) ecs.EntityID {
	return application.state.World.Spawn(
		game.PositionComp{X: x, Y: y},
		game.BuildingComp{Type: buildingType, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: application.state.IslandIDAtTile(x, y)},
		game.BuildRangeComp{Range: radius, CenterX: x, CenterY: y},
	)
}

func spawnAppRangedBuilding(application *App, buildingType core.BuildingID, x, y, radius int) ecs.EntityID {
	return application.state.World.Spawn(
		game.PositionComp{X: x, Y: y},
		game.BuildingComp{Type: buildingType, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: application.state.IslandIDAtTile(x, y)},
		game.BuildRangeComp{Range: radius, CenterX: x, CenterY: y},
	)
}

func (a *App) screenPointForTile(tileX, tileY int) (float64, float64) {
	viewX, viewY := isometric.RotateTile(tileX, tileY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	worldX, worldY := a.projection.Project(viewX, viewY, 0)
	worldY += float64(a.Camera().TileHeight) / 2
	camera := a.Camera()
	return (worldX - camera.X) * camera.Zoom, (worldY - camera.Y) * camera.Zoom
}

func near(left, right float64) bool { return math.Abs(left-right) < 1e-9 }

func containsTileDiamond(diamonds []render.TileDiamond, tileX, tileY int) bool {
	for _, diamond := range diamonds {
		if diamond.TileX == tileX && diamond.TileY == tileY {
			return true
		}
	}
	return false
}

func testBuildingCatalog() buildingcatalog.Catalog {
	catalog, err := buildingcatalog.DefaultWithSource(func(_ buildingcatalog.BuildingID, atlasID int) core.BuildingID {
		return core.NewBuildingID("test", atlasID)
	}, []int{7101, 7102, 7103})
	if err != nil {
		panic(err)
	}
	return catalog
}

func hasPlacementType(building buildingcatalog.Building, buildingType core.BuildingID) bool {
	for _, variant := range building.PlacementVariants() {
		if variant.Placement.BuildingID == buildingType {
			return true
		}
	}
	return false
}
