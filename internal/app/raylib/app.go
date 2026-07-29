//go:build raylib

package raylib

import (
	"fmt"
	"log"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menuraylib "github.com/siredmar/mdcii-engine/internal/menu/renderer/raylib"
	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	raylibbackend "github.com/siredmar/mdcii-engine/internal/render/raylib"
	raylibui "github.com/siredmar/mdcii-engine/internal/ui/backend/raylib"
	uicore "github.com/siredmar/mdcii-engine/internal/ui/core"
	uiresources "github.com/siredmar/mdcii-engine/internal/ui/widget/resources"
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
	presenter    presentationgame.Presenter
	uiResources  *uiresources.Catalog
	uiState      presentationgame.UIState

	renderTexture     rl.RenderTexture2D
	minimapTexture    rl.Texture2D
	renderDeviceScale float32
	renderErr         error
}

// Run owns the native Raylib lifecycle and delegates application behavior to
// the renderer-neutral runtime.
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

	stopCPUProfile, err := profileutil.StartCPU(opts.CPUProfile, opts.CPUProfileDelay)
	if err != nil {
		return fmt.Errorf("start CPU profile: %w", err)
	}
	defer stopCPUProfile()

	rl.SetConfigFlags(rl.FlagVsyncHint | rl.FlagWindowResizable)
	rl.SetTraceLogLevel(rl.LogError)
	rl.InitWindow(screenW, screenH, "mdcii-raylib")
	defer rl.CloseWindow()
	rl.SetWindowState(rl.FlagVsyncHint)
	rl.SetTargetFPS(60)
	rl.SetExitKey(rl.KeyNull)
	defer host.releaseGraphicsResources()

	last := time.Now()
	for !rl.WindowShouldClose() && host.renderErr == nil {
		now := time.Now()
		frameDelta := now.Sub(last).Seconds()
		last = now
		if host.core == nil {
			if host.updateMenu() {
				break
			}
		}
		if host.core != nil {
			host.ensureRenderTexture()
			host.ensureMinimapTexture()
			width, height := currentScreenSize()
			viewport := uicore.Size{W: float64(width), H: float64(height)}
			state, frameErr := host.presenter.Frame(raylibui.InputFrame(viewport, frameDelta), presentationgame.UIFrame{
				Viewport:  viewport,
				Model:     coreRuntime.ShellModel(1, rl.IsTextureValid(host.minimapTexture)),
				FlipGameY: true,
			})
			if frameErr != nil {
				host.renderErr = frameErr
				break
			}
			host.uiState = state
			coreRuntime.UpdateGame(frameDelta, host.inputFrame())
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(0x12, 0x1a, 0x24, 0xff))
		if host.core != nil {
			host.renderGame()
			if host.renderErr == nil {
				host.drawUI()
			}
		} else {
			width, height := currentScreenSize()
			host.menuRenderer.Draw(coreRuntime.MenuState(), width, height)
		}
		rl.EndDrawing()
	}
	return host.renderErr
}

func (a *adapter) startGame() {
	if a == nil || a.runtime == nil || a.runtime.Game() == nil || a.core != nil {
		return
	}
	a.core = a.runtime.Game()
	a.backend = raylibbackend.New(a.core.Atlas())
	a.ui = raylibui.New()
	a.uiResources = uiresources.NewDefaultCatalog()
}

func (a *adapter) updateMenu() bool {
	if a == nil || a.runtime == nil || a.runtime.MenuState() == nil {
		return false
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
		return false
	}
	if directive.Exit {
		return true
	}
	if !directive.GameStarted {
		return false
	}
	a.menuRenderer.Unload()
	a.startGame()
	a.ensureRenderTexture()
	a.ensureMinimapTexture()
	return false
}
