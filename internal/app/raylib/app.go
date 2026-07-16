//go:build raylib

package raylib

import (
	"fmt"
	"log"
	"sort"
	"time"

	imguibackend "github.com/AllenDang/cimgui-go/backend"
	imguiraylib "github.com/AllenDang/cimgui-go/backend/raylibbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	atlascache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildinganimation "github.com/siredmar/mdcii-engine/internal/game/building/animation"
	gameload "github.com/siredmar/mdcii-engine/internal/game/load"
	originalsave "github.com/siredmar/mdcii-engine/internal/game/load/anno1602"
	"github.com/siredmar/mdcii-engine/internal/game/logistics"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/production"
	"github.com/siredmar/mdcii-engine/internal/game/shipping"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderbuild "github.com/siredmar/mdcii-engine/internal/render/build"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
	raylibbackend "github.com/siredmar/mdcii-engine/internal/render/raylib"
	immediate "github.com/siredmar/mdcii-engine/internal/ui"
	gameui "github.com/siredmar/mdcii-engine/internal/ui/game"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
	raylibui "github.com/siredmar/mdcii-engine/internal/ui/raylib"
	worldgen "github.com/siredmar/mdcii-engine/internal/world/generate"
	minimapimage "github.com/siredmar/mdcii-engine/internal/world/minimap"
)

const (
	screenW = 1280
	screenH = 720
	mapSize = 100

	minimapSize   = 150.0
	minimapMargin = 12.0
	minimapLabelH = 18.0

	islandResourcesX     = 20.0
	islandResourcesY     = 86.0
	islandResourcesW     = 320.0
	islandResourceLineH  = 14.0
	debugOverlayX        = 20.0
	debugOverlayY        = 250.0
	debugOverlayW        = 360.0
	debugOverlayH        = 220.0
	selectedShipW        = 165.0
	selectedShipH        = 110.0
	selectedBuildingW    = 255.0
	selectedBuildingH    = 220.0
	selectedOverlayY     = 190.0
	selectedOverlayInset = 5.0
)

type app struct {
	state   *game.GameState
	systems *game.Schedule
	builder *renderbuild.SceneBuilder
	backend *raylibbackend.Backend
	minimap *minimapimage.Image

	camX, camY float64
	zoom       float64

	selectedTileActive bool
	selectedTileX      int
	selectedTileY      int

	showIslandResources bool
	debugOverlay        bool
	debugSelectedTileX  int
	debugSelectedTileY  int
	debugSelectedTile   bool
	debugSelectedField  ecs.EntityID
	debugSelectedProd   ecs.EntityID
	uiMouse             bool

	imguiTexture           imgui.TextureRef
	imguiViewport          imguiview.State
	renderTexture          rl.RenderTexture2D
	minimapTexture         rl.Texture2D
	minimapImguiTexture    imgui.TextureRef
	hasMinimapImguiTexture bool
	renderDeviceScale      float32
	drawTerrain            bool
}

type screenBounds struct {
	x, y, w, h float64
}

func (a *app) camera() render.Camera {
	screenW, screenH := a.renderSize()
	deviceScale := a.renderDeviceScale
	if deviceScale <= 0 {
		deviceScale = 1
	}
	return render.Camera{
		X: a.camX, Y: a.camY, Zoom: a.zoom * float64(deviceScale),
		Rotation:   a.state.Rotation,
		TileWidth:  assetmodel.TileWidth,
		TileHeight: assetmodel.TileHeight,
		ScreenW:    screenW, ScreenH: screenH,
	}
}

func (a *app) renderSize() (int, int) {
	width := int(a.renderTexture.Texture.Width)
	height := int(a.renderTexture.Texture.Height)
	if width > 0 && height > 0 {
		return width, height
	}
	windowWidth, windowHeight := currentScreenSize()
	return shellRenderSize(windowWidth, windowHeight, currentDeviceScale())
}

func (a *app) cursorOnUI(render.Camera) bool {
	return !a.mouseOverGameViewport()
}

func (a *app) mouseOverGameViewport() bool {
	mouse := rl.GetMousePosition()
	windowWidth, windowHeight := currentScreenSize()
	layout := imguiview.CalculateShellLayout(float32(windowWidth), float32(windowHeight), 1)
	return mouse.X >= layout.Game.X && mouse.X <= layout.Game.X+layout.Game.Width &&
		mouse.Y >= layout.Game.Y && mouse.Y <= layout.Game.Y+layout.Game.Height
}

func (a *app) viewportMouse() rl.Vector2 {
	m := rl.GetMousePosition()
	if a.imguiViewport.ImageSize.X <= 0 || a.imguiViewport.ImageSize.Y <= 0 {
		return m
	}
	width, height := a.renderSize()
	return rl.Vector2{
		X: (m.X - a.imguiViewport.ImagePos.X) * float32(width) / a.imguiViewport.ImageSize.X,
		Y: (m.Y - a.imguiViewport.ImagePos.Y) * float32(height) / a.imguiViewport.ImageSize.Y,
	}
}

func statusPanelBounds() screenBounds {
	r := gameui.StatusPanelRect()
	return screenBounds{x: r.X, y: r.Y, w: r.W, h: r.H}
}

func minimapBounds(cam render.Camera) screenBounds {
	return screenBounds{
		x: float64(cam.ScreenW) - minimapSize - minimapMargin - 4,
		y: minimapMargin - 4,
		w: minimapSize + 8,
		h: minimapSize + 8 + minimapLabelH,
	}
}

func (a *app) islandResourcesBounds() screenBounds {
	lines := 3
	if wares := a.state.AllWareNames(); len(wares) == 0 {
		lines++
	} else {
		lines += len(wares)
	}
	return screenBounds{
		x: islandResourcesX - 8,
		y: islandResourcesY - 8,
		w: islandResourcesW,
		h: float64(lines)*islandResourceLineH + 16,
	}
}

func debugOverlayBounds() screenBounds {
	return screenBounds{
		x: debugOverlayX - 8,
		y: debugOverlayY - 8,
		w: debugOverlayW,
		h: debugOverlayH,
	}
}

func selectedShipBounds(cam render.Camera) screenBounds {
	return screenBounds{
		x: float64(cam.ScreenW-170) - selectedOverlayInset,
		y: selectedOverlayY - selectedOverlayInset,
		w: selectedShipW,
		h: selectedShipH,
	}
}

func selectedBuildingBounds(cam render.Camera) screenBounds {
	return screenBounds{
		x: float64(cam.ScreenW-260) - selectedOverlayInset,
		y: selectedOverlayY - selectedOverlayInset,
		w: selectedBuildingW,
		h: selectedBuildingH,
	}
}

