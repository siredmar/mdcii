package renderer

import "github.com/siredmar/mdcii-engine/internal/menu"

// Frame describes a fully resolved menu view without depending on a graphics backend.
type Frame struct {
	Width    int
	Height   int
	Elements []menu.Element
}

func BuildFrame(state *menu.State, width, height int) Frame {
	frame := Frame{Width: width, Height: height}
	if state != nil {
		frame.Elements = state.View(width, height)
	}
	return frame
}
