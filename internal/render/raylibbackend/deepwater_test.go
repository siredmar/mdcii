//go:build rgfw

package raylibbackend

import "testing"

func TestRaylibViewportOriginMatchesProjection(t *testing.T) {
	for _, test := range []struct {
		name       string
		camera     float64
		zoom       float64
		screenSize int
	}{
		{name: "native", camera: 100, zoom: 1, screenSize: 1280},
		{name: "zoomed in", camera: -40, zoom: 2, screenSize: 1280},
		{name: "zoomed out", camera: 80, zoom: 0.5, screenSize: 720},
	} {
		t.Run(test.name, func(t *testing.T) {
			origin := raylibViewportOrigin(test.camera, test.zoom, test.screenSize)
			if screen := raylibScreen(origin, test.camera, test.zoom, test.screenSize); screen != 0 {
				t.Fatalf("viewport origin projects to %v, want 0", screen)
			}
		})
	}
}
