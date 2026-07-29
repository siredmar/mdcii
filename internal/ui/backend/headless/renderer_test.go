package headless

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

func TestRendererRecordsIndependentFrame(t *testing.T) {
	list := draw.List{Commands: []draw.Command{draw.FillRect{}}}
	renderer := &Renderer{}
	if err := renderer.Render(draw.Viewport{Size: core.Size{W: 320, H: 200}}, list, nil); err != nil {
		t.Fatal(err)
	}
	list.Commands[0] = draw.PopClip{}
	if _, ok := renderer.Frames[0].List.Commands[0].(draw.FillRect); !ok {
		t.Fatalf("recorded command = %T", renderer.Frames[0].List.Commands[0])
	}
}