type Options struct {
	OriginalGameDir        string
	OriginalSave           string
	DebugInfiniteResources bool
	Tileset                assetmodel.Tileset
	CPUProfile             string
	CPUProfileDelay        time.Duration
}

func Run(opts Options) error {
	if opts.Tileset == "" {
		opts.Tileset = assetmodel.TilesetGfx
	}
	assetmodel.SetTileset(opts.Tileset)

	atlasObj, err := atlascache.LoadTextureAtlas(opts.Tileset, opts.OriginalGameDir)
	if err != nil {
		return fmt.Errorf("load atlas: %w", err)
	}
	catalog, err := originalsave.LoadBuildingCatalog(opts.OriginalGameDir)
	if err != nil {
		return fmt.Errorf("load building catalog: %w", err)
	}
	originalsave.ApplyBuildingRadii(catalog)

	var state *game.GameState
	if opts.OriginalSave != "" {
		var loader gameload.Loader = originalsave.NewLoader(opts.OriginalGameDir, catalog)
		state, err = loader.Load(opts.OriginalSave)
		if err != nil {
			return fmt.Errorf("load savegame: %w", err)
		}
	} else {
		state = game.NewGameState(worldgen.Generate(mapSize, mapSize, time.Now().UnixNano()))
	}
	originalsave.ApplyFieldConfig(state, catalog)
	state.DebugInfiniteResources = opts.DebugInfiniteResources
	configureBuildingVisuals(state, hasDrawableAtlasID(atlasObj))
	state.EnsureStartingShip()

	a := &app{
		state:       state,
		systems:     game.NewSchedule(production.New(), buildinganimation.New(), logistics.New(), shipping.New()),
		builder:     renderbuild.NewSceneBuilder(state),
		backend:     raylibbackend.New(atlasObj),
		minimap:     minimapimage.New(state.Map),
		zoom:        1.0,
		drawTerrain: opts.OriginalSave == "",
	}
	a.systems.Initialize(state)
	// Center camera on the map center (mirrors the ebiten binary).
	cx, cy := iso.TileToScreen(state.Map.Width/2, state.Map.Height/2, 0)
	a.camX = cx - float64(screenW)/2
	a.camY = cy - float64(screenH)/2

	uiBackend := imguiraylib.NewRaylibBackend()
	if _, err := imguibackend.CreateBackend[imguiraylib.RaylibBackendFlags](uiBackend); err != nil {
		return fmt.Errorf("create ImGui backend: %w", err)
	}
	uiBackend.SetConfigFlags(
		imguiraylib.RaylibBackendFlagsVsyncHint,
		imguiraylib.RaylibBackendFlagsResizable,
	)
	uiBackend.SetBgColor(imgui.NewVec4(0.07, 0.10, 0.14, 1))
	stopCPUProfile, err := profileutil.StartCPU(opts.CPUProfile, opts.CPUProfileDelay)
	if err != nil {
		return fmt.Errorf("start CPU profile: %w", err)
	}
	defer stopCPUProfile()
	uiBackend.CreateWindow("mdcii-raylib", screenW, screenH)

	uiBackend.SetAfterCreateContextHook(func() {
		a.ensureRenderTexture(uiBackend)
		a.ensureMinimapTexture(uiBackend)
	})
	uiBackend.SetBeforeDestroyContextHook(func() {
		a.releaseGraphicsResources(uiBackend)
	})
	uiBackend.SetBeforeImGuiRenderHook(func() {
		a.renderGame(uiBackend)
	})

	last := time.Now()
	uiBackend.SetBeforeRenderHook(func() {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.1 {
			dt = 0.1
		}
		a.handleInput(dt)

		// Core simulation tick — identical order to the ebiten binary.
		a.systems.Update(a.state, dt)
	})
	uiBackend.Run(func() {
		status := a.statusPanel()
		state := imguiview.Draw(imguiview.Frame{
			Texture:        a.imguiTexture,
			MinimapTexture: a.minimapImguiTexture,
			HasMinimap:     a.hasMinimapImguiTexture,
			FlipV:          true,
			Shell:          true,
			Scale:          1,
			StatusText: fmt.Sprintf(
				"Ready  |  Treasury: 18,500  |  Population: %d  |  Zoom: %.2fx  |  Raylib renderer",
				status.Population,
				a.zoom,
			),
			OnReset: a.resetCamera,
		})
		if state.MinimapClicked {
			a.warpToMinimap(state.MinimapX, state.MinimapY)
		}
		a.imguiViewport = state
	})
	return nil
}

func (a *app) releaseGraphicsResources(uiBackend *imguiraylib.RaylibBackend) {
	if a.renderTexture.Texture.Width > 0 {
		uiBackend.DeleteTexture(a.imguiTexture)
		rl.UnloadRenderTexture(a.renderTexture)
		a.renderTexture = rl.RenderTexture2D{}
		a.imguiTexture = imgui.TextureRef{}
	}
	if a.hasMinimapImguiTexture {
		uiBackend.DeleteTexture(a.minimapImguiTexture)
		a.minimapImguiTexture = imgui.TextureRef{}
		a.hasMinimapImguiTexture = false
	}
	a.unloadMinimapTexture()
	a.backend.Unload()
}

func (a *app) ensureRenderTexture(uiBackend *imguiraylib.RaylibBackend) {
	windowWidth, windowHeight := currentScreenSize()
	deviceScale := currentDeviceScale()
	width, height := shellRenderSize(windowWidth, windowHeight, deviceScale)
	if width <= 0 || height <= 0 {
		return
	}
	if int(a.renderTexture.Texture.Width) == width && int(a.renderTexture.Texture.Height) == height && a.renderDeviceScale == deviceScale {
		return
	}
	hadTexture := a.renderTexture.Texture.Width > 0
	oldCamera := a.camera()
	centerX := oldCamera.X + float64(oldCamera.ScreenW)/2/oldCamera.Zoom
	centerY := oldCamera.Y + float64(oldCamera.ScreenH)/2/oldCamera.Zoom
	oldTexture := a.renderTexture
	oldRef := a.imguiTexture
	newTexture := rl.LoadRenderTexture(int32(width), int32(height))
	newRef := uiBackend.CreateTextureFromTexture2D(newTexture.Texture)
	if oldTexture.Texture.Width > 0 {
		uiBackend.DeleteTexture(oldRef)
		rl.UnloadRenderTexture(oldTexture)
	}
	a.renderTexture = newTexture
	a.imguiTexture = newRef
	a.renderDeviceScale = deviceScale
	if hadTexture {
		newCamera := a.camera()
		a.camX = centerX - float64(newCamera.ScreenW)/2/newCamera.Zoom
		a.camY = centerY - float64(newCamera.ScreenH)/2/newCamera.Zoom
	} else {
		a.centerCameraOnMapTile(a.state.Map.Width/2, a.state.Map.Height/2)
	}
}

