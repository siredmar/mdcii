//go:build !headless

package main

import (
	"errors"
	"flag"
	"fmt"
	"image/color"
	"log"
	"os"
	"sort"
	"time"

	imguibackend "github.com/AllenDang/cimgui-go/backend"
	imguiebiten "github.com/AllenDang/cimgui-go/backend/ebiten-backend"
	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/siredmar/mdcii-engine/internal/app/raylibapp"
	"github.com/siredmar/mdcii-engine/internal/atlascache"
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/gfx"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	minimapimage "github.com/siredmar/mdcii-engine/internal/minimap"
	"github.com/siredmar/mdcii-engine/internal/originalsave"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/internal/render/ebitenbackend"
	"github.com/siredmar/mdcii-engine/internal/renderplan"
	"github.com/siredmar/mdcii-engine/internal/ui"
	"github.com/siredmar/mdcii-engine/internal/ui/ebitenui"
	"github.com/siredmar/mdcii-engine/internal/ui/gameui"
	"github.com/siredmar/mdcii-engine/internal/ui/imguiview"
	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
	animations "github.com/siredmar/mdcii-engine/pkg/texture/animations"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// defaultScreenW/H are the device-independent window dimensions requested at
	// startup. The actual framebuffer is physical-resolution and tracked in the
	// Game fields (see LayoutF).
	defaultScreenW = 1280
	defaultScreenH = 720
	mapSize        = 100

	visualCatalog = "assets/building-visuals.json"
)

type Game struct {
	state      *game.GameState
	atlas      *gfx.SpriteAtlas
	minimap    *ui.Minimap
	panel      *ui.Panel
	status     gameui.StatusPanel
	uiMouse    bool
	imguiShell bool

	imguiViewport imguiview.State

	// Rendering seam: a backend-neutral scene builder feeds the active Renderer
	// backend. Terrain is a backend-specific cached pass (see internal/render).
	sceneBuilder *render.SceneBuilder
	backend      *ebitenbackend.Backend
	terrain      *ebitenbackend.TerrainRenderer
	minimapImage *ebiten.Image
	drawTerrain  bool

	camX, camY float64
	zoom       float64
	lastTime   time.Time

	// screenW/screenH are the physical-resolution framebuffer dimensions (in
	// physical pixels), updated every frame by LayoutF. uiScale is the OS device
	// scale factor (e.g. 1.5 on a HiDPI/fractional display); it folds into
	// renderScale() so the visible world span stays constant while sprites render
	// at native resolution. lastUIScale tracks the scale the UI geometry was built
	// with so panels/minimap rebuild only when the monitor scale changes.
	screenW     int
	screenH     int
	uiScale     float64
	lastUIScale float64

	// Drag state
	dragging   bool
	dragStartX int
	dragStartY int
	dragCamX   float64
	dragCamY   float64

	buildMenuTypes originalsave.BuildMenuTypes

	// showIslandResources toggles the full island-resource overlay (all islands,
	// all wares). Toggled with the R key.
	showIslandResources bool

	debugOverlay            bool
	debugLayer              debugOverlayLayer
	debugSelectedProducer   ecs.EntityID
	debugSelectedField      ecs.EntityID
	debugSelectedTileX      int
	debugSelectedTileY      int
	debugSelectedTileActive bool

	// Influence-radius overlay context, recomputed each frame (see
	// computeRadiusOverlay). When active, the covered area is outlined in white
	// and everything outside it is shadowed grey. Coverage is measured as the
	// distance from the building's footprint *edge* (the inclusive tile bounding
	// box in map-tile coordinates), so the footprint itself is always covered and
	// radius N reaches N tiles around it. radiusR2 is the squared radius in tiles.
	radiusActive bool
	radiusMinX   float64
	radiusMinY   float64
	radiusMaxX   float64
	radiusMaxY   float64
	radiusR2     float64
}

type gameViewport struct {
	game             *Game
	uiBackend        *imguiebiten.EbitenBackend
	textureCache     imguiebiten.TextureCache
	image            *ebiten.Image
	texture          imgui.TextureRef
	textureID        imgui.TextureID
	minimapTexture   imgui.TextureRef
	minimapTextureID imgui.TextureID
}

func (v *gameViewport) Update() error {
	v.uiBackend.BeginFrame()
	v.ensureMinimapTexture()
	state := imguiview.Draw(imguiview.Frame{
		Texture:        v.texture,
		MinimapTexture: v.minimapTexture,
		HasMinimap:     v.minimapTextureID != 0,
		Shell:          true,
		Scale:          float32(v.game.uiScale),
		StatusText: fmt.Sprintf(
			"Ready  |  Treasury: 18,500  |  Population: %d  |  Zoom: %.2fx  |  Ebiten renderer",
			v.game.status.Population,
			v.game.zoom,
		),
		OnReset: v.game.resetCamera,
	})
	if state.MinimapClicked {
		v.game.warpToMinimap(state.MinimapX, state.MinimapY)
	}
	v.game.imguiViewport = state
	v.resizeGame(imageDimension(state.ImageSize.X), imageDimension(state.ImageSize.Y))
	v.uiBackend.EndFrame()
	return v.game.Update()
}

func (v *gameViewport) Draw(screen *ebiten.Image) {
	v.image.Clear()
	v.game.Draw(v.image)
	screen.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	imgui.Render()
	imguiebiten.Render(screen, imgui.CurrentDrawData(), v.textureCache, ebiten.FilterLinear)
}

func (v *gameViewport) Layout(outsideWidth, outsideHeight int) (int, int) {
	width, height := v.LayoutF(float64(outsideWidth), float64(outsideHeight))
	return int(width), int(height)
}

func (v *gameViewport) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	width, height := v.game.LayoutF(outsideWidth, outsideHeight)
	v.uiBackend.Layout(int(width), int(height))
	layout := imguiview.CalculateShellLayout(float32(width), float32(height), float32(v.game.uiScale))
	v.resizeGame(imageDimension(layout.Game.Width), imageDimension(layout.Game.Height))
	v.ensureMinimapTexture()
	return width, height
}

func (v *gameViewport) resizeGame(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	v.resize(width, height)
	v.game.resizeViewport(width, height)
}

func (v *gameViewport) resize(width, height int) {
	if v.image != nil {
		currentWidth, currentHeight := v.image.Size()
		if currentWidth == width && currentHeight == height {
			return
		}
	}

	v.image = ebiten.NewImage(width, height)
	if v.textureID == 0 {
		v.textureID = imgui.TextureID(v.textureCache.NextId())
		v.texture = *imgui.NewTextureRefTextureID(v.textureID)
	}
	v.textureCache.SetTexture(v.textureID, v.image)
}

func (v *gameViewport) ensureMinimapTexture() {
	if v.minimapTextureID != 0 || v.game.minimapImage == nil {
		return
	}
	v.minimapTextureID = imgui.TextureID(v.textureCache.NextId())
	v.minimapTexture = *imgui.NewTextureRefTextureID(v.minimapTextureID)
	v.textureCache.SetTexture(v.minimapTextureID, v.game.minimapImage)
}

func imageDimension(value float32) int {
	if value < 1 {
		return 1
	}
	return int(value + 0.5)
}

type debugOverlayLayer int

const (
	debugLayerFarmsWoodworkers debugOverlayLayer = iota
)

type GameOptions struct {
	OriginalGameDir        string
	OriginalSave           string
	DebugInfiniteResources bool
	Tileset                core.Tileset
}

