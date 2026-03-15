package engine

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

type Renderer interface {
	Clear(clr color.Color)
	DrawSprite(img *ebiten.Image, x, y float64, opts *DrawOpts)
	DrawRect(x, y, w, h float64, clr color.Color, filled bool)
	DrawText(text string, x, y float64, clr color.Color)
	ScreenSize() (int, int)
	SetCamera(x, y, zoom float64)
	Camera() (x, y, zoom float64)
	Target() *ebiten.Image
}

type DrawOpts struct {
	ScaleX, ScaleY   float64
	Rotation         float64
	OriginX, OriginY float64
	ColorScale       [4]float64 // RGBA multipliers
}
