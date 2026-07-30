package menu

import "github.com/siredmar/mdcii-engine/internal/ui/core"

const (
	CanvasWidth  = 1024
	CanvasHeight = 768
)

func Origin(viewport core.Size) core.Point {
	return core.Point{
		X: (viewport.W - CanvasWidth) / 2,
		Y: (viewport.H - CanvasHeight) / 2,
	}
}
