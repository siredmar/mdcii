//go:build raylib

package raylibbackend

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/internal/renderplan"
)

// tileColor maps a terrain tile type to a flat fill color. The raylib backend
// draws terrain as solid isometric diamonds (it has no ebiten tile textures),
// which is sufficient to place buildings/actors correctly in the 2D view.
func tileColor(t mapgen.TileType) rl.Color {
	switch t {
	case mapgen.TileWater:
		return rl.NewColor(0x1A, 0x55, 0x8A, 0xFF)
	case mapgen.TileSand:
		return rl.NewColor(0xC8, 0xB8, 0x6A, 0xFF)
	case mapgen.TileForest:
		return rl.NewColor(0x24, 0x66, 0x36, 0xFF)
	case mapgen.TileGrass:
		return rl.NewColor(0x58, 0x9B, 0x4A, 0xFF)
	default:
		return rl.NewColor(0x20, 0x20, 0x20, 0xFF)
	}
}

// DrawTerrain fills the visible terrain tiles as isometric diamonds for the
// given camera. Mirrors the scene builder's culling/projection so it aligns
// with buildings drawn by DrawScene.
func (b *Backend) DrawTerrain(m *mapgen.GameMap, cam render.Camera) {
	rot := cam.Rotation
	zoom := cam.Zoom
	viewW, viewH := renderplan.RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		cam.X, cam.Y, zoom, viewW, viewH, cam.ScreenW, cam.ScreenH, renderplan.TerrainCullMargin)

	hw := float64(cam.TileWidth) / 2
	hh := float64(cam.TileHeight) / 2
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := renderplan.ViewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			sx, sy := iso.TileToScreen(vx, vy, 0)
			// Diamond apex (top) in world space; the four corners follow the
			// same layout as the ebiten terrain quad.
			topX := screen(sx, cam.X, zoom, cam.ScreenW)
			topY := screen(sy, cam.Y, zoom, cam.ScreenH)
			clr := tileColor(m.GetTile(mx, my))
			top := rl.NewVector2(float32(topX), float32(topY))
			right := rl.NewVector2(float32(topX+hw*zoom), float32(topY+hh*zoom))
			bottom := rl.NewVector2(float32(topX), float32(topY+2*hh*zoom))
			left := rl.NewVector2(float32(topX-hw*zoom), float32(topY+hh*zoom))
			// Two triangles: (top,right,bottom) and (top,bottom,left), wound CCW.
			rl.DrawTriangle(top, bottom, right, clr)
			rl.DrawTriangle(top, left, bottom, clr)
		}
	}
}

// screen projects one world axis coordinate to a screen coordinate using the
// same zoom-about-center transform as DrawScene.
func screen(world, cam, zoom float64, screenSize int) float64 {
	return (world-cam)*zoom + float64(screenSize)/2*(1-zoom)
}