func NewGame(opts GameOptions) *Game {
	// Switch tile dimensions before anything reads them or builds visuals.
	if opts.Tileset == "" {
		opts.Tileset = core.TilesetGfx
	}
	core.SetTileset(opts.Tileset)

	atlasObj, err := atlascache.LoadTextureAtlas(opts.Tileset, opts.OriginalGameDir)
	if err != nil {
		log.Fatalln("Error loading texture atlas:", err)
	}
	ani, err := animations.New(atlasObj)
	if err != nil {
		log.Fatalln("Error:", err)
	}

	// Load the original building catalog once and inject the real cod
	// coverage radii into the core building defs before anything reads them.
	catalog, err := originalsave.LoadBuildingCatalog(opts.OriginalGameDir)
	if err != nil {
		log.Fatalln("Error loading building catalog:", err)
	}
	originalsave.ApplyBuildingRadii(catalog)
	log.Printf("cod coverage radii: Harbor=%d Marketplace=%d House=%d FisherHut=%d Woodcutter=%d Farm=%d",
		core.BuildingDefs[core.Harbor].Production.Radius,
		core.BuildingDefs[core.Marketplace].Production.Radius,
		core.BuildingDefs[core.House].Production.Radius,
		core.BuildingDefs[core.FisherHut].Production.Radius,
		core.BuildingDefs[core.Woodcutter].Production.Radius,
		core.BuildingDefs[core.Farm].Production.Radius)

	var state *game.GameState
	if opts.OriginalSave != "" {
		state, err = originalsave.LoadGameStateWithCatalog(originalsave.Options{
			GameDir: opts.OriginalGameDir,
			GamPath: opts.OriginalSave,
		}, catalog)
		if err != nil {
			log.Fatalln("Error loading original savegame:", err)
		}
	} else {
		seed := time.Now().UnixNano()
		state = game.NewGameState(mapgen.GenerateMap(mapSize, mapSize, seed))
	}
	originalsave.ApplyFieldConfig(state, catalog)
	state.DebugInfiniteResources = opts.DebugInfiniteResources
	configureBuildingVisuals(state, hasAnimationID(ani))

	atlas := gfx.NewSpriteAtlas(ani)

	state.EnsureStartingShip()

	g := &Game{
		state:          state,
		atlas:          atlas,
		zoom:           1.0,
		lastTime:       time.Now(),
		buildMenuTypes: originalsave.BuildMenuTypesFromCatalog(catalog),
		minimapImage:   ebiten.NewImageFromImage(minimapimage.New(state.Map).RGBA()),
		drawTerrain:    opts.OriginalSave == "",
		imguiShell:     true,
		// Physical framebuffer defaults before the first LayoutF; scale 1 keeps the
		// scale-1.0 path identical to the pre-DPI behavior.
		screenW: defaultScreenW,
		screenH: defaultScreenH,
		uiScale: 1,
		// lastUIScale starts at a sentinel that no real device scale equals, so the
		// first LayoutF always rebuilds the UI at the confirmed monitor scale (even
		// when that scale is exactly 1.0).
		lastUIScale: -1,
	}
	g.minimap = ui.NewMinimap(float64(g.screenW)-(160+10)*g.uiScale, 10*g.uiScale, 160*g.uiScale, 160*g.uiScale)

	// Rendering seam: scene builder (backend-neutral) + ebiten backend + cached
	// terrain pass. Swapping backend here (e.g. raylib) is the only change
	// needed to render with a different graphics library.
	g.sceneBuilder = render.NewSceneBuilder(state)
	g.backend = ebitenbackend.New(atlas, atlasObj)
	g.terrain = ebitenbackend.NewTerrainRenderer(state.Map, g.backend)
	g.markBuildingRenderIndexDirty()

	// Center camera on map center. The /renderScale() factor in the screen↔world
	// paths makes the visible center identical regardless of uiScale.
	cx, cy := iso.TileToScreen(state.Map.Width/2, state.Map.Height/2, 0)
	g.camX = cx - float64(g.screenW)/2/g.renderScale()
	g.camY = cy - float64(g.screenH)/2/g.renderScale()

	g.buildPanel()
	return g
}

// renderScale is the world→screen factor: the user-facing zoom multiplied by the
// OS device scale. Folding uiScale in here means the framebuffer growing by
// uiScale and the render factor growing by uiScale cancel in every camera/cursor
// computation, so the visible world span stays exactly what it is at scale 1.0.
func (g *Game) renderScale() float64 { return g.zoom * g.uiScale }

func (g *Game) buildPanel() {
	s := g.uiScale
	panelW := 160.0 * s
	panelH := 400.0 * s
	px := 10.0 * s
	py := float64(g.screenH) - panelH - 10*s
	stride := 30.0 * s
	btnPad := 5.0 * s
	btnH := 25.0 * s

	p := &ui.Panel{X: px, Y: py, W: panelW, H: panelH}

	type btnDef struct {
		label string
		mode  game.GameMode
		btype core.BuildingType
	}
	defs := []btnDef{
		{"Harbor", game.ModeBuild, g.buildMenuTypes.Harbor},
		{"Marketplace", game.ModeBuild, g.buildMenuTypes.Marketplace},
		{"House", game.ModeBuild, g.buildMenuTypes.House},
		{"Fisher Hut", game.ModeBuild, g.buildMenuTypes.FisherHut},
		{"Woodcutter", game.ModeBuild, g.buildMenuTypes.Woodcutter},
		{"Farm", game.ModeBuild, g.buildMenuTypes.Farm},
		{"Field", game.ModeBuild, core.Field},
		{"Tree", game.ModeBuild, core.Tree},
		{"Road", game.ModeRoad, core.Road},
		{"Delete", game.ModeDelete, core.Road},
	}

	for i, d := range defs {
		dd := d
		btn := &ui.Button{
			X:     px + btnPad,
			Y:     py + btnPad + float64(i)*stride,
			W:     panelW - 10*s,
			H:     btnH,
			Label: dd.label,
			OnClick: func() {
				if dd.mode == game.ModeDelete {
					g.state.Mode = game.ModeDelete
				} else if dd.mode == game.ModeRoad {
					g.state.Mode = game.ModeRoad
				} else {
					g.state.Mode = game.ModeBuild
					g.state.SelectedBuildingType = dd.btype
				}
				g.updateButtonStates()
			},
		}
		p.Buttons = append(p.Buttons, btn)
	}

	// Normal mode button
	normalBtn := &ui.Button{
		X:     px + btnPad,
		Y:     py + btnPad + float64(len(defs))*stride,
		W:     panelW - 10*s,
		H:     btnH,
		Label: "Select",
		OnClick: func() {
			g.state.Mode = game.ModeNormal
			g.updateButtonStates()
		},
	}
	p.Buttons = append(p.Buttons, normalBtn)

	// Rotate buttons
	rotL := &ui.Button{
		X: px + btnPad, Y: py + btnPad + float64(len(defs)+1)*stride,
		W: (panelW - 15*s) / 2, H: btnH,
		Label: "Rot L",
		OnClick: func() {
			if g.state.Mode == game.ModeBuild {
				g.state.BuildRotation = (g.state.BuildRotation + 3) % 4
			} else {
				g.state.Rotation = (g.state.Rotation + 3) % 4
			}
		},
	}
	rotR := &ui.Button{
		X: px + 10*s + (panelW-15*s)/2, Y: py + btnPad + float64(len(defs)+1)*stride,
		W: (panelW - 15*s) / 2, H: btnH,
		Label: "Rot R",
		OnClick: func() {
			if g.state.Mode == game.ModeBuild {
				g.state.BuildRotation = (g.state.BuildRotation + 1) % 4
			} else {
				g.state.Rotation = (g.state.Rotation + 1) % 4
			}
		},
	}
	p.Buttons = append(p.Buttons, rotL, rotR)

	// Save/Load
	saveBtn := &ui.Button{
		X: px + btnPad, Y: py + btnPad + float64(len(defs)+2)*stride,
		W: (panelW - 15*s) / 2, H: btnH,
		Label: "Save",
		OnClick: func() {
			if err := g.state.SaveGame("saves/game.json"); err != nil {
				log.Printf("Save error: %v", err)
			}
		},
	}
	loadBtn := &ui.Button{
		X: px + 10*s + (panelW-15*s)/2, Y: py + btnPad + float64(len(defs)+2)*stride,
		W: (panelW - 15*s) / 2, H: btnH,
		Label: "Load",
		OnClick: func() {
			gs, err := game.LoadGame("saves/game.json")
			if err != nil {
				log.Printf("Load error: %v", err)
				return
			}
			configureBuildingVisuals(gs, hasAnimationID(g.atlas.Animations))
			g.state = gs
			g.invalidateTerrainChunks()
			g.markBuildingRenderIndexDirty()
		},
	}
	p.Buttons = append(p.Buttons, saveBtn, loadBtn)

	g.panel = p
	g.updateButtonStates()
}

func (g *Game) updateButtonStates() {
	for _, b := range g.panel.Buttons {
		b.Active = false
	}
	// Simple: activate based on current mode
	switch g.state.Mode {
	case game.ModeBuild:
		for _, b := range g.panel.Buttons {
			def, ok := core.BuildingDefs[g.state.SelectedBuildingType]
			if ok && b.Label == def.Name {
				b.Active = true
			}
		}
	case game.ModeRoad:
		for _, b := range g.panel.Buttons {
			if b.Label == "Road" {
				b.Active = true
			}
		}
	case game.ModeDelete:
		for _, b := range g.panel.Buttons {
			if b.Label == "Delete" {
				b.Active = true
			}
		}
	case game.ModeNormal:
		for _, b := range g.panel.Buttons {
			if b.Label == "Select" {
				b.Active = true
			}
		}
	}
}

