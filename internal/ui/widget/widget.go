package widget

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Widget interface {
	ID() core.ID
	Bounds() core.Rect
	SetBounds(core.Rect)
	Visible() bool
	Enabled() bool
	HitTest() bool
	Children() []Widget
	Paint(PaintContext)
}

type Base struct {
	WidgetID core.ID
	Rect     core.Rect
	Hidden   bool
	Disabled bool
	Hit      bool
}

func (base *Base) ID() core.ID              { return base.WidgetID }
func (base *Base) Bounds() core.Rect        { return base.Rect }
func (base *Base) SetBounds(rect core.Rect) { base.Rect = rect }
func (base *Base) Visible() bool            { return !base.Hidden }
func (base *Base) Enabled() bool            { return !base.Disabled }
func (base *Base) HitTest() bool            { return base.Hit }
func (base *Base) Children() []Widget       { return nil }
func (base *Base) Paint(PaintContext)       {}

type PaintContext struct {
	Draw  *draw.List
	State core.VisualState
}

type EventContext struct {
	outputs []core.Output
	signals []core.Signal
}

func (context *EventContext) Emit(output core.Output) {
	context.outputs = append(context.outputs, output)
}

func (context *EventContext) Signal(signal core.Signal) {
	context.signals = append(context.signals, signal)
}

type Activator interface {
	Activate(*EventContext)
}

// Focusable can opt a widget into or out of keyboard focus. Widgets that do
// not implement it are focusable when they activate or handle keys.
type Focusable interface {
	Focusable() bool
}

// PointerHandler receives pointer events targeted at this widget. Returning
// true stops the event from bubbling to ancestors.
type PointerHandler interface {
	Pointer(*EventContext, core.Event) bool
}

type WheelHandler interface {
	Wheel(*EventContext, float64) bool
}

// KeyHandler handles a key while this widget or one of its descendants has
// focus. Returning true stops the event from bubbling to its parent.
type KeyHandler interface {
	Key(*EventContext, core.Key) bool
}

type SignalHandler interface {
	Signal(*EventContext, core.Signal) bool
}

type VisualStateProvider interface {
	VisualState() core.VisualState
}

type Clipper interface {
	ClipChildren() bool
}
