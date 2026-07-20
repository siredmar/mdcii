package buildmenu

import (
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/localization"
)

type CategoryCell struct {
	Category buildingcatalog.CategoryID
	Label    string
	Selected bool
	Demolish bool
}

type BuildingCell struct {
	Building  buildingcatalog.Building
	Label     string
	Selected  bool
	Buildable bool
}

type Palette struct {
	Category      buildingcatalog.CategoryID
	Title         string
	Cells         []BuildingCell
	Page          int
	PageCount     int
	PreviousLabel string
	NextLabel     string
}

type View struct {
	Title        string
	CategoryGrid [8]CategoryCell
	Palette      *Palette
}

func BuildView(state State, catalog buildingcatalog.Catalog, policy buildingcatalog.AccessPolicy, texts localization.Catalog) View {
	view := View{Title: texts.Menus.Build.Text}
	categories := catalog.OrderedCategories()
	categoryIndex := 0
	for cell := range view.CategoryGrid {
		if cell == 3 {
			demolish := texts.Menus.Build.Actions["demolish"]
			view.CategoryGrid[cell] = CategoryCell{Label: demolish.Text, Selected: state.Demolition, Demolish: true}
			continue
		}
		category := categories[categoryIndex]
		categoryIndex++
		categoryTexts, _ := texts.Category(category.ID)
		view.CategoryGrid[cell] = CategoryCell{
			Category: category.ID,
			Label:    categoryTexts.Text,
			Selected: state.Category == category.ID,
		}
	}
	if state.Category == "" {
		return view
	}
	category, ok := catalog.Category(state.Category)
	if !ok {
		return view
	}
	categoryTexts, ok := texts.Category(state.Category)
	if !ok {
		return view
	}
	visible := visibleBuildings(category, policy)
	pageCount := pageCount(len(visible))
	page := state.Page
	if page >= pageCount {
		page = pageCount - 1
	}
	if page < 0 {
		page = 0
	}
	start := page * PalettePageSize
	end := start + PalettePageSize
	if end > len(visible) {
		end = len(visible)
	}
	cells := make([]BuildingCell, 0, PalettePageSize)
	for _, building := range visible[start:end] {
		entry := categoryTexts.Building[building.ID]
		cells = append(cells, BuildingCell{
			Building:  building,
			Label:     entry.Text,
			Selected:  state.SelectedBuilding == building.ID,
			Buildable: policy.Access(building.ID).Buildable,
		})
	}
	view.Palette = &Palette{
		Category:      state.Category,
		Title:         categoryTexts.Text,
		Cells:         cells,
		Page:          page,
		PageCount:     pageCount,
		PreviousLabel: texts.Menus.Build.Actions["previous_page"].Text,
		NextLabel:     texts.Menus.Build.Actions["next_page"].Text,
	}
	return view
}

func PageCount(catalog buildingcatalog.Catalog, policy buildingcatalog.AccessPolicy, id buildingcatalog.CategoryID) int {
	category, ok := catalog.Category(id)
	if !ok {
		return 0
	}
	return pageCount(len(visibleBuildings(category, policy)))
}

func visibleBuildings(category buildingcatalog.Category, policy buildingcatalog.AccessPolicy) []buildingcatalog.Building {
	buildings := make([]buildingcatalog.Building, 0, len(category.Buildings))
	for _, building := range category.Buildings {
		if policy.Access(building.ID).Visible {
			buildings = append(buildings, building)
		}
	}
	return buildings
}

func pageCount(buildings int) int {
	if buildings == 0 {
		return 1
	}
	return (buildings + PalettePageSize - 1) / PalettePageSize
}
