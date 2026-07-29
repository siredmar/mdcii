package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWidgetCoreHasNoRendererDependencies(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test file")
	}
	root := filepath.Dir(filename)
	packages := []string{"core", "draw", "widget", "layout", "controls", "theme", "shell"}
	for _, directory := range packages {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
				return err
			}
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, forbidden := range []string{"cimgui-go", "hajimehoshi/ebiten", "gen2brain/raylib"} {
				if strings.Contains(string(data), forbidden) {
					t.Errorf("%s imports renderer dependency %q", path, forbidden)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
