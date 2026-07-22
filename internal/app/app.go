// Package app owns renderer-neutral application state and behavior.
package app

import (
	"fmt"
	"math/rand"
	"time"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	atlascache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildinganimation "github.com/siredmar/mdcii-engine/internal/game/building/animation"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	gameload "github.com/siredmar/mdcii-engine/internal/game/load"
	originalsave "github.com/siredmar/mdcii-engine/internal/game/load/anno1602"
	"github.com/siredmar/mdcii-engine/internal/game/logistics"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/production"
	"github.com/siredmar/mdcii-engine/internal/game/shipping"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/localization"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderbuild "github.com/siredmar/mdcii-engine/internal/render/build"
	immediate "github.com/siredmar/mdcii-engine/internal/ui"
	"github.com/siredmar/mdcii-engine/internal/ui/buildmenu"
	gameui "github.com/siredmar/mdcii-engine/internal/ui/game"
	world "github.com/siredmar/mdcii-engine/internal/world"
	worldgen "github.com/siredmar/mdcii-engine/internal/world/generate"
	minimapimage "github.com/siredmar/mdcii-engine/internal/world/minimap"
)

const (
	DefaultScreenWidth  = 1280
	DefaultScreenHeight = 720
	defaultMapSize      = 100
)

// Options configures the renderer-neutral application. CPU profiling remains
// here because both graphical runners expose the same command-line contract.
type Options struct {
	OriginalGameDir        string
	OriginalSave           string
	DebugInfiniteResources bool
	Tileset                assetmodel.Tileset
	CPUProfile             string
	CPUProfileDelay        time.Duration
	ScreenWidth            int
	ScreenHeight           int
	DeviceScale            float64
	MapSize                int
	Seed                   int64
	Language               string
}

// Input is one renderer-translated input snapshot.
type Input struct {
	CursorX, CursorY float64
	CursorOnUI       bool
	WheelY           float64
	PanX, PanY       float64
	DragX, DragY     float64
	PrimaryPressed   bool
	SecondaryPressed bool
	RotateLeft       bool
	RotateRight      bool
	Cancel           bool
	SelectBuild      bool
	BuildType        core.BuildingType
	SelectRoad       bool
	SelectDelete     bool
	ToggleBuildMenu  bool
	SelectCategory   bool
	CategoryID       buildingcatalog.CategoryID
	SelectBuilding   bool
	BuildingID       buildingcatalog.BuildingID
	SelectDemolition bool
	ToggleResources  bool
	ToggleDebug      bool
	ResetCamera      bool
	MinimapClicked   bool
	MinimapX         float32
	MinimapY         float32
	FPS              int
}

// Frame is the complete renderer-neutral output for one draw.
type Frame struct {
	Camera          render.Camera
	Scene           *render.Scene
	Overlay         *render.Overlay
	ImmediateUI     immediate.DrawData
	Map             *world.GameMap
	DrawTerrain     bool
	TerrainRevision uint64
}

// Renderer consumes a complete application frame. Concrete render packages
// decide how to draw terrain, scene items, overlays, and immediate UI data.
type Renderer interface {
	Render(Frame) error
}

// App owns all state shared by graphical frontends.
type App struct {
	state           *game.GameState
	systems         *game.Schedule
	builder         *renderbuild.SceneBuilder
	projection      isometric.Projection
	atlas           *atlas.TextureAtlas
	minimap         *minimapimage.Image
	buildingCatalog buildingcatalog.Catalog
	buildingAccess  buildingcatalog.AccessPolicy
	buildMenu       buildmenu.State
	texts           localization.Catalog
	placementRNG    *rand.Rand

	camX, camY       float64
	zoom             float64
	screenW, screenH int
	deviceScale      float64
	drawTerrain      bool
	terrainRevision  uint64
	input            Input

	showResources      bool
	debugOverlay       bool
	debugSelectedTileX int
	debugSelectedTileY int
	debugSelectedTile  bool
	debugSelectedField ecs.EntityID
	debugSelectedProd  ecs.EntityID
	buildAreas         []game.BuildArea
	selectedRadius     buildingradius.Coverage
	hasSelectedRadius  bool
}

