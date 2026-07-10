package immediate

import "testing"

func TestPanelTextAndButtonEmitDrawData(t *testing.T) {
	var ctx Context
	ctx.BeginFrame(InputFrame{})
	ctx.Panel("status", Rect{X: 8, Y: 8, W: 180, H: 80})
	ctx.Text("Population: 10")
	clicked := ctx.Button("build-house", "House")
	ctx.EndPanel()
	draw := ctx.EndFrame()

	if clicked {
		t.Fatalf("button clicked without mouse press")
	}
	if len(draw.Rects) != 2 {
		t.Fatalf("rect count = %d, want 2", len(draw.Rects))
	}
	if len(draw.Text) != 2 {
		t.Fatalf("text count = %d, want 2", len(draw.Text))
	}
	if draw.Text[0].Text != "Population: 10" || draw.Text[1].Text != "House" {
		t.Fatalf("unexpected text runs: %#v", draw.Text)
	}
}

func TestPanelCapturesMouse(t *testing.T) {
	var ctx Context
	ctx.BeginFrame(InputFrame{MouseX: 20, MouseY: 20})
	ctx.Panel("status", Rect{X: 8, Y: 8, W: 180, H: 80})
	ctx.EndPanel()
	_ = ctx.EndFrame()

	if !ctx.WantCaptureMouse() {
		t.Fatalf("panel did not capture mouse")
	}
}

func TestButtonClick(t *testing.T) {
	var ctx Context
	input := InputFrame{MouseX: 20, MouseY: 20}
	input.MousePressed[MouseButtonLeft] = true
	ctx.BeginFrame(input)
	ctx.Panel("status", Rect{X: 8, Y: 8, W: 180, H: 80})
	clicked := ctx.Button("build-house", "House")
	ctx.EndPanel()
	_ = ctx.EndFrame()

	if !clicked {
		t.Fatalf("button did not report click")
	}
	if !ctx.WantCaptureMouse() {
		t.Fatalf("button did not capture mouse")
	}
}
