//go:build raylib

package raylib

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/siredmar/mdcii-engine/internal/render"
)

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

func TestRaylibScreenUsesTopLeftCameraOrigin(t *testing.T) {
	if got := raylibScreen(140, 100, 2, 1280); got != 80 {
		t.Fatalf("raylibScreen() = %v, want 80", got)
	}
}

func TestDrawItemTintCombinesWithBaseColor(t *testing.T) {
	got := drawItemTint(
		rl.NewColor(100, 150, 200, 255),
		&render.DrawItem{TintR: 255, TintG: 128, TintB: 64, TintA: 128},
	)
	if got.R != 100 || got.G != 75 || got.B != 50 || got.A != 128 {
		t.Fatalf("drawItemTint() = %+v", got)
	}
}
