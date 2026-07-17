//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/render"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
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
	points := screenplan.TileDiamond(d.TileX, d.TileY, mapW, mapH, cam)
	clr := rl.NewColor(d.R, d.G, d.B, d.A)

	rl.DrawTriangle(
		rl.NewVector2(float32(points[0].X), float32(points[0].Y)),
		rl.NewVector2(float32(points[1].X), float32(points[1].Y)),
		rl.NewVector2(float32(points[3].X), float32(points[3].Y)),
		clr,
	)
	rl.DrawTriangle(
		rl.NewVector2(float32(points[2].X), float32(points[2].Y)),
		rl.NewVector2(float32(points[3].X), float32(points[3].Y)),
		rl.NewVector2(float32(points[1].X), float32(points[1].Y)),
		clr,
	)
}
