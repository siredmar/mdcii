package widget_test

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/backend/headless"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/layout"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

func TestButtonActivatesOnReleaseInside(t *testing.T) {
	button := testButton("root/button", core.Rect{X: 10, Y: 10, W: 80, H: 30})
	root := layout.NewCanvas("root", core.Rect{W: 200, H: 100}, button)
	runtime := &widget.Runtime{}

	pressed := core.InputFrame{Pointer: core.Point{X: 20, Y: 20}}
	pressed.PointerPressed[core.PointerPrimary] = true
	result, err := runtime.Frame(root, pressed)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 0 || !result.CapturePointer {
		t.Fatalf("press result = %+v", result)
	}
	fill, ok := result.Draw.Commands[0].(draw.FillRect)
	if !ok || fill.Color.R != 3 {
		t.Fatalf("pressed visual = %#v", result.Draw.Commands[0])
	}

	released := core.InputFrame{Pointer: pressed.Pointer}
	released.PointerReleased[core.PointerPrimary] = true
	result, err = runtime.Frame(root, released)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 1 || result.Outputs[0].Kind != core.Activate || result.Outputs[0].Source != button.ID() {
		t.Fatalf("release outputs = %+v", result.Outputs)
	}
}

func TestButtonReleaseOutsideDoesNotActivate(t *testing.T) {
	button := testButton("root/button", core.Rect{X: 10, Y: 10, W: 80, H: 30})
	root := layout.NewCanvas("root", core.Rect{W: 200, H: 100}, button)
	runtime := &widget.Runtime{}
	pressed := core.InputFrame{Pointer: core.Point{X: 20, Y: 20}}
	pressed.PointerPressed[core.PointerPrimary] = true
	if _, err := runtime.Frame(root, pressed); err != nil {
		t.Fatal(err)
	}
	released := core.InputFrame{Pointer: core.Point{X: 150, Y: 80}}
	released.PointerReleased[core.PointerPrimary] = true
	result, err := runtime.Frame(root, released)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 0 {
		t.Fatalf("outputs = %+v", result.Outputs)
	}
}

func TestListWheelAndScrollButtonUseSameOutput(t *testing.T) {
	items := make([]controls.ListItem, 12)
	for index := range items {
		items[index] = controls.ListItem{Key: string(rune('A' + index)), Label: string(rune('A' + index))}
	}
	list := controls.NewList("root/list", core.Rect{X: 10, Y: 10, W: 100, H: 280}, items, 0)
	signal := core.Signal{Target: list.ID(), Kind: core.ScrollBy, Int: 1}
	button := controls.NewButton("root/down", core.Rect{X: 120, Y: 10, W: 20, H: 20}, theme.Skin{}, controls.Action{Signal: &signal})
	root := layout.NewCanvas("root", core.Rect{W: 200, H: 320}, list, button)

	runtime := &widget.Runtime{}
	wheel := core.InputFrame{Pointer: core.Point{X: 20, Y: 20}, WheelY: -1}
	result, err := runtime.Frame(root, wheel)
	if err != nil {
		t.Fatal(err)
	}
	assertOffsetOutput(t, result.Outputs, list.ID(), 1)

	pressed := core.InputFrame{Pointer: core.Point{X: 125, Y: 15}}
	pressed.PointerPressed[core.PointerPrimary] = true
	if _, err := runtime.Frame(root, pressed); err != nil {
		t.Fatal(err)
	}
	released := core.InputFrame{Pointer: pressed.Pointer}
	released.PointerReleased[core.PointerPrimary] = true
	result, err = runtime.Frame(root, released)
	if err != nil {
		t.Fatal(err)
	}
	assertOffsetOutput(t, result.Outputs, list.ID(), 1)
}

func TestToggleAndRadioGroupEmitControlledChanges(t *testing.T) {
	toggle := controls.NewToggle("root/toggle", core.Rect{W: 40, H: 20}, true, theme.Skin{})
	first := controls.NewRadioOption("root/group/first", "", core.Rect{Y: 30, W: 40, H: 20}, "first", false, theme.Skin{})
	second := controls.NewRadioOption("root/group/second", "", core.Rect{Y: 50, W: 40, H: 20}, "second", true, theme.Skin{})
	group := controls.NewRadioGroup("root/group", core.Rect{Y: 30, W: 40, H: 40}, "first", first, second)
	if !first.Selected || second.Selected {
		t.Fatalf("radio selection: first=%v second=%v", first.Selected, second.Selected)
	}
	root := layout.NewCanvas("root", core.Rect{W: 100, H: 100}, toggle, group)
	runtime := &widget.Runtime{}

	outputs := activate(t, runtime, root, core.Point{X: 1, Y: 1})
	if len(outputs) != 1 || outputs[0].Kind != core.Toggle || outputs[0].Value != core.Bool(false) {
		t.Fatalf("toggle outputs = %+v", outputs)
	}
	outputs = activate(t, runtime, root, core.Point{X: 1, Y: 51})
	if len(outputs) != 1 || outputs[0].Source != group.ID() || outputs[0].Value != core.String("second") {
		t.Fatalf("radio outputs = %+v", outputs)
	}
}

