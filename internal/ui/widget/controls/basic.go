package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type Image struct {
	widget.Base
	Drawable theme.Drawable
}

func (image *Image) Paint(context widget.PaintContext) {
	if image.Drawable != nil {
		image.Drawable.Paint(context.Draw, image.Bounds())
	}
}

type Text struct {
	widget.Base
	Value string
	Style TextStyle
}

func (text *Text) Paint(context widget.PaintContext) {
	text.Style.paint(context.Draw, text.Bounds(), text.Value)
}

type Panel struct {
	widget.Base
	Background theme.Drawable
	ChildNodes []widget.Widget
	Clip       bool
}

func (panel *Panel) Children() []widget.Widget { return panel.ChildNodes }
func (panel *Panel) ClipChildren() bool        { return panel.Clip }

func (panel *Panel) Paint(context widget.PaintContext) {
	if panel.Background != nil {
		panel.Background.Paint(context.Draw, panel.Bounds())
	}
}

func NewPanel(id core.ID, bounds core.Rect, children ...widget.Widget) *Panel {
	return &Panel{
		Base:       widget.Base{WidgetID: id, Rect: bounds},
		ChildNodes: children,
	}
}

type Visible struct {
	widget.Base
	Child widget.Widget
}

func Show(id core.ID, visible bool, child widget.Widget) *Visible {
	container := &Visible{Base: widget.Base{WidgetID: id, Hidden: !visible}, Child: child}
	if child != nil {
		container.Rect = child.Bounds()
	}
	return container
}

func (visible *Visible) Children() []widget.Widget {
	if visible.Child == nil {
		return nil
	}
	return []widget.Widget{visible.Child}
}
