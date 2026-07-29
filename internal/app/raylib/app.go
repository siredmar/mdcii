//go:build raylib

package raylib

import (
	"fmt"
	"log"
	"time"

	imguibackend "github.com/AllenDang/cimgui-go/backend"
	imguiraylib "github.com/AllenDang/cimgui-go/backend/raylibbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menuraylib "github.com/siredmar/mdcii-engine/internal/menu/renderer/raylib"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	raylibbackend "github.com/siredmar/mdcii-engine/internal/render/raylib"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
	raylibui "github.com/siredmar/mdcii-engine/internal/ui/raylib"
)

const (
	screenW = appcore.DefaultScreenWidth
	screenH = appcore.DefaultScreenHeight
)

type Options = appcore.Options

type adapter struct {
	session      *appcore.Session
	menuRenderer *menuraylib.Renderer
	core         *appcore.App
	backend      *raylibbackend.Backend
	ui           *raylibui.Renderer

	imguiTexture           imgui.TextureRef
	imguiViewport          imguiview.State
	renderTexture          rl.RenderTexture2D
	minimapTexture         rl.Texture2D
	minimapImguiTexture    imgui.TextureRef
	hasMinimapImguiTexture bool
	renderDeviceScale      float32

	pendingReset    bool
	pendingMinimap  bool
	pendingMinimapX float32
	pendingMinimapY float32
}

// Run owns the Raylib/ImGui lifecycle and delegates all application behavior
// to the renderer-neutral parent package.
func Run(opts Options) error {
	session, err := appcore.NewSession(opts)
	if err != nil {
		return err
	}
	runtime := &adapter{session: session}
	if session.Mode() == appcore.SessionGame {
		runtime.startGame()
	} else {
		runtime.menuRenderer = menuraylib.New(session.MenuAssets())
	}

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
	uiBackend.SetExitKey(rl.KeyNull)
	uiBackend.SetAfterCreateContextHook(func() {
		if runtime.core == nil {
			runtime.menuRenderer.EnsureTextures()
		} else {
			runtime.ensureRenderTexture(uiBackend)
			runtime.ensureMinimapTexture(uiBackend)
		}
	})
	uiBackend.SetBeforeDestroyContextHook(func() {
		runtime.releaseGraphicsResources(uiBackend)
	})
	uiBackend.SetBeforeImGuiRenderHook(func() {
		if runtime.core != nil {
			runtime.renderGame(uiBackend)
		}
	})
	uiBackend.SetAfterRenderHook(func() {
		if runtime.core != nil {
			return
		}
		width, height := currentScreenSize()
		runtime.menuRenderer.Draw(runtime.session.MenuState(), width, height)
	})

	last := time.Now()
	uiBackend.SetBeforeRenderHook(func() {
		now := time.Now()
		delta := now.Sub(last).Seconds()
		last = now
		if runtime.core == nil {
			runtime.updateMenu(uiBackend)
			return
		}
		runtime.ensureRenderTexture(uiBackend)
		runtime.core.Update(delta, runtime.pollInput())
	})
	uiBackend.Run(func() {
		if runtime.core == nil {
			return
		}
		state := imguiview.Draw(imguiview.Frame{
			Texture:         runtime.imguiTexture,
			MinimapTexture:  runtime.minimapImguiTexture,
			HasMinimap:      runtime.hasMinimapImguiTexture,
			FlipV:           true,
			Shell:           true,
			Scale:           1,
			StatusText:      runtime.core.StatusText(),
			Texts:           runtime.core.Texts(),
			BuildMenuActive: runtime.core.BuildMenuActive(),
			BuildMenu:       runtime.core.BuildMenuView(),
			OnReset: func() {
				runtime.pendingReset = true
			},
		})
		if state.MinimapClicked {
			runtime.pendingMinimap = true
			runtime.pendingMinimapX = state.MinimapX
			runtime.pendingMinimapY = state.MinimapY
		}
		runtime.imguiViewport = state
	})
	return nil
}

