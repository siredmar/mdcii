//go:build raylib && !headless

package main

import (
	"flag"
	"log"

	raylibapp "github.com/siredmar/mdcii-engine/internal/app/raylib"
	"github.com/siredmar/mdcii-engine/internal/asset"
)

func main() {
	originalGameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	originalSave := flag.String("gam", "", "original Anno 1602 .gam/.szs savegame or scenario path to load")
	debugInfiniteResources := flag.Bool("debug-infinite-resources", false, "keep every producer supplied and drained so production animations run without a resource-transport chain")
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile while the renderer loop runs")
	cpuProfileDelay := flag.Duration("cpuprofile-delay", 0, "delay CPU profiling until renderer warmup completes")
	renderer := flag.String("renderer", "raylib", "renderer selected at build time")
	language := flag.String("language", "en", "display language: en or de")
	tilesetFlag := flag.String("tileset", "gfx", "tileset / zoom level: gfx (large 64x32), mgfx (medium 32x16), sgfx (small 16x8)")
	flag.Parse()

	if *renderer != "raylib" {
		log.Fatalf("renderer %q is not included in this build; omit -tags raylib for Ebiten", *renderer)
	}
	tileset, ok := asset.ParseTileset(*tilesetFlag)
	if !ok {
		log.Fatalf("invalid -tileset %q: must be one of gfx, mgfx, sgfx", *tilesetFlag)
	}

	if err := raylibapp.Run(raylibapp.Options{
		OriginalGameDir:        *originalGameDir,
		OriginalSave:           *originalSave,
		DebugInfiniteResources: *debugInfiniteResources,
		Tileset:                tileset,
		CPUProfile:             *cpuProfile,
		CPUProfileDelay:        *cpuProfileDelay,
		Language:               *language,
	}); err != nil {
		log.Fatal(err)
	}
}
