package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type atlasMetadataFile struct {
	ImagesMeta map[int]json.RawMessage
}

func TestBundledAtlasContainsBuildingVisualManifestIDs(t *testing.T) {
	catalog, err := LoadBuildingVisualCatalog(filepath.Join("..", "..", "assets", "building-visuals.json"))
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join("..", "..", "assets", "gfx-stadtfld.json"))
	if err != nil {
		t.Fatal(err)
	}
	var atlasFile atlasMetadataFile
	if err := json.Unmarshal(data, &atlasFile); err != nil {
		t.Fatal(err)
	}

	if err := catalog.ValidateAtlasIDs(func(id int) bool {
		_, ok := atlasFile.ImagesMeta[id]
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
