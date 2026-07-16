package atlas

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	files "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	haeusercache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/buildings"
	"github.com/siredmar/mdcii-engine/internal/asset/anno1602/cachepath"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
)

type tileset struct {
	name      string
	bshSearch string
	tileW     int
	tileH     int
}

var tilesets = map[assetmodel.Tileset]tileset{
	assetmodel.TilesetGfx:  {name: "gfx-stadtfld", bshSearch: "/gfx/stadtfld.bsh", tileW: 64, tileH: 32},
	assetmodel.TilesetMgfx: {name: "mgfx-stadtfld", bshSearch: "/mgfx/stadtfld.bsh", tileW: 32, tileH: 16},
	assetmodel.TilesetSgfx: {name: "sgfx-stadtfld", bshSearch: "/sgfx/stadtfld.bsh", tileW: 16, tileH: 8},
}

// LoadTextureAtlas loads the cached atlas for the given tileset, generating it
// from the original game files if it is missing.
func LoadTextureAtlas(tileset assetmodel.Tileset, originalGameDir string) (*atlas.TextureAtlas, error) {
	cacheDir, err := cachepath.CacheDir()
	if err != nil {
		return nil, err
	}

	ts, ok := tilesets[tileset]
	if !ok {
		return nil, fmt.Errorf("unsupported tileset %q", tileset)
	}
	atlasJSONPath := filepath.Join(cacheDir, ts.name+".json")

	atlasObj, missing, err := loadCachedAtlas(atlasJSONPath, ts.name)
	if err != nil {
		return nil, err
	}
	if !missing {
		log.Printf("asset cache: reusing texture atlas %s", atlasJSONPath)
		log.Printf("texture atlas loaded: %s (%dx%d), tiles %dx%d",
			atlasObj.AtlasMeta.Name, atlasObj.AtlasMeta.Width, atlasObj.AtlasMeta.Height,
			assetmodel.TileWidth, assetmodel.TileHeight)
		return atlasObj, nil
	}

	log.Printf("asset cache: creating texture atlas %s", atlasJSONPath)
	if err := generateTextureAtlasCache(ts, originalGameDir, cacheDir); err != nil {
		return nil, err
	}

	atlasObj, missing, err = loadCachedAtlas(atlasJSONPath, ts.name)
	if err != nil {
		return nil, err
	}
	if missing {
		return nil, fmt.Errorf("generated atlas cache %s is incomplete", atlasJSONPath)
	}

	log.Printf("asset cache: created texture atlas %s", atlasJSONPath)
	log.Printf("texture atlas loaded: %s (%dx%d), tiles %dx%d",
		atlasObj.AtlasMeta.Name, atlasObj.AtlasMeta.Width, atlasObj.AtlasMeta.Height,
		assetmodel.TileWidth, assetmodel.TileHeight)
	return atlasObj, nil
}

func loadCachedAtlas(jsonPath, expectedName string) (*atlas.TextureAtlas, bool, error) {
	if _, err := os.Stat(jsonPath); err != nil {
		if os.IsNotExist(err) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("stat atlas cache %s: %w", jsonPath, err)
	}

	atlasObj, err := atlas.LoadAtlasFromJSON(jsonPath)
	if err != nil {
		return nil, false, fmt.Errorf("load cached atlas %s: %w", jsonPath, err)
	}
	missing, err := atlasPNGsMissing(jsonPath, atlasObj)
	if err != nil {
		return nil, false, err
	}
	if missing {
		return nil, true, nil
	}
	if err := validateAtlas(atlasObj, expectedName); err != nil {
		return nil, false, fmt.Errorf("invalid atlas cache %s: %w", jsonPath, err)
	}
	return atlasObj, false, nil
}

func atlasPNGsMissing(jsonPath string, atlasObj *atlas.TextureAtlas) (bool, error) {
	maxPNGIndex := -1
	for _, set := range atlasObj.ImagesMeta {
		if set == nil {
			continue
		}
		for _, animation := range set.Animations {
			if animation == nil {
				continue
			}
			for _, frame := range animation.Images {
				if frame.Metadata.PNGIndex > maxPNGIndex {
					maxPNGIndex = frame.Metadata.PNGIndex
				}
			}
		}
	}

	prefix := strings.TrimSuffix(jsonPath, filepath.Ext(jsonPath))
	for index := 0; index <= maxPNGIndex; index++ {
		pngPath := fmt.Sprintf("%s-%04d.png", prefix, index)
		if _, err := os.Stat(pngPath); err != nil {
			if os.IsNotExist(err) {
				return true, nil
			}
			return false, fmt.Errorf("stat atlas PNG %s: %w", pngPath, err)
		}
	}
	return false, nil
}

func validateAtlas(atlasObj *atlas.TextureAtlas, expectedName string) error {
	if atlasObj.AtlasMeta.Name != expectedName {
		return fmt.Errorf("name is %q, want %q", atlasObj.AtlasMeta.Name, expectedName)
	}
	if len(atlasObj.Images) == 0 {
		return fmt.Errorf("no PNG sheets")
	}
	if len(atlasObj.ImagesMeta) == 0 {
		return fmt.Errorf("no image metadata")
	}
	frames := 0
	for buildingID, set := range atlasObj.ImagesMeta {
		if set == nil {
			return fmt.Errorf("building %d has no rotation set", buildingID)
		}
		for rotation, animation := range set.Animations {
			if animation == nil {
				return fmt.Errorf("building %d rotation %d has no animation", buildingID, rotation)
			}
			for _, frame := range animation.Images {
				pngIndex := frame.Metadata.PNGIndex
				if pngIndex < 0 || pngIndex >= len(atlasObj.Images) {
					return fmt.Errorf("building %d references PNG sheet %d", buildingID, pngIndex)
				}
				if frame.Sprite == nil {
					return fmt.Errorf("building %d has an unloaded sprite", buildingID)
				}
				frames++
			}
		}
	}
	if frames == 0 {
		return fmt.Errorf("no image frames")
	}
	return nil
}

func generateTextureAtlasCache(ts tileset, originalGameDir, cacheDir string) error {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}

	f, err := files.New(originalGameDir)
	if err != nil {
		return err
	}
	buildings, err := haeusercache.Load(originalGameDir)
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
