//go:build !headless

package main

import (
	"flag"
	"fmt"
	"sort"
	"strings"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	"github.com/siredmar/mdcii-engine/internal/asset"
)

type rendererFunc func(appcore.Options) error

func run(defaultRenderer string, renderers map[string]rendererFunc) error {
	originalGameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	originalSave := flag.String("gam", "", "original Anno 1602 .gam/.szs savegame or scenario path to load")
	debugInfiniteResources := flag.Bool("debug-infinite-resources", false, "keep every producer supplied and drained so production animations run without a resource-transport chain")
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile while the renderer loop runs")
	cpuProfileDelay := flag.Duration("cpuprofile-delay", 0, "delay CPU profiling until renderer warmup completes")
	screenshot := flag.String("screenshot", "", "write the first fully rendered game viewport to this PNG file and exit")
	renderer := flag.String("renderer", defaultRenderer, "renderer: ebiten or raylib")
	language := flag.String("language", "en", "display language: en or de")
	tilesetFlag := flag.String("tileset", "gfx", "tileset / zoom level: gfx (large 64x32), mgfx (medium 32x16), sgfx (small 16x8)")
	flag.Parse()

	start, err := rendererFor(*renderer, renderers)
	if err != nil {
		return err
	}
	tileset, ok := asset.ParseTileset(*tilesetFlag)
	if !ok {
		return fmt.Errorf("invalid -tileset %q: must be one of gfx, mgfx, sgfx", *tilesetFlag)
	}

	return start(appcore.Options{
		OriginalGameDir:        *originalGameDir,
		OriginalSave:           *originalSave,
		DebugInfiniteResources: *debugInfiniteResources,
		Tileset:                tileset,
		CPUProfile:             *cpuProfile,
		CPUProfileDelay:        *cpuProfileDelay,
		ScreenshotPath:         *screenshot,
		Language:               *language,
	})
}

func rendererFor(name string, renderers map[string]rendererFunc) (rendererFunc, error) {
	start, ok := renderers[name]
	if ok {
		return start, nil
	}
	names := make([]string, 0, len(renderers))
	for candidate := range renderers {
		names = append(names, candidate)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("invalid -renderer %q: available renderers: %s", name, strings.Join(names, ", "))
}