func configureBuildingVisuals(state *game.GameState, hasAtlasID func(int) bool) {
	catalog, err := game.LoadBuildingVisualCatalog(visualCatalog)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Building visual catalog error: %v", err)
		}
		return
	}
	if err := catalog.ValidateAtlasIDs(hasAtlasID); err != nil {
		log.Printf("Building visual catalog error: %v", err)
		return
	}
	state.SetBuildingVisualCatalog(catalog)
}

func hasAnimationID(ani *animations.Animations) func(int) bool {
	return func(id int) bool {
		if ani == nil || ani.Animations == nil {
			return false
		}
		_, ok := ani.Animations[id]
		return ok
	}
}

func (g *Game) Update() error {
	now := time.Now()
	dt := now.Sub(g.lastTime).Seconds()
	g.lastTime = now
	if dt > 0.1 {
		dt = 0.1
	}

	// Zoom
	_, wy := ebiten.Wheel()
	if wy > 0 {
		g.zoom *= 1.1
		if g.zoom > 4.0 {
			g.zoom = 4.0
		}
	} else if wy < 0 {
		g.zoom /= 1.1
		if g.zoom < 0.25 {
			g.zoom = 0.25
		}
	}

	// Camera drag with middle mouse / right mouse
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.dragging = true
		g.dragStartX, g.dragStartY = g.viewportCursor()
		g.dragCamX = g.camX
		g.dragCamY = g.camY
	}
	if g.dragging {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			mx, my := g.viewportCursor()
			g.camX = g.dragCamX - float64(mx-g.dragStartX)/g.renderScale()
			g.camY = g.dragCamY - float64(my-g.dragStartY)/g.renderScale()
		} else {
			g.dragging = false
		}
	}

	// Keyboard camera
	speed := 300.0 / g.zoom * dt
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		g.camY -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		g.camY += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.camX -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.camX += speed
	}

	// Rotation with Q/E
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if g.state.Mode == game.ModeBuild {
			g.state.BuildRotation = (g.state.BuildRotation + 3) % 4
		} else {
			g.state.Rotation = (g.state.Rotation + 3) % 4
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		if g.state.Mode == game.ModeBuild {
			g.state.BuildRotation = (g.state.BuildRotation + 1) % 4
		} else {
			g.state.Rotation = (g.state.Rotation + 1) % 4
		}
	}

	// Toggle the full island-resource overlay.
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.showIslandResources = !g.showIslandResources
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyO) {
		g.debugOverlay = !g.debugOverlay
		g.debugLayer = debugLayerFarmsWoodworkers
	}

	// Escape to normal mode
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.state.Mode = game.ModeNormal
		g.updateButtonStates()
	}

	g.updateStatusPanel()

	// UI updates
	g.panel.Update()
	g.updateUICapture()

	// Mouse click on world
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !g.isMouseOnUI() {
		if g.debugOverlay {
			g.handleDebugOverlayWorldClick()
		} else {
			g.handleWorldClick()
		}
	}

	// Game systems
	g.state.UpdateProduction(dt)
	g.state.UpdateFields(dt)
	g.state.UpdateBuildingAnimations(dt)
	g.state.UpdateCarts(dt)
	g.state.UpdateShips(dt)

	return nil
}

func (g *Game) isMouseOnUI() bool {
	if !g.imguiViewport.Hovered || g.imguiViewport.ControlsHovered {
		return true
	}
	if g.imguiShell {
		return false
	}
	mx, my := g.viewportCursor()
	fx, fy := float64(mx), float64(my)

	if g.uiMouse {
		return true
	}
	// Panel
	if fx >= g.panel.X && fx <= g.panel.X+g.panel.W && fy >= g.panel.Y && fy <= g.panel.Y+g.panel.H {
		return true
	}
	// Minimap
	if fx >= g.minimap.X && fx <= g.minimap.X+g.minimap.W && fy >= g.minimap.Y && fy <= g.minimap.Y+g.minimap.H {
		return true
	}
	return false
}

func (g *Game) viewportCursor() (int, int) {
	mx, my := ebiten.CursorPosition()
	if g.imguiViewport.ImageSize.X <= 0 || g.imguiViewport.ImageSize.Y <= 0 {
		return mx, my
	}
	x := (float64(mx) - float64(g.imguiViewport.ImagePos.X)) * float64(g.screenW) / float64(g.imguiViewport.ImageSize.X)
	y := (float64(my) - float64(g.imguiViewport.ImagePos.Y)) * float64(g.screenH) / float64(g.imguiViewport.ImageSize.Y)
	return int(x), int(y)
}

func (g *Game) handleWorldClick() {
	mx, my := g.viewportCursor()
	// Convert screen position to world position (view space), then to map coords
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY

	// ScreenToTile gives us view-space tile coords; rotate to map coords
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)

	switch g.state.Mode {
	case game.ModeNormal:
		// Try to select a ship
		shipID, found := g.state.GetShipAtTile(tx, ty)
		if found {
			g.state.SelectedShip = shipID
			g.state.SelectedBuilding = 0
		} else if buildingID, found := g.state.GetBuildingAtTile(tx, ty); found {
			g.state.SelectedBuilding = buildingID
			g.state.SelectedShip = 0
		} else if g.state.SelectedShip != 0 {
			// Move selected ship
			g.state.MoveShip(g.state.SelectedShip, worldX, worldY)
		} else {
			g.state.SelectedBuilding = 0
		}

	case game.ModeBuild:
		btype := g.state.SelectedBuildingType
		if g.state.CanPlaceBuilding(btype, tx, ty) {
			g.state.PlaceBuilding(btype, tx, ty)
			g.invalidateTerrainChunks()
			g.markBuildingRenderIndexDirty()
		}

	case game.ModeRoad:
		if g.state.PlaceRoad(tx, ty) != 0 {
			g.invalidateTerrainChunks()
			g.markBuildingRenderIndexDirty()
		}

	case game.ModeDelete:
		// Find and delete building at this tile
		ids := g.state.World.Query("game.PositionComp", "game.BuildingComp")
		for _, id := range ids {
			pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, id)
			if !ok {
				continue
			}
			bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id)
			if !ok {
				continue
			}
			if tx >= pos.X && tx < pos.X+bc.Width && ty >= pos.Y && ty < pos.Y+bc.Height {
				if isRoadEntity(g.state.World, id, bc) {
					g.state.DeleteRoad(pos.X, pos.Y)
				} else {
					g.state.DeleteBuilding(id)
				}
				g.invalidateTerrainChunks()
				g.markBuildingRenderIndexDirty()
				break
			}
		}
	}
}

func (g *Game) handleDebugOverlayWorldClick() {
	g.state.EnsureFieldBackedTiles()
	tx, ty := g.cursorMapTile()
	g.debugSelectedTileX = tx
	g.debugSelectedTileY = ty
	g.debugSelectedTileActive = true
	g.debugSelectedField = 0

	if fieldID, ok := g.debugFieldAtTile(tx, ty); ok {
		field, _ := ecs.GetComponent[game.FieldComp](g.state.World, fieldID)
		g.debugSelectedField = fieldID
		g.debugSelectedProducer = field.FarmID
		if g.debugSelectedProducer == 0 {
			if producerID, ok := g.debugProducerForField(fieldID); ok {
				g.debugSelectedProducer = producerID
			}
		}
		return
	}
	if growthID, ok := g.debugGrowthAtTile(tx, ty); ok {
		g.debugSelectedField = growthID
		g.debugSelectedProducer = 0
		return
	}

	if id, found := g.debugProducerAtTile(tx, ty); found {
		g.debugSelectedProducer = id
		return
	}
	g.debugSelectedProducer = 0
}

func (g *Game) debugFieldAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range g.state.World.Query("game.FieldComp", "game.PositionComp") {
		if g.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (g *Game) debugGrowthAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range g.state.World.Query("game.PositionComp", "game.BuildingComp") {
		if !g.state.IsGrowthTile(id) || !g.debugEntityCoversTile(id, tx, ty) {
			continue
		}
		return id, true
	}
	return 0, false
}

func (g *Game) debugProducerForField(fieldID ecs.EntityID) (ecs.EntityID, bool) {
	for _, id := range g.state.World.Query("game.PositionComp", "game.BuildingComp", "game.BuildRangeComp") {
		for _, targetID := range g.state.FieldTargetsForProducer(id) {
			if targetID == fieldID {
				return id, true
			}
		}
	}
	return 0, false
}

