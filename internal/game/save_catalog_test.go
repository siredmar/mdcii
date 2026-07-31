package game

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/game/building"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestNativeSaveLoadsExactBuildingCatalog(t *testing.T) {
	catalog, err := building.NewCatalog("test-v1", building.Source{
		Format:       "test",
		SHA256:       "raw",
		ParsedSHA256: "parsed",
	}, []building.Definition{{
		ID: core.NewBuildingID("test", 1), Name: "Test", Kind: building.KindBuilding, Width: 1, Height: 1,
	}})
	if err != nil {
		t.Fatal(err)
	}
	store := building.NewStore(filepath.Join(t.TempDir(), "catalogs"))
	if err := store.Save(catalog); err != nil {
		t.Fatal(err)
	}

	state := NewGameStateWithOptions(testMap(4, 4, mapgen.TileGrass), GameStateOptions{
		SpawnForestTrees: false,
		BuildingCatalog:  catalog,
	})
	savePath := filepath.Join(t.TempDir(), "game.json")
	if err := state.SaveGame(savePath); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGame(savePath); err == nil || !strings.Contains(err.Error(), string(catalog.ID)) {
		t.Fatalf("LoadGame without catalog store error = %v", err)
	}
	loaded, err := LoadGameWithCatalogs(savePath, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Buildings == nil || loaded.Buildings.ID != catalog.ID {
		t.Fatalf("loaded catalog = %#v, want %q", loaded.Buildings, catalog.ID)
	}
}