// New loads original assets and a save, or creates a generated world.
func New(opts Options) (*App, error) {
	if opts.Language == "" {
		opts.Language = localization.DefaultLanguage
	}
	texts, err := localization.Load(opts.Language)
	if err != nil {
		return nil, err
	}
	if opts.Tileset == "" {
		opts.Tileset = assetmodel.TilesetGfx
	}
	assetmodel.SetTileset(opts.Tileset)

	atlasObj, err := atlascache.LoadTextureAtlas(opts.Tileset, opts.OriginalGameDir)
	if err != nil {
		return nil, fmt.Errorf("load atlas: %w", err)
	}
	catalog, err := originalsave.LoadBuildingCatalog(opts.OriginalGameDir)
	if err != nil {
		return nil, fmt.Errorf("load building catalog: %w", err)
	}
	originalsave.ApplyBuildingRadii(catalog)
	buildings, err := originalsave.BuildMenuCatalog(catalog)
	if err != nil {
		return nil, fmt.Errorf("build menu catalog: %w", err)
	}
	if err := buildings.Validate(); err != nil {
		return nil, fmt.Errorf("validate build menu catalog: %w", err)
	}
	if err := buildings.ValidateRegisteredBuildingDefs(); err != nil {
		return nil, fmt.Errorf("validate build menu model definitions: %w", err)
	}

	var state *game.GameState
	if opts.OriginalSave != "" {
		var loader gameload.Loader = originalsave.NewLoader(opts.OriginalGameDir, catalog)
		state, err = loader.Load(opts.OriginalSave)
		if err != nil {
			return nil, fmt.Errorf("load savegame: %w", err)
		}
	} else {
		size := opts.MapSize
		if size <= 0 {
			size = defaultMapSize
		}
		seed := opts.Seed
		if seed == 0 {
			seed = time.Now().UnixNano()
		}
		state = game.NewGameState(worldgen.Generate(size, size, seed))
	}
	originalsave.ApplyFieldConfig(state, catalog)
	state.DebugInfiniteResources = opts.DebugInfiniteResources
	if err := configureBuildingVisuals(state, buildings, hasDrawableAtlasID(atlasObj)); err != nil {
		return nil, fmt.Errorf("configure building visuals: %w", err)
	}
	state.EnsureStartingShip()

	return newApp(state, atlasObj, buildings, texts, opts), nil
}

func newApp(state *game.GameState, atlasObj *atlas.TextureAtlas, buildings buildingcatalog.Catalog, texts localization.Catalog, opts Options) *App {
	width, height := opts.ScreenWidth, opts.ScreenHeight
	if width <= 0 {
		width = DefaultScreenWidth
	}
	if height <= 0 {
		height = DefaultScreenHeight
	}
	scale := opts.DeviceScale
	if scale <= 0 {
		scale = 1
	}
	seed := state.Map.Seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	a := &App{
		state:           state,
		systems:         game.NewSchedule(production.New(), buildinganimation.New(), logistics.New(), shipping.New()),
		builder:         renderbuild.NewSceneBuilder(state),
		projection:      isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)},
		atlas:           atlasObj,
		minimap:         minimapimage.New(state.Map),
		buildingCatalog: buildings,
		buildingAccess:  buildingcatalog.AllAccessible{},
		texts:           texts,
		placementRNG:    rand.New(rand.NewSource(seed)),
		zoom:            1,
		screenW:         width,
		screenH:         height,
		deviceScale:     scale,
		drawTerrain:     opts.OriginalSave == "",
	}
	a.systems.Initialize(state)
	a.ResetCamera()
	return a
}

// Update applies input and advances the simulation.
func (a *App) Update(dt float64, input Input) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.1 {
		dt = 0.1
	}
	a.input = input
	a.handleInput(dt, input)
	a.systems.Update(a.state, dt)
}

// BuildFrame builds all backend-neutral draw data for the current state.
func (a *App) BuildFrame() Frame {
	cam := a.Camera()
	a.buildAreas = a.state.BuildAreas()
	a.selectedRadius, a.hasSelectedRadius = a.selectedBuildingRadius()
	scene := a.builder.Build(cam, a)
	if item, ok := a.buildPreviewItem(cam); ok {
		scene.Items = append(scene.Items, item)
	}
	ui, _ := gameui.BuildFrame(immediate.InputFrame{
		MouseX: a.input.CursorX, MouseY: a.input.CursorY,
		ScreenW: cam.ScreenW, ScreenH: cam.ScreenH,
	}, gameui.Frame{Status: a.Status()})
	return Frame{
		Camera:          cam,
		Scene:           scene,
		Overlay:         a.overlay(cam),
		ImmediateUI:     scaleImmediateUI(ui, a.deviceScale),
		Map:             a.state.Map,
		DrawTerrain:     a.drawTerrain,
		TerrainRevision: a.terrainRevision,
	}
}

// Render sends the current frame to a concrete renderer.
func (a *App) Render(renderer Renderer) error { return renderer.Render(a.BuildFrame()) }

// Resize changes the physical render target while retaining the visible center.
func (a *App) Resize(width, height int, deviceScale float64) {
	if width <= 0 || height <= 0 {
		return
	}
	old := a.Camera()
	centerX := old.X + float64(old.ScreenW)/2/old.Zoom
	centerY := old.Y + float64(old.ScreenH)/2/old.Zoom
	if deviceScale <= 0 {
		deviceScale = 1
	}
	a.screenW, a.screenH, a.deviceScale = width, height, deviceScale
	next := a.Camera()
	a.camX = centerX - float64(next.ScreenW)/2/next.Zoom
	a.camY = centerY - float64(next.ScreenH)/2/next.Zoom
}

