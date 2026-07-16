package minimap

import (
	"testing"

	mapgen "github.com/siredmar/mdcii-engine/internal/world"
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

func TestTileAt(t *testing.T) {
	for _, test := range []struct {
		name          string
		x, y          float32
		width, height int
		wantX, wantY  int
		wantOK        bool
	}{
		{name: "top left", width: 100, height: 50, wantOK: true},
		{name: "center", x: 0.5, y: 0.5, width: 100, height: 50, wantX: 50, wantY: 25, wantOK: true},
		{name: "bottom right edge", x: 1, y: 1, width: 100, height: 50, wantX: 99, wantY: 49, wantOK: true},
		{name: "clamped", x: -1, y: 2, width: 100, height: 50, wantY: 49, wantOK: true},
		{name: "empty", x: 0.5, y: 0.5},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotX, gotY, gotOK := TileAt(test.x, test.y, test.width, test.height)
			if gotX != test.wantX || gotY != test.wantY || gotOK != test.wantOK {
				t.Fatalf("TileAt = (%d,%d,%v), want (%d,%d,%v)", gotX, gotY, gotOK, test.wantX, test.wantY, test.wantOK)
			}
		})
	}
}
