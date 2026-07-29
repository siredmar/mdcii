//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/siredmar/mdcii-engine/internal/render"
	ebitentext "github.com/siredmar/mdcii-engine/internal/render/ebiten/text"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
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
	for _, edge := range overlay.TileEdges {
		b.drawOverlayTileEdge(edge, cam, overlay.MapWidth, overlay.MapHeight)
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

func (b *Backend) drawOverlayTileEdge(edge render.TileEdge, cam render.Camera, mapW, mapH int) {
	points := screenplan.TileDiamond(edge.TileX, edge.TileY, mapW, mapH, cam)
	from := points[int(edge.Edge)%len(points)]
	to := points[(int(edge.Edge)+1)%len(points)]
	thickness := edge.Thickness
	if thickness <= 0 {
		thickness = 2
	}
	vector.StrokeLine(
		b.target,
		float32(from.X), float32(from.Y), float32(to.X), float32(to.Y),
		float32(thickness), color.RGBA{edge.R, edge.G, edge.B, edge.A}, false,
	)
}

func (b *Backend) drawOverlayTileDiamond(d render.TileDiamond, cam render.Camera, mapW, mapH int) {
	points := screenplan.TileDiamond(d.TileX, d.TileY, mapW, mapH, cam)

	var p vector.Path
	p.MoveTo(float32(points[0].X), float32(points[0].Y))
	p.LineTo(float32(points[1].X), float32(points[1].Y))
	p.LineTo(float32(points[2].X), float32(points[2].Y))
	p.LineTo(float32(points[3].X), float32(points[3].Y))
	p.Close()
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(color.RGBA{d.R, d.G, d.B, d.A})
	vector.FillPath(b.target, &p, nil, op)
}
