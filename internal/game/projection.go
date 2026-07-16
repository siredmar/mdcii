package game

import "github.com/siredmar/mdcii-engine/internal/asset"

// projectTile preserves the legacy simulation coordinate convention without
// coupling the game domain to a concrete render-plan package.
func projectTile(tx, ty, rotation int) (float64, float64) {
	rx, ry := tx, ty
	switch rotation % 4 {
	case 1:
		rx, ry = -ty, tx
	case 2:
		rx, ry = -tx, -ty
	case 3:
		rx, ry = ty, -tx
	}
	return float64(rx-ry) * float64(asset.TileWidth) / 2,
		float64(rx+ry) * float64(asset.TileHeight) / 2
}

func unprojectTile(x, y float64, rotation int) (int, int) {
	y -= float64(asset.TileHeight) / 2
	fx := x/float64(asset.TileWidth) + y/float64(asset.TileHeight)
	fy := y/float64(asset.TileHeight) - x/float64(asset.TileWidth)
	rx, ry := floorCoordinate(fx+0.5), floorCoordinate(fy+0.5)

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

func rotateTile(tx, ty, mapWidth, mapHeight, rotation int) (int, int) {
	switch rotation % 4 {
	case 1:
		return mapHeight - 1 - ty, tx
	case 2:
		return mapWidth - 1 - tx, mapHeight - 1 - ty
	case 3:
		return ty, mapWidth - 1 - tx
	default:
		return tx, ty
	}
}

func floorCoordinate(value float64) int {
	integer := int(value)
	if value < 0 && value != float64(integer) {
		integer--
	}
	return integer
}
