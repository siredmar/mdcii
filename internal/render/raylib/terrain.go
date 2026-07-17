//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// tileColor matches the generated tiles in gfx.SpriteAtlas.
func tileColor(t mapgen.TileType) rl.Color {
	switch t {
	case mapgen.TileWater:
		return rl.NewColor(0x1A, 0x5C, 0x9C, 0xFF)
	case mapgen.TileSand:
		return rl.NewColor(0xC2, 0xA6, 0x4E, 0xFF)
	case mapgen.TileForest:
		fallthrough
	case mapgen.TileGrass:
		return rl.NewColor(0x4A, 0x7C, 0x3F, 0xFF)
	default:
		return rl.NewColor(0x20, 0x20, 0x20, 0xFF)
	}
}

func drawTerrainTile(t mapgen.TileType, topX, topY, zoom float64, tileWidth, tileHeight int) {
	hw := float64(tileWidth) / 2
	hh := float64(tileHeight) / 2
	top := rl.NewVector2(float32(topX), float32(topY))
	right := rl.NewVector2(float32(topX+hw*zoom), float32(topY+hh*zoom))
	bottom := rl.NewVector2(float32(topX), float32(topY+2*hh*zoom))
	left := rl.NewVector2(float32(topX-hw*zoom), float32(topY+hh*zoom))
	color := tileColor(t)
	rl.DrawTriangle(top, bottom, right, color)
	rl.DrawTriangle(top, left, bottom, color)

	point := func(x, y float64) rl.Vector2 {
		return rl.NewVector2(float32(topX+x*zoom), float32(topY+y*zoom))
	}
	switch t {
	case mapgen.TileWater:
		for index := 0; index < 2; index++ {
			y := float64(10 + index*10)
			rl.DrawLineEx(
				point(-12+float64(index*5), y),
				point(8-float64(index*3), y+1),
				float32(0.7*zoom),
				rl.NewColor(0x33, 0x88, 0xCC, 0x80),
			)
		}
	case mapgen.TileSand:
		for index := 0; index < 4; index++ {
			rl.DrawCircleV(
				point(-12+float64(index*7), float64(12+(index%2)*6)),
				float32(0.8*zoom),
				rl.NewColor(0xD0, 0xB8, 0x60, 0x60),
			)
		}
	case mapgen.TileForest, mapgen.TileGrass:
		for index := 0; index < 3; index++ {
			y := float64(8 + index*8)
			rl.DrawLineEx(
				point(-10+float64(index*3), y),
				point(8-float64(index*2), y+2),
				float32(0.5*zoom),
				rl.NewColor(0x55, 0x8C, 0x4F, 0x60),
			)
		}
	}
}

// DrawTerrain fills the visible terrain tiles as isometric diamonds for the
// given camera. Mirrors the scene builder's culling/projection so it aligns
// with buildings drawn by DrawScene.
func (b *Backend) DrawTerrain(m *mapgen.GameMap, cam render.Camera) {
	rot := cam.Rotation
	zoom := cam.Zoom
	projection := isometric.Projection{TileWidth: float64(cam.TileWidth), TileHeight: float64(cam.TileHeight)}
	viewW, viewH := renderplan.RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		cam.X, cam.Y, zoom, viewW, viewH, cam.ScreenW, cam.ScreenH, renderplan.TerrainCullMargin)

	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := renderplan.ViewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			sx, sy := projection.Project(vx, vy, 0)
			topX, topY := screenplan.WorldToScreen(cam, sx, sy)
			drawTerrainTile(m.GetTile(mx, my), topX, topY, zoom, cam.TileWidth, cam.TileHeight)
		}
	}
}
