package gadget

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/cod/basegad"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Flags struct {
	NoSelection bool
}

type Blueprint struct {
	GadgetID int
	Bounds   core.Rect
	Base     draw.ImageRef
	PressOff int
	Flags    Flags
}

func BlueprintFrom(source basegad.BaseGadGadget, collection string) Blueprint {
	return Blueprint{
		GadgetID: source.Id,
		Bounds: core.Rect{
			X: float64(source.Pos.X),
			Y: float64(source.Pos.Y),
			W: float64(source.Size.W),
			H: float64(source.Size.H),
		},
		Base:     draw.ImageRef{Collection: collection, Frame: source.Gfxnr},
		PressOff: source.Pressoff,
		Flags:    Flags{NoSelection: source.Noselflg != 0},
	}
}

type Catalog struct {
	blueprints map[int]Blueprint
}

func NewCatalog(source *basegad.Basegad, collection string) Catalog {
	blueprints := make(map[int]Blueprint)
	if source != nil {
		for _, entry := range source.GetGadgets() {
			if entry != nil {
				blueprints[entry.Id] = BlueprintFrom(*entry, collection)
			}
		}
	}
	return Catalog{blueprints: blueprints}
}

func NewCatalogFromBlueprints(blueprints ...Blueprint) Catalog {
	result := Catalog{blueprints: make(map[int]Blueprint, len(blueprints))}
	for _, blueprint := range blueprints {
		result.blueprints[blueprint.GadgetID] = blueprint
	}
	return result
}

func (catalog Catalog) Lookup(id int) (Blueprint, bool) {
	blueprint, ok := catalog.blueprints[id]
	return blueprint, ok
}
