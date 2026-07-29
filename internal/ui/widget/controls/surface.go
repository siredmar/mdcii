package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

// Surface is a drawable pointer target for viewports, minimaps, and other
// coordinate-bearing controls.
type Surface struct {
	widget.Base
	Drawable  theme.Drawable
	Action    *core.Output
	Normalize bool
}

func NewSurface(id core.ID, bounds core.Rect, drawable theme.Drawable) *Surface {
	return &Surface{
		Base:     widget.Base{WidgetID: id, Rect: bounds, Hit: true},
		Drawable: drawable,
	}
}

func (surface *Surface) Paint(context widget.PaintContext) {
	if surface.Drawable != nil {
		surface.Drawable.Paint(context.Draw, surface.Bounds())
	}
}

func (*Surface) Focusable() bool { return false }

func (surface *Surface) Pointer(context *widget.EventContext, event core.Event) bool {
	if event.Kind != core.EventPointerUp || event.Button != core.PointerPrimary || surface.Action == nil {
		return true
	}
	bounds := surface.Bounds()
	if !bounds.Contains(event.Pointer) {
		return true
	}
	point := event.LocalPointer
	if surface.Normalize && bounds.W > 0 && bounds.H > 0 {
		point.X /= bounds.W
		point.Y /= bounds.H
	}
	output := *surface.Action
	if output.Source == "" {
		output.Source = surface.ID()
	}
	output.Value = core.Position(point)
	context.Emit(output)
	return true
}