func (g *Game) debugProducerAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range g.state.World.Query("game.PositionComp", "game.BuildingComp") {
		if !g.state.IsFieldBackedProducer(id) || !g.debugEntityCoversTile(id, tx, ty) {
			continue
		}
		return id, true
	}
	return 0, false
}

func (g *Game) debugEntityCoversTile(id ecs.EntityID, tx, ty int) bool {
	pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, id)
	if !ok {
		return false
	}
	width, height := 1, 1
	if bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id); ok {
		width = bc.Width
		height = bc.Height
	}
	return tx >= pos.X && tx < pos.X+width && ty >= pos.Y && ty < pos.Y+height
}

func (g *Game) cursorMapTile() (int, int) {
	mx, my := g.viewportCursor()
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	return iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)
}

func (g *Game) updateStatusPanel() {
	mode := "Select"
	switch g.state.Mode {
	case game.ModeBuild:
		def := core.BuildingDefs[g.state.SelectedBuildingType]
		mode = fmt.Sprintf("Build: %s", def.Name)
	case game.ModeRoad:
		mode = "Build: Road"
	case game.ModeDelete:
		mode = "Delete"
	}

	pop := 0
	ids := g.state.World.Query("game.SettlementComp")
	for _, id := range ids {
		sc, ok := ecs.GetComponent[game.SettlementComp](g.state.World, id)
		if ok {
			pop += sc.Population
		}
	}

	mx, my := g.viewportCursor()
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)

	g.status = gameui.StatusPanel{
		Title:         "mdcii",
		Mode:          mode,
		Population:    pop,
		TileX:         tx,
		TileY:         ty,
		Zoom:          g.zoom,
		ViewRotation:  g.state.Rotation,
		BuildRotation: g.state.BuildRotation,
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x11, 0x22, 0x33, 0xFF})

	g.computeRadiusOverlay()
	cam := g.camera()
	g.backend.SetTarget(screen)
	g.backend.DrawDeepWater(cam)
	if g.drawTerrain {
		g.terrain.Draw(screen, cam)
	}
	g.backend.DrawScene(g.sceneBuilder.Build(cam, g))
	g.drawBuildPreview(screen, cam)
	g.drawRadiusOverlay(cam)
	g.drawDebugWorldOverlay(cam)

	if !g.imguiShell {
		g.drawStatusPanel(screen, cam)
		g.backend.DrawOverlay(g.panelOverlay(cam))
		g.drawMinimap(screen, cam)
	}

	// Selected ship info
	g.drawShipInfo(cam)
	g.drawBuildingInfo(cam)
	g.drawIslandResourcesOverlay(cam)
	g.drawDebugOverlay(cam)
	g.drawFPSOverlay(cam)
}

func (g *Game) invalidateTerrainChunks() {
	if g.terrain != nil {
		g.terrain.Invalidate()
	}
}

// markBuildingRenderIndexDirty invalidates the scene builder's cached building
// index (rebuilt on the next frame).
func (g *Game) markBuildingRenderIndexDirty() {
	if g.sceneBuilder != nil {
		g.sceneBuilder.Invalidate()
	}
}

// camera snapshots the current view state for the render backends.
func (g *Game) camera() render.Camera {
	return render.Camera{
		X:          g.camX,
		Y:          g.camY,
		Zoom:       g.renderScale(),
		Rotation:   g.state.Rotation,
		TileWidth:  core.TileWidth,
		TileHeight: core.TileHeight,
		ScreenW:    g.screenW,
		ScreenH:    g.screenH,
	}
}

// BuildingShadowed implements render.Shadower: a building footprint center (map
// tile coords) is dimmed when outside the active radius overlay.
func (g *Game) BuildingShadowed(centerX, centerY float64) bool {
	return !g.pointInRadius(centerX, centerY)
}

// WorldPointShadowed implements render.Shadower for world-space actor positions.
func (g *Game) WorldPointShadowed(worldX, worldY float64) bool {
	return g.worldPointOutsideRadius(worldX, worldY)
}

func rotatedMapSize(mapW, mapH, rotation int) (int, int) {
	return renderplan.RotatedMapSize(mapW, mapH, rotation)
}

func (g *Game) visibleViewTileRangeWithMargin(viewW, viewH int, margin float64) (int, int, int, int) {
	// Passing renderScale() + the physical framebuffer keeps the screenW/zoom
	// ratio (hence the visible tile range) identical to the scale-1.0 behavior.
	return renderplan.VisibleViewTileRangeWithMargin(g.camX, g.camY, g.renderScale(), viewW, viewH, g.screenW, g.screenH, margin)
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

func (g *Game) atlasBuildingImage(atlasID, buildingRotation, viewRotation, animationFrame int) (*ebiten.Image, float64, float64) {
	if g.atlas.Animations == nil {
		return nil, 0, 0
	}
	atlasRot := rotation.IntToRotation((buildingRotation - viewRotation + 4) % 4)
	byRotation, ok := g.atlas.Animations.Animations[atlasID]
	if !ok {
		return nil, 0, 0
	}
	anim := byRotation[atlasRot]
	if anim == nil || len(anim.Frames) == 0 {
		return nil, 0, 0
	}
	frame := animationFrame % len(anim.Frames)
	meta := anim.FrameMeta[frame]
	return anim.Frames[frame], float64(meta.PivotX), float64(meta.PivotY)
}

func (g *Game) drawBuildPreview(screen *ebiten.Image, cam render.Camera) {
	if g.state.Mode != game.ModeBuild && g.state.Mode != game.ModeRoad {
		return
	}
	if g.isMouseOnUI() {
		return
	}

	mx, my := g.viewportCursor()
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)

	var canPlace bool
	if g.state.Mode == game.ModeRoad {
		canPlace = g.state.Map.InBounds(tx, ty) && g.state.Map.IsLand(tx, ty) && !g.state.HasRoad(tx, ty)
	} else {
		canPlace = g.state.CanPlaceBuilding(g.state.SelectedBuildingType, tx, ty)
	}

	var r, gr, b uint8
	if canPlace {
		r, gr, b = 0x00, 0xFF, 0x00
	} else {
		r, gr, b = 0xFF, 0x00, 0x00
	}

	def := core.BuildingDef{Width: 1, Height: 1}
	if g.state.Mode == game.ModeBuild {
		def = core.BuildingDefs[g.state.SelectedBuildingType]
	}
	previewW, previewH := def.Width, def.Height
	if g.state.Mode == game.ModeBuild {
		previewW, previewH = game.RotatedFootprint(def.Width, def.Height, g.state.BuildRotation)
	}

	overlay := g.newScreenOverlay(cam)
	for dy := 0; dy < previewH; dy++ {
		for dx := 0; dx < previewW; dx++ {
			ptx, pty := tx+dx, ty+dy
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: ptx, TileY: pty,
				R: r, G: gr, B: b, A: 0x80,
			})
		}
	}
	g.backend.DrawOverlay(overlay)

	if g.state.Mode == game.ModeBuild {
		g.drawAtlasBuildPreview(screen, tx, ty, canPlace)
	}
}

func (g *Game) drawAtlasBuildPreview(screen *ebiten.Image, tx, ty int, canPlace bool) {
	atlasID, ok := g.state.AtlasBuildingIDForType(g.state.SelectedBuildingType)
	if !ok {
		return
	}
	frame := int(time.Now().UnixMilli() / 120)
	img, anchorX, anchorY := g.atlasBuildingImage(atlasID, g.state.BuildRotation, g.state.Rotation, frame)
	if img == nil {
		return
	}

	m := g.state.Map
	offX, offY := game.AtlasBuildingAnchorTileOffset(g.state.SelectedBuildingType, g.state.BuildRotation)
	vx, vy := iso.RotateTile(tx+offX, ty+offY, m.Width, m.Height, (4-g.state.Rotation)%4)
	sx, sy := iso.TileToScreen(vx, vy, 0)
	rs := g.renderScale()
	drawX := (sx - g.camX) * rs
	drawY := (sy - g.camY) * rs

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-(anchorX + float64(core.TileWidth)/2), -anchorY)
	op.GeoM.Scale(rs, rs)
	op.GeoM.Translate(drawX, drawY)
	if canPlace {
		op.ColorScale.Scale(1, 1, 1, 0.7)
	} else {
		op.ColorScale.Scale(1, 0.35, 0.35, 0.7)
	}
	screen.DrawImage(img, op)
}

// defaultInfluenceRadius is a last-resort display fallback (in tiles) for
// buildings whose type carries radius 0 — e.g. an imported building with no cod
// radius. Every player-placeable type now has a real cod radius in
// core.BuildingDefs, so this is rarely hit.
const defaultInfluenceRadius = 8.0

