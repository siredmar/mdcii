package atlas

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/asset/anno1602/cachepath"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

func TestLoadTextureAtlasUsesExistingCacheWithoutOriginalFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		t.Fatal(err)
	}
	writeTestAtlas(t, cacheDir, "gfx-stadtfld", true)

	atlasObj, err := LoadTextureAtlas(assetmodel.TilesetGfx, filepath.Join(home, "missing-game"))
	if err != nil {
		t.Fatal(err)
	}
	if len(atlasObj.Images) != 1 || atlasObj.ImagesMeta[1].Animations[rotation.Rotation(0)].Images[0].Sprite == nil {
		t.Fatal("cached atlas did not load its PNG sprite")
	}
}

func TestLoadTextureAtlasDoesNotReplaceInvalidExistingJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(cacheDir, "gfx-stadtfld.json")
	if err := os.WriteFile(jsonPath, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = LoadTextureAtlas(assetmodel.TilesetGfx, filepath.Join(home, "missing-game"))
	if err == nil || !strings.Contains(err.Error(), "load cached atlas") {
		t.Fatalf("error = %v, want cached atlas error", err)
	}
	data, readErr := os.ReadFile(jsonPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != "{" {
		t.Fatalf("invalid cache was replaced with %q", data)
	}
}

func TestLoadCachedAtlasReportsMissingPNG(t *testing.T) {
	dir := t.TempDir()
	jsonPath := writeTestAtlas(t, dir, "gfx-stadtfld", false)

	_, missing, err := loadCachedAtlas(jsonPath, "gfx-stadtfld")
	if err != nil {
		t.Fatal(err)
	}
	if !missing {
		t.Fatal("missing PNG was treated as a cache hit")
	}
}

func TestLoadCachedAtlasRejectsNegativePNGIndex(t *testing.T) {
	dir := t.TempDir()
	jsonPath := writeTestAtlas(t, dir, "gfx-stadtfld", true)
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(string(data), `"pngIndex":0`, `"pngIndex":-1`, 1)
	if invalid == string(data) {
		t.Fatal("test atlas JSON did not contain pngIndex")
	}
	if err := os.WriteFile(jsonPath, []byte(invalid), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, err = loadCachedAtlas(jsonPath, "gfx-stadtfld")
	if err == nil || !strings.Contains(err.Error(), "negative PNG index") {
		t.Fatalf("error = %v, want negative PNG index error", err)
	}
}

func writeTestAtlas(t *testing.T, dir, name string, writePNG bool) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	metadata := map[int]*atlas.ImageSetRotation{
		1: {
			Animations: map[rotation.Rotation]*atlas.Animation{
				rotation.Rotation(0): {
					Images: []atlas.Image{{Metadata: atlas.Metadata{
						BuildingID: 1,
						PNGIndex:   0,
						Width:      1,
						Height:     1,
					}}},
					Steps: 1,
				},
			},
		},
	}
	export := struct {
		AtlasMeta  atlas.AtlasMeta
		ImagesMeta map[int]*atlas.ImageSetRotation
	}{
		AtlasMeta:  atlas.AtlasMeta{Name: name, Width: 1, Height: 1},
		ImagesMeta: metadata,
	}
	data, err := json.Marshal(export)
	if err != nil {
		t.Fatal(err)
	}
	jsonPath := filepath.Join(dir, name+".json")
	if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if writePNG {
		pngPath := filepath.Join(dir, name+"-0000.png")
		file, err := os.Create(pngPath)
		if err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
		if err := png.Encode(file, img); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return jsonPath
}