func (a *app) renderGame(uiBackend *imguiraylib.RaylibBackend) {
	a.ensureRenderTexture(uiBackend)
	rl.BeginTextureMode(a.renderTexture)
	rl.DisableDepthTest()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAlpha)
	rl.ClearBackground(rl.NewColor(0x11, 0x22, 0x33, 0xFF))
	cam := a.camera()
	a.backend.DrawDeepWater(cam)
	if a.drawTerrain {
		a.backend.DrawTerrain(a.state.Map, cam)
	}
	scene := a.builder.Build(cam, a)
	if item, ok := a.buildPreviewItem(cam); ok {
		scene.Items = append(scene.Items, item)
	}
	a.backend.DrawScene(scene)
	a.backend.DrawOverlay(a.overlay(cam))
	rl.EndBlendMode()
	rl.EndTextureMode()
}

func (a *app) resetCamera() {
	a.centerCameraOnMapTile(a.state.Map.Width/2, a.state.Map.Height/2)
}

func (a *app) warpToMinimap(normalizedX, normalizedY float32) {
	mapWidth, mapHeight := a.state.Map.Width, a.state.Map.Height
	tileX, tileY, ok := minimapimage.TileAt(normalizedX, normalizedY, mapWidth, mapHeight)
	if !ok {
		return
	}
	a.centerCameraOnMapTile(tileX, tileY)
}

func (a *app) centerCameraOnMapTile(tileX, tileY int) {
	mapWidth, mapHeight := a.state.Map.Width, a.state.Map.Height
	viewX, viewY := iso.RotateTile(tileX, tileY, mapWidth, mapHeight, (4-a.state.Rotation)%4)
	worldX, worldY := iso.TileToScreen(viewX, viewY, 0)
	worldY += float64(assetmodel.TileHeight) / 2
	cam := a.camera()
	a.camX = worldX - float64(cam.ScreenW)/2/cam.Zoom
	a.camY = worldY - float64(cam.ScreenH)/2/cam.Zoom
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
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		if a.cursorOnUI(a.camera()) {
			return
		} else if a.debugOverlay {
			a.handleDebugOverlayWorldClick()
		} else {
			a.selectTileUnderCursor()
		}
	}
	// World rotation with Q/E.
	if rl.IsKeyPressed(rl.KeyE) {
		if a.state.Mode == game.ModeBuild {
			a.state.BuildRotation = (a.state.BuildRotation + 1) % 4
		} else {
			a.state.Rotation = (a.state.Rotation + 1) % 4
			a.builder.Invalidate()
		}
	}
	if rl.IsKeyPressed(rl.KeyQ) {
		if a.state.Mode == game.ModeBuild {
			a.state.BuildRotation = (a.state.BuildRotation + 3) % 4
		} else {
			a.state.Rotation = (a.state.Rotation + 3) % 4
			a.builder.Invalidate()
		}
	}
	a.handleBuildHotkeys()
}

func (a *app) overlay(cam render.Camera) *render.Overlay {
	o := &render.Overlay{
		Camera:    cam,
		MapWidth:  a.state.Map.Width,
		MapHeight: a.state.Map.Height,
		Text: []render.ScreenText{
			{X: float64(cam.ScreenW - 72), Y: float64(cam.ScreenH - 22), Text: fmt.Sprintf("FPS %d", rl.GetFPS()), Size: 12, R: 0x00, G: 0xE0, B: 0x00, A: 0xFF},
		},
	}
	if a.selectedTileActive {
		o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{
			TileX: a.selectedTileX, TileY: a.selectedTileY,
			R: 0x40, G: 0xA0, B: 0xFF, A: 0x70,
		})
		o.Text = append(o.Text, render.ScreenText{
			X: 16, Y: statusPanelBounds().y + statusPanelBounds().h + 4,
			Text: fmt.Sprintf("selected tile %d,%d", a.selectedTileX, a.selectedTileY),
			Size: 12, R: 0xD0, G: 0xD0, B: 0xD0, A: 0xFF,
		})
	}
	a.appendRadiusOverlay(o, cam)
	a.appendEditPreview(o, cam)
	a.appendDebugWorldOverlay(o)
	a.appendIslandResourcesOverlay(o, cam)
	a.appendDebugOverlay(o)
	a.appendSelectedShipOverlay(o, cam)
	a.appendSelectedBuildingOverlay(o, cam)
	return o
}

func (a *app) drawStatusPanel(cam render.Camera) {
	draw, _ := a.buildUIFrame(cam)
	raylibui.New().Draw(draw)
}

func (a *app) updateUICapture(cam render.Camera) {
	_, a.uiMouse = a.buildUIFrame(cam)
}

func (a *app) buildUIFrame(cam render.Camera) (immediate.DrawData, bool) {
	input := raylibui.InputFrame(cam.ScreenW, cam.ScreenH, 0)
	m := a.viewportMouse()
	input.MouseX = float64(m.X)
	input.MouseY = float64(m.Y)
	return gameui.BuildFrame(input, gameui.Frame{
		Status: a.statusPanel(),
	})
}

func (a *app) statusPanel() gameui.StatusPanel {
	tx, ty, _, _ := a.cursorMapTile()
	pop := 0
	for _, id := range a.state.World.Query("game.SettlementComp") {
		if sc, ok := ecs.GetComponent[game.SettlementComp](a.state.World, id); ok {
			pop += sc.Population
		}
	}
	return gameui.StatusPanel{
		Rect:          gameui.StatusPanelRect(),
		Title:         "Raylib renderer",
		Mode:          a.modeLabel(),
		Population:    pop,
		TileX:         tx,
		TileY:         ty,
		Zoom:          a.zoom,
		ViewRotation:  a.state.Rotation,
		BuildRotation: a.state.BuildRotation,
	}
}

func (a *app) selectTileUnderCursor() {
	tx, ty, worldX, worldY := a.cursorMapTile()
	if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
		a.selectedTileActive = false
		a.state.SelectedBuilding = 0
		a.state.SelectedShip = 0
		return
	}
	a.selectedTileActive = true
	a.selectedTileX = tx
	a.selectedTileY = ty
	if a.state.Mode == game.ModeBuild {
		if a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty) {
			a.state.PlaceBuilding(a.state.SelectedBuildingType, tx, ty)
			a.builder.Invalidate()
		}
		return
	}
	if a.state.Mode == game.ModeRoad {
		if a.state.PlaceRoad(tx, ty) != 0 {
			a.builder.Invalidate()
		}
		return
	}
	if a.state.Mode == game.ModeDelete {
		a.deleteAtTile(tx, ty)
		return
	}
	if shipID, found := a.state.GetShipAtTile(tx, ty); found {
		a.state.SelectedShip = shipID
		a.state.SelectedBuilding = 0
		return
	}
	if buildingID, found := a.state.GetBuildingAtTile(tx, ty); found {
		a.state.SelectedBuilding = buildingID
		a.state.SelectedShip = 0
		return
	}
	if a.state.SelectedShip != 0 {
		a.state.MoveShip(a.state.SelectedShip, worldX, worldY)
		return
	}
	a.state.SelectedBuilding = 0
	a.state.SelectedShip = 0
}

