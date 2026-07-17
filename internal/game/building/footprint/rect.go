package footprint

import "github.com/siredmar/mdcii-engine/internal/world"

// Rect is a building's half-open integer footprint on the tile map.
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Contains reports whether tile is inside the footprint.
func (r Rect) Contains(tile world.TileCoord) bool {
	return tile.X >= r.X && tile.X < r.X+r.Width &&
		tile.Y >= r.Y && tile.Y < r.Y+r.Height
}

// Tiles visits footprint tiles in row-major order until yield returns false.
func (r Rect) Tiles(yield func(world.TileCoord) bool) {
	for y := r.Y; y < r.Y+r.Height; y++ {
		for x := r.X; x < r.X+r.Width; x++ {
			if !yield(world.TileCoord{X: x, Y: y}) {
				return
			}
		}
	}
}

// Center returns the tile containing the footprint's integer center.
func (r Rect) Center() world.TileCoord {
	return world.TileCoord{X: r.X + r.Width/2, Y: r.Y + r.Height/2}
}
