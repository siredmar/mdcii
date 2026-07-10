//go:build !raylib

package raylibui

import "github.com/siredmar/mdcii-engine/internal/ui/immediate"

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