func TestInvisibleSubtreeDoesNotPaintOrCapture(t *testing.T) {
	button := testButton("root/hidden/button", core.Rect{W: 80, H: 30})
	hidden := controls.Show("root/hidden", false, button)
	root := layout.NewCanvas("root", core.Rect{W: 100, H: 100}, hidden)
	result, err := (&widget.Runtime{}).Frame(root, core.InputFrame{Pointer: core.Point{X: 1, Y: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if result.CapturePointer || len(result.Draw.Commands) != 0 {
		t.Fatalf("hidden result = %+v", result)
	}
}

func TestRuntimeRejectsDuplicateIDs(t *testing.T) {
	root := layout.NewCanvas("root", core.Rect{W: 100, H: 100},
		&widget.Base{WidgetID: "root/duplicate"},
		&widget.Base{WidgetID: "root/duplicate"},
	)
	if _, err := (&widget.Runtime{}).Frame(root, core.InputFrame{}); err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestKeyboardFocusTraversalAndActivation(t *testing.T) {
	first := testButton("root/first", core.Rect{W: 80, H: 30})
	second := testButton("root/second", core.Rect{Y: 40, W: 80, H: 30})
	root := layout.NewCanvas("root", core.Rect{W: 100, H: 100}, first, second)
	runtime := &widget.Runtime{}

	result, err := runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyTab: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.CaptureKeys {
		t.Fatal("tab did not focus the first button")
	}
	result, err = runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyEnter: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 1 || result.Outputs[0].Source != first.ID() {
		t.Fatalf("first activation outputs = %+v", result.Outputs)
	}

	_, err = runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyTab: true}})
	if err != nil {
		t.Fatal(err)
	}
	result, err = runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeySpace: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 1 || result.Outputs[0].Source != second.ID() {
		t.Fatalf("second activation outputs = %+v", result.Outputs)
	}
}

func TestEscapeClearsKeyboardFocus(t *testing.T) {
	root := testButton("root/button", core.Rect{W: 80, H: 30})
	runtime := &widget.Runtime{}
	if _, err := runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyTab: true}}); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyEscape: true}})
	if err != nil {
		t.Fatal(err)
	}
	if result.CaptureKeys {
		t.Fatal("escape did not clear focus")
	}
}

func TestFocusedWidgetCanInterceptDefaultKey(t *testing.T) {
	root := &keyCatcher{Base: widget.Base{WidgetID: "root/catcher", Rect: core.Rect{W: 80, H: 30}, Hit: true}}
	runtime := &widget.Runtime{}
	if _, err := runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyTab: true}}); err != nil {
		t.Fatal(err)
	}
	result, err := runtime.Frame(root, core.InputFrame{KeysPressed: map[core.Key]bool{core.KeyEscape: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.CaptureKeys || len(result.Outputs) != 1 || result.Outputs[0].Value != core.String("escape") {
		t.Fatalf("intercepted escape result = %+v", result)
	}
}

type keyCatcher struct {
	widget.Base
}

func (catcher *keyCatcher) Key(context *widget.EventContext, key core.Key) bool {
	if key != core.KeyEscape {
		return false
	}
	context.Emit(core.Output{Source: catcher.ID(), Kind: core.ValueChanged, Value: core.String(string(key))})
	return true
}

func TestDriverInjectsRenderer(t *testing.T) {
	recorder := &headless.Renderer{}
	driver := widget.NewDriver(nil, recorder, nil)
	root := layout.NewCanvas("root", core.Rect{W: 320, H: 200})
	if _, err := driver.Frame(root, core.InputFrame{Viewport: core.Size{W: 320, H: 200}}); err != nil {
		t.Fatal(err)
	}
	if len(recorder.Frames) != 1 || recorder.Frames[0].Viewport.Size != (core.Size{W: 320, H: 200}) {
		t.Fatalf("frames = %+v", recorder.Frames)
	}
}

func testButton(id core.ID, bounds core.Rect) *controls.Button {
	skin := theme.Skin{States: map[core.VisualState]theme.Drawable{
		0:                           theme.Solid{Color: draw.Color{R: 1}},
		core.Hovered:                theme.Solid{Color: draw.Color{R: 2}},
		core.Hovered | core.Pressed: theme.Solid{Color: draw.Color{R: 3}},
	}}
	output := core.Output{Kind: core.Activate}
	return controls.NewButton(id, bounds, skin, controls.Action{Output: &output})
}

func activate(t *testing.T, runtime *widget.Runtime, root widget.Widget, point core.Point) []core.Output {
	t.Helper()
	pressed := core.InputFrame{Pointer: point}
	pressed.PointerPressed[core.PointerPrimary] = true
	if _, err := runtime.Frame(root, pressed); err != nil {
		t.Fatal(err)
	}
	released := core.InputFrame{Pointer: point}
	released.PointerReleased[core.PointerPrimary] = true
	result, err := runtime.Frame(root, released)
	if err != nil {
		t.Fatal(err)
	}
	return result.Outputs
}

func assertOffsetOutput(t *testing.T, outputs []core.Output, source core.ID, offset int) {
	t.Helper()
	if len(outputs) != 1 || outputs[0].Source != source || outputs[0].Kind != core.ValueChanged || outputs[0].Value != core.Int(offset) {
		t.Fatalf("offset outputs = %+v", outputs)
	}
}
