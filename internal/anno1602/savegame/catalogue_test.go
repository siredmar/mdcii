package savegame

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFindsSortedGAMFiles(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "SAVEGAME")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"zwei.GAM", "ignore.txt", "eins.gam"} {
		if err := os.WriteFile(filepath.Join(directory, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "eins" || got[1].Name != "zwei" {
		t.Fatalf("savegames = %+v", got)
	}
	if got[0].Path != filepath.Join(directory, "eins.gam") {
		t.Fatalf("path = %q", got[0].Path)
	}
}

func TestLoadAllowsMissingSavegameDirectory(t *testing.T) {
	got, err := Load(t.TempDir())
	if err != nil || got != nil {
		t.Fatalf("savegames = %+v, error = %v", got, err)
	}
}
