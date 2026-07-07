//go:build !headless

package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"sort"
	"time"

	"github.com/siredmar/mdcii-engine/internal/atlascache"
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/gfx"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/internal/originalsave"
	"github.com/siredmar/mdcii-engine/internal/renderplan"
	"github.com/siredmar/mdcii-engine/internal/ui"
	animations "github.com/siredmar/mdcii-engine/pkg/texture/animations"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// defaultScreenW/H are the device-independent window dimensions requested at
	// startup. The actual framebuffer is physical-resolution and tracked in the
	// Game fields (see LayoutF).
	defaultScreenW = 1280
	defaultScreenH = 720
	mapSize        = 100

	visualCatalog    = "assets/building-visuals.json"
	terrainChunkSize = 16
)

type Game struct {
	state   *game.GameState
	atlas   *gfx.SpriteAtlas
	minimap *ui.Minimap
	infoBar *ui.InfoBar
	tooltip *ui.Tooltip
	panel   *ui.Panel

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

	minimapDirty             bool
	buildingRenderIndex      map[tileKey][]buildingRenderEntry
	buildingRenderIndexDirty bool
	terrainChunks            map[int]map[tileKey]terrainChunk
	buildMenuTypes           originalsave.BuildMenuTypes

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

type debugOverlayLayer int

const (
	debugLayerFarmsWoodworkers debugOverlayLayer = iota
)

type tileKey struct {
	X int
	Y int
}

type buildingRenderEntry struct {
	id          ecs.EntityID
	pos         game.PositionComp
	building    game.BuildingComp
	visual      game.BuildingVisualComp
	hasVisual   bool
	nonBlocking bool
}

type terrainChunk struct {
	img          *ebiten.Image
	minVX, maxVX int
	minVY, maxVY int
	minSX, minSY float64
	maxSX, maxSY float64
}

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
		infoBar:        &ui.InfoBar{},
		tooltip:        &ui.Tooltip{},
		zoom:           1.0,
		lastTime:       time.Now(),
		minimapDirty:   true,
		terrainChunks:  make(map[int]map[tileKey]terrainChunk),
		buildMenuTypes: originalsave.BuildMenuTypesFromCatalog(catalog),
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
				g.minimapDirty = true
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
				g.minimapDirty = true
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
			g.minimapDirty = true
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
		g.dragStartX, g.dragStartY = ebiten.CursorPosition()
		g.dragCamX = g.camX
		g.dragCamY = g.camY
	}
	if g.dragging {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			mx, my := ebiten.CursorPosition()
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
			g.minimapDirty = true
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		if g.state.Mode == game.ModeBuild {
			g.state.BuildRotation = (g.state.BuildRotation + 1) % 4
		} else {
			g.state.Rotation = (g.state.Rotation + 1) % 4
			g.minimapDirty = true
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

	// UI updates
	g.panel.Update()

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

	// Update info bar
	g.updateInfoBar()

	return nil
}

func (g *Game) isMouseOnUI() bool {
	mx, my := ebiten.CursorPosition()
	fx, fy := float64(mx), float64(my)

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

func (g *Game) handleWorldClick() {
	mx, my := ebiten.CursorPosition()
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
			g.minimapDirty = true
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
				g.minimapDirty = true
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
	mx, my := ebiten.CursorPosition()
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	return iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)
}

func (g *Game) updateInfoBar() {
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

	mx, my := ebiten.CursorPosition()
	worldX := float64(mx)/g.renderScale() + g.camX
	worldY := float64(my)/g.renderScale() + g.camY
	vx, vy := iso.ScreenToTile(worldX, worldY, 0)
	tx, ty := iso.RotateTile(vx, vy, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)

	g.infoBar.Text = fmt.Sprintf("Mode: %s | Pop: %d | Tile: %d,%d | Zoom: %.1f | View: %d | Build: %d", mode, pop, tx, ty, g.zoom, g.state.Rotation, g.state.BuildRotation)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x11, 0x22, 0x33, 0xFF})

	g.computeRadiusOverlay()
	g.drawTerrain(screen)
	g.drawActors(screen)
	g.drawBuildPreview(screen)
	g.drawRadiusOverlay(screen)
	g.drawDebugWorldOverlay(screen)

	// UI
	g.infoBar.Draw(screen)
	g.panel.Draw(screen)

	// Minimap
	if g.minimapDirty {
		g.renderMinimap()
		g.minimapDirty = false
	}
	g.minimap.Draw(screen)

	// Selected ship info
	g.drawShipInfo(screen)
	g.drawBuildingInfo(screen)
	g.drawIslandResourcesOverlay(screen)
	g.drawDebugOverlay(screen)

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("FPS: %.0f", ebiten.ActualFPS()), g.screenW-int(80*g.uiScale), g.screenH-int(16*g.uiScale))
}

