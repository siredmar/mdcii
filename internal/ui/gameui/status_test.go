package gameui

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
)

func TestBuildStatusPanelEmitsSharedText(t *testing.T) {
	var ctx immediate.Context
	ctx.BeginFrame(immediate.InputFrame{})
	BuildStatusPanel(&ctx, StatusPanel{
		Rect:          immediate.Rect{X: 8, Y: 8, W: 240, H: 80},
		Title:         "mdcii-raylib",
		Mode:          "Build: House",
		Population:    42,
		TileX:         12,
		TileY:         34,
		Zoom:          1.25,
		ViewRotation:  2,
		BuildRotation: 3,
	})
	draw := ctx.EndFrame()

	if len(draw.Rects) != 1 {
		t.Fatalf("rect count = %d, want 1", len(draw.Rects))
	}
	want := []string{
		"mdcii-raylib",
		"Mode: Build: House",
		"Pop: 42  Tile: 12,34",
		"Zoom: 1.25x  View: 2  Build: 3",
	}
	if len(draw.Text) != len(want) {
		t.Fatalf("text count = %d, want %d", len(draw.Text), len(want))
	}
	for i := range want {
		if draw.Text[i].Text != want[i] {
			t.Fatalf("text[%d] = %q, want %q", i, draw.Text[i].Text, want[i])
		}
	}
}

func TestBuildStatusPanelCapturesMouse(t *testing.T) {
	var ctx immediate.Context
	ctx.BeginFrame(immediate.InputFrame{MouseX: 10, MouseY: 10})
	BuildStatusPanel(&ctx, StatusPanel{
		Rect: immediate.Rect{X: 8, Y: 8, W: 240, H: 80},
		Mode: "Normal",
	})
	_ = ctx.EndFrame()

	if !ctx.WantCaptureMouse() {
		t.Fatalf("status panel did not capture mouse")
	}
}

func TestBuildStatusPanelUsesDefaultRect(t *testing.T) {
	var ctx immediate.Context
	ctx.BeginFrame(immediate.InputFrame{})
	BuildStatusPanel(&ctx, StatusPanel{Mode: "Normal"})
	draw := ctx.EndFrame()

	if len(draw.Rects) != 1 {
		t.Fatalf("rect count = %d, want 1", len(draw.Rects))
	}
	if draw.Rects[0].Rect != StatusPanelRect() {
		t.Fatalf("rect = %#v, want %#v", draw.Rects[0].Rect, StatusPanelRect())
	}
}

func TestBuildFrameReturnsDrawDataAndCapture(t *testing.T) {
	draw, capture := BuildFrame(immediate.InputFrame{MouseX: 10, MouseY: 10}, Frame{
		Status: StatusPanel{Mode: "Normal"},
	})

	if len(draw.Rects) != 1 {
		t.Fatalf("rect count = %d, want 1", len(draw.Rects))
	}
	if !capture {
		t.Fatalf("frame did not capture mouse")
	}
}