// Camera returns the active backend-neutral camera.
func (a *App) Camera() render.Camera {
	return render.Camera{
		X: a.camX, Y: a.camY, Zoom: a.zoom * a.deviceScale,
		Rotation: a.state.Rotation, TileWidth: int(a.projection.TileWidth), TileHeight: int(a.projection.TileHeight),
		ScreenW: a.screenW, ScreenH: a.screenH,
	}
}

func (a *App) ResetCamera() { a.centerCameraOnMapTile(a.state.Map.Width/2, a.state.Map.Height/2) }

func (a *App) WarpToMinimap(x, y float32) {
	tileX, tileY, ok := minimapimage.TileAt(x, y, a.state.Map.Width, a.state.Map.Height)
	if ok {
		a.centerCameraOnMapTile(tileX, tileY)
	}
}

func (a *App) centerCameraOnMapTile(tileX, tileY int) {
	viewX, viewY := isometric.RotateTile(tileX, tileY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	worldX, worldY := a.projection.Project(viewX, viewY, 0)
	worldY += a.projection.TileHeight / 2
	cam := a.Camera()
	a.camX = worldX - float64(cam.ScreenW)/2/cam.Zoom
	a.camY = worldY - float64(cam.ScreenH)/2/cam.Zoom
}

func (a *App) Atlas() *atlas.TextureAtlas   { return a.atlas }
func (a *App) Map() *world.GameMap          { return a.state.Map }
func (a *App) Minimap() *minimapimage.Image { return a.minimap }
func (a *App) State() *game.GameState       { return a.state }
func (a *App) Zoom() float64                { return a.zoom }
func (a *App) DrawTerrain() bool            { return a.drawTerrain }

func (a *App) BuildingCatalog() buildingcatalog.Catalog { return a.buildingCatalog }
func (a *App) Texts() localization.Catalog              { return a.texts }
func (a *App) BuildMenuState() buildmenu.State          { return a.buildMenu }
func (a *App) BuildMenuActive() bool                    { return a.buildMenu.Active }
func (a *App) CanRightDragCamera() bool {
	return a.state.Mode != game.ModeBuild && a.state.Mode != game.ModeRoad
}

func (a *App) BuildMenuView() buildmenu.View {
	return buildmenu.BuildView(a.buildMenu, a.buildingCatalog, a.buildingAccess, a.texts)
}

// PointerCaptured reports whether backend-neutral in-game UI owns the pointer.
// Native shells should OR this with their own window/control capture state.
func (a *App) PointerCaptured(x, y float64) bool {
	r := gameui.StatusPanelRect()
	scale := a.deviceScale
	return x >= r.X*scale && x <= (r.X+r.W)*scale && y >= r.Y*scale && y <= (r.Y+r.H)*scale
}

func (a *App) invalidateWorld() {
	a.builder.Invalidate()
	a.terrainRevision++
}

func scaleImmediateUI(data immediate.DrawData, scale float64) immediate.DrawData {
	if scale <= 0 || scale == 1 {
		return data
	}
	for index := range data.Rects {
		r := &data.Rects[index].Rect
		r.X, r.Y, r.W, r.H = r.X*scale, r.Y*scale, r.W*scale, r.H*scale
	}
	for index := range data.Text {
		text := &data.Text[index]
		text.X, text.Y = text.X*scale, text.Y*scale
		if text.Size > 0 {
			text.Size = int32(float64(text.Size) * scale)
		}
	}
	return data
}

func configureBuildingVisuals(state *game.GameState, buildings buildingcatalog.Catalog, has func(int) bool) error {
	visuals := game.DefaultBuildingVisualCatalog()
	for _, category := range buildings.OrderedCategories() {
		for _, building := range category.Buildings {
			for _, variant := range building.PlacementVariants() {
				visuals[variant.Placement.BuildingType] = game.BuildingVisualDef{AtlasID: variant.Graphic.AtlasID}
			}
		}
	}
	if err := visuals.ValidateAtlasIDs(has); err != nil {
		return err
	}
	state.SetBuildingVisualCatalog(visuals)
	return nil
}

func hasDrawableAtlasID(atlasObj *atlas.TextureAtlas) func(int) bool {
	return func(id int) bool {
		if atlasObj == nil || atlasObj.ImagesMeta[id] == nil {
			return false
		}
		for _, animation := range atlasObj.ImagesMeta[id].Animations {
			if animation == nil {
				continue
			}
			for _, image := range animation.Images {
				meta := image.Metadata
				if meta.PNGIndex >= 0 && meta.PNGIndex < len(atlasObj.Images) && meta.Width > 0 && meta.Height > 0 {
					return true
				}
			}
		}
		return false
	}
}