func (g *Game) drawTerrain(screen *ebiten.Image) {
	rot := g.state.Rotation
	m := g.state.Map
	viewW, viewH := rotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := g.visibleViewTileRangeWithMargin(viewW, viewH, renderplan.TerrainCullMargin)

	rs := g.renderScale()
	cacheRot := (4 - rot) % 4
	for chunkMinVY := (minVY / terrainChunkSize) * terrainChunkSize; chunkMinVY <= maxVY; chunkMinVY += terrainChunkSize {
		for chunkMinVX := (minVX / terrainChunkSize) * terrainChunkSize; chunkMinVX <= maxVX; chunkMinVX += terrainChunkSize {
			chunk := g.terrainChunk(cacheRot, chunkMinVX, chunkMinVY)
			if chunk.img == nil {
				continue
			}
			drawX := (chunk.minSX - g.camX) * rs
			drawY := (chunk.minSY - g.camY) * rs
			w := (chunk.maxSX - chunk.minSX) * rs
			h := (chunk.maxSY - chunk.minSY) * rs
			if drawX+w < 0 || drawY+h < 0 || drawX > float64(g.screenW) || drawY > float64(g.screenH) {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(rs, rs)
			op.GeoM.Translate(drawX, drawY)
			screen.DrawImage(chunk.img, op)
		}
	}
}

func (g *Game) invalidateTerrainChunks() {
	g.terrainChunks = make(map[int]map[tileKey]terrainChunk)
}

func (g *Game) terrainChunk(rot, minVX, minVY int) terrainChunk {
	if g.terrainChunks == nil {
		g.terrainChunks = make(map[int]map[tileKey]terrainChunk)
	}
	if g.terrainChunks[rot] == nil {
		g.terrainChunks[rot] = make(map[tileKey]terrainChunk)
	}
	key := tileKey{X: minVX, Y: minVY}
	if chunk, ok := g.terrainChunks[rot][key]; ok {
		return chunk
	}
	m := g.state.Map
	viewW, viewH := rotatedMapSize(m.Width, m.Height, rot)
	maxVX := min(viewW-1, minVX+terrainChunkSize-1)
	maxVY := min(viewH-1, minVY+terrainChunkSize-1)
	chunk := g.buildTerrainChunk(rot, minVX, maxVX, minVY, maxVY)
	g.terrainChunks[rot][key] = chunk
	return chunk
}

func (g *Game) buildTerrainChunk(rot, minVX, maxVX, minVY, maxVY int) terrainChunk {
	minSX, minSY := math.Inf(1), math.Inf(1)
	maxSX, maxSY := math.Inf(-1), math.Inf(-1)
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			sx, sy := iso.TileToScreen(vx, vy, 0)
			minSX = math.Min(minSX, sx-float64(core.TileWidth)/2)
			minSY = math.Min(minSY, sy)
			maxSX = math.Max(maxSX, sx+float64(core.TileWidth)/2)
			maxSY = math.Max(maxSY, sy+float64(core.TileHeight))
		}
	}

	img := ebiten.NewImage(int(math.Ceil(maxSX-minSX)), int(math.Ceil(maxSY-minSY)))
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := viewTileToMapTile(vx, vy, g.state.Map.Width, g.state.Map.Height, rot)
			tile := g.state.Map.GetTile(mx, my)
			tileImg := g.terrainTileImage(tile)
			if tileImg == nil {
				continue
			}
			sx, sy := iso.TileToScreen(vx, vy, 0)
			op := &ebiten.DrawImageOptions{}
			// Terrain diamonds are generated at the gfx native size (gfx.TileWidth
			// x gfx.TileHeight); scale them to the active tileset's tile size so
			// they tile seamlessly on the mgfx/sgfx grids too.
			bw := tileImg.Bounds().Dx()
			bh := tileImg.Bounds().Dy()
			if bw > 0 && bh > 0 {
				op.GeoM.Scale(float64(core.TileWidth)/float64(bw), float64(core.TileHeight)/float64(bh))
			}
			op.GeoM.Translate(-float64(core.TileWidth)/2, 0)
			op.GeoM.Translate(sx-minSX, sy-minSY)
			img.DrawImage(tileImg, op)
		}
	}

	return terrainChunk{
		img:   img,
		minVX: minVX, maxVX: maxVX,
		minVY: minVY, maxVY: maxVY,
		minSX: minSX, minSY: minSY,
		maxSX: maxSX, maxSY: maxSY,
	}
}