func (a *adapter) startGame() {
	if a == nil || a.session == nil || a.session.Game() == nil || a.core != nil {
		return
	}
	a.core = a.session.Game()
	a.backend = raylibbackend.New(a.core.Atlas())
	a.ui = raylibui.New()
}

func (a *adapter) updateMenu(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.session == nil || a.session.MenuState() == nil {
		return
	}
	mouse := rl.GetMousePosition()
	width, height := currentScreenSize()
	command := a.session.MenuState().Update(width, height, menu.Input{
		CursorX:         int(mouse.X),
		CursorY:         int(mouse.Y),
		WheelY:          float64(rl.GetMouseWheelMove()),
		PrimaryDown:     rl.IsMouseButtonDown(rl.MouseButtonLeft),
		PrimaryPressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		PrimaryReleased: rl.IsMouseButtonReleased(rl.MouseButtonLeft),
	})
	exit, err := a.session.ApplyMenuCommand(command)
	if err != nil {
		log.Printf("continue last game: %v", err)
		return
	}
	if exit {
		uiBackend.SetShouldClose(true)
		return
	}
	if a.session.Mode() != appcore.SessionGame {
		return
	}
	a.menuRenderer.Unload()
	a.startGame()
	a.ensureRenderTexture(uiBackend)
	a.ensureMinimapTexture(uiBackend)
}

func (a *adapter) pollInput() appcore.Input {
	mouse := rl.GetMousePosition()
	delta := rl.GetMouseDelta()
	native := nativeInput{
		mouseX:          float64(mouse.X),
		mouseY:          float64(mouse.Y),
		wheelY:          float64(rl.GetMouseWheelMove()),
		dragX:           float64(delta.X),
		dragY:           float64(delta.Y),
		dragging:        rl.IsMouseButtonDown(rl.MouseButtonMiddle) || (a.core.CanRightDragCamera() && rl.IsMouseButtonDown(rl.MouseButtonRight)),
		primaryPressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		rightPressed:    rl.IsMouseButtonPressed(rl.MouseButtonRight),
		panLeft:         rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft),
		panRight:        rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight),
		panUp:           rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp),
		panDown:         rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown),
		rotateLeft:      rl.IsKeyPressed(rl.KeyQ),
		rotateRight:     rl.IsKeyPressed(rl.KeyE),
		cancel:          rl.IsKeyPressed(rl.KeyEscape),
		deleteMode:      rl.IsKeyPressed(rl.KeyDelete) || rl.IsKeyPressed(rl.KeyBackspace),
		toggleResources: rl.IsKeyPressed(rl.KeyR),
		toggleDebug:     rl.IsKeyPressed(rl.KeyO),
		resetCamera:     a.pendingReset,
		minimapClicked:  a.pendingMinimap,
		minimapX:        a.pendingMinimapX,
		minimapY:        a.pendingMinimapY,
		fps:             int(rl.GetFPS()),
		buildMenuActive: a.core.BuildMenuActive(),
		buildKeys: [9]bool{
			rl.IsKeyPressed(rl.KeyOne),
			rl.IsKeyPressed(rl.KeyTwo),
			rl.IsKeyPressed(rl.KeyThree),
			rl.IsKeyPressed(rl.KeyFour),
			rl.IsKeyPressed(rl.KeyFive),
			rl.IsKeyPressed(rl.KeySix),
			rl.IsKeyPressed(rl.KeySeven),
			rl.IsKeyPressed(rl.KeyEight),
			rl.IsKeyPressed(rl.KeyNine),
		},
	}
	a.pendingReset = false
	a.pendingMinimap = false
	width, height := a.renderSize()
	input := translateInput(native, a.imguiViewport, width, height)
	input.CursorOnUI = input.CursorOnUI || a.core.PointerCaptured(input.CursorX, input.CursorY)
	return input
}

