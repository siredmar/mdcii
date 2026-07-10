//go:build raylib

package raylibui

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
)

type Renderer struct{}

func New() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Draw(data immediate.DrawData) {
	for _, rect := range data.Rects {
		rl.DrawRectangle(
			int32(rect.Rect.X),
			int32(rect.Rect.Y),
			int32(rect.Rect.W),
			int32(rect.Rect.H),
			raylibColor(rect.Color),
		)
	}
	for _, text := range data.Text {
		size := text.Size
		if size <= 0 {
			size = 12
		}
		rl.DrawText(text.Text, int32(text.X), int32(text.Y), size, raylibColor(text.Color))
	}
}

func raylibColor(c immediate.Color) rl.Color {
	return rl.NewColor(c.R, c.G, c.B, c.A)
}