func (g *Game) terrainTileImage(tile mapgen.TileType) *ebiten.Image {
	switch tile {
	case mapgen.TileWater:
		return g.atlas.Tiles["water"]
	case mapgen.TileGrass:
		return g.atlas.Tiles["grass"]
	case mapgen.TileSand:
		return g.atlas.Tiles["sand"]
	case mapgen.TileForest:
		return g.atlas.Tiles["grass"]
	default:
		return nil
	}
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

type actorDraw struct {
	depth float64
	layer int
	draw  func(*ebiten.Image)
}

func (g *Game) drawActors(screen *ebiten.Image) {
	actors := make([]actorDraw, 0)
	actors = append(actors, g.collectBuildingDraws()...)
	actors = append(actors, g.collectShipDraws()...)
	actors = append(actors, g.collectFieldWorkerDraws()...)
	actors = append(actors, g.collectCartDraws()...)

	sort.SliceStable(actors, func(i, j int) bool {
		return renderplan.DrawBefore(actors[i].depth, actors[i].layer, actors[j].depth, actors[j].layer)
	})

	for _, actor := range actors {
		actor.draw(screen)
	}
}

func (g *Game) markBuildingRenderIndexDirty() {
	g.buildingRenderIndexDirty = true
}

func (g *Game) ensureBuildingRenderIndex() {
	if !g.buildingRenderIndexDirty && g.buildingRenderIndex != nil {
		return
	}
	g.buildingRenderIndex = make(map[tileKey][]buildingRenderEntry)
	ids := g.state.World.QueryUnsorted("game.PositionComp", "game.BuildingComp")
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id)
		if !ok {
			continue
		}
		x, y := buildingRenderAnchorTile(g.state.World, id, pos, bc)
		key := tileKey{X: x, Y: y}
		entry := buildingRenderEntry{
			id:       id,
			pos:      *pos,
			building: *bc,
		}
		if vis, ok := ecs.GetComponent[game.BuildingVisualComp](g.state.World, id); ok {
			entry.visual = *vis
			entry.hasVisual = true
		}
		if _, ok := ecs.GetComponent[game.NonBlockingComp](g.state.World, id); ok {
			entry.nonBlocking = true
		}
		g.buildingRenderIndex[key] = append(g.buildingRenderIndex[key], entry)
	}
	g.buildingRenderIndexDirty = false
}

func buildingRenderAnchorTile(world *ecs.World, id ecs.EntityID, pos *game.PositionComp, bc *game.BuildingComp) (int, int) {
	anchorTileX, anchorTileY := pos.X, pos.Y
	if vis, ok := ecs.GetComponent[game.BuildingVisualComp](world, id); ok && bc.Type != core.Tree && !isRoadEntity(world, id, bc) {
		offX, offY := 0, 0
		if vis.HasAnchorOffset {
			offX, offY = vis.AnchorOffsetX, vis.AnchorOffsetY
		} else {
			offX, offY = game.AtlasBuildingAnchorTileOffset(bc.Type, bc.Rotation)
		}
		anchorTileX += offX
		anchorTileY += offY
	}
	return anchorTileX, anchorTileY
}

func isRoadEntity(world *ecs.World, id ecs.EntityID, bc *game.BuildingComp) bool {
	if bc != nil && bc.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[game.RoadComp](world, id)
	return ok
}

func (g *Game) collectBuildingDraws() []actorDraw {
	rot := g.state.Rotation
	m := g.state.Map

	g.ensureBuildingRenderIndex()
	viewW, viewH := rotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := g.visibleViewTileRangeWithMargin(viewW, viewH, renderplan.SpriteCullMargin)
	actors := make([]actorDraw, 0, 512)
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := viewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			for _, entry := range g.buildingRenderIndex[tileKey{X: mx, Y: my}] {
				if actor, ok := g.collectBuildingDraw(entry, rot, m, vx, vy); ok {
					actors = append(actors, actor)
				}
			}
		}
	}
	return actors
}

