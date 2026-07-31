package build

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// noShadow is a Shadower that never dims (no active radius overlay).
type noShadow struct{}

func (noShadow) BuildingShadowed(x, y float64) bool   { return false }
func (noShadow) WorldPointShadowed(x, y float64) bool { return false }

func filledMap(w, h int, fill mapgen.TileType) *mapgen.GameMap {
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

func testCamera(gs *game.GameState) render.Camera {
	// Center the view on the map center (mirrors the real app), so placed
	// buildings near the center fall inside the visible tile range.
	cx, cy := buildTestProjection().Project(gs.Map.Width/2, gs.Map.Height/2, 0)
	return render.Camera{
		X:          cx - 1280.0/2,
		Y:          cy - 720.0/2,
		Zoom:       1,
		Rotation:   gs.Rotation,
		TileWidth:  assetmodel.TileWidth,
		TileHeight: assetmodel.TileHeight,
		ScreenW:    1280, ScreenH: 720,
	}
}

// TestBuildSceneEmitsBuildingItems verifies the scene builder adapts the ECS
// world into building DrawItems in view-tile space without touching a backend.
func TestBuildSceneEmitsBuildingItems(t *testing.T) {
	gs := newTestGameState(filledMap(40, 40, mapgen.TileGrass))
	// A farm is a normal (blocking) building with a visual.
	farmID := gs.PlaceBuilding(core.Farm, 20, 20)
	if farmID == 0 {
		t.Fatal("farm not placed")
	}

	b := NewSceneBuilder(gs)
	scene := b.Build(testCamera(gs), noShadow{})

	var buildings int
	for _, it := range scene.Items {
		if it.Kind == render.ItemBuilding {
			buildings++
			if it.BuildingID != string(core.Farm) {
				continue
			}
			if it.Shadowed {
				t.Errorf("farm item shadowed with no active radius overlay")
			}
		}
	}
	if buildings == 0 {
		t.Fatal("scene has no building items for a placed farm")
	}
}

// TestBuildSceneInvalidateRebuildsIndex verifies that placing a building after
// the first Build is reflected once the cached index is invalidated.
func TestBuildSceneInvalidateRebuildsIndex(t *testing.T) {
	gs := newTestGameState(filledMap(40, 40, mapgen.TileGrass))
	b := NewSceneBuilder(gs)
	cam := testCamera(gs)

	before := len(b.Build(cam, noShadow{}).Items)

	if gs.PlaceBuilding(core.Farm, 20, 20) == 0 {
		t.Fatal("farm not placed")
	}
	b.Invalidate()

	after := len(b.Build(cam, noShadow{}).Items)
	if after <= before {
		t.Fatalf("scene item count did not grow after placing a building: before=%d after=%d", before, after)
	}
}

func TestBuildingItemResolvesIndependentAnimationPhasesFromSharedClock(t *testing.T) {
	gs := newTestGameState(filledMap(40, 40, mapgen.TileGrass))
	gs.ConfigureBuildingAnimationTimers(animationTestCatalog(map[core.BuildingID]animationTestDefinition{
		core.House: {AnimationTime: 100},
	}))
	visual := game.BuildingVisualComp{AtlasID: 501}
	building := game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true}
	position := game.PositionComp{X: 20, Y: 20}
	firstID := gs.World.Spawn(position, building, visual, game.BuildingAnimationComp{TimerID: 100, StartedTick: 0})
	secondID := gs.World.Spawn(position, building, visual, game.BuildingAnimationComp{TimerID: 100, StartedTick: 2})
	gs.AdvanceAnimationTimers(0.4)
	b := NewSceneBuilder(gs)

	first := b.buildingItem(buildingEntry{id: firstID, pos: position, building: building, visual: visual, hasVisual: true}, testCamera(gs), noShadow{}, 20, 20)
	second := b.buildingItem(buildingEntry{id: secondID, pos: position, building: building, visual: visual, hasVisual: true}, testCamera(gs), noShadow{}, 20, 20)

	if first.Frame != 4 {
		t.Fatalf("first frame = %d, want 4", first.Frame)
	}
	if second.Frame != 2 {
		t.Fatalf("second frame = %d, want 2", second.Frame)
	}
}

