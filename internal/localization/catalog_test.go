package localization

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
)

func TestBuiltinLanguagesCoverCompleteBuildingCatalog(t *testing.T) {
	for _, language := range []string{"en", "de"} {
		t.Run(language, func(t *testing.T) {
			texts, err := Load(language)
			if err != nil {
				t.Fatal(err)
			}
			for _, category := range buildingcatalog.Default().OrderedCategories() {
				for _, building := range category.Buildings {
					entry, ok := texts.Building(category.ID, building.ID)
					if !ok || entry.Kind != string(building.ID) || entry.Text == "" {
						t.Fatalf("building %q text = %+v, found %v", building.ID, entry, ok)
					}
				}
			}
		})
	}
}

func TestBuiltinLanguagesUseStableKindsAndDifferentDisplayText(t *testing.T) {
	en, err := Load("en")
	if err != nil {
		t.Fatal(err)
	}
	de, err := Load("de")
	if err != nil {
		t.Fatal(err)
	}
	enResidence, _ := en.Building(buildingcatalog.CategoryPublic, buildingcatalog.BuildingResidence)
	deResidence, _ := de.Building(buildingcatalog.CategoryPublic, buildingcatalog.BuildingResidence)
	if enResidence.Kind != deResidence.Kind || enResidence.Kind != "residence" {
		t.Fatalf("residence kinds differ: en=%q de=%q", enResidence.Kind, deResidence.Kind)
	}
	if enResidence.Text == deResidence.Text {
		t.Fatalf("residence display texts should differ: %q", enResidence.Text)
	}
}

func TestUnsupportedLanguageFails(t *testing.T) {
	if _, err := Load("fr"); err == nil {
		t.Fatal("unsupported language should fail")
	}
}
