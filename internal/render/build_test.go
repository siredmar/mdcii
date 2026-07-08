package render

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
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

func testCamera(gs *game.GameState) Camera {
	// Center the view on the map center (mirrors the real app), so placed
	// buildings near the center fall inside the visible tile range.
	cx, cy := iso.TileToScreen(gs.Map.Width/2, gs.Map.Height/2, 0)
	return Camera{
		X:          cx - 1280.0/2,
		Y:          cy - 720.0/2,
		Zoom:       1,
		Rotation:   gs.Rotation,
		TileWidth:  core.TileWidth,
		TileHeight: core.TileHeight,
		ScreenW:    1280, ScreenH: 720,
	}
}

// TestBuildSceneEmitsBuildingItems verifies the scene builder adapts the ECS
// world into building DrawItems in view-tile space without touching a backend.
func TestBuildSceneEmitsBuildingItems(t *testing.T) {
	gs := game.NewGameState(filledMap(40, 40, mapgen.TileGrass))
	// A farm is a normal (blocking) building with a visual.
	farmID := gs.PlaceBuilding(core.Farm, 20, 20)
	if farmID == 0 {
		t.Fatal("farm not placed")
	}

	b := NewSceneBuilder(gs)
	scene := b.Build(testCamera(gs), noShadow{})

	var buildings int
	for _, it := range scene.Items {
		if it.Kind == ItemBuilding {
			buildings++
			if it.BuildingType != int(core.Farm) {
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
	gs := game.NewGameState(filledMap(40, 40, mapgen.TileGrass))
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
