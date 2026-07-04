package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/testsupport"
)

func TestBundledAtlasContainsBuildingVisualManifestIDs(t *testing.T) {
	gameDir := "/home/armin/games/anno1602"
	catalog, err := LoadBuildingVisualCatalog(filepath.Join("..", "..", "assets", "building-visuals.json"))
	if err != nil {
		t.Fatal(err)
	}

	atlasObj := testsupport.LoadGfxAtlas(t, gameDir)

	if err := catalog.ValidateAtlasIDs(func(id int) bool {
		_, ok := atlasObj.ImagesMeta[id]
		return ok
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDefaultBuildingVisualCatalogMatchesManifest(t *testing.T) {
	catalog, err := LoadBuildingVisualCatalog(filepath.Join("..", "..", "assets", "building-visuals.json"))
	if err != nil {
		t.Fatal(err)
	}

	defaults := DefaultBuildingVisualCatalog()
	if len(defaults) != len(catalog) {
		t.Fatalf("default catalog entries = %d, want %d", len(defaults), len(catalog))
	}
	for btype, def := range catalog {
		if defaults[btype] != def {
			t.Fatalf("default visual for %v = %+v, want %+v", btype, defaults[btype], def)
		}
	}
}
