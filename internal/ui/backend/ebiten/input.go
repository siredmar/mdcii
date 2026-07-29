//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	engine "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func InputFrame(viewport core.Size, deltaSeconds float64) core.InputFrame {
	x, y := engine.CursorPosition()
	_, wheelY := engine.Wheel()
	result := core.InputFrame{
		Pointer:      core.Point{X: float64(x), Y: float64(y)},
		WheelY:       wheelY,
		KeysDown:     make(map[core.Key]bool),
		KeysPressed:  make(map[core.Key]bool),
		Text:         engine.AppendInputChars(nil),
		DeltaSeconds: deltaSeconds,
		Viewport:     viewport,
	}
	for button, native := range map[core.PointerButton]engine.MouseButton{
		core.PointerPrimary:   engine.MouseButtonLeft,
		core.PointerMiddle:    engine.MouseButtonMiddle,
		core.PointerSecondary: engine.MouseButtonRight,
	} {
		result.PointerDown[button] = engine.IsMouseButtonPressed(native)
		result.PointerPressed[button] = inpututil.IsMouseButtonJustPressed(native)
		result.PointerReleased[button] = inpututil.IsMouseButtonJustReleased(native)
	}
	for key, native := range ebitenKeys {
		result.KeysDown[key] = engine.IsKeyPressed(native)
		result.KeysPressed[key] = inpututil.IsKeyJustPressed(native)
	}
	return result
}

var ebitenKeys = map[core.Key]engine.Key{
	core.KeyEnter:  engine.KeyEnter,
	core.KeySpace:  engine.KeySpace,
	core.KeyEscape: engine.KeyEscape,
	core.KeyUp:     engine.KeyArrowUp,
	core.KeyDown:   engine.KeyArrowDown,
	core.KeyLeft:   engine.KeyArrowLeft,
	core.KeyRight:  engine.KeyArrowRight,
	core.KeyTab:    engine.KeyTab,
}
