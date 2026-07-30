package menu

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func TestOriginCentersFixedCanvas(t *testing.T) {
	tests := []struct {
		name     string
		viewport core.Size
		want     core.Point
	}{
		{name: "native", viewport: core.Size{W: 1024, H: 768}, want: core.Point{}},
		{name: "larger", viewport: core.Size{W: 1280, H: 960}, want: core.Point{X: 128, Y: 96}},
		{name: "widescreen", viewport: core.Size{W: 1920, H: 1080}, want: core.Point{X: 448, Y: 156}},
		{name: "smaller", viewport: core.Size{W: 800, H: 600}, want: core.Point{X: -112, Y: -84}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Origin(test.viewport); got != test.want {
				t.Fatalf("origin = %+v, want %+v", got, test.want)
			}
		})
	}
}
