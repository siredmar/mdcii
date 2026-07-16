//go:build !raylib && !headless

package ebiten

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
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

func TestViewportPointMapsShellImageToRenderPixels(t *testing.T) {
	viewport := imguiview.State{
		ImagePos:  imgui.NewVec2(100, 50),
		ImageSize: imgui.NewVec2(500, 250),
	}
	x, y := viewportPoint(350, 175, viewport, 1000, 500)
	if x != 500 || y != 250 {
		t.Fatalf("viewportPoint() = (%v,%v), want (500,250)", x, y)
	}
}