func (g *Game) collectBuildingDraw(entry buildingRenderEntry, rot int, m *mapgen.GameMap, vx, vy int) (actorDraw, bool) {
	pos := &entry.pos
	bc := &entry.building
	rs := g.renderScale()
	sx, sy := iso.TileToScreen(vx, vy, 0)
	drawX := (sx - g.camX) * rs
	drawY := (sy - g.camY) * rs
	if entry.hasVisual {
		drawY += float64(entry.visual.DrawOffsetY) * rs
	}
	if !g.anchorNearScreen(drawX, drawY) {
		return actorDraw{}, false
	}

	var img *ebiten.Image
	anchorX, anchorY := 0.0, 0.0
	hasAtlasAnchor := false
	hasTileAnchor := false
	if atlasImg, x, y := g.atlasBuildingFrame(entry, bc, rot); atlasImg != nil {
		img = atlasImg
		anchorX = x
		anchorY = y
		hasAtlasAnchor = true
	} else if bc.Type == core.Tree {
		img = g.atlas.Tree[rot]
	} else if isRoadEntity(g.state.World, entry.id, bc) {
		img = g.atlas.Road["straight_h"]
		hasTileAnchor = true
	} else if imgs, ok := g.atlas.Buildings[bc.Type]; ok {
		viewRot := (bc.Rotation - rot + 4) % 4
		img = imgs[viewRot]
	}

	if img != nil {
		if !hasAtlasAnchor && !hasTileAnchor && anchorX == 0 {
			anchorX = float64(img.Bounds().Dx()) / 2
		}
		if !hasAtlasAnchor && !hasTileAnchor {
			if bc.Type == core.Tree {
				anchorY = g.atlas.TreeFootY
			} else if !isRoadEntity(g.state.World, entry.id, bc) {
				anchorY = g.atlas.FootprintY[bc.Type]
			}
		}
		if !g.spriteIntersectsScreen(drawX, drawY, anchorX, anchorY, img.Bounds().Dx(), img.Bounds().Dy()) {
			return actorDraw{}, false
		}
		img, anchorX, anchorY, drawX, drawY, rs := img, anchorX, anchorY, drawX, drawY, rs
		shadowed := !g.pointInRadius(
			float64(pos.X)+float64(bc.Width)/2-0.5,
			float64(pos.Y)+float64(bc.Height)/2-0.5,
		)
		return actorDraw{
			depth: g.buildingDepth(pos, bc),
			layer: buildingRenderLayer(entry),
			draw: func(screen *ebiten.Image) {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(-(anchorX + float64(core.TileWidth)/2), -anchorY)
				op.GeoM.Scale(rs, rs)
				op.GeoM.Translate(drawX, drawY)
				if shadowed {
					op.ColorScale.Scale(radiusShadowScale, radiusShadowScale, radiusShadowScale, 1)
				}
				screen.DrawImage(img, op)
			},
		}, true
	}
	return actorDraw{}, false
}

func buildingRenderLayer(entry buildingRenderEntry) int {
	if entry.nonBlocking {
		return 0
	}
	return 1
}

func (g *Game) anchorNearScreen(drawX, drawY float64) bool {
	return renderplan.AnchorNearScreen(drawX, drawY, g.renderScale(), g.screenW, g.screenH)
}

func (g *Game) spriteIntersectsScreen(drawX, drawY, anchorX, anchorY float64, imgW, imgH int) bool {
	return renderplan.SpriteIntersectsScreen(drawX, drawY, anchorX, anchorY, imgW, imgH, g.renderScale(), g.screenW, g.screenH)
}

func (g *Game) buildingDepth(pos *game.PositionComp, bc *game.BuildingComp) float64 {
	return game.BuildingDrawDepth(*pos, *bc, g.state.Map.Width, g.state.Map.Height, g.state.Rotation)
}

