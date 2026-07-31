package buildings

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
)

func TestCatalogFromEntriesSkipsDuplicateIDs(t *testing.T) {
	var logs bytes.Buffer
	previousLogOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() {
		log.SetOutput(previousLogOutput)
	})

	first := &buildingscod.Building{Id: 7, Gfx: 42}
	duplicate := &buildingscod.Building{Id: 7, Gfx: 99}
	catalog, err := catalogFromEntries([]*buildingscod.Building{first, duplicate})
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.BuildingsVector) != 1 {
		t.Fatalf("building count = %d, want 1", len(catalog.BuildingsVector))
	}
	if got := catalog.Buildings[7]; got != first {
		t.Fatalf("building 7 = %+v, want first entry %+v", got, first)
	}
	if !strings.Contains(logs.String(), "warning: duplicate haeuser building ID 7; skipping later entry") {
		t.Fatalf("log output = %q, want duplicate ID warning", logs.String())
	}
}

func TestSourceCacheFilenameIncludesParserVersion(t *testing.T) {
	got := sourceCacheFilename("abc123")
	if got != "haeuser-v2-abc123.json" {
		t.Fatalf("source cache filename = %q, want %q", got, "haeuser-v2-abc123.json")
	}
}

func TestLoadGeneratesMissingCatalogOnce(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "assets", Filename)
	generated := 0
	generate := func() (*buildingscod.Buildings, error) {
		generated++
		building := &buildingscod.Building{Id: 20001, Gfx: 42}
		return &buildingscod.Buildings{
			IdOffset:        20000,
			Buildings:       map[int]*buildingscod.Building{building.Id: building},
			BuildingsVector: []*buildingscod.Building{building},
		}, nil
	}

	first, err := load(cachePath, generate)
	if err != nil {
		t.Fatal(err)
	}
	if generated != 1 {
		t.Fatalf("generator calls = %d, want 1", generated)
	}
	if first.Buildings[20001].Gfx != 42 {
		t.Fatalf("generated catalog = %+v", first.Buildings[20001])
	}

	oldTime := time.Unix(1_000_000, 0)
	if err := os.Chtimes(cachePath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	second, err := load(cachePath, func() (*buildingscod.Buildings, error) {
		return nil, errors.New("generator called for existing cache")
	})
	if err != nil {
		t.Fatal(err)
	}
	if generated != 1 {
		t.Fatalf("generator calls after cache hit = %d, want 1", generated)
	}
	if second.Buildings[20001].Gfx != 42 {
		t.Fatalf("cached catalog = %+v", second.Buildings[20001])
	}
	info, err := os.Stat(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(oldTime) {
		t.Fatalf("cache modification time = %v, want %v", info.ModTime(), oldTime)
	}
}

func TestLoadDoesNotReplaceInvalidCatalog(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), Filename)
	if err := os.WriteFile(cachePath, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	called := false
	_, err := load(cachePath, func() (*buildingscod.Buildings, error) {
		called = true
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "load cached haeuser catalog") {
		t.Fatalf("error = %v, want cached catalog error", err)
	}
	if called {
		t.Fatal("generator called for existing invalid cache")
	}
}

func TestLoadUsesExistingCacheWithoutOriginalFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cachePath := filepath.Join(home, ".mdcii", "assets", Filename)
	building := &buildingscod.Building{Id: 20002, Gfx: 77}
	if err := Write(cachePath, &buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{building},
	}); err != nil {
		t.Fatal(err)
	}

	catalog, err := Load(filepath.Join(home, "missing-game"))
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Buildings[20002].Gfx != 77 {
		t.Fatalf("cached catalog = %+v", catalog.Buildings[20002])
	}
}
