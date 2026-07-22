package imgui

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
)

func TestViewportContainsPointUsesCurrentBounds(t *testing.T) {
	state := State{
		ImagePos:        imgui.Vec2{X: 100, Y: 50},
		ImageSize:       imgui.Vec2{X: 500, Y: 250},
		Hovered:         false,
		ControlsHovered: true,
	}

	if !state.ViewportContainsPoint(350, 175) {
		t.Fatal("point inside viewport was rejected by stale hover state")
	}
	if state.ViewportContainsPoint(50, 175) {
		t.Fatal("point outside viewport was accepted")
	}
}

func TestViewportContainsPointFallsBackToHoverWithoutBounds(t *testing.T) {
	if !(State{Hovered: true}).ViewportContainsPoint(0, 0) {
		t.Fatal("hovered viewport without bounds was rejected")
	}
	if (State{Hovered: true, ControlsHovered: true}).ViewportContainsPoint(0, 0) {
		t.Fatal("hovered shell control without bounds was accepted as viewport")
	}
}
