package layout

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
)

type Canvas struct {
	widget.Base
	ChildNodes []widget.Widget
}

func NewCanvas(id core.ID, bounds core.Rect, children ...widget.Widget) *Canvas {
	return &Canvas{Base: widget.Base{WidgetID: id, Rect: bounds}, ChildNodes: children}
}

func (canvas *Canvas) Children() []widget.Widget { return canvas.ChildNodes }

type Overlay struct {
	widget.Base
	ChildNodes []widget.Widget
	Fill       bool
}

func NewOverlay(id core.ID, bounds core.Rect, children ...widget.Widget) *Overlay {
	overlay := &Overlay{Base: widget.Base{WidgetID: id, Rect: bounds}, ChildNodes: children}
	overlay.layout()
	return overlay
}

func (overlay *Overlay) SetBounds(bounds core.Rect) {
	overlay.Base.SetBounds(bounds)
	overlay.layout()
}

func (overlay *Overlay) Children() []widget.Widget { return overlay.ChildNodes }

func (overlay *Overlay) layout() {
	if !overlay.Fill {
		return
	}
	for _, child := range overlay.ChildNodes {
		child.SetBounds(overlay.Bounds())
	}
}

type Viewport struct {
	widget.Base
	ChildNodes []widget.Widget
}

func NewViewport(id core.ID, bounds core.Rect, children ...widget.Widget) *Viewport {
	return &Viewport{Base: widget.Base{WidgetID: id, Rect: bounds, Hit: true}, ChildNodes: children}
}

func (viewport *Viewport) Children() []widget.Widget { return viewport.ChildNodes }
func (viewport *Viewport) ClipChildren() bool        { return true }
