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
	runtime      *appcore.Runtime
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
	renderErr              error
}

// Run owns the Raylib/ImGui lifecycle and delegates all application behavior
// to the renderer-neutral parent package.
func Run(opts Options) error {
	coreRuntime, err := appcore.NewRuntime(opts)
	if err != nil {
		return err
	}
	host := &adapter{runtime: coreRuntime}
	if coreRuntime.Mode() == appcore.SessionGame {
		host.startGame()
	} else {
		host.menuRenderer = menuraylib.New(coreRuntime.MenuAssets())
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
		if host.core == nil {
			host.menuRenderer.EnsureTextures()
		} else {
			host.ensureRenderTexture(uiBackend)
			host.ensureMinimapTexture(uiBackend)
		}
	})
	uiBackend.SetBeforeDestroyContextHook(func() {
		host.releaseGraphicsResources(uiBackend)
	})
	uiBackend.SetBeforeImGuiRenderHook(func() {
		if host.core != nil {
			host.renderGame(uiBackend)
		}
	})
	uiBackend.SetAfterRenderHook(func() {
		if host.core != nil {
			return
		}
		width, height := currentScreenSize()
		host.menuRenderer.Draw(coreRuntime.MenuState(), width, height)
	})

	last := time.Now()
	var frameDelta float64
	uiBackend.SetBeforeRenderHook(func() {
		now := time.Now()
		frameDelta = now.Sub(last).Seconds()
		last = now
		if host.core == nil {
			host.updateMenu(uiBackend)
		}
		if host.core != nil {
			host.ensureRenderTexture(uiBackend)
		}
	})
	uiBackend.Run(func() {
		if host.core == nil {
			return
		}
		state := imguiview.Draw(imguiview.Frame{
			Textures: imguiview.TextureConfig{
				Game:    host.imguiTexture,
				Minimap: host.minimapImguiTexture,
				FlipV:   true,
			},
			Model: coreRuntime.ShellModel(1, host.hasMinimapImguiTexture),
		})
		host.imguiViewport = state
		coreRuntime.UpdateGame(frameDelta, host.inputFrame())
	})
	return host.renderErr
}

func (a *adapter) startGame() {
	if a == nil || a.runtime == nil || a.runtime.Game() == nil || a.core != nil {
		return
	}
	a.core = a.runtime.Game()
	a.backend = raylibbackend.New(a.core.Atlas())
	a.ui = raylibui.New()
}

func (a *adapter) updateMenu(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.runtime == nil || a.runtime.MenuState() == nil {
		return
	}
	mouse := rl.GetMousePosition()
	width, height := currentScreenSize()
	directive, err := a.runtime.UpdateMenu(width, height, menu.Input{
		CursorX:         int(mouse.X),
		CursorY:         int(mouse.Y),
		WheelY:          float64(rl.GetMouseWheelMove()),
		PrimaryDown:     rl.IsMouseButtonDown(rl.MouseButtonLeft),
		PrimaryPressed:  rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		PrimaryReleased: rl.IsMouseButtonReleased(rl.MouseButtonLeft),
	})
	if err != nil {
		log.Printf("continue last game: %v", err)
		return
	}
	if directive.Exit {
		uiBackend.SetShouldClose(true)
		return
	}
	if !directive.GameStarted {
		return
	}
	a.menuRenderer.Unload()
	a.startGame()
	a.ensureRenderTexture(uiBackend)
	a.ensureMinimapTexture(uiBackend)
}
