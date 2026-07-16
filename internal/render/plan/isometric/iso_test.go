package isometric

import (
	"testing"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
)

// TestScreenToTilePicksVisualDiamond verifies that a screen point at the visual
// center of a tile's drawn diamond maps back to that tile. TileToScreen anchors
// a tile at the top apex of its diamond, so the visual center is half a tile
// below the apex; picking must account for that or the selection lands a tile
// too low (the reported "cursor is half a tile above the highlight" bug).
func TestScreenToTilePicksVisualDiamond(t *testing.T) {
	assetmodel.TileWidth, assetmodel.TileHeight = 64, 32
	tiles := [][2]int{{0, 0}, {5, 5}, {3, 7}, {10, 2}}
	for _, tile := range tiles {
		tx, ty := tile[0], tile[1]
		apexX, apexY := TileToScreen(tx, ty, 0)
		cx := apexX
		cy := apexY + float64(assetmodel.TileHeight)/2 // visual center of the diamond
		gx, gy := ScreenToTile(cx, cy, 0)
		if gx != tx || gy != ty {
			t.Errorf("ScreenToTile(center of %d,%d) = (%d,%d), want (%d,%d)", tx, ty, gx, gy, tx, ty)
		}
	}
}

// TestScreenToTileRotationRoundTrip checks that picking the visual center of a
// tile round-trips under every rotation.
func TestScreenToTileRotationRoundTrip(t *testing.T) {
	assetmodel.TileWidth, assetmodel.TileHeight = 64, 32
	for rot := 0; rot < 4; rot++ {
		for _, tile := range [][2]int{{0, 0}, {4, 6}, {9, 1}} {
			tx, ty := tile[0], tile[1]
			apexX, apexY := TileToScreen(tx, ty, rot)
			cx := apexX
			cy := apexY + float64(assetmodel.TileHeight)/2
			gx, gy := ScreenToTile(cx, cy, rot)
			if gx != tx || gy != ty {
				t.Errorf("rot=%d ScreenToTile(center of %d,%d) = (%d,%d), want (%d,%d)", rot, tx, ty, gx, gy, tx, ty)
			}
		}
	}
}
