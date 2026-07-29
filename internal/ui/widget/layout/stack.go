package layout

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
)

type Axis int

const (
	Horizontal Axis = iota
	Vertical
)

type Stack struct {
	widget.Base
	Axis       Axis
	Gap        float64
	Padding    core.Insets
	ChildNodes []widget.Widget
}

func NewStack(id core.ID, bounds core.Rect, axis Axis, children ...widget.Widget) *Stack {
	stack := &Stack{Base: widget.Base{WidgetID: id, Rect: bounds}, Axis: axis, ChildNodes: children}
	stack.layout()
	return stack
}

func (stack *Stack) SetBounds(bounds core.Rect) {
	stack.Base.SetBounds(bounds)
	stack.layout()
}

func (stack *Stack) Children() []widget.Widget { return stack.ChildNodes }

func (stack *Stack) layout() {
	content := stack.Padding.Shrink(stack.Bounds())
	if len(stack.ChildNodes) == 0 {
		return
	}
	if stack.Axis == Horizontal {
		width := max(0, (content.W-stack.Gap*float64(len(stack.ChildNodes)-1))/float64(len(stack.ChildNodes)))
		for index, child := range stack.ChildNodes {
			child.SetBounds(core.Rect{X: content.X + float64(index)*(width+stack.Gap), Y: content.Y, W: width, H: content.H})
		}
		return
	}
	height := max(0, (content.H-stack.Gap*float64(len(stack.ChildNodes)-1))/float64(len(stack.ChildNodes)))
	for index, child := range stack.ChildNodes {
		child.SetBounds(core.Rect{X: content.X, Y: content.Y + float64(index)*(height+stack.Gap), W: content.W, H: height})
	}
}
