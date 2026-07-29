package controls_test

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/layout"
)

func TestSurfaceEmitsNormalizedPointerPosition(t *testing.T) {
	action := core.Output{Kind: core.Activate}
	surface := controls.NewSurface("minimap", core.Rect{X: 10, Y: 20, W: 100, H: 50}, nil)
	surface.Action = &action
	surface.Normalize = true
	root := layout.NewCanvas("root", core.Rect{W: 200, H: 100}, surface)
	runtime := &widget.Runtime{}

	pressed, err := runtime.Frame(root, core.InputFrame{
		Pointer:        core.Point{X: 35, Y: 45},
		PointerPressed: [core.PointerButtonCount]bool{core.PointerPrimary: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if pressed.CaptureKeys {
		t.Fatal("pointer-only surface captured keyboard focus")
	}
	result, err := runtime.Frame(root, core.InputFrame{
		Pointer:         core.Point{X: 35, Y: 45},
		PointerReleased: [core.PointerButtonCount]bool{core.PointerPrimary: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 1 {
		t.Fatalf("outputs = %d, want 1", len(result.Outputs))
	}
	value := result.Outputs[0].Value
	if value.Kind != core.PointValue || value.Point != (core.Point{X: 0.25, Y: 0.5}) {
		t.Fatalf("point = %#v", value)
	}
}

func TestSurfaceCapturesPointerWithoutAction(t *testing.T) {
	surface := controls.NewSurface("game", core.Rect{W: 100, H: 50}, nil)
	result, err := (&widget.Runtime{}).Frame(surface, core.InputFrame{Pointer: core.Point{X: 20, Y: 10}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.CapturePointer {
		t.Fatal("surface did not capture pointer")
	}
}
