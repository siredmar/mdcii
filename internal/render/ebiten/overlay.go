//go:build !raylib && !headless

package ebiten

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/siredmar/mdcii-engine/internal/render"
	ebitentext "github.com/siredmar/mdcii-engine/internal/render/ebiten/text"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
)

// DrawOverlay renders backend-neutral debug/helper overlay primitives.
func (b *Backend) DrawOverlay(overlay *render.Overlay) {
	if b.target == nil || overlay == nil {
		return
	}
	cam := overlay.Camera
	for _, d := range overlay.TileDiamonds {
		b.drawOverlayTileDiamond(d, cam, overlay.MapWidth, overlay.MapHeight)
	}
	for _, r := range overlay.Rects {
		vector.DrawFilledRect(
			b.target,
			float32(r.X), float32(r.Y), float32(r.W), float32(r.H),
			color.RGBA{r.R, r.G, r.B, r.A},
			false,
		)
	}
	for _, t := range overlay.Text {
		ebitentext.Draw(b.target, t.Text, t.X, t.Y, t.Size, color.RGBA{t.R, t.G, t.B, t.A})
	}
}

func (b *Backend) drawOverlayTileDiamond(d render.TileDiamond, cam render.Camera, mapW, mapH int) {
	vx, vy := iso.RotateTile(d.TileX, d.TileY, mapW, mapH, (4-cam.Rotation)%4)
	sx, sy := iso.TileToScreen(vx, vy, 0)
	drawX := float32((sx - cam.X) * cam.Zoom)
	drawY := float32((sy - cam.Y) * cam.Zoom)
	hw := float32(float64(cam.TileWidth) / 2 * cam.Zoom)
	hh := float32(float64(cam.TileHeight) / 2 * cam.Zoom)

	var p vector.Path
	p.MoveTo(drawX, drawY)
	p.LineTo(drawX+hw, drawY+hh)
	p.LineTo(drawX, drawY+2*hh)
	p.LineTo(drawX-hw, drawY+hh)
	p.Close()
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(color.RGBA{d.R, d.G, d.B, d.A})
	vector.FillPath(b.target, &p, nil, op)
}
