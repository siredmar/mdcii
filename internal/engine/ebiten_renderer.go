package engine

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type EbitenRenderer struct {
	target *ebiten.Image
	camX   float64
	camY   float64
	zoom   float64
}

func NewEbitenRenderer(target *ebiten.Image) *EbitenRenderer {
	return &EbitenRenderer{
		target: target,
		zoom:   1.0,
	}
}

func (r *EbitenRenderer) Clear(clr color.Color) {
	r.target.Fill(clr)
}

func (r *EbitenRenderer) DrawSprite(img *ebiten.Image, x, y float64, opts *DrawOpts) {
	op := &ebiten.DrawImageOptions{}

	scaleX, scaleY := 1.0, 1.0
	if opts != nil {
		scaleX, scaleY = opts.ScaleX, opts.ScaleY
		if scaleX == 0 {
			scaleX = 1.0
		}
		if scaleY == 0 {
			scaleY = 1.0
		}
		op.GeoM.Translate(-opts.OriginX, -opts.OriginY)
		if opts.Rotation != 0 {
			op.GeoM.Rotate(opts.Rotation)
		}
		op.GeoM.Scale(scaleX, scaleY)
		if opts.ColorScale != [4]float64{} {
			op.ColorScale.Scale(
				float32(opts.ColorScale[0]),
				float32(opts.ColorScale[1]),
				float32(opts.ColorScale[2]),
				float32(opts.ColorScale[3]),
			)
		}
	}

	op.GeoM.Translate((x-r.camX)*r.zoom, (y-r.camY)*r.zoom)
	if r.zoom != 1.0 {
		op.GeoM.Scale(r.zoom, r.zoom)
	}

	r.target.DrawImage(img, op)
}

func (r *EbitenRenderer) DrawRect(x, y, w, h float64, clr color.Color, filled bool) {
	sx := float32((x - r.camX) * r.zoom)
	sy := float32((y - r.camY) * r.zoom)
	sw := float32(w * r.zoom)
	sh := float32(h * r.zoom)

	if filled {
		vector.DrawFilledRect(r.target, sx, sy, sw, sh, clr, false)
	} else {
		vector.StrokeRect(r.target, sx, sy, sw, sh, 1, clr, false)
	}
}

func (r *EbitenRenderer) DrawText(text string, x, y float64, clr color.Color) {
	sx := int((x - r.camX) * r.zoom)
	sy := int((y - r.camY) * r.zoom)
	_ = clr // ebitenutil.DebugPrintAt uses a fixed color
	ebitenutil.DebugPrintAt(r.target, fmt.Sprint(text), sx, sy)
}

func (r *EbitenRenderer) ScreenSize() (int, int) {
	return r.target.Bounds().Dx(), r.target.Bounds().Dy()
}

func (r *EbitenRenderer) SetCamera(x, y, zoom float64) {
	r.camX = x
	r.camY = y
	r.zoom = zoom
}

func (r *EbitenRenderer) Camera() (x, y, zoom float64) {
	return r.camX, r.camY, r.zoom
}

func (r *EbitenRenderer) Target() *ebiten.Image {
	return r.target
}