// influenceRadius returns the coverage radius (in tiles) to visualize for a
// building type. It prefers an explicit per-entity override (>0), then the
// type's cod radius from core.BuildingDefs, and only falls back to
// defaultInfluenceRadius when neither is set.
func influenceRadius(btype core.BuildingType, override float64) float64 {
	if override > 0 {
		return override
	}
	if def, ok := core.BuildingDefs[btype]; ok && def.Production.Radius > 0 {
		return float64(def.Production.Radius)
	}
	// defaultInfluenceRadius is display-only: buildings with radius 0 still get a
	// coverage hint in the overlay.
	return defaultInfluenceRadius
}

// buildingCoverageRadius returns the coverage radius (in tiles) to display for an
// existing building entity. The per-entity BuildRangeComp is authoritative: it
// carries the building's real COD radius.
func (g *Game) buildingCoverageRadius(id ecs.EntityID, btype core.BuildingType) float64 {
	if br, ok := ecs.GetComponent[game.BuildRangeComp](g.state.World, id); ok && br.Range > 0 {
		return float64(br.Range)
	}
	if _, ok := ecs.GetComponent[game.OriginalBuildingComp](g.state.World, id); ok {
		return 0
	}
	return influenceRadius(btype, 0)
}

// computeRadiusOverlay determines whether an influence-radius overlay should be
// shown this frame and, if so, records the building's footprint bounding box
// (inclusive, in map-tile coordinates) and squared radius. Coverage is measured
// from the footprint edge, so the footprint is always covered and radius N
// reaches N tiles around it. Shown for the current build preview (build mode)
// and for the selected building (normal mode). Must run before drawActors so
// out-of-radius sprites can be shadowed.
func (g *Game) computeRadiusOverlay() {
	g.radiusActive = false

	var minX, minY, maxX, maxY, radius float64
	switch {
	case g.state.Mode == game.ModeBuild && !g.isMouseOnUI():
		mx, my := g.viewportCursor()
		worldX := float64(mx)/g.renderScale() + g.camX
		worldY := float64(my)/g.renderScale() + g.camY
		vx, vy := iso.ScreenToTile(worldX, worldY, 0)
		tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)
		def := core.BuildingDefs[g.state.SelectedBuildingType]
		pw, ph := game.RotatedFootprint(def.Width, def.Height, g.state.BuildRotation)
		minX, minY = float64(tx), float64(ty)
		maxX, maxY = float64(tx+pw-1), float64(ty+ph-1)
		radius = influenceRadius(g.state.SelectedBuildingType, 0)

	case g.state.SelectedBuilding != 0:
		pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, g.state.SelectedBuilding)
		if !ok {
			return
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, g.state.SelectedBuilding)
		if !ok || isRoadEntity(g.state.World, g.state.SelectedBuilding, bc) {
			return
		}
		minX, minY = float64(pos.X), float64(pos.Y)
		maxX, maxY = float64(pos.X+bc.Width-1), float64(pos.Y+bc.Height-1)
		radius = g.buildingCoverageRadius(g.state.SelectedBuilding, bc.Type)

	default:
		return
	}

	if radius <= 0 {
		return
	}
	g.radiusActive = true
	g.radiusMinX = minX
	g.radiusMinY = minY
	g.radiusMaxX = maxX
	g.radiusMaxY = maxY
	// Add a small bonus so the circular boundary rounds outward and pulls in the
	// corner-diagonal tiles (distance ~1.41 from the footprint) that pure
	// euclidean edge distance would otherwise clip. Keeps the shape round without
	// squaring it off.
	effective := radius + radiusCornerBonus
	g.radiusR2 = effective * effective
}

// radiusCornerBonus widens the coverage boundary slightly so diagonal
// corner-adjacent tiles are included (see computeRadiusOverlay).
const radiusCornerBonus = 0.5

// pointInRadius reports whether a tile at map-tile coordinates lies within the
// active influence radius, measured as the distance from the footprint edge
// (the stored bounding box). Tiles on the footprint have distance 0; radius N
// reaches N tiles around it. Safe to call when no overlay is active (returns
// true, so nothing is shadowed).
func (g *Game) pointInRadius(mx, my float64) bool {
	if !g.radiusActive {
		return true
	}
	dx := 0.0
	if mx < g.radiusMinX {
		dx = g.radiusMinX - mx
	} else if mx > g.radiusMaxX {
		dx = mx - g.radiusMaxX
	}
	dy := 0.0
	if my < g.radiusMinY {
		dy = g.radiusMinY - my
	} else if my > g.radiusMaxY {
		dy = my - g.radiusMaxY
	}
	return dx*dx+dy*dy <= g.radiusR2
}

// worldPointOutsideRadius reports whether a world-space pixel position (view
// space, as stored in WorldPosComp) falls outside the active radius. Used to
// shadow moving actors (ships, carts).
func (g *Game) worldPointOutsideRadius(worldX, worldY float64) bool {
	if !g.radiusActive {
		return false
	}
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	mx, my := viewTileToMapTile(vx, vy, g.state.Map.Width, g.state.Map.Height, (4-g.state.Rotation)%4)
	return !g.pointInRadius(float64(mx), float64(my))
}

// radiusShadowScale is the RGB multiplier applied to out-of-radius sprites so
// they read as shadowed relative to the fully-lit covered area.
const radiusShadowScale = 0.55

// drawRadiusOverlay renders the coverage visualization using the context set by
// computeRadiusOverlay: out-of-radius visible tiles are shadowed with a light
// grey wash. Sprite shadowing is handled separately in the actor draws.
func (g *Game) drawRadiusOverlay(cam render.Camera) {
	if !g.radiusActive {
		return
	}
	rot := g.state.Rotation
	m := g.state.Map
	viewW, viewH := rotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := g.visibleViewTileRangeWithMargin(viewW, viewH, renderplan.TerrainCullMargin)
	overlay := g.newScreenOverlay(cam)

	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := viewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			if !m.InBounds(mx, my) || g.pointInRadius(float64(mx), float64(my)) {
				continue
			}
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: mx, TileY: my,
				R: 0x00, G: 0x00, B: 0x00, A: 0x40,
			})
		}
	}
	g.backend.DrawOverlay(overlay)
}

func (g *Game) drawShipInfo(cam render.Camera) {
	if g.state.SelectedShip == 0 {
		return
	}
	st, ok := ecs.GetComponent[game.StorageComp](g.state.World, g.state.SelectedShip)
	if !ok {
		return
	}

	s := g.uiScale
	x := g.screenW - int(170*s)
	y := int(190 * s)
	overlay := g.newScreenOverlay(cam)
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: float64(x - int(5*s)), Y: float64(y - int(5*s)),
		W: 165 * s, H: 110 * s,
		R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	g.appendOverlayText(overlay, "Ship Cargo:", x, y)
	// Line strides stay at the native debug-font height (sprites-only scope): the
	// scaled box just gets generous margins on a HiDPI display.
	y += 16
	for wt := core.WareType(0); wt <= core.Cotton; wt++ {
		amt := st.Wares[wt]
		g.appendOverlayText(overlay, fmt.Sprintf("%s: %.0f/50", core.WareNames[wt], amt), x, y)
		y += 14
	}
	g.backend.DrawOverlay(overlay)
}

func (g *Game) drawBuildingInfo(cam render.Camera) {
	if g.state.SelectedBuilding == 0 {
		return
	}

	s := g.uiScale
	x := g.screenW - int(260*s)
	y := int(190 * s)
	overlay := g.newScreenOverlay(cam)
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: float64(x - int(5*s)), Y: float64(y - int(5*s)),
		W: 255 * s, H: 220 * s,
		R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	g.appendOverlayText(overlay, "Building:", x, y)
	y += 16

	if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](g.state.World, g.state.SelectedBuilding); ok {
		g.appendOverlayText(overlay, fmt.Sprintf("COD %d %s", orig.CODID, orig.BuildSample), x, y)
		y += 14
	}
	if rc, ok := ecs.GetComponent[game.RoadConnectionComp](g.state.World, g.state.SelectedBuilding); ok {
		status := "NOT road-connected"
		if rc.Connected {
			status = "road-connected"
		}
		g.appendOverlayText(overlay, status, x, y)
		y += 14
	}
	if bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, g.state.SelectedBuilding); ok && !isRoadEntity(g.state.World, g.state.SelectedBuilding, bc) {
		radius := g.buildingCoverageRadius(g.state.SelectedBuilding, bc.Type)
		g.appendOverlayText(overlay, fmt.Sprintf("Coverage radius: %.0f", radius), x, y)
		y += 14
	}
	if prod, ok := ecs.GetComponent[game.OriginalProductionComp](g.state.World, g.state.SelectedBuilding); ok {
		status := "idle"
		if prod.Active {
			status = "producing"
		}
		mode := "cont"
		if prod.AnimationMode == game.AnimationOnProduce {
			mode = "step"
		}
		g.appendOverlayText(overlay, fmt.Sprintf("%s %s %.0f%% [%s]", status, prod.Produces, productionProgressPercent(prod), mode), x, y)
		y += 14
	}
	if res, ok := ecs.GetComponent[game.BuildingResourceComp](g.state.World, g.state.SelectedBuilding); ok {
		y = g.appendBuildingWareSection(overlay, "Inbox:", res.Inbox, res.Capacity, x, y)
		y = g.appendBuildingWareSection(overlay, "Outbox:", res.Outbox, res.Capacity, x, y)
		y = g.appendBuildingWareSection(overlay, "Stock:", res.Wares, res.Capacity, x, y)
	}
	if island, ok := ecs.GetComponent[game.IslandComp](g.state.World, g.state.SelectedBuilding); ok {
		g.appendOverlayText(overlay, fmt.Sprintf("Island %d", island.IslandID), x, y)
	}
	g.backend.DrawOverlay(overlay)
}

