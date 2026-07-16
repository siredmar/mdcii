package testsupport

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
	buildingsCod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	files "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
	"github.com/siredmar/mdcii-engine/internal/asset/anno1602/cachepath"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
)

const gfxAtlasName = "gfx-stadtfld"

// LoadGfxAtlas loads the cached gfx atlas, generating it from an installed game
// directory if needed.
func LoadGfxAtlas(tb testing.TB, gameDir string) *atlas.TextureAtlas {
	tb.Helper()

	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		tb.Fatalf("atlas cache dir: %v", err)
	}
	atlasJSONPath := filepath.Join(cacheDir, gfxAtlasName+".json")

	if atlasObj, err := atlas.LoadAtlasFromJSON(atlasJSONPath); err == nil && len(atlasObj.Images) > 0 && len(atlasObj.ImagesMeta) > 0 {
		return atlasObj
	}
	if gameDir == "" {
		tb.Skip("original game directory not available")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "HAEUSER.COD")); err != nil {
		tb.Skipf("original Anno install not available: %v", err)
	}

	if err := generateGfxAtlas(gameDir, cacheDir); err != nil {
		tb.Fatalf("generate atlas cache: %v", err)
	}
	atlasObj, err := atlas.LoadAtlasFromJSON(atlasJSONPath)
	if err != nil {
		tb.Fatalf("load atlas cache: %v", err)
	}
	if len(atlasObj.Images) == 0 {
		tb.Fatalf("atlas cache %s has no PNG sheets", atlasJSONPath)
	}
	return atlasObj
}

func generateGfxAtlas(gameDir, cacheDir string) error {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}

	f, err := files.New(gameDir)
	if err != nil {
		return err
	}
	haeuserCodPath, err := f.FindPathForFile("haeuser.cod")
	if err != nil {
		return err
	}
	haeuserCod, err := cod.NewCodWithResolver(f, haeuserCodPath, true)
	if err != nil {
		return err
	}
	if err := haeuserCod.Parse(); err != nil {
		return err
	}
	buildings, err := buildingsCod.NewBuildings(haeuserCod)
	if err != nil {
		return err
	}

	bshPath, err := f.FindPathForFile("/gfx/stadtfld.bsh")
	if err != nil {
		return err
	}
	stadtfldBsh, err := bsh.NewPng(bsh.WithFile(bshPath), bsh.WithConvertAll())
	if err != nil {
		return err
	}
	tsAtlas, err := atlas.New(4096, 4096, buildings,
		atlas.WithOutputDir(cacheDir),
		atlas.WithName(gfxAtlasName),
		atlas.WithImages(stadtfldBsh),
		atlas.WithTileSize(64, 32),
	)
	if err != nil {
		return err
	}
	return tsAtlas.Export()
}