type nativeInput struct {
	mouseX, mouseY  float64
	wheelY          float64
	dragX, dragY    float64
	dragging        bool
	primaryPressed  bool
	rightPressed    bool
	panLeft         bool
	panRight        bool
	panUp           bool
	panDown         bool
	rotateLeft      bool
	rotateRight     bool
	cancel          bool
	deleteMode      bool
	toggleResources bool
	toggleDebug     bool
	resetCamera     bool
	minimapClicked  bool
	minimapX        float32
	minimapY        float32
	fps             int
	buildKeys       [9]bool
	buildMenuActive bool
}

// translateInput is deliberately pure so native input semantics can be tested
// without opening a Raylib window.
func translateInput(native nativeInput, viewport imguiview.State, renderWidth, renderHeight int) appcore.Input {
	cursorX, cursorY := native.mouseX, native.mouseY
	if viewport.ImageSize.X > 0 && viewport.ImageSize.Y > 0 {
		cursorX = (native.mouseX - float64(viewport.ImagePos.X)) * float64(renderWidth) / float64(viewport.ImageSize.X)
		cursorY = (native.mouseY - float64(viewport.ImagePos.Y)) * float64(renderHeight) / float64(viewport.ImageSize.Y)
	}
	input := appcore.Input{
		CursorX:          cursorX,
		CursorY:          cursorY,
		CursorOnUI:       !viewport.ViewportContainsPoint(native.mouseX, native.mouseY),
		WheelY:           native.wheelY,
		PrimaryPressed:   native.primaryPressed,
		SecondaryPressed: native.rightPressed,
		RotateLeft:       native.rotateLeft,
		RotateRight:      native.rotateRight,
		Cancel:           native.cancel,
		SelectDelete:     native.deleteMode,
		ToggleResources:  native.toggleResources,
		ToggleDebug:      native.toggleDebug,
		ResetCamera:      native.resetCamera,
		MinimapClicked:   native.minimapClicked,
		MinimapX:         native.minimapX,
		MinimapY:         native.minimapY,
		ToggleBuildMenu:  viewport.ToggleBuildMenu,
		SelectCategory:   viewport.SelectCategory,
		CategoryID:       viewport.CategoryID,
		SelectBuilding:   viewport.SelectBuilding,
		BuildingID:       viewport.BuildingID,
		SelectDemolition: viewport.SelectDemolition,
		FPS:              native.fps,
	}
	if native.panLeft {
		input.PanX--
	}
	if native.panRight {
		input.PanX++
	}
	if native.panUp {
		input.PanY--
	}
	if native.panDown {
		input.PanY++
	}
	if native.dragging {
		input.DragX, input.DragY = native.dragX, native.dragY
		if viewport.ImageSize.X > 0 && viewport.ImageSize.Y > 0 {
			input.DragX *= float64(renderWidth) / float64(viewport.ImageSize.X)
			input.DragY *= float64(renderHeight) / float64(viewport.ImageSize.Y)
		}
	}

	buildings := [9]struct {
		category buildingcatalog.CategoryID
		building buildingcatalog.BuildingID
	}{
		{buildingcatalog.CategoryPublic, buildingcatalog.BuildingResidence},
		{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingForester},
		{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainFarm},
		{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainField},
		{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingTreeField},
		{buildingcatalog.CategoryStreets, buildingcatalog.BuildingDirtRoad},
		{buildingcatalog.CategoryHarbor, buildingcatalog.BuildingWarehouse},
		{buildingcatalog.CategoryPublic, buildingcatalog.BuildingMarketplace},
		{buildingcatalog.CategoryHarbor, buildingcatalog.BuildingFisherHut},
	}
	for index, pressed := range native.buildKeys {
		if !pressed {
			continue
		}
		if !native.buildMenuActive {
			input.ToggleBuildMenu = true
		}
		input.SelectCategory = true
		input.CategoryID = buildings[index].category
		input.SelectBuilding = true
		input.BuildingID = buildings[index].building
	}
	return input
}

func (a *adapter) renderGame(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.core == nil || a.backend == nil || a.ui == nil {
		return
	}
	a.ensureRenderTexture(uiBackend)
	if a.renderTexture.Texture.Width <= 0 || a.renderTexture.Texture.Height <= 0 {
		return
	}
	_ = a.core.Render(a)
}

