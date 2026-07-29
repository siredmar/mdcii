//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
)

func (a *adapter) inputFrame() appcore.InputFrame {
	mouse := rl.GetMousePosition()
	delta := rl.GetMouseDelta()
	native := nativeInput{
		mouseX:          float64(mouse.X),
		mouseY:          float64(mouse.Y),
		wheelY:          float64(rl.GetMouseWheelMove()),
		dragX:           float64(delta.X),
		dragY:           float64(delta.Y),
		middleDrag:      rl.IsMouseButtonDown(rl.MouseButtonMiddle),
		secondaryDrag:   rl.IsMouseButtonDown(rl.MouseButtonRight),
		primaryPressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		rightPressed:    rl.IsMouseButtonPressed(rl.MouseButtonRight),
		panLeft:         rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft),
		panRight:        rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight),
		panUp:           rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp),
		panDown:         rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown),
		rotateLeft:      rl.IsKeyPressed(rl.KeyQ),
		rotateRight:     rl.IsKeyPressed(rl.KeyE),
		cancel:          rl.IsKeyPressed(rl.KeyEscape),
		deleteMode:      rl.IsKeyPressed(rl.KeyDelete) || rl.IsKeyPressed(rl.KeyBackspace),
		toggleResources: rl.IsKeyPressed(rl.KeyR),
		toggleDebug:     rl.IsKeyPressed(rl.KeyO),
		resetCamera:     a.uiState.Events.ResetCamera,
		minimapClicked:  a.uiState.Events.MinimapClicked,
		minimapX:        a.uiState.Events.MinimapX,
		minimapY:        a.uiState.Events.MinimapY,
		fps:             int(rl.GetFPS()),
		buildMenuActive: a.core.BuildMenuActive(),
		buildKeys: [appcore.BuildHotkeyCount]bool{
			rl.IsKeyPressed(rl.KeyOne),
			rl.IsKeyPressed(rl.KeyTwo),
			rl.IsKeyPressed(rl.KeyThree),
			rl.IsKeyPressed(rl.KeyFour),
			rl.IsKeyPressed(rl.KeyFive),
			rl.IsKeyPressed(rl.KeySix),
			rl.IsKeyPressed(rl.KeySeven),
			rl.IsKeyPressed(rl.KeyEight),
			rl.IsKeyPressed(rl.KeyNine),
		},
	}
	width, height := a.renderSize()
	frame := translateInputFrame(native, a.uiState, width, height)
	a.uiState.Events = appcore.ShellInput{}
	return frame
}

type nativeInput struct {
	mouseX, mouseY  float64
	wheelY          float64
	dragX, dragY    float64
	dragging        bool
	middleDrag      bool
	secondaryDrag   bool
	primaryPressed  bool
	rightPressed    bool
	panLeft         bool
	panRight        bool
	panUp           bool
	panDown         bool
	rotateLeft      bool
	rotateRight     bool
	cancel          bool
	deleteMode      bool
	toggleResources bool
	toggleDebug     bool
	resetCamera     bool
	minimapClicked  bool
	minimapX        float32
	minimapY        float32
	fps             int
	buildKeys       [appcore.BuildHotkeyCount]bool
	buildMenuActive bool
}

func translateInput(native nativeInput, viewport presentationgame.UIState, renderWidth, renderHeight int) appcore.Input {
	return appcore.TranslateInput(translateInputFrame(native, viewport, renderWidth, renderHeight))
}

func translateInputFrame(native nativeInput, viewport presentationgame.UIState, renderWidth, renderHeight int) appcore.InputFrame {
	return appcore.InputFrame{
		Host: appcore.HostInput{
			PointerX:         native.mouseX,
			PointerY:         native.mouseY,
			WheelY:           native.wheelY,
			DragX:            native.dragX,
			DragY:            native.dragY,
			Dragging:         native.dragging,
			MiddleDrag:       native.middleDrag,
			SecondaryDrag:    native.secondaryDrag,
			PrimaryPressed:   native.primaryPressed,
			SecondaryPressed: native.rightPressed,
			PanLeft:          native.panLeft,
			PanRight:         native.panRight,
			PanUp:            native.panUp,
			PanDown:          native.panDown,
			RotateLeft:       native.rotateLeft,
			RotateRight:      native.rotateRight,
			Cancel:           native.cancel,
			SelectDelete:     native.deleteMode,
			ToggleResources:  native.toggleResources,
			ToggleDebug:      native.toggleDebug,
			BuildKeys:        native.buildKeys,
			FPS:              native.fps,
		},
		Shell: appcore.ShellInput{
			ResetCamera:      native.resetCamera,
			MinimapClicked:   native.minimapClicked,
			MinimapX:         native.minimapX,
			MinimapY:         native.minimapY,
			ToggleBuildMenu:  viewport.Events.ToggleBuildMenu,
			SelectCategory:   viewport.Events.SelectCategory,
			CategoryID:       viewport.Events.CategoryID,
			SelectBuilding:   viewport.Events.SelectBuilding,
			BuildingID:       viewport.Events.BuildingID,
			SelectDemolition: viewport.Events.SelectDemolition,
		},
		Viewport: appcore.ViewportState{
			X:                        viewport.GameBounds.X,
			Y:                        viewport.GameBounds.Y,
			Width:                    viewport.GameBounds.W,
			Height:                   viewport.GameBounds.H,
			Hovered:                  viewport.ViewportContainsPoint(native.mouseX, native.mouseY),
			ControlsHovered:          !viewport.ViewportContainsPoint(native.mouseX, native.mouseY),
			AdditionalPointerCapture: viewport.CapturePointer,
		},
		Render:          appcore.RenderMetrics{Width: renderWidth, Height: renderHeight},
		BuildMenuActive: native.buildMenuActive,
	}
}
