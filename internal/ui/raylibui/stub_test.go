//go:build !raylib

package raylibui

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
)

func TestStubDrawAcceptsImmediateDrawData(t *testing.T) {
	New().Draw(immediate.DrawData{
		Rects: []immediate.ColoredRect{{
			Rect:  immediate.Rect{X: 1, Y: 2, W: 3, H: 4},
			Color: immediate.Color{R: 0x10, G: 0x20, B: 0x30, A: 0xFF},
		}},
		Text: []immediate.TextRun{{X: 5, Y: 6, Text: "status"}},
	})
}

func TestStubInputFrameCarriesFrameMetadata(t *testing.T) {
	frame := InputFrame(320, 200, 1.0/60.0)
	if frame.ScreenW != 320 || frame.ScreenH != 200 {
		t.Fatalf("screen size = %dx%d", frame.ScreenW, frame.ScreenH)
	}
	if frame.DeltaSeconds != 1.0/60.0 {
		t.Fatalf("delta = %v", frame.DeltaSeconds)
	}
}
