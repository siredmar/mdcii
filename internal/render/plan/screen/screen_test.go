package screen

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/render"
)

func TestWorldToScreenUsesTopLeftCameraOrigin(t *testing.T) {
	camera := render.Camera{X: 100, Y: 40, Zoom: 2}
	x, y := WorldToScreen(camera, 140, 70)
	if x != 80 || y != 60 {
		t.Fatalf("screen point = (%v,%v), want (80,60)", x, y)
	}
}

func TestRectVisibleIncludesTouchingEdges(t *testing.T) {
	tests := []struct {
		name           string
		x, y, width, h float64
		want           bool
	}{
		{name: "inside", x: 10, y: 20, width: 30, h: 40, want: true},
		{name: "touch left", x: -20, y: 10, width: 20, h: 10, want: true},
		{name: "left of viewport", x: -21, y: 10, width: 20, h: 10, want: false},
		{name: "touch bottom", x: 10, y: 100, width: 10, h: 0, want: true},
		{name: "below viewport", x: 10, y: 101, width: 10, h: 10, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := RectVisible(test.x, test.y, test.width, test.h, 200, 100); got != test.want {
				t.Fatalf("RectVisible() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestBuildingAnchorMatchesBackendFormula(t *testing.T) {
	camera := render.Camera{X: -20, Y: 10, Zoom: 1.5, TileWidth: 64, TileHeight: 32}
	item := render.DrawItem{TileVX: 3, TileVY: 2, DrawOffsetY: 4}
	x, y := BuildingAnchor(item, 7, 11, camera)
	// Tile (3,2) projects to (32,80). Apply pivot/tile anchor and camera:
	// x=(32-(7+32)-(-20))*1.5=19.5, y=(80-11+4-10)*1.5=94.5.
	if x != 19.5 || y != 94.5 {
		t.Fatalf("building anchor = (%v,%v), want (19.5,94.5)", x, y)
	}
}

func TestTileDiamondReturnsRotatedScreenVertices(t *testing.T) {
	camera := render.Camera{
		X: 16, Y: 8, Zoom: 2, Rotation: 1,
		TileWidth: 64, TileHeight: 32,
	}
	got := TileDiamond(1, 2, 5, 4, camera)
	// Inverse view rotation maps map tile (1,2) to view tile (2,3), whose apex
	// is (-32,80), then camera projection yields (-96,144).
	want := [4]Point{
		{X: -96, Y: 144},
		{X: -32, Y: 176},
		{X: -96, Y: 208},
		{X: -160, Y: 176},
	}
	if got != want {
		t.Fatalf("diamond = %#v, want %#v", got, want)
	}
}

func TestMultiplyRGBACombinesEveryChannel(t *testing.T) {
	got := MultiplyRGBA(
		RGBA{R: 100, G: 150, B: 200, A: 255},
		RGBA{R: 255, G: 128, B: 64, A: 128},
	)
	want := RGBA{R: 100, G: 75, B: 50, A: 128}
	if got != want {
		t.Fatalf("multiplied color = %+v, want %+v", got, want)
	}
}

func TestShadeRGBAPreservesAlphaAndClamps(t *testing.T) {
	if got, want := ShadeRGBA(RGBA{R: 100, G: 150, B: 200, A: 128}, 0.55), (RGBA{R: 55, G: 82, B: 110, A: 128}); got != want {
		t.Fatalf("shaded color = %+v, want %+v", got, want)
	}
	if got := ShadeRGBA(RGBA{R: 200, G: 1, B: 0, A: 64}, 2); got != (RGBA{R: 255, G: 2, B: 0, A: 64}) {
		t.Fatalf("bright color = %+v", got)
	}
	if got := ShadeRGBA(RGBA{R: 200, G: 1, B: 0, A: 64}, -1); got != (RGBA{A: 64}) {
		t.Fatalf("negative-scale color = %+v", got)
	}
}

func TestDrawItemRGBAAppliesTintBeforeShadow(t *testing.T) {
	got := DrawItemRGBA(
		RGBA{R: 255, G: 255, B: 255, A: 255},
		render.DrawItem{
			TintR: 128, TintG: 200, TintB: 64, TintA: 192,
			Shadowed: true,
		},
	)
	want := RGBA{R: 70, G: 110, B: 35, A: 192}
	if got != want {
		t.Fatalf("draw item color = %+v, want %+v", got, want)
	}
}
