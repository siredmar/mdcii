//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/render"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
)

// DrawOverlay renders backend-neutral debug/helper overlay primitives. Drawing
// must happen between rl.BeginDrawing and rl.EndDrawing.
func (b *Backend) DrawOverlay(overlay *render.Overlay) {
	if overlay == nil {
		return
	}
	cam := overlay.Camera
	for _, d := range overlay.TileDiamonds {
		b.drawTileDiamond(d, cam, overlay.MapWidth, overlay.MapHeight)
	}
	for _, r := range overlay.Rects {
		rl.DrawRectangle(
			int32(r.X), int32(r.Y), int32(r.W), int32(r.H),
			rl.NewColor(r.R, r.G, r.B, r.A),
		)
	}
	for _, t := range overlay.Text {
		size := t.Size
		if size <= 0 {
			size = 12
		}
		rl.DrawText(t.Text, int32(t.X), int32(t.Y), size, rl.NewColor(t.R, t.G, t.B, t.A))
	}
}

func (b *Backend) drawTileDiamond(d render.TileDiamond, cam render.Camera, mapW, mapH int) {
	vx, vy := iso.RotateTile(d.TileX, d.TileY, mapW, mapH, (4-cam.Rotation)%4)
	sx, sy := iso.TileToScreen(vx, vy, 0)
	x := float32((sx-cam.X)*cam.Zoom + float64(cam.ScreenW)/2*(1-cam.Zoom))
	y := float32((sy-cam.Y)*cam.Zoom + float64(cam.ScreenH)/2*(1-cam.Zoom))
	hw := float32(float64(cam.TileWidth) / 2 * cam.Zoom)
	hh := float32(float64(cam.TileHeight) / 2 * cam.Zoom)
	clr := rl.NewColor(d.R, d.G, d.B, d.A)

	rl.DrawTriangle(
		rl.NewVector2(x, y),
		rl.NewVector2(x+hw, y+hh),
		rl.NewVector2(x-hw, y+hh),
		clr,
	)
	rl.DrawTriangle(
		rl.NewVector2(x, y+2*hh),
		rl.NewVector2(x-hw, y+hh),
		rl.NewVector2(x+hw, y+hh),
		clr,
	)
}
