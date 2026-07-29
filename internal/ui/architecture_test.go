package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRendererNeutralUIPackagesHaveNoBackendDependencies(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test file")
	}
	root := filepath.Dir(filename)
	backendPackages := map[string]struct{}{
		"backend": {},
	}
	forbiddenDependencies := []string{
		"cimgui-go",
		"hajimehoshi/ebiten",
		"gen2brain/raylib",
		"internal/render/ebiten",
		"internal/render/raylib",
		"internal/presentation/",
	}

	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if entry.IsDir() {
			if relative == "." {
				return nil
			}
			packageName := strings.Split(relative, string(os.PathSeparator))[0]
			if _, backend := backendPackages[packageName]; backend {
				return filepath.SkipDir
			}
			return nil
		}
		if path == filename || filepath.Ext(path) != ".go" {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		for _, forbidden := range forbiddenDependencies {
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
