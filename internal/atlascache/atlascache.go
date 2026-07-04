package atlascache

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/runtimepaths"
	"github.com/siredmar/mdcii-engine/pkg/bsh"
	"github.com/siredmar/mdcii-engine/pkg/cod"
	buildingsCod "github.com/siredmar/mdcii-engine/pkg/cod/buildings"
	"github.com/siredmar/mdcii-engine/pkg/files"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
)

type tileset struct {
	name      string
	bshSearch string
	tileW     int
	tileH     int
}

var tilesets = map[core.Tileset]tileset{
	core.TilesetGfx:  {name: "gfx-stadtfld", bshSearch: "/gfx/stadtfld.bsh", tileW: 64, tileH: 32},
	core.TilesetMgfx: {name: "mgfx-stadtfld", bshSearch: "/mgfx/stadtfld.bsh", tileW: 32, tileH: 16},
	core.TilesetSgfx: {name: "sgfx-stadtfld", bshSearch: "/sgfx/stadtfld.bsh", tileW: 16, tileH: 8},
}

// LoadTextureAtlas loads the cached atlas for the given tileset, generating it
// from the original game files if it is missing.
func LoadTextureAtlas(tileset core.Tileset, originalGameDir string) (*atlas.TextureAtlas, error) {
	cacheDir, err := runtimepaths.AtlasCacheDir()
	if err != nil {
		return nil, err
	}

	ts, ok := tilesets[tileset]
	if !ok {
		return nil, fmt.Errorf("unsupported tileset %q", tileset)
	}
	atlasJSONPath := filepath.Join(cacheDir, ts.name+".json")

	atlasObj, err := atlas.LoadAtlasFromJSON(atlasJSONPath)
	if err == nil && len(atlasObj.Images) > 0 && len(atlasObj.ImagesMeta) > 0 {
		fmt.Printf("Loading existing atlas for tileset %q...\n", tileset)
		fmt.Printf("Atlas loaded: %s (%dx%d), tiles %dx%d\n",
			atlasObj.AtlasMeta.Name, atlasObj.AtlasMeta.Width, atlasObj.AtlasMeta.Height,
			core.TileWidth, core.TileHeight)
		return atlasObj, nil
	}

	if err := generateTextureAtlasCache(ts, originalGameDir, cacheDir); err != nil {
		return nil, err
	}

	atlasObj, err = atlas.LoadAtlasFromJSON(atlasJSONPath)
	if err != nil {
		return nil, err
	}
	if len(atlasObj.Images) == 0 {
		return nil, fmt.Errorf("atlas cache %s has no PNG sheets", atlasJSONPath)
	}

	fmt.Println("Atlas created and exported.")
	fmt.Printf("Atlas loaded: %s (%dx%d), tiles %dx%d\n",
		atlasObj.AtlasMeta.Name, atlasObj.AtlasMeta.Width, atlasObj.AtlasMeta.Height,
		core.TileWidth, core.TileHeight)
	return atlasObj, nil
}

func generateTextureAtlasCache(ts tileset, originalGameDir, cacheDir string) error {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}

	f := files.CreateInstance(originalGameDir)
	haeuserCodPath, err := f.FindPathForFile("haeuser.cod")
	if err != nil {
		return err
	}
	haeuserCod, err := cod.NewCod(haeuserCodPath, true)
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

	bshPath, err := f.FindPathForFile(ts.bshSearch)
	if err != nil {
		return err
	}
	stadtfldBsh, err := bsh.NewPng(bsh.WithFile(bshPath), bsh.WithConvertAll())
	if err != nil {
		return err
	}
	tsAtlas, err := atlas.New(4096, 4096, buildings,
		atlas.WithOutputDir(cacheDir),
		atlas.WithName(ts.name),
		atlas.WithImages(stadtfldBsh),
		atlas.WithTileSize(ts.tileW, ts.tileH),
	)
	if err != nil {
		return err
	}
	return tsAtlas.Export()
}
