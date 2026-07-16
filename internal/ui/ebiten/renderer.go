//go:build !raylib && !headless

package ebiten

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	immediate "github.com/siredmar/mdcii-engine/internal/ui"
)

type Renderer struct{}

func New() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Draw(target *ebiten.Image, data immediate.DrawData) {
	if target == nil {
		return
	}
	for _, rect := range data.Rects {
		vector.DrawFilledRect(
			target,
			float32(rect.Rect.X),
			float32(rect.Rect.Y),
			float32(rect.Rect.W),
			float32(rect.Rect.H),
			ebitenColor(rect.Color),
			false,
		)
	}
	for _, text := range data.Text {
		ebitenutil.DebugPrintAt(target, text.Text, int(text.X), int(text.Y))
	}
}

func ebitenColor(c immediate.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
