package theme

import "github.com/siredmar/mdcii-engine/internal/ui/core"

type Skin struct {
	States map[core.VisualState]Drawable
}

func (skin Skin) Resolve(state core.VisualState) Drawable {
	if len(skin.States) == 0 {
		return nil
	}
	candidates := []core.VisualState{
		state,
		state &^ core.Focused,
		state &^ core.Pressed,
		state &^ (core.Focused | core.Pressed),
		state &^ core.Hovered,
		state & (core.Disabled | core.Checked | core.Selected),
		state & (core.Checked | core.Selected),
		0,
	}
	seen := make(map[core.VisualState]struct{}, len(candidates))
	for _, candidate := range candidates {
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		if drawable, ok := skin.States[candidate]; ok {
			return drawable
		}
	}
	return nil
}