func (g *Game) atlasBuildingFrame(entry buildingRenderEntry, bc *game.BuildingComp, viewRotation int) (*ebiten.Image, float64, float64) {
	if !entry.hasVisual || g.atlas.Animations == nil {
		return nil, 0, 0
	}
	vis := entry.visual
	// Always read the live frame: producers advance their frame either via the
	// time-based updater (continuous) or per produced unit (on-produce), and in
	// neither case is the cached render-index frame kept in sync.
	if current, ok := ecs.GetComponent[game.BuildingVisualComp](g.state.World, entry.id); ok {
		vis.AnimationFrame = current.AnimationFrame
	}
	return g.atlasBuildingImage(vis.AtlasID, bc.Rotation, viewRotation, vis.AnimationFrame)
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

func (g *Game) collectShipDraws() []actorDraw {
	rot := g.state.Rotation
	ids := g.state.World.Query("game.ShipComp", "game.WorldPosComp")
	actors := make([]actorDraw, 0, len(ids))
	for _, id := range ids {
		wp, ok := ecs.GetComponent[game.WorldPosComp](g.state.World, id)
		if !ok {
			continue
		}

		rs := g.renderScale()
		drawX := (wp.X - g.camX) * rs
		drawY := (wp.Y - g.camY) * rs

		img := g.atlas.Ship[rot]
		if img != nil {
			iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
			img, drawX, drawY := img, drawX, drawY
			selected := g.state.SelectedShip == id
			shadowed := g.worldPointOutsideRadius(wp.X, wp.Y)
			actors = append(actors, actorDraw{
				depth: wp.Y,
				layer: 2,
				draw: func(screen *ebiten.Image) {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(-float64(iw)/2, -float64(ih)/2)
					op.GeoM.Scale(rs, rs)
					op.GeoM.Translate(drawX, drawY)
					if selected {
						op.ColorScale.Scale(1.3, 1.3, 1.3, 1)
					} else if shadowed {
						op.ColorScale.Scale(radiusShadowScale, radiusShadowScale, radiusShadowScale, 1)
					}
					screen.DrawImage(img, op)
				},
			})
		}
	}
	return actors
}

func (g *Game) collectCartDraws() []actorDraw {
	ids := g.state.World.Query("game.CartComp", "game.WorldPosComp")
	actors := make([]actorDraw, 0, len(ids))
	for _, id := range ids {
		cart, ok := ecs.GetComponent[game.CartComp](g.state.World, id)
		if !ok || cart.State == game.CartIdle {
			continue
		}
		wp, ok := ecs.GetComponent[game.WorldPosComp](g.state.World, id)
		if !ok {
			continue
		}

		rs := g.renderScale()
		drawX := (wp.X - g.camX) * rs
		drawY := (wp.Y - g.camY) * rs

		// Hub carts render red; producer-owned input collectors render yellow.
		cx, cy := drawX, drawY
		radius := float32(4 * rs)
		if radius < 3 {
			radius = 3
		}
		clr := color.RGBA{0xE0, 0x20, 0x20, 0xFF}
		if cart.Kind == game.CartProducerCollector {
			clr = color.RGBA{0xF5, 0xD0, 0x20, 0xFF}
		}
		if g.worldPointOutsideRadius(wp.X, wp.Y) {
			clr = color.RGBA{
				R: uint8(float64(clr.R) * radiusShadowScale),
				G: uint8(float64(clr.G) * radiusShadowScale),
				B: uint8(float64(clr.B) * radiusShadowScale),
				A: clr.A,
			}
		}
		actors = append(actors, actorDraw{
			depth: wp.Y,
			layer: 2,
			draw: func(screen *ebiten.Image) {
				vector.DrawFilledCircle(screen, float32(cx), float32(cy), radius, clr, true)
			},
		})
	}
	return actors
}

func (g *Game) collectFieldWorkerDraws() []actorDraw {
	ids := g.state.World.Query("game.FieldWorkerComp", "game.WorldPosComp")
	actors := make([]actorDraw, 0, len(ids))
	for _, id := range ids {
		wp, ok := ecs.GetComponent[game.WorldPosComp](g.state.World, id)
		if !ok {
			continue
		}
		rs := g.renderScale()
		drawX := (wp.X - g.camX) * rs
		drawY := (wp.Y - g.camY) * rs
		cx, cy := drawX, drawY
		radius := float32(4 * rs)
		if radius < 3 {
			radius = 3
		}
		clr := color.RGBA{0x20, 0x80, 0xFF, 0xFF}
		if g.worldPointOutsideRadius(wp.X, wp.Y) {
			clr = color.RGBA{
				R: uint8(float64(clr.R) * radiusShadowScale),
				G: uint8(float64(clr.G) * radiusShadowScale),
				B: uint8(float64(clr.B) * radiusShadowScale),
				A: clr.A,
			}
		}
		actors = append(actors, actorDraw{
			depth: wp.Y,
			layer: 2,
			draw: func(screen *ebiten.Image) {
				vector.DrawFilledCircle(screen, float32(cx), float32(cy), radius, clr, true)
			},
		})
	}
	return actors
}

func (g *Game) drawBuildPreview(screen *ebiten.Image) {
	if g.state.Mode != game.ModeBuild && g.state.Mode != game.ModeRoad {
		return
	}
	if g.isMouseOnUI() {
		return
	}

	mx, my := ebiten.CursorPosition()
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

	var clr color.RGBA
	if canPlace {
		clr = color.RGBA{0x00, 0xFF, 0x00, 0x80}
	} else {
		clr = color.RGBA{0xFF, 0x00, 0x00, 0x80}
	}

	def := core.BuildingDef{Width: 1, Height: 1}
	if g.state.Mode == game.ModeBuild {
		def = core.BuildingDefs[g.state.SelectedBuildingType]
	}
	previewW, previewH := def.Width, def.Height
	if g.state.Mode == game.ModeBuild {
		previewW, previewH = game.RotatedFootprint(def.Width, def.Height, g.state.BuildRotation)
	}

	rot := g.state.Rotation
	m := g.state.Map
	for dy := 0; dy < previewH; dy++ {
		for dx := 0; dx < previewW; dx++ {
			ptx, pty := tx+dx, ty+dy
			pvx, pvy := iso.RotateTile(ptx, pty, m.Width, m.Height, (4-rot)%4)
			sx, sy := iso.TileToScreen(pvx, pvy, 0)
			drawX := float32((sx - g.camX) * g.renderScale())
			drawY := float32((sy - g.camY) * g.renderScale())

			scale := float32(g.renderScale())
			hw := float32(core.TileWidth) / 2 * scale
			hh := float32(core.TileHeight) / 2 * scale

			var p vector.Path
			p.MoveTo(drawX, drawY)
			p.LineTo(drawX+hw, drawY+hh)
			p.LineTo(drawX, drawY+2*hh)
			p.LineTo(drawX-hw, drawY+hh)
			p.Close()

			op := &vector.DrawPathOptions{}
			op.ColorScale.ScaleWithColor(clr)
			vector.FillPath(screen, &p, nil, op)
		}
	}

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
		mx, my := ebiten.CursorPosition()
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
func (g *Game) drawRadiusOverlay(screen *ebiten.Image) {
	if !g.radiusActive {
		return
	}
	rot := g.state.Rotation
	m := g.state.Map
	viewW, viewH := rotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := g.visibleViewTileRangeWithMargin(viewW, viewH, renderplan.TerrainCullMargin)

	inRadius := func(vx, vy int) bool {
		mx, my := viewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
		return g.pointInRadius(float64(mx), float64(my))
	}

	rs := g.renderScale()
	hw := float64(core.TileWidth) / 2 * rs
	hh := float64(core.TileHeight) / 2 * rs

	var shadow vector.Path

	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			if inRadius(vx, vy) {
				continue
			}
			sx, sy := iso.TileToScreen(vx, vy, 0)
			dX := (sx - g.camX) * rs
			dY := (sy - g.camY) * rs
			shadow.MoveTo(float32(dX), float32(dY))
			shadow.LineTo(float32(dX+hw), float32(dY+hh))
			shadow.LineTo(float32(dX), float32(dY+2*hh))
			shadow.LineTo(float32(dX-hw), float32(dY+hh))
			shadow.Close()
		}
	}

	shadowOp := &vector.DrawPathOptions{}
	shadowOp.ColorScale.ScaleWithColor(color.RGBA{0x00, 0x00, 0x00, 0x40})
	vector.FillPath(screen, &shadow, nil, shadowOp)
}

