//go:build !raylib && !headless

// Package ebiten adapts the renderer-neutral application to Ebiten.
package ebiten

import (
	"errors"
	"fmt"
	"image/color"
	"log"
	"math"
	"time"

	imguibackend "github.com/AllenDang/cimgui-go/backend"
	imguiebiten "github.com/AllenDang/cimgui-go/backend/ebiten-backend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	animations "github.com/siredmar/mdcii-engine/internal/asset/ebiten/animation"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menuebiten "github.com/siredmar/mdcii-engine/internal/menu/renderer/ebiten"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	ebitenbackend "github.com/siredmar/mdcii-engine/internal/render/ebiten"
	ebitenui "github.com/siredmar/mdcii-engine/internal/ui/ebiten"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

type Options = appcore.Options
type RunOptions = appcore.Options
type GameOptions = appcore.Options

type frameRenderer struct {
	backend    *ebitenbackend.Backend
	terrain    *ebitenbackend.TerrainRenderer
	terrainMap *world.GameMap
	ui         *ebitenui.Renderer
	target     *ebiten.Image
	revision   uint64
}

func (r *frameRenderer) Render(frame appcore.Frame) error {
	if r.target == nil {
		return nil
	}
	r.target.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	r.backend.SetTarget(r.target)
	r.backend.DrawDeepWater(frame.Camera)
	if frame.DrawTerrain && frame.Map != nil {
		if r.terrainMap != frame.Map {
			r.terrain = ebitenbackend.NewTerrainRenderer(frame.Map, r.backend)
			r.terrainMap = frame.Map
			r.revision = frame.TerrainRevision
		}
		if r.revision != frame.TerrainRevision {
			r.terrain.Invalidate()
			r.revision = frame.TerrainRevision
		}
		r.terrain.Draw(r.target, frame.Camera)
	}
	r.backend.DrawScene(frame.Scene)
	r.backend.DrawOverlay(frame.Overlay)
	r.ui.Draw(r.target, frame.ImmediateUI)
	return nil
}

type gameViewport struct {
	app          *appcore.App
	renderer     *frameRenderer
	uiBackend    *imguiebiten.EbitenBackend
	textureCache imguiebiten.TextureCache

	image            *ebiten.Image
	texture          imgui.TextureRef
	textureID        imgui.TextureID
	minimapImage     *ebiten.Image
	minimapTexture   imgui.TextureRef
	minimapTextureID imgui.TextureID
	imguiViewport    imguiview.State

	uiScale        float64
	lastTime       time.Time
	dragging       bool
	lastMouseX     float64
	lastMouseY     float64
	resetRequested bool
	minimapClicked bool
	minimapX       float32
	minimapY       float32
}

func newGameViewport(application *appcore.App, uiBackend *imguiebiten.EbitenBackend) (*gameViewport, error) {
	animationSet, err := animations.New(application.Atlas())
	if err != nil {
		return nil, fmt.Errorf("load animations: %w", err)
	}
	spriteAtlas := gfx.NewSpriteAtlas(animationSet)
	backend := ebitenbackend.New(spriteAtlas, application.Atlas())
	viewport := &gameViewport{
		app:          application,
		uiBackend:    uiBackend,
		textureCache: imguiebiten.NewCache(),
		minimapImage: ebiten.NewImageFromImage(application.Minimap().RGBA()),
		uiScale:      1,
		lastTime:     time.Now(),
	}
	viewport.renderer = &frameRenderer{
		backend: backend,
		ui:      ebitenui.New(),
	}
	viewport.resize(appcore.DefaultScreenWidth, appcore.DefaultScreenHeight)
	application.Resize(appcore.DefaultScreenWidth, appcore.DefaultScreenHeight, 1)
	return viewport, nil
}

func (v *gameViewport) Update() error {
	v.uiBackend.BeginFrame()
	v.ensureMinimapTexture()
	state := imguiview.Draw(imguiview.Frame{
		Texture:         v.texture,
		MinimapTexture:  v.minimapTexture,
		HasMinimap:      v.minimapTextureID != 0,
		Shell:           true,
		Scale:           float32(v.uiScale),
		StatusText:      v.app.StatusText(),
		Texts:           v.app.Texts(),
		BuildMenuActive: v.app.BuildMenuActive(),
		BuildMenu:       v.app.BuildMenuView(),
		OnReset: func() {
			v.resetRequested = true
		},
	})
	if state.MinimapClicked {
		v.minimapClicked = true
		v.minimapX, v.minimapY = state.MinimapX, state.MinimapY
	}
	v.imguiViewport = state
	v.resizeGame(imageDimension(state.ImageSize.X), imageDimension(state.ImageSize.Y))
	v.uiBackend.EndFrame()

	now := time.Now()
	dt := now.Sub(v.lastTime).Seconds()
	v.lastTime = now
	v.app.Update(dt, v.input())
	return nil
}

func (v *gameViewport) Draw(screen *ebiten.Image) {
	v.renderer.target = v.image
	_ = v.app.Render(v.renderer)
	screen.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	imgui.Render()
	imguiebiten.Render(screen, imgui.CurrentDrawData(), v.textureCache, ebiten.FilterLinear)
}

func (v *gameViewport) Layout(outsideWidth, outsideHeight int) (int, int) {
	width, height := v.LayoutF(float64(outsideWidth), float64(outsideHeight))
	return int(width), int(height)
}

func (v *gameViewport) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	if scale <= 0 {
		scale = 1
	}
	v.uiScale = scale
	width, height := outsideWidth*scale, outsideHeight*scale
	v.uiBackend.Layout(int(width), int(height))
	layout := imguiview.CalculateShellLayout(float32(width), float32(height), float32(scale))
	v.resizeGame(imageDimension(layout.Game.Width), imageDimension(layout.Game.Height))
	v.ensureMinimapTexture()
	return width, height
}