func TestBuildSceneGoldenSnapshot(t *testing.T) {
	gs := newTestGameState(filledMap(40, 40, mapgen.TileGrass))
	gs.Rotation = 1

	farmID := gs.PlaceBuildingRotated(core.Farm, 20, 20, 1)
	if farmID == 0 {
		t.Fatal("farm not placed")
	}
	gs.World.Set(farmID, game.BuildingVisualComp{
		AtlasID:         101,
		AnimationFrame:  2,
		DrawOffsetY:     -6,
		AnchorOffsetX:   3,
		AnchorOffsetY:   -4,
		HasAnchorOffset: true,
	})
	roadID := gs.PlaceBuildingRotated(core.Road, 19, 20, 0)
	if roadID == 0 {
		t.Fatal("road not placed")
	}
	shipX, shipY := buildTestProjection().Project(22, 18, 0)
	shipID := gs.CreateShip(shipX, shipY)
	gs.SelectedShip = shipID

	scene := NewSceneBuilder(gs).Build(testCamera(gs), noShadow{})
	actual := mustSceneSnapshotJSON(t, scene)
	expected, err := os.ReadFile("testdata/golden_scene.json")
	if err != nil {
		t.Fatalf("read golden scene: %v\n%s", err, actual)
	}
	if !bytes.Equal(actual, expected) {
		t.Fatalf("golden scene mismatch\nwant:\n%s\ngot:\n%s", expected, actual)
	}
}

func TestBuildSceneCarriesRoadConnectionMasks(t *testing.T) {
	gs := newTestGameState(filledMap(40, 40, mapgen.TileGrass))
	gs.PlaceRoad(20, 20)
	gs.PlaceRoad(21, 20)
	scene := NewSceneBuilder(gs).Build(testCamera(gs), noShadow{})

	connections := make(map[uint8]bool)
	for _, item := range scene.Items {
		if item.IsRoad {
			connections[item.RoadConnections] = true
		}
	}
	if !connections[game.ConnE] || !connections[game.ConnW] {
		t.Fatalf("road masks in scene = %v, want reciprocal east/west", connections)
	}
}

func buildTestProjection() isometric.Projection {
	return isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
}

type sceneSnapshot struct {
	Camera render.Camera  `json:"camera"`
	Items  []itemSnapshot `json:"items"`
}

type itemSnapshot struct {
	Kind         render.ItemKind `json:"kind"`
	Depth        float64         `json:"depth"`
	Layer        int             `json:"layer"`
	TileVX       int             `json:"tileVX,omitempty"`
	TileVY       int             `json:"tileVY,omitempty"`
	DrawOffsetY  float64         `json:"drawOffsetY,omitempty"`
	AtlasID      int             `json:"atlasID,omitempty"`
	Frame        int             `json:"frame,omitempty"`
	HasVisual    bool            `json:"hasVisual,omitempty"`
	BuildingRot  int             `json:"buildingRot,omitempty"`
	ViewRotation int             `json:"viewRotation,omitempty"`
	BuildingID   string          `json:"buildingType,omitempty"`
	IsRoad       bool            `json:"isRoad,omitempty"`
	IsTree       bool            `json:"isTree,omitempty"`
	Shadowed     bool            `json:"shadowed,omitempty"`
	Selected     bool            `json:"selected,omitempty"`
	WorldX       float64         `json:"worldX,omitempty"`
	WorldY       float64         `json:"worldY,omitempty"`
	MR           uint8           `json:"mr,omitempty"`
	MG           uint8           `json:"mg,omitempty"`
	MB           uint8           `json:"mb,omitempty"`
	MA           uint8           `json:"ma,omitempty"`
	Radius       float64         `json:"radius,omitempty"`
	MinRadius    float64         `json:"minRadius,omitempty"`
}

func mustSceneSnapshotJSON(t *testing.T, scene *render.Scene) []byte {
	t.Helper()
	snap := sceneSnapshot{Camera: scene.Camera, Items: make([]itemSnapshot, 0, len(scene.Items))}
	for _, it := range scene.Items {
		snap.Items = append(snap.Items, itemSnapshot{
			Kind:         it.Kind,
			Depth:        it.Depth,
			Layer:        it.Layer,
			TileVX:       it.TileVX,
			TileVY:       it.TileVY,
			DrawOffsetY:  it.DrawOffsetY,
			AtlasID:      it.AtlasID,
			Frame:        it.Frame,
			HasVisual:    it.HasVisual,
			BuildingRot:  it.BuildingRot,
			ViewRotation: it.ViewRotation,
			BuildingID:   it.BuildingID,
			IsRoad:       it.IsRoad,
			IsTree:       it.IsTree,
			Shadowed:     it.Shadowed,
			Selected:     it.Selected,
			WorldX:       it.WorldX,
			WorldY:       it.WorldY,
			MR:           it.MR,
			MG:           it.MG,
			MB:           it.MB,
			MA:           it.MA,
			Radius:       it.Radius,
			MinRadius:    it.MinRadius,
		})
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}