func (g *Game) drawShipInfo(screen *ebiten.Image) {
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
	vector.DrawFilledRect(screen, float32(x-int(5*s)), float32(y-int(5*s)), float32(165*s), float32(110*s), color.RGBA{0x22, 0x22, 0x22, 0xCC}, false)
	ebitenutil.DebugPrintAt(screen, "Ship Cargo:", x, y)
	// Line strides stay at the native debug-font height (sprites-only scope): the
	// scaled box just gets generous margins on a HiDPI display.
	y += 16
	for wt := core.WareType(0); wt <= core.Cotton; wt++ {
		amt := st.Wares[wt]
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s: %.0f/50", core.WareNames[wt], amt), x, y)
		y += 14
	}
}

func (g *Game) drawBuildingInfo(screen *ebiten.Image) {
	if g.state.SelectedBuilding == 0 {
		return
	}

	s := g.uiScale
	x := g.screenW - int(260*s)
	y := int(190 * s)
	vector.DrawFilledRect(screen, float32(x-int(5*s)), float32(y-int(5*s)), float32(255*s), float32(220*s), color.RGBA{0x22, 0x22, 0x22, 0xCC}, false)
	ebitenutil.DebugPrintAt(screen, "Building:", x, y)
	y += 16

	if orig, ok := ecs.GetComponent[game.OriginalBuildingComp](g.state.World, g.state.SelectedBuilding); ok {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("COD %d %s", orig.CODID, orig.BuildSample), x, y)
		y += 14
	}
	if rc, ok := ecs.GetComponent[game.RoadConnectionComp](g.state.World, g.state.SelectedBuilding); ok {
		status := "NOT road-connected"
		if rc.Connected {
			status = "road-connected"
		}
		ebitenutil.DebugPrintAt(screen, status, x, y)
		y += 14
	}
	if bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, g.state.SelectedBuilding); ok && !isRoadEntity(g.state.World, g.state.SelectedBuilding, bc) {
		radius := g.buildingCoverageRadius(g.state.SelectedBuilding, bc.Type)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Coverage radius: %.0f", radius), x, y)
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
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s %s %.0f%% [%s]", status, prod.Produces, productionProgressPercent(prod), mode), x, y)
		y += 14
	}
	if res, ok := ecs.GetComponent[game.BuildingResourceComp](g.state.World, g.state.SelectedBuilding); ok {
		y = drawBuildingWareSection(screen, "Inbox:", res.Inbox, res.Capacity, x, y)
		y = drawBuildingWareSection(screen, "Outbox:", res.Outbox, res.Capacity, x, y)
		y = drawBuildingWareSection(screen, "Stock:", res.Wares, res.Capacity, x, y)
	}
	if island, ok := ecs.GetComponent[game.IslandComp](g.state.World, g.state.SelectedBuilding); ok {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Island %d", island.IslandID), x, y)
	}
}

func (g *Game) drawDebugWorldOverlay(screen *ebiten.Image) {
	if !g.debugOverlay || g.debugLayer != debugLayerFarmsWoodworkers {
		return
	}
	g.drawTargetableFieldHighlights(screen)
	if g.debugSelectedTileActive {
		g.drawTileDiamond(screen, g.debugSelectedTileX, g.debugSelectedTileY, color.RGBA{0x40, 0xA0, 0xFF, 0x70})
	}
}

