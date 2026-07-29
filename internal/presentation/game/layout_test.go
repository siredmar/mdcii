package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func TestCalculateShellLayout(t *testing.T) {
	layout := CalculateShellLayout(1280, 720, 1)
	if layout.Game != (core.Rect{W: 1020, H: 678}) {
		t.Fatalf("game = %#v", layout.Game)
	}
	if layout.Sidebar != (core.Rect{X: 1020, W: 260, H: 678}) {
		t.Fatalf("sidebar = %#v", layout.Sidebar)
	}
	if layout.Statusbar != (core.Rect{Y: 678, W: 1280, H: 42}) {
		t.Fatalf("statusbar = %#v", layout.Statusbar)
	}
}

func TestCalculateShellLayoutKeepsSmallWindowsUsable(t *testing.T) {
	layout := CalculateShellLayout(480, 320, 1)
	if layout.Game.W < 320 || layout.Game.H < 1 || layout.Map.Empty() {
		t.Fatalf("layout = %#v", layout)
	}
}
