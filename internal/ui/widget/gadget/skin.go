package gadget

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type StateFrames map[core.VisualState]int

func ButtonFrames(blueprint Blueprint, hoverOffset int) StateFrames {
	frames := StateFrames{0: 0}
	if hoverOffset == 0 {
		hoverOffset = blueprint.PressOff
	}
	if hoverOffset != 0 {
		frames[core.Hovered] = hoverOffset
	}
	if blueprint.PressOff != 0 {
		frames[core.Hovered|core.Pressed] = blueprint.PressOff
		frames[core.Pressed] = blueprint.PressOff
	}
	return frames
}

func Skin(blueprint Blueprint, frames StateFrames) theme.Skin {
	states := make(map[core.VisualState]theme.Drawable, len(frames))
	for state, offset := range frames {
		states[state] = theme.Sprite{
			Ref: draw.ImageRef{
				Collection: blueprint.Base.Collection,
				Frame:      blueprint.Base.Frame + offset,
			},
		}
	}
	return theme.Skin{States: states}
}
