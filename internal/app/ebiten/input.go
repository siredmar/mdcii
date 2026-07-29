//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
)

func (v *gameViewport) inputFrame() appcore.InputFrame {
	mouseX, mouseY := ebiten.CursorPosition()
	middleDrag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	secondaryDrag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	dragX, dragY := v.dragDelta(float64(mouseX), float64(mouseY), middleDrag || secondaryDrag)
	_, wheelY := ebiten.Wheel()
	frame := appcore.InputFrame{
		Host: appcore.HostInput{
			PointerX:         float64(mouseX),
			PointerY:         float64(mouseY),
			WheelY:           wheelY,
			DragX:            dragX,
			DragY:            dragY,
			MiddleDrag:       middleDrag,
			SecondaryDrag:    secondaryDrag,
			PrimaryPressed:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
			SecondaryPressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
			PanLeft:          ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft),
			PanRight:         ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight),
			PanUp:            ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp),
			PanDown:          ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown),
			RotateLeft:       inpututil.IsKeyJustPressed(ebiten.KeyQ),
			RotateRight:      inpututil.IsKeyJustPressed(ebiten.KeyE),
			Cancel:           inpututil.IsKeyJustPressed(ebiten.KeyEscape),
			SelectDelete:     inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
			ToggleResources:  inpututil.IsKeyJustPressed(ebiten.KeyR),
			ToggleDebug:      inpututil.IsKeyJustPressed(ebiten.KeyO),
			BuildKeys:        ebitenBuildKeys(),
			FPS:              int(ebiten.ActualFPS() + 0.5),
		},
		Shell: v.uiState.Events,
		Viewport: appcore.ViewportState{
			X:                        v.uiState.GameBounds.X,
			Y:                        v.uiState.GameBounds.Y,
			Width:                    v.uiState.GameBounds.W,
			Height:                   v.uiState.GameBounds.H,
			Hovered:                  v.uiState.ViewportContainsPoint(float64(mouseX), float64(mouseY)),
			ControlsHovered:          !v.uiState.ViewportContainsPoint(float64(mouseX), float64(mouseY)),
			AdditionalPointerCapture: v.uiState.CapturePointer,
		},
		Render:          appcore.RenderMetrics{Width: v.app.Camera().ScreenW, Height: v.app.Camera().ScreenH},
		BuildMenuActive: v.app.BuildMenuActive(),
	}
	v.uiState.Events = appcore.ShellInput{}
	return frame
}

func (v *gameViewport) dragDelta(mouseX, mouseY float64, down bool) (float64, float64) {
	if !down {
		v.dragging = false
		return 0, 0
	}
	if !v.dragging {
		v.dragging = true
		v.lastMouseX, v.lastMouseY = mouseX, mouseY
		return 0, 0
	}
	dx, dy := mouseX-v.lastMouseX, mouseY-v.lastMouseY
	v.lastMouseX, v.lastMouseY = mouseX, mouseY
	return dx, dy
}

func ebitenBuildKeys() [appcore.BuildHotkeyCount]bool {
	return [appcore.BuildHotkeyCount]bool{
		inpututil.IsKeyJustPressed(ebiten.Key1),
		inpututil.IsKeyJustPressed(ebiten.Key2),
		inpututil.IsKeyJustPressed(ebiten.Key3),
		inpututil.IsKeyJustPressed(ebiten.Key4),
		inpututil.IsKeyJustPressed(ebiten.Key5),
		inpututil.IsKeyJustPressed(ebiten.Key6),
		inpututil.IsKeyJustPressed(ebiten.Key7),
		inpututil.IsKeyJustPressed(ebiten.Key8),
		inpututil.IsKeyJustPressed(ebiten.Key9),
	}
}
