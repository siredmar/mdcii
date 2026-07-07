package iso

import "github.com/siredmar/mdcii-engine/internal/core"

// tileW/tileH read the active tileset's dimensions from core at call time
// (core.TileWidth/TileHeight are set once at startup via core.SetTileset).
func tileW() int { return core.TileWidth }
func tileH() int { return core.TileHeight }

// TileToScreen converts tile coordinates to screen pixel coordinates using
// standard isometric diamond projection. Rotation (0-3) rotates the view
// by 90-degree increments.
func TileToScreen(tx, ty int, rotation int) (float64, float64) {
	rx, ry := tx, ty
	switch rotation % 4 {
	case 1:
		rx, ry = -ty, tx
	case 2:
		rx, ry = -tx, -ty
	case 3:
		rx, ry = ty, -tx
	}
	sx := float64(rx-ry) * float64(tileW()) / 2
	sy := float64(rx+ry) * float64(tileH()) / 2
	return sx, sy
}

// ScreenToTile converts screen pixel coordinates back to tile coordinates,
// accounting for the current rotation.
func ScreenToTile(sx, sy float64, rotation int) (int, int) {
	// TileToScreen anchors a tile at the top apex of its diamond, so the drawn
	// diamond body spans [apex.y, apex.y+tileH] with its center at apex.y+tileH/2.
	// Shift the sample point up by half a tile before inverting so a screen
	// point maps to the diamond that visually contains it, rather than the tile
	// whose apex is nearest (which lands half a tile too low).
	sy -= float64(tileH()) / 2
	// Invert the isometric projection.
	fx := sx/float64(tileW()) + sy/float64(tileH())
	fy := sy/float64(tileH()) - sx/float64(tileW())

	rx := int(floor(fx + 0.5))
	ry := int(floor(fy + 0.5))

	// Undo rotation.
	switch rotation % 4 {
	case 1:
		rx, ry = ry, -rx
	case 2:
		rx, ry = -rx, -ry
	case 3:
		rx, ry = -ry, rx
	}
	return rx, ry
}

// RotateTile rotates a tile coordinate within map bounds (mapW x mapH)
// by the given rotation (0-3).
func RotateTile(tx, ty, mapW, mapH, rotation int) (int, int) {
	switch rotation % 4 {
	case 1:
		return mapH - 1 - ty, tx
	case 2:
		return mapW - 1 - tx, mapH - 1 - ty
	case 3:
		return ty, mapW - 1 - tx
	}
	return tx, ty
}

func floor(x float64) float64 {
	xi := int(x)
	if x < 0 && x != float64(xi) {
		xi--
	}
	return float64(xi)
}
