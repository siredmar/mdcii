package theme

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

func TestSkinUsesCheckedFallbackBeforeNormal(t *testing.T) {
	normal := Solid{Color: draw.Color{R: 1}}
	checked := Solid{Color: draw.Color{R: 2}}
	skin := Skin{States: map[core.VisualState]Drawable{0: normal, core.Checked: checked}}

	got := skin.Resolve(core.Checked | core.Hovered | core.Pressed)
	if got != checked {
		t.Fatalf("drawable = %#v, want checked", got)
	}
}
