package imgui

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/localization"
	"github.com/siredmar/mdcii-engine/internal/ui/buildmenu"
)

func TestBuildCategoryGridUsesEqualFourByTwoCells(t *testing.T) {
	shell := CalculateShellLayout(1280, 720, 1)
	layout := calculateBuildMenuLayout(shell, buildmenu.View{})
	first := layout.Categories[0]
	for i, cell := range layout.Categories {
		if cell.Width != first.Width || cell.Height != first.Height {
			t.Fatalf("category cell %d size = %vx%v, want %vx%v", i, cell.Width, cell.Height, first.Width, first.Height)
		}
	}
	if layout.Categories[3].Y != layout.Categories[0].Y || layout.Categories[4].Y <= layout.Categories[0].Y {
		t.Fatal("category cells are not arranged as four columns by two rows")
	}
}

func TestPaletteAnchorsAboveSelectedCategoryRow(t *testing.T) {
	texts, _ := localization.Load("en")
	state := buildmenu.State{Active: true, Category: buildingcatalog.CategoryMilitary}
	view := buildmenu.BuildView(state, buildingcatalog.Default(), buildingcatalog.AllAccessible{}, texts)
	shell := CalculateShellLayout(1280, 720, 1)
	layout := calculateBuildMenuLayout(shell, view)
	selectedIndex := 0
	if layout.Palette.Y+layout.Palette.Height > layout.Categories[selectedIndex].Y {
		t.Fatalf("palette bottom %v overlaps selected row at %v", layout.Palette.Y+layout.Palette.Height, layout.Categories[selectedIndex].Y)
	}
	if layout.Palette.Y+layout.Palette.Height > layout.Categories[0].Y {
		t.Fatal("palette hides part of the persistent category grid")
	}
	if layout.Palette.Y < shell.Map.Y+shell.Map.Height {
		t.Fatal("palette overlaps minimap")
	}
}

func TestPaletteSizeFollowsCategoryGrid(t *testing.T) {
	texts, _ := localization.Load("en")
	catalog := buildingcatalog.Default()
	shell := CalculateShellLayout(1280, 720, 1)
	mining := calculateBuildMenuLayout(shell, buildmenu.BuildView(
		buildmenu.State{Active: true, Category: buildingcatalog.CategoryMining}, catalog, buildingcatalog.AllAccessible{}, texts,
	))
	agriculture := calculateBuildMenuLayout(shell, buildmenu.BuildView(
		buildmenu.State{Active: true, Category: buildingcatalog.CategoryAgriculture}, catalog, buildingcatalog.AllAccessible{}, texts,
	))
	if agriculture.Palette.Height <= mining.Palette.Height {
		t.Fatalf("5-row palette height %v <= 1-row palette height %v", agriculture.Palette.Height, mining.Palette.Height)
	}
	wideView := buildmenu.BuildView(buildmenu.State{Active: true, Category: buildingcatalog.CategoryMining}, catalog, buildingcatalog.AllAccessible{}, texts)
	wideView.Palette.Width = 5
	wide := calculateBuildMenuLayout(shell, wideView)
	if wide.Palette.Width <= mining.Palette.Width || wide.Palette.X >= mining.Palette.X {
		t.Fatalf("wider palette = %+v, original = %+v", wide.Palette, mining.Palette)
	}
}

func TestBuildingCellsKeepSameGeometryAcrossLanguages(t *testing.T) {
	catalog := buildingcatalog.Default()
	state := buildmenu.State{Active: true, Category: buildingcatalog.CategoryAgriculture}
	en, _ := localization.Load("en")
	de, _ := localization.Load("de")
	shell := CalculateShellLayout(1280, 720, 1)
	enLayout := calculateBuildMenuLayout(shell, buildmenu.BuildView(state, catalog, buildingcatalog.AllAccessible{}, en))
	deLayout := calculateBuildMenuLayout(shell, buildmenu.BuildView(state, catalog, buildingcatalog.AllAccessible{}, de))
	if len(enLayout.Buildings) != len(deLayout.Buildings) {
		t.Fatal("localized labels changed building cell count")
	}
	for i, cell := range enLayout.Buildings {
		if cell != deLayout.Buildings[i] {
			t.Fatalf("localized labels changed building cell %d geometry", i)
		}
		if cell.Width != enLayout.Buildings[0].Width || cell.Height != enLayout.Buildings[0].Height {
			t.Fatalf("building cell %d size differs", i)
		}
	}
}
