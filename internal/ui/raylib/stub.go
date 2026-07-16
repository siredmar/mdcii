//go:build !raylib

package raylib

import immediate "github.com/siredmar/mdcii-engine/internal/ui"

type Renderer struct{}

func New() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Draw(_ immediate.DrawData) {}

func InputFrame(screenW, screenH int, deltaSeconds float64) immediate.InputFrame {
	return immediate.InputFrame{
		DeltaSeconds: deltaSeconds,
		ScreenW:      screenW,
		ScreenH:      screenH,
	}
}
