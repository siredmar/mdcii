package gadget

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type Builder struct {
	Catalog Catalog
	Prefix  core.ID
	Offset  core.Point
}

func (builder Builder) Image(gadgetID int) (*controls.Image, error) {
	return builder.ImageFrame(gadgetID, 0)
}

func (builder Builder) ImageFrame(gadgetID, frameOffset int) (*controls.Image, error) {
	blueprint, ok := builder.Catalog.Lookup(gadgetID)
	if !ok {
		return nil, fmt.Errorf("gadget %d not found", gadgetID)
	}
	return &controls.Image{
		Base: controlsBase(builder.Prefix, blueprint, builder.Offset, false),
		Drawable: theme.Sprite{Ref: draw.ImageRef{
			Collection: blueprint.Base.Collection,
			Frame:      blueprint.Base.Frame + frameOffset,
		}},
	}, nil
}

func (builder Builder) Button(gadgetID int, frames StateFrames, action controls.Action) (*controls.Button, error) {
	blueprint, ok := builder.Catalog.Lookup(gadgetID)
	if !ok {
		return nil, fmt.Errorf("gadget %d not found", gadgetID)
	}
	return controls.NewButton(
		gadgetIDFor(builder.Prefix, gadgetID),
		offsetBounds(blueprint.Bounds, builder.Offset),
		Skin(blueprint, frames),
		action,
	), nil
}

func controlsBase(prefix core.ID, blueprint Blueprint, offset core.Point, hit bool) widget.Base {
	return widget.Base{
		WidgetID: gadgetIDFor(prefix, blueprint.GadgetID),
		Rect:     offsetBounds(blueprint.Bounds, offset),
		Hit:      hit,
	}
}

func offsetBounds(bounds core.Rect, offset core.Point) core.Rect {
	bounds.X += offset.X
	bounds.Y += offset.Y
	return bounds
}

func gadgetIDFor(prefix core.ID, gadgetID int) core.ID {
	return prefix.Child(fmt.Sprintf("gadget-%d", gadgetID))
}
