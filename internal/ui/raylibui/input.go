//go:build raylib

package raylibui

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
)

func InputFrame(screenW, screenH int, deltaSeconds float64) immediate.InputFrame {
	mouse := rl.GetMousePosition()
	frame := immediate.InputFrame{
		MouseX:       float64(mouse.X),
		MouseY:       float64(mouse.Y),
		MouseWheelY:  float64(rl.GetMouseWheelMove()),
		DeltaSeconds: deltaSeconds,
		ScreenW:      screenW,
		ScreenH:      screenH,
	}
	frame.MouseDown[immediate.MouseButtonLeft] = rl.IsMouseButtonDown(rl.MouseButtonLeft)
	frame.MouseDown[immediate.MouseButtonMiddle] = rl.IsMouseButtonDown(rl.MouseButtonMiddle)
	frame.MouseDown[immediate.MouseButtonRight] = rl.IsMouseButtonDown(rl.MouseButtonRight)
	frame.MousePressed[immediate.MouseButtonLeft] = rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	frame.MousePressed[immediate.MouseButtonMiddle] = rl.IsMouseButtonPressed(rl.MouseButtonMiddle)
	frame.MousePressed[immediate.MouseButtonRight] = rl.IsMouseButtonPressed(rl.MouseButtonRight)
	return frame
}
