package catalog

import (
	"testing"

	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestDefaultCatalogIsCompleteAndValid(t *testing.T) {
	catalog := Default()
	if err := catalog.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := len(catalog.OrderedCategories()); got != 7 {
		t.Fatalf("category count = %d, want 7", got)
	}
	if got := countBuildings(catalog); got != 75 {
		t.Fatalf("building count = %d, want 75", got)
	}
}

func TestDefaultCatalogSupportsNamedAndIndexedAccess(t *testing.T) {
	catalog := Default()
	if got := catalog.Categories.Public.Residence.ID; got != BuildingResidence {
		t.Fatalf("named residence id = %q", got)
	}
	building, ok := catalog.Building(BuildingResidence)
	if !ok {
		t.Fatal("indexed residence lookup failed")
	}
	if building.Progression == nil || building.Progression.InitialTier != "barracks" {
		t.Fatalf("residence progression = %#v", building.Progression)
	}
	if got := catalog.Categories.Public; got.Width != 4 || got.Height != 4 {
		t.Fatalf("public menu grid = %dx%d, want 4x4", got.Width, got.Height)
	}
	if got := catalog.Categories.Public.Monument.MenuPosition; got != (MenuPosition{X: 2, Y: 3}) {
		t.Fatalf("monument menu position = %+v, want (2,3)", got)
	}
}

func TestDefaultWithSourceBuildsPlacementVariants(t *testing.T) {
	atlasIDs := []int{7101, 7102, 7103}
	catalog, err := DefaultWithSource(func(_ BuildingID, atlasID int) model.BuildingID {
		return model.NewBuildingID("test", atlasID)
	}, atlasIDs)
	if err != nil {
		t.Fatal(err)
	}
	building, ok := catalog.Building(BuildingResidence)
	if !ok {
		t.Fatal("indexed residence lookup failed")
	}
	variants := building.PlacementVariants()
	if len(variants) != len(atlasIDs) {
		t.Fatalf("residence variant count = %d, want %d", len(variants), len(atlasIDs))
	}
	for i, atlasID := range atlasIDs {
		if got := variants[i]; got.Placement.BuildingID != model.NewBuildingID("test", atlasID) || got.Graphic.AtlasID != atlasID {
			t.Fatalf("residence variant %d = %+v, want atlas ID %d", i, got, atlasID)
		}
	}
}

func TestEveryDefaultBuildingIsVisibleAndBuildable(t *testing.T) {
	policy := AllAccessible{}
	for _, category := range Default().OrderedCategories() {
		for _, building := range category.Buildings {
			access := policy.Access(building.ID)
			if !access.Visible || !access.Buildable {
				t.Fatalf("building %q access = %+v", building.ID, access)
			}
		}
	}
}

func TestCategoryOrderMatchesBuildGrid(t *testing.T) {
	got := Default().OrderedCategories()
	want := []CategoryID{
		CategoryMilitary, CategoryStreets, CategoryMining, CategoryProduction,
		CategoryAgriculture, CategoryHarbor, CategoryPublic,
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("category %d = %q, want %q", i, got[i].ID, id)
		}
	}
}

func TestCatalogRejectsInvalidMenuPositions(t *testing.T) {
	tests := []struct {
		name     string
		position MenuPosition
	}{
		{name: "overlap", position: MenuPosition{X: 0, Y: 0}},
		{name: "outside grid", position: MenuPosition{X: 4, Y: 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			catalog := Default()
			category := catalog.ordered[0]
			category.Buildings[1].MenuPosition = test.position
			catalog.ordered[0] = category
			if err := catalog.Validate(); err == nil {
				t.Fatal("Validate accepted invalid building menu position")
			}
		})
	}
}

func countBuildings(catalog Catalog) int {
	count := 0
	for _, category := range catalog.OrderedCategories() {
		count += len(category.Buildings)
	}
	return count
}
