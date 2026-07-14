package minimap

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

func TestNewClassifiesOnlyLandAndWater(t *testing.T) {
	gameMap := &mapgen.GameMap{
		Width: 4, Height: 1,
		Tiles: [][]mapgen.TileType{{mapgen.TileWater, mapgen.TileGrass, mapgen.TileSand, mapgen.TileForest}},
	}

	got := New(gameMap)
	if got.Width != 4 || got.Height != 1 || len(got.Pixels) != 4 {
		t.Fatalf("minimap size = %dx%d pixels=%d", got.Width, got.Height, len(got.Pixels))
	}
	if got.Pixels[0] != waterColor {
		t.Fatalf("water pixel = %v, want %v", got.Pixels[0], waterColor)
	}
	for index := 1; index < len(got.Pixels); index++ {
		if got.Pixels[index] != landColor {
			t.Fatalf("land pixel %d = %v, want %v", index, got.Pixels[index], landColor)
		}
	}
	if got.RGBA().RGBAAt(3, 0) != landColor {
		t.Fatal("RGBA conversion changed the land color")
	}
}
