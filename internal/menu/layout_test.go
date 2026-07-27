package menu

import "testing"

func TestOriginCentersFixedCanvas(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		want          Point
	}{
		{name: "native", width: 1024, height: 768, want: Point{}},
		{name: "larger", width: 1280, height: 960, want: Point{X: 128, Y: 96}},
		{name: "widescreen", width: 1920, height: 1080, want: Point{X: 448, Y: 156}},
		{name: "smaller", width: 800, height: 600, want: Point{X: -112, Y: -84}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Origin(test.width, test.height); got != test.want {
				t.Fatalf("Origin(%d, %d) = %+v, want %+v", test.width, test.height, got, test.want)
			}
		})
	}
}

func TestRectContainsUsesHalfOpenBounds(t *testing.T) {
	rect := Rect{X: 10, Y: 20, Width: 30, Height: 40}
	for _, point := range []Point{{X: 10, Y: 20}, {X: 39, Y: 59}} {
		if !rect.Contains(point.X, point.Y) {
			t.Fatalf("expected %+v inside %+v", point, rect)
		}
	}
	for _, point := range []Point{{X: 9, Y: 20}, {X: 40, Y: 20}, {X: 10, Y: 60}} {
		if rect.Contains(point.X, point.Y) {
			t.Fatalf("expected %+v outside %+v", point, rect)
		}
	}
}
