package buildmenu

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
)

func TestRightClickClearsBuildingButKeepsCategoryOpen(t *testing.T) {
	catalog := buildingcatalog.Default()
	policy := buildingcatalog.AllAccessible{}
	state := State{}
	state.Enter()
	if !state.SelectCategory(catalog, buildingcatalog.CategoryProduction) {
		t.Fatal("select category failed")
	}
	if !state.SelectBuilding(catalog, policy, buildingcatalog.BuildingToolSmith) {
		t.Fatal("select building failed")
	}
	if !state.RightClick() {
		t.Fatal("right click did not clear selected building")
	}
	if !state.Active || state.Category != buildingcatalog.CategoryProduction || state.SelectedBuilding != "" {
		t.Fatalf("right-click state = %+v", state)
	}
	if state.RightClick() {
		t.Fatal("right click reported a change without a selected building")
	}
}

func TestSelectingAnotherCategoryClearsPlacement(t *testing.T) {
	catalog := buildingcatalog.Default()
	policy := buildingcatalog.AllAccessible{}
	state := State{}
	state.Enter()
	state.SelectCategory(catalog, buildingcatalog.CategoryPublic)
	state.SelectBuilding(catalog, policy, buildingcatalog.BuildingResidence)
	state.SelectCategory(catalog, buildingcatalog.CategoryHarbor)
	if state.Category != buildingcatalog.CategoryHarbor || state.SelectedBuilding != "" {
		t.Fatalf("category switch state = %+v", state)
	}
}

func TestDemolitionIsExclusiveAndClosesPalette(t *testing.T) {
	catalog := buildingcatalog.Default()
	policy := buildingcatalog.AllAccessible{}
	state := State{}
	state.Enter()
	state.SelectCategory(catalog, buildingcatalog.CategoryPublic)
	state.SelectBuilding(catalog, policy, buildingcatalog.BuildingResidence)
	state.SelectDemolition()
	if !state.Active || !state.Demolition || state.Category != "" || state.SelectedBuilding != "" {
		t.Fatalf("demolition state = %+v", state)
	}
}

func TestEscapeCollapsesPaletteBeforeLeavingBuildContext(t *testing.T) {
	catalog := buildingcatalog.Default()
	state := State{}
	state.Enter()
	state.SelectCategory(catalog, buildingcatalog.CategoryPublic)
	state.Escape()
	if !state.Active || state.Category != "" {
		t.Fatalf("first escape state = %+v", state)
	}
	state.Escape()
	if state.Active {
		t.Fatalf("second escape state = %+v", state)
	}
}

type lockedPolicy struct {
	locked buildingcatalog.BuildingID
	hidden buildingcatalog.BuildingID
}

func (p lockedPolicy) Access(id buildingcatalog.BuildingID) buildingcatalog.Access {
	return buildingcatalog.Access{Visible: id != p.hidden, Buildable: id != p.locked}
}

func TestFutureLockedBuildingCannotBeSelected(t *testing.T) {
	catalog := buildingcatalog.Default()
	state := State{}
	state.Enter()
	state.SelectCategory(catalog, buildingcatalog.CategoryPublic)
	if state.SelectBuilding(catalog, lockedPolicy{locked: buildingcatalog.BuildingResidence}, buildingcatalog.BuildingResidence) {
		t.Fatal("locked building was selected")
	}
}
