package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRuntimeAndInputHaveNoRendererDependencies(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test file")
	}
	root := filepath.Dir(filename)
	for _, name := range []string{"input.go", "runtime.go", "session.go"} {
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"cimgui-go", "hajimehoshi/ebiten", "gen2brain/raylib"} {
			if strings.Contains(string(data), forbidden) {
				t.Errorf("%s imports renderer dependency %q", path, forbidden)
			}
		}
	}
}
