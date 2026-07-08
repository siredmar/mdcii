//go:build raylib

// Command mdcii-raylib runs the game with the raylib rendering backend. It
// shares the exact same core (internal/game, internal/ecs) and scene builder
// (internal/render) as the ebiten binary — only the renderer differs. Build:
//
//	go build -tags raylib ./cmd/mdcii-raylib
package main

import (
	"flag"
	"log"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/atlascache"
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/internal/originalsave"
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/internal/render/raylibbackend"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
)

const (
	screenW = 1280
	screenH = 720
	mapSize = 100
)

type app struct {
	state   *game.GameState
	builder *render.SceneBuilder
	backend *raylibbackend.Backend

	camX, camY float64
	zoom       float64
}

// noShadow disables radius dimming in the raylib view (the radius overlay is an
// ebiten HUD feature not ported here).
type noShadow struct{}

func (noShadow) BuildingShadowed(x, y float64) bool   { return false }
func (noShadow) WorldPointShadowed(x, y float64) bool { return false }

func (a *app) camera() render.Camera {
	return render.Camera{
		X: a.camX, Y: a.camY, Zoom: a.zoom,
		Rotation:   a.state.Rotation,
		TileWidth:  core.TileWidth,
		TileHeight: core.TileHeight,
		ScreenW:    screenW, ScreenH: screenH,
	}
}

func main() {
	gameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	savePath := flag.String("gam", "", "original .gam savegame to load")
	tilesetFlag := flag.String("tileset", "gfx", "tileset: gfx|mgfx|sgfx")
	flag.Parse()

	tileset, ok := core.ParseTileset(*tilesetFlag)
	if !ok {
		log.Fatalf("unknown tileset %q", *tilesetFlag)
	}
	core.SetTileset(tileset)

	atlasObj, err := atlascache.LoadTextureAtlas(tileset, *gameDir)
	if err != nil {
		log.Fatalln("load atlas:", err)
	}
	catalog, err := originalsave.LoadBuildingCatalog(*gameDir)
	if err != nil {
		log.Fatalln("load building catalog:", err)
	}
	originalsave.ApplyBuildingRadii(catalog)

	var state *game.GameState
	if *savePath != "" {
		state, err = originalsave.LoadGameStateWithCatalog(originalsave.Options{
			GameDir: *gameDir, GamPath: *savePath,
		}, catalog)
		if err != nil {
			log.Fatalln("load savegame:", err)
		}
	} else {
		state = game.NewGameState(mapgen.GenerateMap(mapSize, mapSize, time.Now().UnixNano()))
	}
	originalsave.ApplyFieldConfig(state, catalog)
	configureBuildingVisuals(state, hasAtlasID(atlasObj))
	state.EnsureStartingShip()

	a := &app{
		state:   state,
		builder: render.NewSceneBuilder(state),
		backend: raylibbackend.New(atlasObj),
		zoom:    1.0,
	}
	// Center camera on the map center (mirrors the ebiten binary).
	cx, cy := iso.TileToScreen(state.Map.Width/2, state.Map.Height/2, 0)
	a.camX = cx - float64(screenW)/2
	a.camY = cy - float64(screenH)/2

	rl.SetConfigFlags(rl.FlagWindowResizable | rl.FlagVsyncHint)
	rl.InitWindow(screenW, screenH, "mdcii-raylib")
	rl.SetTargetFPS(60)
	defer rl.CloseWindow()
	defer a.backend.Unload()

	last := time.Now()
	for !rl.WindowShouldClose() {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.1 {
			dt = 0.1
		}
		a.handleInput(dt)

		// Core simulation tick — identical order to the ebiten binary.
		a.state.UpdateProduction(dt)
		a.state.UpdateFields(dt)
		a.state.UpdateBuildingAnimations(dt)
		a.state.UpdateCarts(dt)
		a.state.UpdateShips(dt)

		cam := a.camera()
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(0x11, 0x22, 0x33, 0xFF))
		a.backend.DrawTerrain(a.state.Map, cam)
		a.backend.DrawScene(a.builder.Build(cam, noShadow{}))
		rl.DrawFPS(screenW-90, screenH-24)
		rl.EndDrawing()
	}
}

func (a *app) handleInput(dt float64) {
	// Zoom with mouse wheel.
	if wy := rl.GetMouseWheelMove(); wy != 0 {
		if wy > 0 {
			a.zoom *= 1.1
		} else {
			a.zoom /= 1.1
		}
		if a.zoom > 4.0 {
			a.zoom = 4.0
		}
		if a.zoom < 0.25 {
			a.zoom = 0.25
		}
	}
	// Keyboard camera pan.
	speed := 300.0 / a.zoom * dt
	if rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp) {
		a.camY -= speed
	}
	if rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown) {
		a.camY += speed
	}
	if rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft) {
		a.camX -= speed
	}
	if rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight) {
		a.camX += speed
	}
	// Middle/right-drag pan.
	if rl.IsMouseButtonDown(rl.MouseButtonMiddle) || rl.IsMouseButtonDown(rl.MouseButtonRight) {
		d := rl.GetMouseDelta()
		a.camX -= float64(d.X) / a.zoom
		a.camY -= float64(d.Y) / a.zoom
	}
	// World rotation with Q/E.
	if rl.IsKeyPressed(rl.KeyE) {
		a.state.Rotation = (a.state.Rotation + 1) % 4
		a.builder.Invalidate()
	}
	if rl.IsKeyPressed(rl.KeyQ) {
		a.state.Rotation = (a.state.Rotation + 3) % 4
		a.builder.Invalidate()
	}
}

// hasAtlasID builds an atlas-id predicate from the raw texture atlas metadata,
// without pulling in the ebiten animations package.
func hasAtlasID(atlasObj *atlas.TextureAtlas) func(int) bool {
	return func(id int) bool {
		if atlasObj == nil {
			return false
		}
		_, ok := atlasObj.ImagesMeta[id]
		return ok
	}
}

func configureBuildingVisuals(state *game.GameState, has func(int) bool) {
	catalog, err := game.LoadBuildingVisualCatalog("assets/building-visuals.json")
	if err != nil {
		return
	}
	if err := catalog.ValidateAtlasIDs(has); err != nil {
		log.Printf("building visual catalog: %v", err)
		return
	}
	state.SetBuildingVisualCatalog(catalog)
}