func (g *Game) drawTargetableFieldHighlights(screen *ebiten.Image) {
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
		g.drawTileDiamond(screen, pos.X, pos.Y, clr)
	}
}

func (g *Game) debugFieldWithinSelectedProducer(x, y int) bool {
	return g.state.ProducerTileInRange(g.debugSelectedProducer, x, y)
}

func (g *Game) drawTileDiamond(screen *ebiten.Image, tx, ty int, clr color.RGBA) {
	rot := g.state.Rotation
	vx, vy := iso.RotateTile(tx, ty, g.state.Map.Width, g.state.Map.Height, (4-rot)%4)
	sx, sy := iso.TileToScreen(vx, vy, 0)
	drawX := float32((sx - g.camX) * g.renderScale())
	drawY := float32((sy - g.camY) * g.renderScale())
	scale := float32(g.renderScale())
	hw := float32(core.TileWidth) / 2 * scale
	hh := float32(core.TileHeight) / 2 * scale

	var p vector.Path
	p.MoveTo(drawX, drawY)
	p.LineTo(drawX+hw, drawY+hh)
	p.LineTo(drawX, drawY+2*hh)
	p.LineTo(drawX-hw, drawY+hh)
	p.Close()
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(screen, &p, nil, op)
}

func (g *Game) drawDebugOverlay(screen *ebiten.Image) {
	if !g.debugOverlay {
		return
	}
	s := g.uiScale
	x := int(12 * s)
	y := int(82 * s)
	w := float32(360 * s)
	h := float32(230 * s)
	vector.DrawFilledRect(screen, float32(x), float32(y), w, h, color.RGBA{0x08, 0x14, 0x18, 0xDD}, false)
	ebitenutil.DebugPrintAt(screen, "Debug Overlay (O)", x+int(8*s), y+int(8*s))
	ebitenutil.DebugPrintAt(screen, "[x] farms/woodworkers", x+int(8*s), y+int(26*s))
	y += int(48 * s)

	if g.debugSelectedTileActive {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("selected tile: %d,%d", g.debugSelectedTileX, g.debugSelectedTileY), x+int(8*s), y)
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
				ebitenutil.DebugPrintAt(screen, fmt.Sprintf("COD-ID: %d", codID), x+int(8*s), y)
			} else {
				ebitenutil.DebugPrintAt(screen, "COD-ID: -", x+int(8*s), y)
			}
			y += int(14 * s)
		}
	}
	if g.debugSelectedField != 0 {
		for _, line := range g.debugFieldLines(g.debugSelectedField) {
			ebitenutil.DebugPrintAt(screen, line, x+int(8*s), y)
			y += int(14 * s)
		}
	}
	if g.debugSelectedProducer == 0 {
		if g.debugSelectedTileActive {
			ebitenutil.DebugPrintAt(screen, "no farm/woodworker data at tile", x+int(8*s), y)
		} else {
			ebitenutil.DebugPrintAt(screen, "click a farm, woodcutter, field, or tree", x+int(8*s), y)
		}
		return
	}
	ebitenutil.DebugPrintAt(screen, g.debugProducerLine(g.debugSelectedProducer), x+int(8*s), y)
	y += int(16 * s)
	for _, line := range g.debugWorkerLines(g.debugSelectedProducer) {
		ebitenutil.DebugPrintAt(screen, line, x+int(8*s), y)
		y += int(14 * s)
	}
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
func (g *Game) drawIslandResourcesOverlay(screen *ebiten.Image) {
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

	// Pre-measure: title + hint + island header + one line per ware.
	lines := 3
	if len(wares) == 0 {
		lines++
	} else {
		lines += len(wares)
	}
	panelH := float32(lines*lineH + 16)
	vector.DrawFilledRect(screen, float32(x-8), float32(y-8), 320, panelH, color.RGBA{0x11, 0x11, 0x11, 0xE0}, false)

	ebitenutil.DebugPrintAt(screen, "Island Resources", x, y)
	y += lineH
	ebitenutil.DebugPrintAt(screen, "press R to hide", x, y)
	y += lineH

	if currentID == 0 || res == nil {
		ebitenutil.DebugPrintAt(screen, "no island in view", x, y)
		return
	}

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Island %d %s  cap %.0f  providers %d",
		res.IslandID, g.state.IslandName(res.IslandID), res.Capacity, res.Providers), x, y)
	y += lineH

	if len(wares) == 0 {
		ebitenutil.DebugPrintAt(screen, "  (no resources in game)", x, y)
		return
	}
	for _, ware := range wares {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("  %s: %.0f", ware, res.Wares[ware]), x, y)
		y += lineH
	}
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

