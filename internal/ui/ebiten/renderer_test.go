//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	immediate "github.com/siredmar/mdcii-engine/internal/ui"
)

func TestDrawAcceptsNilTarget(t *testing.T) {
	New().Draw(nil, immediate.DrawData{
		Rects: []immediate.ColoredRect{{
			Rect:  immediate.Rect{X: 1, Y: 2, W: 3, H: 4},
			Color: immediate.Color{R: 1, G: 2, B: 3, A: 4},
		}},
		Text: []immediate.TextRun{{X: 5, Y: 6, Text: "ignored"}},
	})
}

func TestDrawAcceptsImmediateDrawData(t *testing.T) {
	target := ebiten.NewImage(64, 32)
	New().Draw(target, immediate.DrawData{
		Rects: []immediate.ColoredRect{{
			Rect:  immediate.Rect{X: 1, Y: 2, W: 20, H: 10},
			Color: immediate.Color{R: 0x10, G: 0x20, B: 0x30, A: 0xFF},
		}},
		Text: []immediate.TextRun{{X: 4, Y: 5, Text: "status"}},
	})
}

func TestEbitenColor(t *testing.T) {
	got := ebitenColor(immediate.Color{R: 1, G: 2, B: 3, A: 4})
	if got.R != 1 || got.G != 2 || got.B != 3 || got.A != 4 {
		t.Fatalf("color = %#v", got)
	}
}

func TestInputFrameCarriesFrameMetadata(t *testing.T) {
	frame := InputFrame(320, 200, 1.0/60.0)
	if frame.ScreenW != 320 || frame.ScreenH != 200 {
		t.Fatalf("screen size = %dx%d", frame.ScreenW, frame.ScreenH)
	}
	if frame.DeltaSeconds != 1.0/60.0 {
		t.Fatalf("delta = %v", frame.DeltaSeconds)
	}
}
