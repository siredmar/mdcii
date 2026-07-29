//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"testing"
)

func TestImageDimension(t *testing.T) {
	for _, test := range []struct {
		value float32
		want  int
	}{{0, 1}, {0.9, 1}, {1, 1}, {10.4, 10}, {10.6, 11}} {
		if got := imageDimension(test.value); got != test.want {
			t.Fatalf("imageDimension(%v) = %d, want %d", test.value, got, test.want)
		}
	}
}

func TestDragDeltaStartsWithoutJumping(t *testing.T) {
	viewport := &gameViewport{}
	if x, y := viewport.dragDelta(100, 50, true); x != 0 || y != 0 {
		t.Fatalf("initial drag delta = (%v,%v)", x, y)
	}
	if x, y := viewport.dragDelta(112, 42, true); x != 12 || y != -8 {
		t.Fatalf("drag delta = (%v,%v), want (12,-8)", x, y)
	}
	viewport.dragDelta(112, 42, false)
	if x, y := viewport.dragDelta(500, 500, true); x != 0 || y != 0 {
		t.Fatalf("restarted drag delta = (%v,%v)", x, y)
	}
}