func (a *app) handleBuildHotkeys() {
	if rl.IsKeyPressed(rl.KeyEscape) {
		a.state.Mode = game.ModeNormal
		return
	}
	if rl.IsKeyPressed(rl.KeyOne) {
		a.enterBuildMode(core.House)
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		a.enterBuildMode(core.Woodcutter)
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		a.enterBuildMode(core.Farm)
	}
	if rl.IsKeyPressed(rl.KeyFour) {
		a.enterBuildMode(core.Field)
	}
	if rl.IsKeyPressed(rl.KeyFive) {
		a.enterBuildMode(core.Tree)
	}
	if rl.IsKeyPressed(rl.KeySix) {
		a.state.Mode = game.ModeRoad
		a.state.SelectedBuilding = 0
		a.state.SelectedShip = 0
	}
	if rl.IsKeyPressed(rl.KeySeven) {
		a.enterBuildMode(core.Harbor)
	}
	if rl.IsKeyPressed(rl.KeyEight) {
		a.enterBuildMode(core.Marketplace)
	}
	if rl.IsKeyPressed(rl.KeyNine) {
		a.enterBuildMode(core.FisherHut)
	}
	if rl.IsKeyPressed(rl.KeyDelete) || rl.IsKeyPressed(rl.KeyBackspace) {
		a.state.Mode = game.ModeDelete
		a.state.SelectedBuilding = 0
		a.state.SelectedShip = 0
	}
	if rl.IsKeyPressed(rl.KeyR) {
		a.showIslandResources = !a.showIslandResources
	}
	if rl.IsKeyPressed(rl.KeyO) {
		a.debugOverlay = !a.debugOverlay
	}
}

func (a *app) enterBuildMode(btype core.BuildingType) {
	a.state.Mode = game.ModeBuild
	a.state.SelectedBuildingType = btype
	a.state.SelectedBuilding = 0
	a.state.SelectedShip = 0
}

func (a *app) cursorMapTile() (tx, ty int, worldX, worldY float64) {
	cam := a.camera()
	m := a.viewportMouse()
	worldX = (float64(m.X)-float64(cam.ScreenW)/2*(1-cam.Zoom))/cam.Zoom + cam.X
	worldY = (float64(m.Y)-float64(cam.ScreenH)/2*(1-cam.Zoom))/cam.Zoom + cam.Y
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty = iso.RotateTile(vx, vy, a.state.Map.Width, a.state.Map.Height, a.state.Rotation)
	return tx, ty, worldX, worldY
}

func (a *app) deleteAtTile(tx, ty int) {
	id, found := a.state.GetBuildingAtTile(tx, ty)
	if !found {
		return
	}
	bc, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id)
	if !ok {
		return
	}
	if bc.Type == core.Road {
		if pos, ok := ecs.GetComponent[game.PositionComp](a.state.World, id); ok {
			a.state.DeleteRoad(pos.X, pos.Y)
		}
	} else {
		a.state.DeleteBuilding(id)
	}
	a.state.SelectedBuilding = 0
	a.state.SelectedShip = 0
	a.builder.Invalidate()
}

func (a *app) handleDebugOverlayWorldClick() {
	a.state.EnsureFieldBackedTiles()
	tx, ty, _, _ := a.cursorMapTile()
	a.debugSelectedTileX = tx
	a.debugSelectedTileY = ty
	a.debugSelectedTile = true
	a.debugSelectedField = 0

	if fieldID, ok := a.debugFieldAtTile(tx, ty); ok {
		field, _ := ecs.GetComponent[game.FieldComp](a.state.World, fieldID)
		a.debugSelectedField = fieldID
		a.debugSelectedProd = field.FarmID
		if a.debugSelectedProd == 0 {
			if producerID, ok := a.debugProducerForField(fieldID); ok {
				a.debugSelectedProd = producerID
			}
		}
		return
	}
	if growthID, ok := a.debugGrowthAtTile(tx, ty); ok {
		a.debugSelectedField = growthID
		a.debugSelectedProd = 0
		return
	}
	if id, ok := a.debugProducerAtTile(tx, ty); ok {
		a.debugSelectedProd = id
		return
	}
	a.debugSelectedProd = 0
}

func (a *app) debugFieldAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range a.state.World.Query("game.FieldComp", "game.PositionComp") {
		if a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *app) debugGrowthAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range a.state.World.Query("game.PositionComp", "game.BuildingComp") {
		if a.state.IsGrowthTile(id) && a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *app) debugProducerForField(fieldID ecs.EntityID) (ecs.EntityID, bool) {
	for _, id := range a.state.World.Query("game.PositionComp", "game.BuildingComp", "game.BuildRangeComp") {
		for _, targetID := range a.state.FieldTargetsForProducer(id) {
			if targetID == fieldID {
				return id, true
			}
		}
	}
	return 0, false
}

func (a *app) debugProducerAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range a.state.World.Query("game.PositionComp", "game.BuildingComp") {
		if a.state.IsFieldBackedProducer(id) && a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *app) debugEntityCoversTile(id ecs.EntityID, tx, ty int) bool {
	pos, ok := ecs.GetComponent[game.PositionComp](a.state.World, id)
	if !ok {
		return false
	}
	width, height := 1, 1
	if bc, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id); ok {
		width = bc.Width
		height = bc.Height
	}
	return tx >= pos.X && tx < pos.X+width && ty >= pos.Y && ty < pos.Y+height
}