// Render implements app.Renderer using Raylib's concrete render and UI
// backends. The parent has already built scene, overlay, and immediate UI data.
func (a *adapter) Render(frame appcore.Frame) error {
	if a == nil || a.backend == nil || a.ui == nil {
		return nil
	}
	rl.BeginTextureMode(a.renderTexture)
	rl.DisableDepthTest()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAlpha)
	rl.ClearBackground(rl.NewColor(0x11, 0x22, 0x33, 0xFF))
	a.backend.DrawDeepWater(frame.Camera)
	if frame.DrawTerrain && frame.Map != nil {
		a.backend.DrawTerrain(frame.Map, frame.Camera)
	}
	a.backend.DrawScene(frame.Scene)
	a.backend.DrawOverlay(frame.Overlay)
	a.ui.Draw(frame.ImmediateUI)
	rl.EndBlendMode()
	rl.EndTextureMode()
	return nil
}

func (a *adapter) ensureRenderTexture(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.core == nil {
		return
	}
	windowWidth, windowHeight := currentScreenSize()
	deviceScale := currentDeviceScale()
	width, height := shellRenderSize(windowWidth, windowHeight, deviceScale)
	if width <= 0 || height <= 0 {
		return
	}
	if int(a.renderTexture.Texture.Width) == width &&
		int(a.renderTexture.Texture.Height) == height &&
		a.renderDeviceScale == deviceScale {
		return
	}

	oldTexture := a.renderTexture
	oldReference := a.imguiTexture
	newTexture := rl.LoadRenderTexture(int32(width), int32(height))
	newReference := uiBackend.CreateTextureFromTexture2D(newTexture.Texture)
	if oldTexture.Texture.Width > 0 {
		uiBackend.DeleteTexture(oldReference)
		rl.UnloadRenderTexture(oldTexture)
	}
	a.renderTexture = newTexture
	a.imguiTexture = newReference
	a.renderDeviceScale = deviceScale
	a.core.Resize(width, height, float64(deviceScale))
}

func (a *adapter) ensureMinimapTexture(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.core == nil {
		return
	}
	minimap := a.core.Minimap()
	if rl.IsTextureValid(a.minimapTexture) || minimap == nil || minimap.Width <= 0 || minimap.Height <= 0 {
		if rl.IsTextureValid(a.minimapTexture) && !a.hasMinimapImguiTexture {
			a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
			a.hasMinimapImguiTexture = true
		}
		return
	}
	imageData := rl.GenImageColor(minimap.Width, minimap.Height, rl.Blank)
	a.minimapTexture = rl.LoadTextureFromImage(imageData)
	rl.UnloadImage(imageData)
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UpdateTexture(a.minimapTexture, minimap.Pixels)
		rl.SetTextureFilter(a.minimapTexture, rl.FilterBilinear)
		rl.SetTextureWrap(a.minimapTexture, rl.WrapClamp)
		a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
		a.hasMinimapImguiTexture = true
	}
}

func (a *adapter) releaseGraphicsResources(uiBackend *imguiraylib.RaylibBackend) {
	if a.menuRenderer != nil {
		a.menuRenderer.Unload()
	}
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
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UnloadTexture(a.minimapTexture)
		a.minimapTexture = rl.Texture2D{}
	}
	if a.backend != nil {
		a.backend.Unload()
	}
}

func (a *adapter) renderSize() (int, int) {
	width := int(a.renderTexture.Texture.Width)
	height := int(a.renderTexture.Texture.Height)
	if width > 0 && height > 0 {
		return width, height
	}
	windowWidth, windowHeight := currentScreenSize()
	return shellRenderSize(windowWidth, windowHeight, currentDeviceScale())
}

func currentScreenSize() (int, int) {
	width, height := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())
	if width <= 0 {
		width = screenW
	}
	if height <= 0 {
		height = screenH
	}
	return width, height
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

var _ appcore.Renderer = (*adapter)(nil)
