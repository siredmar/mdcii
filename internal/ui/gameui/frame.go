package gameui

import "github.com/siredmar/mdcii-engine/internal/ui/immediate"

type Frame struct {
	Status StatusPanel
}

func BuildFrame(input immediate.InputFrame, frame Frame) (immediate.DrawData, bool) {
	var ctx immediate.Context
	ctx.BeginFrame(input)
	BuildStatusPanel(&ctx, frame.Status)
	draw := ctx.EndFrame()
	return draw, ctx.WantCaptureMouse()
}
