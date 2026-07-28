package renderer_test

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/menu"
	"github.com/siredmar/mdcii-engine/internal/menu/renderer"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
)

func TestBuildFrameResolvesMenuElements(t *testing.T) {
	assets := &menu.Assets{Gadgets: map[int]menu.Gadget{
		mainmenu.ShipID: {
			ID:       mainmenu.ShipID,
			GFX:      42,
			Position: menu.Point{X: 10, Y: 20},
			Width:    30,
			Height:   40,
		},
	}}
	state := menu.NewState(assets, nil)

	frame := renderer.BuildFrame(state, 1200, 900)

	if frame.Width != 1200 || frame.Height != 900 {
		t.Fatalf("frame size = %dx%d, want 1200x900", frame.Width, frame.Height)
	}
	if len(frame.Elements) != 2 {
		t.Fatalf("element count = %d, want background and ship", len(frame.Elements))
	}
	ship := frame.Elements[1]
	if ship.GadgetID != mainmenu.ShipID || ship.GFX != 42 {
		t.Fatalf("ship element = %+v", ship)
	}
	origin := menu.Origin(frame.Width, frame.Height)
	wantBounds := (menu.Rect{X: origin.X + 10, Y: origin.Y + 20, Width: 30, Height: 40})
	if ship.Bounds != wantBounds {
		t.Fatalf("ship bounds = %+v, want %+v", ship.Bounds, wantBounds)
	}
}