func (a *app) appendEditPreview(o *render.Overlay, cam render.Camera) {
	if a.state.Mode != game.ModeBuild && a.state.Mode != game.ModeRoad && a.state.Mode != game.ModeDelete {
		return
	}
	if a.cursorOnUI(cam) {
		return
	}
	tx, ty, _, _ := a.cursorMapTile()
	if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
		return
	}
	if a.state.Mode == game.ModeRoad {
		canPlace := a.state.Map.InBounds(tx, ty) && a.state.Map.IsLand(tx, ty) && !a.state.HasRoad(tx, ty)
		r, g, b := previewColor(canPlace)
		o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{TileX: tx, TileY: ty, R: r, G: g, B: b, A: 0x80})
		a.appendOverlayText(o, "road: left-click place  Esc cancel", 16, 54)
		return
	}
	if a.state.Mode == game.ModeDelete {
		_, canDelete := a.state.GetBuildingAtTile(tx, ty)
		r, g, b := previewColor(canDelete)
		o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{TileX: tx, TileY: ty, R: r, G: g, B: b, A: 0x80})
		a.appendOverlayText(o, "delete: left-click remove  Esc cancel", 16, 54)
		return
	}
	canPlace := a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty)
	r, g, b, alpha := uint8(0xFF), uint8(0x20), uint8(0x20), uint8(0x80)
	if canPlace {
		r, g, b = 0x20, 0xD8, 0x40
	}
	def := core.BuildingDefs[a.state.SelectedBuildingType]
	w, h := game.RotatedFootprint(def.Width, def.Height, a.state.BuildRotation)
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{
				TileX: tx + dx, TileY: ty + dy,
				R: r, G: g, B: b, A: alpha,
			})
		}
	}
	a.appendOverlayText(o, fmt.Sprintf("build: %s  Q/E rotate  Esc cancel", def.Name), 16, 54)
}

func (a *app) buildPreviewItem(cam render.Camera) (render.DrawItem, bool) {
	if a.state.Mode != game.ModeBuild {
		return render.DrawItem{}, false
	}
	if a.cursorOnUI(cam) {
		return render.DrawItem{}, false
	}
	tx, ty, _, _ := a.cursorMapTile()
	if !a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty) {
		return render.DrawItem{}, false
	}
	atlasID, ok := a.state.AtlasBuildingIDForType(a.state.SelectedBuildingType)
	hasVisual := ok
	if !hasVisual && a.state.SelectedBuildingType != core.Tree {
		return render.DrawItem{}, false
	}
	def := core.BuildingDefs[a.state.SelectedBuildingType]
	width, height := game.RotatedFootprint(def.Width, def.Height, a.state.BuildRotation)
	pos := game.PositionComp{X: tx, Y: ty}
	bc := game.BuildingComp{
		Type:     a.state.SelectedBuildingType,
		Width:    width,
		Height:   height,
		Rotation: a.state.BuildRotation,
		Built:    true,
	}
	offX, offY := 0, 0
	if hasVisual {
		def := core.BuildingDefs[a.state.SelectedBuildingType]
		offX, offY = layout.AnchorTileOffset(def.Width, def.Height, a.state.BuildRotation)
	}
	vx, vy := iso.RotateTile(tx+offX, ty+offY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	return render.DrawItem{
		Kind:         render.ItemBuilding,
		Depth:        game.BuildingDrawDepth(pos, bc, a.state.Map.Width, a.state.Map.Height, cam.Rotation) + 0.01,
		Layer:        2,
		TileVX:       vx,
		TileVY:       vy,
		AtlasID:      atlasID,
		Frame:        int(time.Now().UnixMilli() / 120),
		HasVisual:    hasVisual,
		BuildingRot:  a.state.BuildRotation,
		ViewRotation: cam.Rotation,
		BuildingType: int(a.state.SelectedBuildingType),
		IsTree:       a.state.SelectedBuildingType == core.Tree,
	}, true
}

func (a *app) appendRadiusOverlay(o *render.Overlay, cam render.Camera) {
	minX, minY, maxX, maxY, r2, ok := a.radiusContext()
	if !ok {
		return
	}
	rot := a.state.Rotation
	mapW, mapH := a.state.Map.Width, a.state.Map.Height
	viewW, viewH := renderplan.RotatedMapSize(mapW, mapH, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		cam.X, cam.Y, cam.Zoom, viewW, viewH, cam.ScreenW, cam.ScreenH, renderplan.TerrainCullMargin)
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := renderplan.ViewTileToMapTile(vx, vy, mapW, mapH, (4-rot)%4)
			if pointInFootprintRadius(float64(mx), float64(my), minX, minY, maxX, maxY, r2) {
				continue
			}
			o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{
				TileX: mx, TileY: my,
				R: 0x00, G: 0x00, B: 0x00, A: 0x35,
			})
		}
	}
}

func (a *app) radiusContext() (minX, minY, maxX, maxY, r2 float64, ok bool) {
	var radius float64
	switch {
	case a.state.Mode == game.ModeBuild:
		if a.cursorOnUI(a.camera()) {
			return 0, 0, 0, 0, 0, false
		}
		tx, ty, _, _ := a.cursorMapTile()
		if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
			return 0, 0, 0, 0, 0, false
		}
		def, exists := core.BuildingDefs[a.state.SelectedBuildingType]
		if !exists || def.Production.Radius <= 0 {
			return 0, 0, 0, 0, 0, false
		}
		w, h := game.RotatedFootprint(def.Width, def.Height, a.state.BuildRotation)
		minX, minY = float64(tx), float64(ty)
		maxX, maxY = float64(tx+w-1), float64(ty+h-1)
		radius = float64(def.Production.Radius)
	case a.state.SelectedBuilding != 0:
		pos, posOK := ecs.GetComponent[game.PositionComp](a.state.World, a.state.SelectedBuilding)
		bc, bcOK := ecs.GetComponent[game.BuildingComp](a.state.World, a.state.SelectedBuilding)
		if !posOK || !bcOK || bc.Type == core.Road {
			return 0, 0, 0, 0, 0, false
		}
		radius = a.buildingCoverageRadius(a.state.SelectedBuilding, bc.Type)
		if radius <= 0 {
			return 0, 0, 0, 0, 0, false
		}
		minX, minY = float64(pos.X), float64(pos.Y)
		maxX, maxY = float64(pos.X+bc.Width-1), float64(pos.Y+bc.Height-1)
	default:
		return 0, 0, 0, 0, 0, false
	}
	effective := radius + 0.5
	return minX, minY, maxX, maxY, effective * effective, true
}

func (a *app) buildingCoverageRadius(id ecs.EntityID, btype core.BuildingType) float64 {
	if br, ok := ecs.GetComponent[game.BuildRangeComp](a.state.World, id); ok && br.Range > 0 {
		return float64(br.Range)
	}
	if _, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); ok {
		return 0
	}
	if def, ok := core.BuildingDefs[btype]; ok && def.Production.Radius > 0 {
		return float64(def.Production.Radius)
	}
	return 0
}

// BuildingShadowed implements render.Shadower for raylib scene generation.
func (a *app) BuildingShadowed(centerX, centerY float64) bool {
	minX, minY, maxX, maxY, r2, ok := a.radiusContext()
	if !ok {
		return false
	}
	return !pointInFootprintRadius(centerX, centerY, minX, minY, maxX, maxY, r2)
}

