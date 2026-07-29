package layout

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
)

func TestGridPlacesChildrenInCells(t *testing.T) {
	first := &widget.Base{WidgetID: "first"}
	second := &widget.Base{WidgetID: "second"}
	grid := NewGrid("grid", core.Rect{W: 210, H: 100}, 2, first, second)
	grid.GapX = 10
	grid.layout()

	if first.Bounds() != (core.Rect{W: 100, H: 100}) {
		t.Fatalf("first bounds = %+v", first.Bounds())
	}
	if second.Bounds() != (core.Rect{X: 110, W: 100, H: 100}) {
		t.Fatalf("second bounds = %+v", second.Bounds())
	}
}

func TestViewportClipsChildren(t *testing.T) {
	viewport := NewViewport("viewport", core.Rect{W: 10, H: 10})
	if !viewport.ClipChildren() || !viewport.HitTest() {
		t.Fatalf("viewport = %+v", viewport)
	}
}