func (g *Game) drawDebugWorldOverlay(cam render.Camera) {
	if !g.debugOverlay || g.debugLayer != debugLayerFarmsWoodworkers {
		return
	}
	overlay := &render.Overlay{
		Camera:    cam,
		MapWidth:  g.state.Map.Width,
		MapHeight: g.state.Map.Height,
	}
	g.appendTargetableFieldHighlights(overlay)
	if g.debugSelectedTileActive {
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
			TileX: g.debugSelectedTileX, TileY: g.debugSelectedTileY,
			R: 0x40, G: 0xA0, B: 0xFF, A: 0x70,
		})
	}
	g.backend.DrawOverlay(overlay)
}

func (g *Game) appendTargetableFieldHighlights(overlay *render.Overlay) {
	if g.debugSelectedProducer == 0 {
		return
	}
	for _, id := range g.state.FieldTargetsForProducer(g.debugSelectedProducer) {
		field, ok := ecs.GetComponent[game.FieldComp](g.state.World, id)
		if !ok {
			continue
		}
		pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, id)
		if !ok || !g.debugFieldWithinSelectedProducer(pos.X, pos.Y) {
			continue
		}
		// Ready-to-harvest tiles are green; still-growing tiles are yellow.
		// Anything else (e.g. mid-harvest) stays red.
		clr := color.RGBA{0xD8, 0x24, 0x18, 0x85}
		switch {
		case field.State == game.FieldReady && !field.Harvesting:
			clr = color.RGBA{0x28, 0xC8, 0x40, 0x95} // green
		case field.State == game.FieldInitial || field.State == game.FieldGrowing:
			clr = color.RGBA{0xFF, 0xD0, 0x20, 0x95} // yellow
		}
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
			TileX: pos.X, TileY: pos.Y,
			R: clr.R, G: clr.G, B: clr.B, A: clr.A,
		})
	}
}

func (g *Game) debugFieldWithinSelectedProducer(x, y int) bool {
	return g.state.ProducerTileInRange(g.debugSelectedProducer, x, y)
}

func (g *Game) drawDebugOverlay(cam render.Camera) {
	if !g.debugOverlay {
		return
	}
	s := g.uiScale
	x := int(12 * s)
	y := int(82 * s)
	overlay := &render.Overlay{
		Camera:    cam,
		MapWidth:  g.state.Map.Width,
		MapHeight: g.state.Map.Height,
		Rects: []render.ScreenRect{{
			X: float64(x), Y: float64(y), W: 360 * s, H: 230 * s,
			R: 0x08, G: 0x14, B: 0x18, A: 0xDD,
		}},
	}
	g.appendOverlayText(overlay, "Debug Overlay (O)", x+int(8*s), y+int(8*s))
	g.appendOverlayText(overlay, "[x] farms/woodworkers", x+int(8*s), y+int(26*s))
	y += int(48 * s)

	if g.debugSelectedTileActive {
		g.appendOverlayText(overlay, fmt.Sprintf("selected tile: %d,%d", g.debugSelectedTileX, g.debugSelectedTileY), x+int(8*s), y)
		y += int(14 * s)

		if id, ok := g.state.GetBuildingAtTile(g.debugSelectedTileX, g.debugSelectedTileY); ok {
			codID, hasCOD := -1, false
			if bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id); ok {
				if c, isCOD := core.CODIDForBuildingType(bc.Type); isCOD {
					codID, hasCOD = c, true
				}
			}
			if !hasCOD {
				if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](g.state.World, id); ok {
					codID, hasCOD = orig.CODID, true
				}
			}
			if hasCOD {
				g.appendOverlayText(overlay, fmt.Sprintf("COD-ID: %d", codID), x+int(8*s), y)
			} else {
				g.appendOverlayText(overlay, "COD-ID: -", x+int(8*s), y)
			}
			y += int(14 * s)
		}
	}
	if g.debugSelectedField != 0 {
		for _, line := range g.debugFieldLines(g.debugSelectedField) {
			g.appendOverlayText(overlay, line, x+int(8*s), y)
			y += int(14 * s)
		}
	}
	if g.debugSelectedProducer == 0 {
		if g.debugSelectedTileActive {
			g.appendOverlayText(overlay, "no farm/woodworker data at tile", x+int(8*s), y)
		} else {
			g.appendOverlayText(overlay, "click a farm, woodcutter, field, or tree", x+int(8*s), y)
		}
		g.backend.DrawOverlay(overlay)
		return
	}
	g.appendOverlayText(overlay, g.debugProducerLine(g.debugSelectedProducer), x+int(8*s), y)
	y += int(16 * s)
	for _, line := range g.debugWorkerLines(g.debugSelectedProducer) {
		g.appendOverlayText(overlay, line, x+int(8*s), y)
		y += int(14 * s)
	}
	g.backend.DrawOverlay(overlay)
}

func (g *Game) appendOverlayText(overlay *render.Overlay, text string, x, y int) {
	overlay.Text = append(overlay.Text, render.ScreenText{
		X: float64(x), Y: float64(y),
		Text: text,
		Size: int32(12 * g.uiScale),
		R:    0xFF, G: 0xFF, B: 0xFF, A: 0xFF,
	})
}

func (g *Game) newScreenOverlay(cam render.Camera) *render.Overlay {
	return &render.Overlay{
		Camera:    cam,
		MapWidth:  g.state.Map.Width,
		MapHeight: g.state.Map.Height,
	}
}

func (g *Game) drawFPSOverlay(cam render.Camera) {
	overlay := g.newScreenOverlay(cam)
	overlay.Text = append(overlay.Text, render.ScreenText{
		X:    float64(g.screenW - int(80*g.uiScale)),
		Y:    float64(g.screenH - int(16*g.uiScale)),
		Text: fmt.Sprintf("FPS: %.0f", ebiten.ActualFPS()),
		Size: int32(12 * g.uiScale),
		R:    0xFF, G: 0xFF, B: 0xFF, A: 0xFF,
	})
	g.backend.DrawOverlay(overlay)
}

func (g *Game) debugProducerLine(id ecs.EntityID) string {
	name := g.state.FieldBackedProducerName(id)
	ready := 0
	total := 0
	for _, fid := range g.state.FieldTargetsForProducer(id) {
		field, ok := ecs.GetComponent[game.FieldComp](g.state.World, fid)
		if !ok {
			continue
		}
		pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, fid)
		if !ok || !g.debugFieldWithinProducer(id, pos.X, pos.Y) {
			continue
		}
		total++
		if field.State == game.FieldReady && !field.Harvesting {
			ready++
		}
	}
	return fmt.Sprintf("%s #%d ready %d/%d", name, id, ready, total)
}

func (g *Game) debugFieldWithinProducer(producer ecs.EntityID, x, y int) bool {
	old := g.debugSelectedProducer
	g.debugSelectedProducer = producer
	ok := g.debugFieldWithinSelectedProducer(x, y)
	g.debugSelectedProducer = old
	return ok
}