// drawBuildingWareSection renders a header followed by the sorted
// "ware: amount/capacity" lines for one of a building's ware maps
// (Inbox/Outbox/legacy Stock), returning the next y offset. Empty maps render
// nothing so the panel stays compact.
func drawBuildingWareSection(screen *ebiten.Image, header string, wares map[string]float64, capacity float64, x, y int) int {
	if len(wares) == 0 {
		return y
	}
	keys := make([]string, 0, len(wares))
	for ware := range wares {
		keys = append(keys, ware)
	}
	sort.Strings(keys)
	ebitenutil.DebugPrintAt(screen, header, x, y)
	y += 14
	for _, ware := range keys {
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("  %s: %.0f/%.0f", ware, wares[ware], capacity), x, y)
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

func (g *Game) renderMinimap() {
	img := g.minimap.Image
	img.Fill(color.RGBA{0x22, 0x66, 0xaa, 0xFF})

	m := g.state.Map
	scaleX := g.minimap.W / float64(m.Width)
	scaleY := g.minimap.H / float64(m.Height)

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			tile := m.GetTile(x, y)
			var clr color.RGBA
			switch tile {
			case mapgen.TileWater:
				continue
			case mapgen.TileGrass:
				clr = color.RGBA{0x4a, 0x7c, 0x3f, 0xFF}
			case mapgen.TileSand:
				clr = color.RGBA{0xc2, 0xa6, 0x4e, 0xFF}
			case mapgen.TileForest:
				clr = color.RGBA{0x2D, 0x5A, 0x2D, 0xFF}
			}
			px := float32(float64(x) * scaleX)
			py := float32(float64(y) * scaleY)
			vector.DrawFilledRect(img, px, py, float32(math.Ceil(scaleX)), float32(math.Ceil(scaleY)), clr, false)
		}
	}

	// Draw buildings on minimap
	ids := g.state.World.Query("game.PositionComp", "game.BuildingComp")
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](g.state.World, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id)
		if !ok || bc.Type == core.Tree {
			continue
		}
		px := float32(float64(pos.X) * scaleX)
		py := float32(float64(pos.Y) * scaleY)
		clr := color.RGBA{0xFF, 0xFF, 0x00, 0xFF}
		if bc.Type == core.Harbor {
			clr = color.RGBA{0xFF, 0x00, 0x00, 0xFF}
		}
		vector.DrawFilledRect(img, px, py, float32(math.Max(scaleX*float64(bc.Width), 2)), float32(math.Max(scaleY*float64(bc.Height), 2)), clr, false)
	}
}

// Layout is required by ebiten.Game but is never called once LayoutF is
// implemented (see ebiten.LayoutFer). It returns a sane fallback anyway.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// LayoutF makes the framebuffer physical-resolution: it returns the outside
// (device-independent) size multiplied by the OS device scale factor, so the
// GPU no longer upscales a low-res logical buffer (that upscale was the "not
// crispy" symptom). uiScale is folded into renderScale(), which keeps the
// visible world span and the apparent size of on-screen elements identical to
// scale 1.0 while sprites render into native pixels. Called every frame, so it
// tracks a window dragged between monitors with different scale factors.
func (g *Game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	if s <= 0 {
		s = 1
	}
	g.uiScale = s
	g.screenW = int(outsideWidth * s)
	g.screenH = int(outsideHeight * s)

	// Rebuild UI geometry when the scale changes (monitor move / first frame) so
	// panels and the minimap keep their apparent size and stay under the physical
	// cursor.
	if s != g.lastUIScale {
		g.lastUIScale = s
		g.minimap = ui.NewMinimap(float64(g.screenW)-(160+10)*s, 10*s, 160*s, 160*s)
		g.minimapDirty = true
		g.buildPanel()
		log.Printf("LayoutF: outside=%.0fx%.0f dip, deviceScale=%.3f, framebuffer=%dx%d px",
			outsideWidth, outsideHeight, s, g.screenW, g.screenH)
	}

	return outsideWidth * s, outsideHeight * s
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
	tilesetFlag := flag.String("tileset", "gfx", "tileset / zoom level: gfx (large 64x32), mgfx (medium 32x16), sgfx (small 16x8)")
	flag.Parse()

	tileset, ok := core.ParseTileset(*tilesetFlag)
	if !ok {
		log.Fatalf("invalid -tileset %q: must be one of gfx, mgfx, sgfx", *tilesetFlag)
	}

	if *validateGam {
		if err := validateOriginalSavegame(*originalGameDir, *originalSave, tileset); err != nil {
			log.Fatal(err)
		}
		return
	}

	ebiten.SetWindowSize(defaultScreenW, defaultScreenH)
	ebiten.SetWindowTitle("Isometric City Builder - Anno 1602 Style")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g := NewGame(GameOptions{
		OriginalGameDir:        *originalGameDir,
		OriginalSave:           *originalSave,
		DebugInfiniteResources: *debugInfiniteResources,
		Tileset:                tileset,
	})

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
