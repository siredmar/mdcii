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
