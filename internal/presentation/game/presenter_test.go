package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/presentation/game/shell"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

func TestPresenterEmitsNormalizedMinimapPosition(t *testing.T) {
	presenter := new(Presenter)
	model := shell.Model{Enabled: true, Scale: 1, HasMinimap: true}
	layout := CalculateShellLayout(1000, 700, 1)
	pointer := core.Point{X: layout.Map.X + layout.Map.W*0.25, Y: layout.Map.Y + layout.Map.H*0.75}

	_, err := presenter.Frame(core.InputFrame{
		Pointer: pointer, PointerPressed: pointerButtons(true, false), Viewport: core.Size{W: 1000, H: 700},
	}, UIFrame{Viewport: core.Size{W: 1000, H: 700}, Model: model})
	if err != nil {
		t.Fatal(err)
	}
	state, err := presenter.Frame(core.InputFrame{
		Pointer: pointer, PointerReleased: pointerButtons(true, false), Viewport: core.Size{W: 1000, H: 700},
	}, UIFrame{Viewport: core.Size{W: 1000, H: 700}, Model: model})
	if err != nil {
		t.Fatal(err)
	}
	if !state.Events.MinimapClicked || state.Events.MinimapX != 0.25 || state.Events.MinimapY != 0.75 {
		t.Fatalf("minimap event = %+v", state.Events)
	}
}

func TestPresenterUsesGameImageAndEmitsBuildToggle(t *testing.T) {
	presenter := new(Presenter)
	model := shell.Model{Enabled: true, Scale: 1}
	layout := CalculateShellLayout(1000, 700, 1)
	button := core.Point{X: layout.Sidebar.X + shellPadding + 10, Y: layout.Map.Y + layout.Map.H + 20}

	state, err := presenter.Frame(core.InputFrame{
		Pointer: button, PointerPressed: pointerButtons(true, false), Viewport: core.Size{W: 1000, H: 700},
	}, UIFrame{Viewport: core.Size{W: 1000, H: 700}, Model: model, FlipGameY: true})
	if err != nil {
		t.Fatal(err)
	}
	state, err = presenter.Frame(core.InputFrame{
		Pointer: button, PointerReleased: pointerButtons(true, false), Viewport: core.Size{W: 1000, H: 700},
	}, UIFrame{Viewport: core.Size{W: 1000, H: 700}, Model: model, FlipGameY: true})
	if err != nil {
		t.Fatal(err)
	}
	if !state.Events.ToggleBuildMenu {
		t.Fatal("build toggle not emitted")
	}
	found := false
	for _, command := range state.Draw.Commands {
		image, ok := command.(draw.Image)
		if ok && image.Ref == GameImageRef {
			found = image.FlipY
		}
	}
	if !found {
		t.Fatal("flipped game image command not found")
	}
}

func TestPresenterDoesNotCapturePlainGameViewport(t *testing.T) {
	presenter := new(Presenter)
	state, err := presenter.Frame(core.InputFrame{
		Pointer:  core.Point{X: 100, Y: 100},
		Viewport: core.Size{W: 1000, H: 700},
	}, UIFrame{Viewport: core.Size{W: 1000, H: 700}, Model: shell.Model{Enabled: true, Scale: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if state.CapturePointer {
		t.Fatal("plain game viewport captured world input")
	}
}

func pointerButtons(primary, secondary bool) [core.PointerButtonCount]bool {
	var buttons [core.PointerButtonCount]bool
	buttons[core.PointerPrimary] = primary
	buttons[core.PointerSecondary] = secondary
	return buttons
}
