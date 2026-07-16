package main

import (
	"flag"
	"log"

	"github.com/siredmar/mdcii-engine/internal/app/headless"
	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
)

func main() {
	originalGameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	originalSave := flag.String("gam", "", "original Anno 1602 .gam/.szs savegame or scenario path to load")
	tilesetFlag := flag.String("tileset", "gfx", "tileset / zoom level: gfx (large 64x32), mgfx (medium 32x16), sgfx (small 16x8)")
	flag.Parse()

	tileset, ok := assetmodel.ParseTileset(*tilesetFlag)
	if !ok {
		log.Fatalf("invalid -tileset %q: must be one of gfx, mgfx, sgfx", *tilesetFlag)
	}
	if err := headless.Validate(headless.ValidateOptions{
		GameDir:  *originalGameDir,
		SavePath: *originalSave,
		Tileset:  tileset,
	}); err != nil {
		log.Fatal(err)
	}
}