func (v *gameViewport) resizeGame(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	v.resize(width, height)
	v.app.Resize(width, height, v.uiScale)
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
	if v.minimapTextureID != 0 || v.minimapImage == nil {
		return
	}
	v.minimapTextureID = imgui.TextureID(v.textureCache.NextId())
	v.minimapTexture = *imgui.NewTextureRefTextureID(v.minimapTextureID)
	v.textureCache.SetTexture(v.minimapTextureID, v.minimapImage)
}

func (v *gameViewport) input() appcore.Input {
	mouseX, mouseY := ebiten.CursorPosition()
	cursorX, cursorY := viewportPoint(float64(mouseX), float64(mouseY), v.imguiViewport, v.app.Camera().ScreenW, v.app.Camera().ScreenH)
	pointerCaptured := !v.imguiViewport.ViewportContainsPoint(float64(mouseX), float64(mouseY)) || v.app.PointerCaptured(cursorX, cursorY)
	input := appcore.Input{
		CursorX: cursorX, CursorY: cursorY,
		CursorOnUI:       pointerCaptured,
		PrimaryPressed:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		SecondaryPressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		RotateLeft:       inpututil.IsKeyJustPressed(ebiten.KeyQ),
		RotateRight:      inpututil.IsKeyJustPressed(ebiten.KeyE),
		Cancel:           inpututil.IsKeyJustPressed(ebiten.KeyEscape),
		SelectRoad:       inpututil.IsKeyJustPressed(ebiten.Key6),
		SelectDelete:     inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
		ToggleResources:  inpututil.IsKeyJustPressed(ebiten.KeyR),
		ToggleDebug:      inpututil.IsKeyJustPressed(ebiten.KeyO),
		ResetCamera:      v.resetRequested,
		MinimapClicked:   v.minimapClicked,
		MinimapX:         v.minimapX,
		MinimapY:         v.minimapY,
		ToggleBuildMenu:  v.imguiViewport.ToggleBuildMenu,
		SelectCategory:   v.imguiViewport.SelectCategory,
		CategoryID:       v.imguiViewport.CategoryID,
		SelectBuilding:   v.imguiViewport.SelectBuilding,
		BuildingID:       v.imguiViewport.BuildingID,
		SelectDemolition: v.imguiViewport.SelectDemolition,
		FPS:              int(math.Round(ebiten.ActualFPS())),
	}
	v.resetRequested = false
	v.minimapClicked = false
	_, input.WheelY = ebiten.Wheel()
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		input.PanX--
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		input.PanX++
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		input.PanY--
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		input.PanY++
	}
	v.applyDrag(&input, cursorX, cursorY)
	if categoryID, buildingID, ok := ebitenBuildHotkey(); ok {
		if !v.app.BuildMenuActive() {
			input.ToggleBuildMenu = true
		}
		input.SelectCategory = true
		input.CategoryID = categoryID
		input.SelectBuilding = true
		input.BuildingID = buildingID
	}
	return input
}

func (v *gameViewport) applyDrag(input *appcore.Input, cursorX, cursorY float64) {
	down := ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) ||
		(v.app.CanRightDragCamera() && ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight))
	if !down {
		v.dragging = false
		return
	}
	if !v.dragging {
		v.dragging = true
		v.lastMouseX, v.lastMouseY = cursorX, cursorY
		return
	}
	input.DragX = cursorX - v.lastMouseX
	input.DragY = cursorY - v.lastMouseY
	v.lastMouseX, v.lastMouseY = cursorX, cursorY
}

func viewportPoint(mouseX, mouseY float64, viewport imguiview.State, renderWidth, renderHeight int) (float64, float64) {
	if viewport.ImageSize.X <= 0 || viewport.ImageSize.Y <= 0 {
		return mouseX, mouseY
	}
	x := (mouseX - float64(viewport.ImagePos.X)) * float64(renderWidth) / float64(viewport.ImageSize.X)
	y := (mouseY - float64(viewport.ImagePos.Y)) * float64(renderHeight) / float64(viewport.ImageSize.Y)
	return x, y
}