func (g *Game) debugFieldLines(id ecs.EntityID) []string {
	field, ok := ecs.GetComponent[game.FieldComp](g.state.World, id)
	if !ok {
		return g.debugRawGrowthLines(id)
	}
	pos, _ := ecs.GetComponent[game.PositionComp](g.state.World, id)
	vis, _ := ecs.GetComponent[game.BuildingVisualComp](g.state.World, id)
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", pos.X, pos.Y, field.Resource),
		fmt.Sprintf("state=%s stage=%d/%d frame=%d", debugFieldStateName(field.State), field.Stage, field.MaxStage, vis.AnimationFrame),
		fmt.Sprintf("growth %.1f/%.1fs harvest %.1f/%.1fs", field.GrowthElapsed, field.GrowthDuration, field.HarvestElapsed, field.HarvestDuration),
	}
}

func (g *Game) debugRawGrowthLines(id ecs.EntityID) []string {
	pos, _ := ecs.GetComponent[game.PositionComp](g.state.World, id)
	vis, _ := ecs.GetComponent[game.BuildingVisualComp](g.state.World, id)
	kind := "growth"
	resource := "unknown"
	if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](g.state.World, id); ok {
		if orig.Kind != "" {
			kind = orig.Kind
		}
		if orig.RawMaterial != "" {
			resource = orig.RawMaterial
		} else if orig.Produces != "" {
			resource = orig.Produces
		}
	} else if bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id); ok && bc.Type == core.Tree {
		kind = "Forrest"
		resource = "Wood"
	}
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", pos.X, pos.Y, resource),
		fmt.Sprintf("kind=%s visual-only frame=%d", kind, vis.AnimationFrame),
		"worker: no farm/woodcutter in range",
	}
}

func (g *Game) debugWorkerLines(producer ecs.EntityID) []string {
	for _, id := range g.state.World.Query("game.FieldWorkerComp") {
		worker, ok := ecs.GetComponent[game.FieldWorkerComp](g.state.World, id)
		if !ok || worker.FarmID != producer {
			continue
		}
		target := "none"
		if pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, worker.FieldID); ok {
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
		return fmt.Sprintf("unknown(%d)", state)
	}
}

func debugWorkerStateName(state game.FieldWorkerState) string {
	switch state {
	case game.FieldWorkerGoingToField:
		return "going to field"
	case game.FieldWorkerHarvesting:
		return "harvesting"
	case game.FieldWorkerReturning:
		return "returning"
	default:
		return fmt.Sprintf("unknown(%d)", state)
	}
}

// drawIslandResourcesOverlay renders a scroll-free listing of every stored
// resource on the current island (the view center's island, or the selected
// building's island). Toggled with the R key.
func (g *Game) drawIslandResourcesOverlay(cam render.Camera) {
	if !g.showIslandResources {
		return
	}

	currentID := g.currentIslandID()
	wares := g.state.AllWareNames()

	var res *game.IslandResourceComp
	if currentID != 0 {
		if r, _, ok := g.state.IslandResources(currentID); ok {
			res = r
		}
	}

	x := 20
	y := 20
	const lineH = 14
	overlay := g.newScreenOverlay(cam)

	// Pre-measure: title + hint + island header + one line per ware.
	lines := 3
	if len(wares) == 0 {
		lines++
	} else {
		lines += len(wares)
	}
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: float64(x - 8), Y: float64(y - 8),
		W: 320, H: float64(lines*lineH + 16),
		R: 0x11, G: 0x11, B: 0x11, A: 0xE0,
	})

	g.appendOverlayText(overlay, "Island Resources", x, y)
	y += lineH
	g.appendOverlayText(overlay, "press R to hide", x, y)
	y += lineH

	if currentID == 0 || res == nil {
		g.appendOverlayText(overlay, "no island in view", x, y)
		g.backend.DrawOverlay(overlay)
		return
	}

	g.appendOverlayText(overlay, fmt.Sprintf("Island %d %s  cap %.0f  providers %d",
		res.IslandID, g.state.IslandName(res.IslandID), res.Capacity, res.Providers), x, y)
	y += lineH

	if len(wares) == 0 {
		g.appendOverlayText(overlay, "  (no resources in game)", x, y)
		g.backend.DrawOverlay(overlay)
		return
	}
	for _, ware := range wares {
		g.appendOverlayText(overlay, fmt.Sprintf("  %s: %.0f", ware, res.Wares[ware]), x, y)
		y += lineH
	}
	g.backend.DrawOverlay(overlay)
}

// currentIslandID returns the island the player is currently focused on: the
// selected building's island if any, otherwise the island under the tile at the
// center of the viewport (0 if that is open water).
func (g *Game) currentIslandID() int {
	if g.state.SelectedBuilding != 0 {
		if ic, ok := ecs.GetComponent[game.IslandComp](g.state.World, g.state.SelectedBuilding); ok && ic.IslandID != 0 {
			return ic.IslandID
		}
	}
	// Tile under the screen center.
	worldX := float64(g.screenW)/2/g.renderScale() + g.camX
	worldY := float64(g.screenH)/2/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)
	return g.state.IslandIDAtTile(tx, ty)
}

// appendBuildingWareSection appends a header followed by the sorted
// "ware: amount/capacity" lines for one of a building's ware maps
// (Inbox/Outbox/legacy Stock), returning the next y offset. Empty maps render
// nothing so the panel stays compact.
func (g *Game) appendBuildingWareSection(overlay *render.Overlay, header string, wares map[string]float64, capacity float64, x, y int) int {
	if len(wares) == 0 {
		return y
	}
	keys := make([]string, 0, len(wares))
	for ware := range wares {
		keys = append(keys, ware)
	}
	sort.Strings(keys)
	g.appendOverlayText(overlay, header, x, y)
	y += 14
	for _, ware := range keys {
		g.appendOverlayText(overlay, fmt.Sprintf("  %s: %.0f/%.0f", ware, wares[ware], capacity), x, y)
		y += 14
		if y > 380 {
			break
		}
	}
	return y
}

func productionProgressPercent(prod *game.OriginalProductionComp) float64 {
	if prod.Interval <= 0 {
		return 0
	}
	progress := prod.Elapsed / prod.Interval * 100
	if progress > 100 {
		return 100
	}
	return progress
}

func (g *Game) drawMinimap(screen *ebiten.Image, cam render.Camera) {
	if g.minimapImage == nil {
		return
	}
	g.backend.DrawOverlay(&render.Overlay{
		Camera: cam,
		Rects: []render.ScreenRect{{
			X: g.minimap.X - 1, Y: g.minimap.Y - 1,
			W: g.minimap.W + 2, H: g.minimap.H + 2,
			R: 0x00, G: 0x00, B: 0x00, A: 0xFF,
		}},
	})
	width, height := g.minimapImage.Size()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(g.minimap.W/float64(width), g.minimap.H/float64(height))
	op.GeoM.Translate(g.minimap.X, g.minimap.Y)
	screen.DrawImage(g.minimapImage, op)
}

func (g *Game) updateUICapture() {
	if g.imguiShell {
		g.uiMouse = false
		return
	}
	_, g.uiMouse = g.buildUIFrame(g.uiInputFrame(g.screenW, g.screenH))
}

func (g *Game) uiInputFrame(screenW, screenH int) immediate.InputFrame {
	frame := ebitenui.InputFrame(screenW, screenH, 0)
	mx, my := g.viewportCursor()
	frame.MouseX = float64(mx)
	frame.MouseY = float64(my)
	return frame
}

func (g *Game) buildUIFrame(input immediate.InputFrame) (immediate.DrawData, bool) {
	return gameui.BuildFrame(input, gameui.Frame{Status: g.status})
}

func (g *Game) drawStatusPanel(screen *ebiten.Image, cam render.Camera) {
	draw, _ := g.buildUIFrame(g.uiInputFrame(cam.ScreenW, cam.ScreenH))
	ebitenui.New().Draw(screen, draw)
}

func (g *Game) resetCamera() {
	cx, cy := iso.TileToScreen(g.state.Map.Width/2, g.state.Map.Height/2, 0)
	g.camX = cx - float64(g.screenW)/2/g.renderScale()
	g.camY = cy - float64(g.screenH)/2/g.renderScale()
}

func (g *Game) warpToMinimap(normalizedX, normalizedY float32) {
	mapWidth, mapHeight := g.state.Map.Width, g.state.Map.Height
	tileX, tileY, ok := minimapimage.TileAt(normalizedX, normalizedY, mapWidth, mapHeight)
	if !ok {
		return
	}
	viewX, viewY := iso.RotateTile(tileX, tileY, mapWidth, mapHeight, (4-g.state.Rotation)%4)
	worldX, worldY := iso.TileToScreen(viewX, viewY, 0)
	worldY += float64(core.TileHeight) / 2
	g.camX = worldX - float64(g.screenW)/2/g.renderScale()
	g.camY = worldY - float64(g.screenH)/2/g.renderScale()
}