// WorldPointShadowed implements render.Shadower for moving actor positions.
func (a *app) WorldPointShadowed(worldX, worldY float64) bool {
	minX, minY, maxX, maxY, r2, ok := a.radiusContext()
	if !ok {
		return false
	}
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	mx, my := viewTileToMapTile(vx, vy, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	return !pointInFootprintRadius(float64(mx), float64(my), minX, minY, maxX, maxY, r2)
}

func viewTileToMapTile(vx, vy, mapW, mapH, rotation int) (int, int) {
	return renderplan.ViewTileToMapTile(vx, vy, mapW, mapH, rotation)
}

func isRoadEntity(world *ecs.World, id ecs.EntityID, bc *game.BuildingComp) bool {
	if bc != nil && bc.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[game.RoadComp](world, id)
	return ok
}

func pointInFootprintRadius(mx, my, minX, minY, maxX, maxY, r2 float64) bool {
	dx := 0.0
	if mx < minX {
		dx = minX - mx
	} else if mx > maxX {
		dx = mx - maxX
	}
	dy := 0.0
	if my < minY {
		dy = minY - my
	} else if my > maxY {
		dy = my - maxY
	}
	return dx*dx+dy*dy <= r2
}

func (a *app) appendDebugWorldOverlay(o *render.Overlay) {
	if !a.debugOverlay {
		return
	}
	a.appendTargetableFieldHighlights(o)
	if a.debugSelectedTile {
		o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{
			TileX: a.debugSelectedTileX, TileY: a.debugSelectedTileY,
			R: 0x40, G: 0xA0, B: 0xFF, A: 0x70,
		})
	}
}

func (a *app) appendTargetableFieldHighlights(o *render.Overlay) {
	if a.debugSelectedProd == 0 {
		return
	}
	for _, id := range a.state.FieldTargetsForProducer(a.debugSelectedProd) {
		field, ok := ecs.GetComponent[game.FieldComp](a.state.World, id)
		if !ok {
			continue
		}
		pos, ok := ecs.GetComponent[game.PositionComp](a.state.World, id)
		if !ok || !a.state.ProducerTileInRange(a.debugSelectedProd, pos.X, pos.Y) {
			continue
		}
		r, g, b, alpha := uint8(0xD8), uint8(0x24), uint8(0x18), uint8(0x85)
		switch {
		case field.State == game.FieldReady && !field.Harvesting:
			r, g, b, alpha = 0x28, 0xC8, 0x40, 0x95
		case field.State == game.FieldInitial || field.State == game.FieldGrowing:
			r, g, b, alpha = 0xFF, 0xD0, 0x20, 0x95
		}
		o.TileDiamonds = append(o.TileDiamonds, render.TileDiamond{
			TileX: pos.X, TileY: pos.Y,
			R: r, G: g, B: b, A: alpha,
		})
	}
}

func (a *app) drawMinimap(cam render.Camera) {
	if !rl.IsTextureValid(a.minimapTexture) {
		return
	}
	bounds := minimapBounds(cam)
	x := bounds.x + 4
	y := bounds.y + 4
	rl.DrawRectangle(int32(bounds.x), int32(bounds.y), int32(bounds.w), int32(bounds.h), rl.NewColor(0x08, 0x14, 0x18, 0xDD))
	rl.DrawTexturePro(
		a.minimapTexture,
		rl.NewRectangle(0, 0, float32(a.minimapTexture.Width), float32(a.minimapTexture.Height)),
		rl.NewRectangle(float32(x), float32(y), minimapSize, minimapSize),
		rl.Vector2{}, 0, rl.White,
	)
	rl.DrawText("map", int32(x), int32(y+minimapSize+8), 12, rl.White)
}

func (a *app) ensureMinimapTexture(uiBackend *imguiraylib.RaylibBackend) {
	if rl.IsTextureValid(a.minimapTexture) || a.minimap == nil || a.minimap.Width <= 0 || a.minimap.Height <= 0 {
		if rl.IsTextureValid(a.minimapTexture) && !a.hasMinimapImguiTexture {
			a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
			a.hasMinimapImguiTexture = true
		}
		return
	}
	imageData := rl.GenImageColor(a.minimap.Width, a.minimap.Height, rl.Blank)
	a.minimapTexture = rl.LoadTextureFromImage(imageData)
	rl.UnloadImage(imageData)
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UpdateTexture(a.minimapTexture, a.minimap.Pixels)
		rl.SetTextureFilter(a.minimapTexture, rl.FilterBilinear)
		rl.SetTextureWrap(a.minimapTexture, rl.WrapClamp)
		a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
		a.hasMinimapImguiTexture = true
	}
}

func (a *app) unloadMinimapTexture() {
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UnloadTexture(a.minimapTexture)
		a.minimapTexture = rl.Texture2D{}
	}
}

func (a *app) viewportCenterTile(cam render.Camera) (int, int) {
	worldX := cam.X + float64(cam.ScreenW)/2
	worldY := cam.Y + float64(cam.ScreenH)/2
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	return iso.RotateTile(vx, vy, a.state.Map.Width, a.state.Map.Height, a.state.Rotation)
}

func (a *app) currentIslandID(cam render.Camera) int {
	if a.state.SelectedBuilding != 0 {
		if island, ok := ecs.GetComponent[game.IslandComp](a.state.World, a.state.SelectedBuilding); ok && island.IslandID != 0 {
			return island.IslandID
		}
	}
	tx, ty := a.viewportCenterTile(cam)
	return a.state.IslandIDAtTile(tx, ty)
}

func (a *app) appendIslandResourcesOverlay(o *render.Overlay, cam render.Camera) {
	if !a.showIslandResources {
		return
	}
	currentID := a.currentIslandID(cam)
	wares := a.state.AllWareNames()

	var res *game.IslandResourceComp
	if currentID != 0 {
		if r, _, ok := a.state.IslandResources(currentID); ok {
			res = r
		}
	}

	x, y := islandResourcesX, islandResourcesY
	bounds := a.islandResourcesBounds()
	o.Rects = append(o.Rects, render.ScreenRect{
		X: bounds.x, Y: bounds.y,
		W: bounds.w, H: bounds.h,
		R: 0x11, G: 0x11, B: 0x11, A: 0xE0,
	})

	a.appendOverlayText(o, "Island Resources", x, y)
	y += islandResourceLineH
	a.appendOverlayText(o, "R hides", x, y)
	y += islandResourceLineH

	if currentID == 0 || res == nil {
		a.appendOverlayText(o, "no island in view", x, y)
		return
	}

	a.appendOverlayText(o, fmt.Sprintf("Island %d %s  cap %.0f  providers %d",
		res.IslandID, a.state.IslandName(res.IslandID), res.Capacity, res.Providers), x, y)
	y += islandResourceLineH

	if len(wares) == 0 {
		a.appendOverlayText(o, "  (no resources in game)", x, y)
		return
	}
	for _, ware := range wares {
		a.appendOverlayText(o, fmt.Sprintf("  %s: %.0f", ware, res.Wares[ware]), x, y)
		y += islandResourceLineH
	}
}

