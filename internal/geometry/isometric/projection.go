// Package isometric provides renderer-independent isometric geometry.
package isometric

import "math"

// Projection converts between tile coordinates and projected world-space
// coordinates for one tile size.
type Projection struct {
	TileWidth  float64
	TileHeight float64
}

// Project converts tile coordinates to the top apex of their isometric
// diamond. Rotation is expressed in quarter turns.
func (p Projection) Project(tileX, tileY, rotation int) (x, y float64) {
	rotatedX, rotatedY := tileX, tileY
	switch rotation % 4 {
	case 1:
		rotatedX, rotatedY = -tileY, tileX
	case 2:
		rotatedX, rotatedY = -tileX, -tileY
	case 3:
		rotatedX, rotatedY = tileY, -tileX
	}

	return float64(rotatedX-rotatedY) * p.TileWidth / 2,
		float64(rotatedX+rotatedY) * p.TileHeight / 2
}

// Unproject converts a point inside a projected diamond to tile coordinates.
// Project returns the top apex, so callers round-tripping a tile should add
// half TileHeight to the projected Y coordinate to sample its visual center.
func (p Projection) Unproject(x, y float64, rotation int) (tileX, tileY int) {
	y -= p.TileHeight / 2
	projectedX := x/p.TileWidth + y/p.TileHeight
	projectedY := y/p.TileHeight - x/p.TileWidth
	rotatedX := int(math.Floor(projectedX + 0.5))
	rotatedY := int(math.Floor(projectedY + 0.5))

	switch rotation % 4 {
	case 1:
		rotatedX, rotatedY = rotatedY, -rotatedX
	case 2:
		rotatedX, rotatedY = -rotatedX, -rotatedY
	case 3:
		rotatedX, rotatedY = -rotatedY, rotatedX
	}
	return rotatedX, rotatedY
}

// RotateTile rotates a tile coordinate within map bounds by quarter turns.
func RotateTile(tileX, tileY, mapWidth, mapHeight, rotation int) (x, y int) {
	switch rotation % 4 {
	case 1:
		return mapHeight - 1 - tileY, tileX
	case 2:
		return mapWidth - 1 - tileX, mapHeight - 1 - tileY
	case 3:
		return tileY, mapWidth - 1 - tileX
	default:
		return tileX, tileY
	}
}