func ebitenBuildHotkey() (buildingcatalog.CategoryID, buildingcatalog.BuildingID, bool) {
	keys := []struct {
		key        ebiten.Key
		categoryID buildingcatalog.CategoryID
		buildingID buildingcatalog.BuildingID
	}{
		{ebiten.Key1, buildingcatalog.CategoryPublic, buildingcatalog.BuildingResidence},
		{ebiten.Key2, buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingForester},
		{ebiten.Key3, buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainFarm},
		{ebiten.Key4, buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainField},
		{ebiten.Key5, buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingTreeField},
		{ebiten.Key7, buildingcatalog.CategoryHarbor, buildingcatalog.BuildingWarehouse},
		{ebiten.Key8, buildingcatalog.CategoryPublic, buildingcatalog.BuildingMarketplace},
		{ebiten.Key9, buildingcatalog.CategoryHarbor, buildingcatalog.BuildingFisherHut},
	}
	for _, candidate := range keys {
		if inpututil.IsKeyJustPressed(candidate.key) {
			return candidate.categoryID, candidate.buildingID, true
		}
	}
	return "", "", false
}

func imageDimension(value float32) int {
	if value < 1 {
		return 1
	}
	return int(value + 0.5)
}

type launcher struct {
	session      *appcore.Session
	menuRenderer *menuebiten.Renderer
	game         *gameViewport
	uiBackend    *imguiebiten.EbitenBackend

	outsideWidth  float64
	outsideHeight float64
	screenWidth   int
	screenHeight  int
}

func newLauncher(session *appcore.Session, uiBackend *imguiebiten.EbitenBackend) (*launcher, error) {
	l := &launcher{session: session, uiBackend: uiBackend}
	if session.Mode() == appcore.SessionGame {
		game, err := newGameViewport(session.Game(), uiBackend)
		if err != nil {
			return nil, err
		}
		l.game = game
	} else {
		l.menuRenderer = menuebiten.New(session.MenuAssets())
	}
	return l, nil
}

func (l *launcher) Update() error {
	if l.game != nil {
		return l.game.Update()
	}
	mouseX, mouseY := ebiten.CursorPosition()
	_, wheelY := ebiten.Wheel()
	command := l.session.MenuState().Update(l.screenWidth, l.screenHeight, menu.Input{
		CursorX:         mouseX,
		CursorY:         mouseY,
		WheelY:          wheelY,
		PrimaryDown:     ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		PrimaryPressed:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		PrimaryReleased: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
	})
	exit, err := l.session.ApplyMenuCommand(command)
	if err != nil {
		log.Printf("continue last game: %v", err)
		return nil
	}
	if exit {
		return ebiten.Termination
	}
	if l.session.Mode() != appcore.SessionGame {
		return nil
	}
	game, err := newGameViewport(l.session.Game(), l.uiBackend)
	if err != nil {
		return err
	}
	l.game = game
	if l.outsideWidth > 0 && l.outsideHeight > 0 {
		l.game.LayoutF(l.outsideWidth, l.outsideHeight)
	}
	return l.game.Update()
}

func (l *launcher) Draw(screen *ebiten.Image) {
	if l.game != nil {
		l.game.Draw(screen)
		return
	}
	l.menuRenderer.Draw(screen, l.session.MenuState())
}

func (l *launcher) Layout(outsideWidth, outsideHeight int) (int, int) {
	width, height := l.LayoutF(float64(outsideWidth), float64(outsideHeight))
	return int(width), int(height)
}

func (l *launcher) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	l.outsideWidth = outsideWidth
	l.outsideHeight = outsideHeight
	if l.game != nil {
		return l.game.LayoutF(outsideWidth, outsideHeight)
	}
	scale := ebiten.Monitor().DeviceScaleFactor()
	if scale <= 0 {
		scale = 1
	}
	width, height := outsideWidth*scale, outsideHeight*scale
	l.screenWidth, l.screenHeight = int(width), int(height)
	l.uiBackend.Layout(l.screenWidth, l.screenHeight)
	return width, height
}

func Run(opts RunOptions) error {
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	session, err := appcore.NewSession(opts)
	if err != nil {
		return err
	}
	uiBackend := imguiebiten.NewEbitenBackend()
	if _, err := imguibackend.CreateBackend(uiBackend); err != nil && !errors.Is(err, imguibackend.CExposerError) {
		return fmt.Errorf("create ImGui backend: %w", err)
	}
	uiBackend.CreateWindow("Isometric City Builder - Anno 1602 Style", appcore.DefaultScreenWidth, appcore.DefaultScreenHeight)
	launcher, err := newLauncher(session, uiBackend)
	if err != nil {
		return err
	}
	stopCPUProfile, err := profileutil.StartCPU(opts.CPUProfile, opts.CPUProfileDelay)
	if err != nil {
		return err
	}
	defer stopCPUProfile()
	return ebiten.RunGame(launcher)
}

var _ appcore.Renderer = (*frameRenderer)(nil)
