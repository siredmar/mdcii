package buildmenu

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/localization"
)

func TestCategoryGridHasDemolitionInUpperRight(t *testing.T) {
	texts, err := localization.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	state := State{Active: true}
	view := BuildView(state, buildingcatalog.Default(), buildingcatalog.AllAccessible{}, texts)
	if !view.CategoryGrid[3].Demolish || view.CategoryGrid[3].Label != "Demolish" {
		t.Fatalf("upper-right cell = %+v", view.CategoryGrid[3])
	}
	for i, cell := range view.CategoryGrid {
		if i != 3 && cell.Category == "" {
			t.Fatalf("category cell %d is empty", i)
		}
	}
}

func TestPaletteUsesFixedEightCellPages(t *testing.T) {
	texts, err := localization.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	state := State{Active: true, Category: buildingcatalog.CategoryPublic}
	view := BuildView(state, buildingcatalog.Default(), buildingcatalog.AllAccessible{}, texts)
	if view.Palette == nil || len(view.Palette.Cells) != PalettePageSize || view.Palette.PageCount != 2 {
		t.Fatalf("public palette = %+v", view.Palette)
	}
	state.Page = 1
	view = BuildView(state, buildingcatalog.Default(), buildingcatalog.AllAccessible{}, texts)
	if got := len(view.Palette.Cells); got != 7 {
		t.Fatalf("second page cell count = %d, want 7", got)
	}
}

func TestViewUsesLocalizedTextWithoutChangingIDs(t *testing.T) {
	catalog := buildingcatalog.Default()
	state := State{Active: true, Category: buildingcatalog.CategoryPublic}
	en, _ := localization.Load("en")
	de, _ := localization.Load("de")
	enView := BuildView(state, catalog, buildingcatalog.AllAccessible{}, en)
	deView := BuildView(state, catalog, buildingcatalog.AllAccessible{}, de)
	if enView.Palette.Cells[0].Building.ID != deView.Palette.Cells[0].Building.ID {
		t.Fatal("language changed building identity")
	}
	if enView.Palette.Cells[0].Label == deView.Palette.Cells[0].Label {
		t.Fatal("language did not change display text")
	}
}

func TestViewPreparesHiddenAndLockedStates(t *testing.T) {
	texts, _ := localization.Load("en")
	policy := lockedPolicy{
		locked: buildingcatalog.BuildingResidence,
		hidden: buildingcatalog.BuildingMarketplace,
	}
	state := State{Active: true, Category: buildingcatalog.CategoryPublic}
	view := BuildView(state, buildingcatalog.Default(), policy, texts)
	if len(view.Palette.Cells) != 8 {
		t.Fatalf("visible first page count = %d, want 8", len(view.Palette.Cells))
	}
	if view.Palette.Cells[0].Building.ID != buildingcatalog.BuildingResidence || view.Palette.Cells[0].Buildable {
		t.Fatalf("locked residence cell = %+v", view.Palette.Cells[0])
	}
	for _, cell := range view.Palette.Cells {
		if cell.Building.ID == buildingcatalog.BuildingMarketplace {
			t.Fatal("hidden marketplace is visible")
		}
	}
}
