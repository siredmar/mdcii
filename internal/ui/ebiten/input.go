//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	immediate "github.com/siredmar/mdcii-engine/internal/ui"
)

func InputFrame(screenW, screenH int, deltaSeconds float64) immediate.InputFrame {
	mx, my := ebiten.CursorPosition()
	_, wheelY := ebiten.Wheel()
	frame := immediate.InputFrame{
		MouseX:       float64(mx),
		MouseY:       float64(my),
		MouseWheelY:  wheelY,
		DeltaSeconds: deltaSeconds,
		ScreenW:      screenW,
		ScreenH:      screenH,
	}
	frame.MouseDown[immediate.MouseButtonLeft] = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	frame.MouseDown[immediate.MouseButtonMiddle] = ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	frame.MouseDown[immediate.MouseButtonRight] = ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	frame.MousePressed[immediate.MouseButtonLeft] = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	frame.MousePressed[immediate.MouseButtonMiddle] = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle)
	frame.MousePressed[immediate.MouseButtonRight] = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	return frame
}
