//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func InputFrame(viewport core.Size, deltaSeconds float64) core.InputFrame {
	pointer := rl.GetMousePosition()
	result := core.InputFrame{
		Pointer:      core.Point{X: float64(pointer.X), Y: float64(pointer.Y)},
		WheelY:       float64(rl.GetMouseWheelMove()),
		KeysDown:     make(map[core.Key]bool),
		KeysPressed:  make(map[core.Key]bool),
		DeltaSeconds: deltaSeconds,
		Viewport:     viewport,
	}
	for button, native := range map[core.PointerButton]rl.MouseButton{
		core.PointerPrimary:   rl.MouseLeftButton,
		core.PointerMiddle:    rl.MouseMiddleButton,
		core.PointerSecondary: rl.MouseRightButton,
	} {
		result.PointerDown[button] = rl.IsMouseButtonDown(native)
		result.PointerPressed[button] = rl.IsMouseButtonPressed(native)
		result.PointerReleased[button] = rl.IsMouseButtonReleased(native)
	}
	for key, native := range raylibKeys {
		result.KeysDown[key] = rl.IsKeyDown(native)
		result.KeysPressed[key] = rl.IsKeyPressed(native)
	}
	for runeValue := rl.GetCharPressed(); runeValue != 0; runeValue = rl.GetCharPressed() {
		result.Text = append(result.Text, rune(runeValue))
	}
	return result
}

var raylibKeys = map[core.Key]int32{
	core.KeyEnter:  rl.KeyEnter,
	core.KeySpace:  rl.KeySpace,
	core.KeyEscape: rl.KeyEscape,
	core.KeyUp:     rl.KeyUp,
	core.KeyDown:   rl.KeyDown,
	core.KeyLeft:   rl.KeyLeft,
	core.KeyRight:  rl.KeyRight,
	core.KeyTab:    rl.KeyTab,
}
