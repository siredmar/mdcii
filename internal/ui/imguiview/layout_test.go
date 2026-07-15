package imguiview

import "testing"

func TestCalculateShellLayout(t *testing.T) {
	layout := CalculateShellLayout(1280, 720, 1)
	assertRect(t, "sidebar", layout.Sidebar, Rect{X: 1020, Width: 260, Height: 678})
	assertRect(t, "game", layout.Game, Rect{Width: 1020, Height: 678})
	assertRect(t, "statusbar", layout.Statusbar, Rect{Y: 678, Width: 1280, Height: 42})
	assertRect(t, "map", layout.Map, Rect{X: 1040, Y: 52, Width: 220, Height: 220})
}

func TestCalculateShellLayoutScalesForHiDPI(t *testing.T) {
	layout := CalculateShellLayout(2560, 1440, 2)
	assertRect(t, "sidebar", layout.Sidebar, Rect{X: 2040, Width: 520, Height: 1356})
	assertRect(t, "game", layout.Game, Rect{Width: 2040, Height: 1356})
	assertRect(t, "statusbar", layout.Statusbar, Rect{Y: 1356, Width: 2560, Height: 84})
	assertRect(t, "map", layout.Map, Rect{X: 2080, Y: 104, Width: 440, Height: 440})
}

func TestNormalizedRectPoint(t *testing.T) {
	rect := Rect{X: 100, Y: 20, Width: 200, Height: 100}
	for _, test := range []struct {
		name         string
		x, y         float32
		wantX, wantY float32
	}{
		{name: "center", x: 200, y: 70, wantX: 0.5, wantY: 0.5},
		{name: "clamp before", x: 50, y: 10},
		{name: "clamp after", x: 350, y: 150, wantX: 1, wantY: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			gotX, gotY := normalizedRectPoint(rect, test.x, test.y)
			if gotX != test.wantX || gotY != test.wantY {
				t.Fatalf("normalized point = (%v,%v), want (%v,%v)", gotX, gotY, test.wantX, test.wantY)
			}
		})
	}
}

func TestCalculateShellLayoutKeepsSmallWindowsUsable(t *testing.T) {
	layout := CalculateShellLayout(480, 320, 1)
	if layout.Game.Width < 320 {
		t.Fatalf("game width = %v, want at least 320", layout.Game.Width)
	}
	if layout.Game.Height <= 0 || layout.Map.Width <= 0 {
		t.Fatalf("invalid small-window layout: %+v", layout)
	}
}

func assertRect(t *testing.T, name string, got, want Rect) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %+v, want %+v", name, got, want)
	}
}
