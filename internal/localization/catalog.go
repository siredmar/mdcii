package localization

import (
	"fmt"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
)

type Entry struct {
	Kind string `yaml:"kind"`
	Text string `yaml:"text"`
}

type CommonTexts struct {
	Actions map[string]Entry `yaml:"actions"`
}

type MainMenuTexts struct {
	Entry   `yaml:",inline"`
	Actions map[string]Entry `yaml:"actions"`
}

type CategoryTexts struct {
	Entry    `yaml:",inline"`
	Building map[buildingcatalog.BuildingID]Entry `yaml:"building"`
}

type BuildMenuTexts struct {
	Entry    `yaml:",inline"`
	Actions  map[string]Entry                             `yaml:"actions"`
	Category map[buildingcatalog.CategoryID]CategoryTexts `yaml:"category"`
}

type MenuTexts struct {
	Main  MainMenuTexts  `yaml:"main"`
	Build BuildMenuTexts `yaml:"build"`
}

type StatusTexts struct {
	Ready      Entry `yaml:"ready"`
	Treasury   Entry `yaml:"treasury"`
	Population Entry `yaml:"population"`
	Zoom       Entry `yaml:"zoom"`
}

type Catalog struct {
	Language Entry       `yaml:"language"`
	Common   CommonTexts `yaml:"common"`
	Menus    MenuTexts   `yaml:"menus"`
	Status   StatusTexts `yaml:"status"`
}

func (c Catalog) Category(id buildingcatalog.CategoryID) (CategoryTexts, bool) {
	category, ok := c.Menus.Build.Category[id]
	return category, ok
}

func (c Catalog) Building(categoryID buildingcatalog.CategoryID, buildingID buildingcatalog.BuildingID) (Entry, bool) {
	category, ok := c.Category(categoryID)
	if !ok {
		return Entry{}, false
	}
	entry, ok := category.Building[buildingID]
	return entry, ok
}

func (c Catalog) Validate(buildings buildingcatalog.Catalog) error {
	if err := validateEntry("language", c.Language.Kind, c.Language); err != nil {
		return err
	}
	if err := validateEntry("menus.main", "main", c.Menus.Main.Entry); err != nil {
		return err
	}
	if err := validateEntry("menus.build", "build", c.Menus.Build.Entry); err != nil {
		return err
	}
	if err := validateEntry("status.ready", "ready", c.Status.Ready); err != nil {
		return err
	}
	if err := validateEntry("status.treasury", "treasury", c.Status.Treasury); err != nil {
		return err
	}
	if err := validateEntry("status.population", "population", c.Status.Population); err != nil {
		return err
	}
	if err := validateEntry("status.zoom", "zoom", c.Status.Zoom); err != nil {
		return err
	}
	for _, category := range buildings.OrderedCategories() {
		texts, ok := c.Menus.Build.Category[category.ID]
		if !ok {
			return fmt.Errorf("language %q is missing category %q", c.Language.Kind, category.ID)
		}
		if err := validateEntry("category", string(category.ID), texts.Entry); err != nil {
			return err
		}
		for _, building := range category.Buildings {
			entry, ok := texts.Building[building.ID]
			if !ok {
				return fmt.Errorf("language %q is missing building %q", c.Language.Kind, building.ID)
			}
			if err := validateEntry("building", string(building.ID), entry); err != nil {
				return err
			}
		}
		if len(texts.Building) != len(category.Buildings) {
			return fmt.Errorf("language %q category %q has %d building texts, want %d", c.Language.Kind, category.ID, len(texts.Building), len(category.Buildings))
		}
	}
	if len(c.Menus.Build.Category) != len(buildings.OrderedCategories()) {
		return fmt.Errorf("language %q has %d categories, want %d", c.Language.Kind, len(c.Menus.Build.Category), len(buildings.OrderedCategories()))
	}
	return nil
}

func validateEntry(path, expectedKind string, entry Entry) error {
	if entry.Kind != expectedKind {
		return fmt.Errorf("%s kind is %q, want %q", path, entry.Kind, expectedKind)
	}
	if entry.Text == "" {
		return fmt.Errorf("%s text is empty", path)
	}
	return nil
}
