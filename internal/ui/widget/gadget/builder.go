package gadget

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type Builder struct {
	Catalog Catalog
	Prefix  core.ID
}

func (builder Builder) Image(gadgetID int) (*controls.Image, error) {
	blueprint, ok := builder.Catalog.Lookup(gadgetID)
	if !ok {
		return nil, fmt.Errorf("gadget %d not found", gadgetID)
	}
	return &controls.Image{
		Base:     controlsBase(builder.Prefix, blueprint, false),
		Drawable: theme.Sprite{Ref: blueprint.Base},
	}, nil
}

func (builder Builder) Button(gadgetID int, frames StateFrames, action controls.Action) (*controls.Button, error) {
	blueprint, ok := builder.Catalog.Lookup(gadgetID)
	if !ok {
		return nil, fmt.Errorf("gadget %d not found", gadgetID)
	}
	return controls.NewButton(gadgetIDFor(builder.Prefix, gadgetID), blueprint.Bounds, Skin(blueprint, frames), action), nil
}

func controlsBase(prefix core.ID, blueprint Blueprint, hit bool) widget.Base {
	return widget.Base{
		WidgetID: gadgetIDFor(prefix, blueprint.GadgetID),
		Rect:     blueprint.Bounds,
		Hit:      hit,
	}
}

func gadgetIDFor(prefix core.ID, gadgetID int) core.ID {
	return prefix.Child(fmt.Sprintf("gadget-%d", gadgetID))
}