func (a *app) appendDebugOverlay(o *render.Overlay) {
	if !a.debugOverlay {
		return
	}
	x, y := debugOverlayX, debugOverlayY
	bounds := debugOverlayBounds()
	o.Rects = append(o.Rects, render.ScreenRect{
		X: bounds.x, Y: bounds.y, W: bounds.w, H: bounds.h,
		R: 0x08, G: 0x14, B: 0x18, A: 0xDD,
	})
	a.appendOverlayText(o, "Debug Overlay (O)", x, y)
	y += 18
	a.appendOverlayText(o, "[x] farms/woodworkers", x, y)
	y += 22

	if a.debugSelectedTile {
		a.appendOverlayText(o, fmt.Sprintf("selected tile: %d,%d", a.debugSelectedTileX, a.debugSelectedTileY), x, y)
		y += 14
		if id, ok := a.state.GetBuildingAtTile(a.debugSelectedTileX, a.debugSelectedTileY); ok {
			a.appendOverlayText(o, a.debugCODLine(id), x, y)
			y += 14
		}
	}
	if a.debugSelectedField != 0 {
		for _, line := range a.debugFieldLines(a.debugSelectedField) {
			a.appendOverlayText(o, line, x, y)
			y += 14
		}
	}
	if a.debugSelectedProd == 0 {
		if a.debugSelectedTile {
			a.appendOverlayText(o, "no farm/woodworker data at tile", x, y)
		} else {
			a.appendOverlayText(o, "click a farm, woodcutter, field, or tree", x, y)
		}
		return
	}
	a.appendOverlayText(o, a.debugProducerLine(a.debugSelectedProd), x, y)
	y += 16
	for _, line := range a.debugWorkerLines(a.debugSelectedProd) {
		a.appendOverlayText(o, line, x, y)
		y += 14
	}
}

func (a *app) modeLabel() string {
	switch a.state.Mode {
	case game.ModeBuild:
		if def, ok := core.BuildingDefs[a.state.SelectedBuildingType]; ok {
			return "build " + def.Name
		}
		return "build"
	case game.ModeRoad:
		return "road"
	case game.ModeDelete:
		return "delete"
	default:
		return "select"
	}
}

func previewColor(ok bool) (uint8, uint8, uint8) {
	if ok {
		return 0x20, 0xD8, 0x40
	}
	return 0xFF, 0x20, 0x20
}

func (a *app) appendSelectedShipOverlay(o *render.Overlay, cam render.Camera) {
	if a.state.SelectedShip == 0 {
		return
	}
	st, ok := ecs.GetComponent[game.StorageComp](a.state.World, a.state.SelectedShip)
	if !ok {
		return
	}
	x := float64(cam.ScreenW - 170)
	y := selectedOverlayY
	bounds := selectedShipBounds(cam)
	o.Rects = append(o.Rects, render.ScreenRect{
		X: bounds.x, Y: bounds.y, W: bounds.w, H: bounds.h,
		R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	a.appendOverlayText(o, "Ship Cargo:", x, y)
	y += 16
	for wt := core.WareType(0); wt <= core.Cotton; wt++ {
		a.appendOverlayText(o, fmt.Sprintf("%s: %.0f/50", core.WareNames[wt], st.Wares[wt]), x, y)
		y += 14
	}
}

func (a *app) appendSelectedBuildingOverlay(o *render.Overlay, cam render.Camera) {
	if a.state.SelectedBuilding == 0 {
		return
	}
	x := float64(cam.ScreenW - 260)
	y := selectedOverlayY
	bounds := selectedBuildingBounds(cam)
	o.Rects = append(o.Rects, render.ScreenRect{
		X: bounds.x, Y: bounds.y, W: bounds.w, H: bounds.h,
		R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	a.appendOverlayText(o, "Building:", x, y)
	y += 16
	if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, a.state.SelectedBuilding); ok {
		a.appendOverlayText(o, fmt.Sprintf("COD %d %s", orig.CODID, orig.BuildSample), x, y)
		y += 14
	}
	if rc, ok := ecs.GetComponent[game.RoadConnectionComp](a.state.World, a.state.SelectedBuilding); ok {
		status := "NOT road-connected"
		if rc.Connected {
			status = "road-connected"
		}
		a.appendOverlayText(o, status, x, y)
		y += 14
	}
	if bc, ok := ecs.GetComponent[game.BuildingComp](a.state.World, a.state.SelectedBuilding); ok && !isRoadEntity(a.state.World, a.state.SelectedBuilding, bc) {
		radius := a.buildingCoverageRadius(a.state.SelectedBuilding, bc.Type)
		a.appendOverlayText(o, fmt.Sprintf("Coverage radius: %.0f", radius), x, y)
		y += 14
	}
	if prod, ok := ecs.GetComponent[game.OriginalProductionComp](a.state.World, a.state.SelectedBuilding); ok {
		status := "idle"
		if prod.Active {
			status = "producing"
		}
		mode := "cont"
		if prod.AnimationMode == game.AnimationOnProduce {
			mode = "step"
		}
		a.appendOverlayText(o, fmt.Sprintf("%s %s %.0f%% [%s]", status, prod.Produces, productionProgressPercent(prod), mode), x, y)
		y += 14
	}
	if res, ok := ecs.GetComponent[game.BuildingResourceComp](a.state.World, a.state.SelectedBuilding); ok {
		y = a.appendBuildingWareSection(o, "Inbox:", res.Inbox, res.Capacity, x, y)
		y = a.appendBuildingWareSection(o, "Outbox:", res.Outbox, res.Capacity, x, y)
		y = a.appendBuildingWareSection(o, "Stock:", res.Wares, res.Capacity, x, y)
	}
	if island, ok := ecs.GetComponent[game.IslandComp](a.state.World, a.state.SelectedBuilding); ok {
		a.appendOverlayText(o, fmt.Sprintf("Island %d", island.IslandID), x, y)
	}
}

func (a *app) appendBuildingWareSection(o *render.Overlay, header string, wares map[string]float64, capacity float64, x, y float64) float64 {
	if len(wares) == 0 {
		return y
	}
	keys := make([]string, 0, len(wares))
	for ware := range wares {
		keys = append(keys, ware)
	}
	sort.Strings(keys)
	a.appendOverlayText(o, header, x, y)
	y += 14
	for _, ware := range keys {
		a.appendOverlayText(o, fmt.Sprintf("  %s: %.0f/%.0f", ware, wares[ware], capacity), x, y)
		y += 14
		if y > 380 {
			break
		}
	}
	return y
}

func (a *app) debugCODLine(id ecs.EntityID) string {
	codID, ok := -1, false
	if bc, hasBuilding := ecs.GetComponent[game.BuildingComp](a.state.World, id); hasBuilding {
		if c, hasCOD := core.CODIDForBuildingType(bc.Type); hasCOD {
			codID, ok = c, true
		}
	}
	if !ok {
		if orig, hasOriginal := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); hasOriginal {
			codID, ok = orig.CODID, true
		}
	}
	if ok {
		return fmt.Sprintf("COD-ID: %d", codID)
	}
	return "COD-ID: -"
}

func (a *app) debugProducerLine(id ecs.EntityID) string {
	name := a.state.FieldBackedProducerName(id)
	ready, total := 0, 0
	for _, fid := range a.state.FieldTargetsForProducer(id) {
		field, ok := ecs.GetComponent[game.FieldComp](a.state.World, fid)
		if !ok {
			continue
		}
		pos, ok := ecs.GetComponent[game.PositionComp](a.state.World, fid)
		if !ok || !a.state.ProducerTileInRange(id, pos.X, pos.Y) {
			continue
		}
		total++
		if field.State == game.FieldReady && !field.Harvesting {
			ready++
		}
	}
	return fmt.Sprintf("%s #%d ready %d/%d", name, id, ready, total)
}

func (a *app) debugFieldLines(id ecs.EntityID) []string {
	field, ok := ecs.GetComponent[game.FieldComp](a.state.World, id)
	if !ok {
		return a.debugRawGrowthLines(id)
	}
	pos, _ := ecs.GetComponent[game.PositionComp](a.state.World, id)
	vis, _ := ecs.GetComponent[game.BuildingVisualComp](a.state.World, id)
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", pos.X, pos.Y, field.Resource),
		fmt.Sprintf("state=%s stage=%d/%d frame=%d", debugFieldStateName(field.State), field.Stage, field.MaxStage, vis.AnimationFrame),
		fmt.Sprintf("growth %.1f/%.1fs harvest %.1f/%.1fs", field.GrowthElapsed, field.GrowthDuration, field.HarvestElapsed, field.HarvestDuration),
	}
}

func (a *app) debugRawGrowthLines(id ecs.EntityID) []string {
	pos, _ := ecs.GetComponent[game.PositionComp](a.state.World, id)
	vis, _ := ecs.GetComponent[game.BuildingVisualComp](a.state.World, id)
	kind := "growth"
	resource := "unknown"
	if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); ok {
		if orig.Kind != "" {
			kind = orig.Kind
		}
		if orig.RawMaterial != "" {
			resource = orig.RawMaterial
		} else if orig.Produces != "" {
			resource = orig.Produces
		}
	} else if bc, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id); ok && bc.Type == core.Tree {
		kind = "Forrest"
		resource = "Wood"
	}
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", pos.X, pos.Y, resource),
		fmt.Sprintf("kind=%s visual-only frame=%d", kind, vis.AnimationFrame),
		"worker: no farm/woodcutter in range",
	}
}

