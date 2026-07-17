package isometric

import "testing"

func TestProjectionProjectAllRotationsAndTileSizes(t *testing.T) {
	tests := []struct {
		name           string
		projection     Projection
		rotation       int
		wantProjectedX float64
		wantProjectedY float64
	}{
		{name: "gfx rotation 0", projection: Projection{TileWidth: 64, TileHeight: 32}, rotation: 0, wantProjectedX: -160, wantProjectedY: 16},
		{name: "gfx rotation 1", projection: Projection{TileWidth: 64, TileHeight: 32}, rotation: 1, wantProjectedX: -32, wantProjectedY: -80},
		{name: "gfx rotation 2", projection: Projection{TileWidth: 64, TileHeight: 32}, rotation: 2, wantProjectedX: 160, wantProjectedY: -16},
		{name: "gfx rotation 3", projection: Projection{TileWidth: 64, TileHeight: 32}, rotation: 3, wantProjectedX: 32, wantProjectedY: 80},
		{name: "mgfx rotation 0", projection: Projection{TileWidth: 32, TileHeight: 16}, rotation: 0, wantProjectedX: -80, wantProjectedY: 8},
		{name: "mgfx rotation 1", projection: Projection{TileWidth: 32, TileHeight: 16}, rotation: 1, wantProjectedX: -16, wantProjectedY: -40},
		{name: "mgfx rotation 2", projection: Projection{TileWidth: 32, TileHeight: 16}, rotation: 2, wantProjectedX: 80, wantProjectedY: -8},
		{name: "mgfx rotation 3", projection: Projection{TileWidth: 32, TileHeight: 16}, rotation: 3, wantProjectedX: 16, wantProjectedY: 40},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotX, gotY := test.projection.Project(-2, 3, test.rotation)
			if gotX != test.wantProjectedX || gotY != test.wantProjectedY {
				t.Fatalf("Project(-2, 3, %d) = (%v, %v), want (%v, %v)", test.rotation, gotX, gotY, test.wantProjectedX, test.wantProjectedY)
			}
		})
	}
}

func TestProjectionUnprojectVisualCenterRoundTrip(t *testing.T) {
	projections := []Projection{
		{TileWidth: 64, TileHeight: 32},
		{TileWidth: 32, TileHeight: 16},
		{TileWidth: 16, TileHeight: 8},
	}
	tiles := []struct{ x, y int }{
		{x: -8, y: -5},
		{x: -3, y: 7},
		{x: -1, y: 0},
		{x: 0, y: -1},
		{x: 0, y: 0},
		{x: 4, y: 9},
	}

	for _, projection := range projections {
		for rotation := 0; rotation < 4; rotation++ {
			for _, tile := range tiles {
				projectedX, projectedY := projection.Project(tile.x, tile.y, rotation)
				gotX, gotY := projection.Unproject(projectedX, projectedY+projection.TileHeight/2, rotation)
				if gotX != tile.x || gotY != tile.y {
					t.Errorf("tile size %.0fx%.0f rotation %d round trip (%d,%d) = (%d,%d)", projection.TileWidth, projection.TileHeight, rotation, tile.x, tile.y, gotX, gotY)
				}
			}
		}
	}
}

func TestRotateTileAllRotationsIncludingNegativeCoordinates(t *testing.T) {
	tests := []struct {
		rotation     int
		wantX, wantY int
	}{
		{rotation: 0, wantX: -2, wantY: 4},
		{rotation: 1, wantX: 1, wantY: -2},
		{rotation: 2, wantX: 11, wantY: 1},
		{rotation: 3, wantX: 4, wantY: 11},
	}

	for _, test := range tests {
		gotX, gotY := RotateTile(-2, 4, 10, 6, test.rotation)
		if gotX != test.wantX || gotY != test.wantY {
			t.Errorf("RotateTile(-2, 4, 10, 6, %d) = (%d,%d), want (%d,%d)", test.rotation, gotX, gotY, test.wantX, test.wantY)
		}
	}
}