func (g *Game) panelOverlay(cam render.Camera) *render.Overlay {
	overlay := g.newScreenOverlay(cam)
	if g.panel == nil {
		return overlay
	}
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: g.panel.X, Y: g.panel.Y,
		W: g.panel.W, H: g.panel.H,
		R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	for _, b := range g.panel.Buttons {
		r, gr, bl, a := uint8(0x33), uint8(0x33), uint8(0x33), uint8(0xBB)
		switch {
		case b.Active:
			r, gr, bl, a = 0x33, 0x77, 0xBB, 0xDD
		case b.Hovered():
			r, gr, bl, a = 0x55, 0x55, 0x55, 0xCC
		}
		overlay.Rects = append(overlay.Rects,
			render.ScreenRect{
				X: b.X, Y: b.Y,
				W: b.W, H: b.H,
				R: 0xAA, G: 0xAA, B: 0xAA, A: 0xFF,
			},
			render.ScreenRect{
				X: b.X + 1, Y: b.Y + 1,
				W: b.W - 2, H: b.H - 2,
				R: r, G: gr, B: bl, A: a,
			},
		)
		overlay.Text = append(overlay.Text, render.ScreenText{
			X: b.X + 4, Y: b.Y + 4,
			Text: b.Label,
			Size: 10,
			R:    0xFF, G: 0xFF, B: 0xFF, A: 0xFF,
		})
	}
	return overlay
}

// Layout is required by ebiten.Game but is never called once LayoutF is
// implemented (see ebiten.LayoutFer). It returns a sane fallback anyway.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// LayoutF makes the window framebuffer physical-resolution. The ImGui shell
// separately sizes the game render target to its content region.
func (g *Game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	if s <= 0 {
		s = 1
	}
	if s != g.uiScale || g.lastUIScale < 0 {
		log.Printf("LayoutF: outside=%.0fx%.0f dip, deviceScale=%.3f, framebuffer=%.0fx%.0f px",
			outsideWidth, outsideHeight, s, outsideWidth*s, outsideHeight*s)
	}
	g.uiScale = s
	return outsideWidth * s, outsideHeight * s
}

func (g *Game) resizeViewport(width, height int) {
	if width <= 0 || height <= 0 || (width == g.screenW && height == g.screenH && g.uiScale == g.lastUIScale) {
		return
	}
	oldScale := g.zoom * g.lastUIScale
	if oldScale <= 0 {
		oldScale = g.renderScale()
	}
	centerX := g.camX + float64(g.screenW)/2/oldScale
	centerY := g.camY + float64(g.screenH)/2/oldScale
	g.screenW = width
	g.screenH = height
	g.lastUIScale = g.uiScale
	newScale := g.renderScale()
	g.camX = centerX - float64(width)/2/newScale
	g.camY = centerY - float64(height)/2/newScale
	g.minimap = ui.NewMinimap(float64(width)-(160+10)*g.uiScale, 10*g.uiScale, 160*g.uiScale, 160*g.uiScale)
	g.buildPanel()
}

func validateOriginalSavegame(gameDir, savePath string, tileset core.Tileset) error {
	if savePath == "" {
		return fmt.Errorf("-gam is required with -validate-gam")
	}
	core.SetTileset(tileset)
	atlasObj, err := atlascache.LoadTextureAtlas(tileset, gameDir)
	if err != nil {
		return err
	}
	state, err := originalsave.LoadGameState(originalsave.Options{
		GameDir: gameDir,
		GamPath: savePath,
	})
	if err != nil {
		return err
	}
	if state.Map.Width <= 1 || state.Map.Height <= 1 {
		return fmt.Errorf("imported map has invalid size %dx%d", state.Map.Width, state.Map.Height)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) == 0 {
		return fmt.Errorf("imported save has no atlas visuals")
	}
	uniqueAtlasIDs := map[int]struct{}{}
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			return fmt.Errorf("entity %d missing position", id)
		}
		if !state.Map.InBounds(pos.X, pos.Y) {
			return fmt.Errorf("entity %d position (%d,%d) outside imported map %dx%d", id, pos.X, pos.Y, state.Map.Width, state.Map.Height)
		}
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			return fmt.Errorf("entity %d missing visual", id)
		}
		if err := validateAtlasVisual(id, vis, atlasObj); err != nil {
			return err
		}
		uniqueAtlasIDs[vis.AtlasID] = struct{}{}
	}

	fmt.Printf("Validated original savegame: %s\n", savePath)
	fmt.Printf("Map: %dx%d, visuals: %d, atlas IDs: %d\n", state.Map.Width, state.Map.Height, len(ids), len(uniqueAtlasIDs))
	return nil
}

func validateAtlasVisual(id ecs.EntityID, vis *game.BuildingVisualComp, atlasObj *atlas.TextureAtlas) error {
	if vis.AtlasID <= 0 {
		return fmt.Errorf("entity %d has invalid atlas id %d", id, vis.AtlasID)
	}
	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		return fmt.Errorf("entity %d atlas id %d missing from texture atlas", id, vis.AtlasID)
	}
	for rot := 0; rot < 4; rot++ {
		anim := atlasImage.Animations[rotation.Rotation(rot)]
		if anim == nil || len(anim.Images) == 0 {
			return fmt.Errorf("entity %d atlas id %d rotation %d has no frames", id, vis.AtlasID, rot)
		}
		frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
		if frame.Sprite == nil {
			return fmt.Errorf("entity %d atlas id %d rotation %d frame has no sprite", id, vis.AtlasID, rot)
		}
		if frame.Sprite.Bounds().Empty() {
			return fmt.Errorf("entity %d atlas id %d rotation %d frame has empty bounds", id, vis.AtlasID, rot)
		}
	}
	return nil
}

func main() {
	originalGameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	originalSave := flag.String("gam", "", "original Anno 1602 .gam/.szs savegame or scenario path to load")
	validateGam := flag.Bool("validate-gam", false, "validate original savegame import and atlas frames without opening a window")
	debugInfiniteResources := flag.Bool("debug-infinite-resources", false, "keep every producer supplied and drained so production animations run without a resource-transport chain")
	cpuProfile := flag.String("cpuprofile", "", "write a CPU profile while the renderer loop runs")
	cpuProfileDelay := flag.Duration("cpuprofile-delay", 0, "delay CPU profiling until renderer warmup completes")
	renderer := flag.String("renderer", "ebiten", "renderer: ebiten|raylib (raylib requires an rgfw-enabled build)")
	tilesetFlag := flag.String("tileset", "gfx", "tileset / zoom level: gfx (large 64x32), mgfx (medium 32x16), sgfx (small 16x8)")
	flag.Parse()

	tileset, ok := core.ParseTileset(*tilesetFlag)
	if !ok {
		log.Fatalf("invalid -tileset %q: must be one of gfx, mgfx, sgfx", *tilesetFlag)
	}
	if *renderer != "ebiten" && *renderer != "raylib" {
		log.Fatalf("invalid -renderer %q: must be one of ebiten, raylib", *renderer)
	}

	if *validateGam {
		if err := validateOriginalSavegame(*originalGameDir, *originalSave, tileset); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *renderer == "raylib" {
		if err := raylibapp.Run(raylibapp.Options{
			OriginalGameDir:        *originalGameDir,
			OriginalSave:           *originalSave,
			DebugInfiniteResources: *debugInfiniteResources,
			Tileset:                tileset,
			CPUProfile:             *cpuProfile,
			CPUProfileDelay:        *cpuProfileDelay,
		}); err != nil {
			log.Fatal(err)
		}
		return
	}

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g := NewGame(GameOptions{
		OriginalGameDir:        *originalGameDir,
		OriginalSave:           *originalSave,
		DebugInfiniteResources: *debugInfiniteResources,
		Tileset:                tileset,
	})

	uiBackend := imguiebiten.NewEbitenBackend()
	if _, err := imguibackend.CreateBackend(uiBackend); err != nil && !errors.Is(err, imguibackend.CExposerError) {
		log.Fatal(err)
	}
	uiBackend.CreateWindow("Isometric City Builder - Anno 1602 Style", defaultScreenW, defaultScreenH)
	viewport := &gameViewport{
		game:         g,
		uiBackend:    uiBackend,
		textureCache: imguiebiten.NewCache(),
	}
	stopCPUProfile, err := profileutil.StartCPU(*cpuProfile, *cpuProfileDelay)
	if err != nil {
		log.Fatal(err)
	}
	defer stopCPUProfile()
	if err := ebiten.RunGame(viewport); err != nil {
		log.Fatal(err)
	}
}