func (a *app) debugWorkerLines(producer ecs.EntityID) []string {
	for _, id := range a.state.World.Query("game.FieldWorkerComp") {
		worker, ok := ecs.GetComponent[game.FieldWorkerComp](a.state.World, id)
		if !ok || worker.FarmID != producer {
			continue
		}
		target := "none"
		if pos, ok := ecs.GetComponent[game.PositionComp](a.state.World, worker.FieldID); ok {
			target = fmt.Sprintf("%d,%d", pos.X, pos.Y)
		}
		carry := "empty"
		if worker.CarryingResource != "" {
			carry = fmt.Sprintf("%.0f %s", worker.Amount, worker.CarryingResource)
		}
		return []string{
			fmt.Sprintf("worker: %s -> %s", debugWorkerStateName(worker.State), target),
			fmt.Sprintf("carrying: %s", carry),
		}
	}
	return []string{"worker: idle"}
}

func debugFieldStateName(state game.FieldState) string {
	switch state {
	case game.FieldInitial:
		return "initial"
	case game.FieldGrowing:
		return "growing"
	case game.FieldReady:
		return "ready"
	case game.FieldHarvesting:
		return "harvesting"
	default:
		return fmt.Sprintf("state(%d)", state)
	}
}

func debugWorkerStateName(state game.FieldWorkerState) string {
	switch state {
	case game.FieldWorkerGoingToField:
		return "going"
	case game.FieldWorkerHarvesting:
		return "harvesting"
	case game.FieldWorkerReturning:
		return "returning"
	default:
		return fmt.Sprintf("state(%d)", state)
	}
}

func (a *app) appendOverlayText(o *render.Overlay, text string, x, y float64) {
	o.Text = append(o.Text, render.ScreenText{
		X: x, Y: y, Text: text,
		Size: 12, R: 0xF0, G: 0xF0, B: 0xF0, A: 0xFF,
	})
}

func productionProgressPercent(prod *game.OriginalProductionComp) float64 {
	if prod.Interval <= 0 {
		return 0
	}
	progress := prod.Elapsed / prod.Interval * 100
	if progress > 100 {
		return 100
	}
	if progress < 0 {
		return 0
	}
	return progress
}

func currentScreenSize() (int, int) {
	w, h := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())
	if w <= 0 {
		w = screenW
	}
	if h <= 0 {
		h = screenH
	}
	return w, h
}

func currentDeviceScale() float32 {
	scale := rl.GetWindowScaleDPI().X
	if scale <= 0 {
		return 1
	}
	return scale
}

func shellRenderSize(windowWidth, windowHeight int, deviceScale float32) (int, int) {
	if deviceScale <= 0 {
		deviceScale = 1
	}
	layout := imguiview.CalculateShellLayout(float32(windowWidth), float32(windowHeight), 1)
	width := int(layout.Game.Width*deviceScale + 0.5)
	height := int(layout.Game.Height*deviceScale + 0.5)
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return width, height
}

// hasDrawableAtlasID builds an atlas-id predicate from the raw texture atlas
// metadata, without pulling in the ebiten animations package.
func hasDrawableAtlasID(atlasObj *atlas.TextureAtlas) func(int) bool {
	return func(id int) bool {
		if atlasObj == nil {
			return false
		}
		set := atlasObj.ImagesMeta[id]
		if set == nil {
			return false
		}
		for _, anim := range set.Animations {
			if anim == nil {
				continue
			}
			for _, img := range anim.Images {
				m := img.Metadata
				if m.PNGIndex >= 0 && m.PNGIndex < len(atlasObj.Images) && m.Width > 0 && m.Height > 0 {
					return true
				}
			}
		}
		return false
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
