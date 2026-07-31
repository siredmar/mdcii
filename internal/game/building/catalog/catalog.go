package catalog

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/game/building"
	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

type PlacementKind string

const (
	PlacementBuilding PlacementKind = "building"
	PlacementField    PlacementKind = "field"
	PlacementRoad     PlacementKind = "road"
	PlacementBridge   PlacementKind = "bridge"
	PlacementWall     PlacementKind = "wall"
)

type GraphicRef struct {
	AtlasID int
	Frame   int
}

type PlacementRef struct {
	BuildingID model.BuildingID
	Kind       PlacementKind
}

type MaterialCost struct {
	WareID model.Ware
	Amount int
}

type ProgressionRef struct {
	Family      string
	InitialTier string
}

type MenuPosition struct {
	X int
	Y int
}

type BuildingVariant struct {
	Placement PlacementRef
	Graphic   GraphicRef
}

type Building struct {
	ID           BuildingID
	MenuPosition MenuPosition
	Placement    PlacementRef
	Graphic      GraphicRef
	Variants     []BuildingVariant
	Costs        []MaterialCost
	Progression  *ProgressionRef
}

func (b Building) PlacementVariants() []BuildingVariant {
	variants := make([]BuildingVariant, 1, len(b.Variants)+1)
	variants[0] = BuildingVariant{Placement: b.Placement, Graphic: b.Graphic}
	return append(variants, b.Variants...)
}

type Category struct {
	ID        CategoryID
	Width     int
	Height    int
	Buildings []Building
}

type Access struct {
	Visible   bool
	Buildable bool
}

type AccessPolicy interface {
	Access(BuildingID) Access
}

type AllAccessible struct{}

func (AllAccessible) Access(BuildingID) Access {
	return Access{Visible: true, Buildable: true}
}

type Catalog struct {
	Categories Categories
	ordered    []Category
	category   map[CategoryID]Category
	building   map[BuildingID]Building
}

func newCatalog(categories Categories, ordered []Category) Catalog {
	c := Catalog{
		Categories: categories,
		ordered:    append([]Category(nil), ordered...),
		category:   make(map[CategoryID]Category, len(ordered)),
		building:   make(map[BuildingID]Building),
	}
	for _, category := range ordered {
		c.category[category.ID] = category
		for _, building := range category.Buildings {
			c.building[building.ID] = building
		}
	}
	return c
}

func (c Catalog) OrderedCategories() []Category {
	return append([]Category(nil), c.ordered...)
}

func (c Catalog) Category(id CategoryID) (Category, bool) {
	category, ok := c.category[id]
	return category, ok
}

func (c Catalog) Building(id BuildingID) (Building, bool) {
	building, ok := c.building[id]
	return building, ok
}

func (c Catalog) Validate() error {
	if len(c.ordered) != 7 {
		return fmt.Errorf("building catalog has %d categories, want 7", len(c.ordered))
	}
	categories := make(map[CategoryID]struct{}, len(c.ordered))
	buildings := make(map[BuildingID]struct{})
	for _, category := range c.ordered {
		if category.ID == "" {
			return fmt.Errorf("building catalog contains an empty category id")
		}
		if _, exists := categories[category.ID]; exists {
			return fmt.Errorf("building catalog contains duplicate category %q", category.ID)
		}
		categories[category.ID] = struct{}{}
		if category.Width <= 0 || category.Height <= 0 {
			return fmt.Errorf("building category %q has invalid menu grid %dx%d", category.ID, category.Width, category.Height)
		}
		if len(category.Buildings) == 0 {
			return fmt.Errorf("building category %q is empty", category.ID)
		}
		positions := make(map[MenuPosition]BuildingID, len(category.Buildings))
		for _, building := range category.Buildings {
			if building.ID == "" {
				return fmt.Errorf("building category %q contains an empty building id", category.ID)
			}
			if _, exists := buildings[building.ID]; exists {
				return fmt.Errorf("building catalog contains duplicate building %q", building.ID)
			}
			buildings[building.ID] = struct{}{}
			for variantIndex, variant := range building.PlacementVariants() {
				if variant.Graphic.AtlasID <= 0 {
					return fmt.Errorf("building %q variant %d has invalid atlas id %d", building.ID, variantIndex, variant.Graphic.AtlasID)
				}
				if variant.Placement.BuildingID == "" || variant.Placement.Kind == "" {
					return fmt.Errorf("building %q variant %d has incomplete placement metadata", building.ID, variantIndex)
				}
			}
			position := building.MenuPosition
			if position.X < 0 || position.X >= category.Width || position.Y < 0 || position.Y >= category.Height {
				return fmt.Errorf("building %q has menu position (%d,%d) outside category %q grid %dx%d", building.ID, position.X, position.Y, category.ID, category.Width, category.Height)
			}
			if occupant, exists := positions[position]; exists {
				return fmt.Errorf("buildings %q and %q share menu position (%d,%d) in category %q", occupant, building.ID, position.X, position.Y, category.ID)
			}
			positions[position] = building.ID
		}
	}
	return nil
}

func (c Catalog) ValidateBuildingDefinitions(definitions *building.Catalog) error {
	if definitions == nil {
		return fmt.Errorf("game-data building catalog is required")
	}
	for _, category := range c.ordered {
		for _, building := range category.Buildings {
			for variantIndex, variant := range building.PlacementVariants() {
				definition, ok := definitions.Definition(variant.Placement.BuildingID)
				if !ok {
					return fmt.Errorf("building %q variant %d has no registered model definition", building.ID, variantIndex)
				}
				if definition.Width <= 0 || definition.Height <= 0 {
					return fmt.Errorf("building %q variant %d has invalid footprint %dx%d", building.ID, variantIndex, definition.Width, definition.Height)
				}
			}
		}
	}
	return nil
}
