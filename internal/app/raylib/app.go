//go:build raylib

package raylib

import (
	"fmt"
	"log"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
	presentationmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu"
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
	runtime     *appcore.Runtime
	menuFrame   presentationmenu.UIState
	core        *appcore.App
	backend     *raylibbackend.Backend
	ui          *raylibui.Renderer
	presenter   presentationgame.Presenter
	uiResources *uiresources.Catalog
	uiState     presentationgame.UIState

	renderTexture     rl.RenderTexture2D
	minimapTexture    rl.Texture2D
	renderDeviceScale float32
	renderErr         error
}

// Run owns the native Raylib lifecycle and delegates application behavior to
// the renderer-neutral runtime.
func Run(opts Options) error {
	if opts.ScreenshotPath != "" {
		if err := appcore.PrepareScreenshot(opts.ScreenshotPath); err != nil {
			return err
		}
	}
	coreRuntime, err := appcore.NewRuntime(opts)
	if err != nil {
		return err
	}
	host := &adapter{runtime: coreRuntime}
	if coreRuntime.Mode() == appcore.SessionGame {
		host.startGame()
	} else {
		host.ui = raylibui.New()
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
			if host.updateMenu(frameDelta) {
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
			if host.ui != nil && coreRuntime.MenuAssets() != nil {
				host.renderErr = host.ui.Render(host.menuFrame.Viewport, host.menuFrame.Draw, coreRuntime.MenuAssets().Resources)
			}
		}
		captured := false
		if opts.ScreenshotPath != "" && host.renderErr == nil && host.core != nil {
			host.renderErr = captureScreenshot(opts.ScreenshotPath, host.renderTexture)
			captured = host.renderErr == nil
		}
		rl.EndDrawing()
		if captured {
			log.Printf("screenshot saved: %s", opts.ScreenshotPath)
			return nil
		}
	}
	return host.renderErr
}

func captureScreenshot(path string, target rl.RenderTexture2D) error {
	if !rl.IsRenderTextureValid(target) {
		return fmt.Errorf("capture screenshot: invalid game render texture")
	}
	image := rl.LoadImageFromTexture(target.Texture)
	if image == nil || !rl.IsImageValid(image) {
		return fmt.Errorf("capture screenshot: invalid game image")
	}
	defer rl.UnloadImage(image)
	rl.ImageFlipVertical(image)
	if !rl.ExportImage(*image, path) {
		return fmt.Errorf("write screenshot %q", path)
	}
	return appcore.VerifyScreenshot(path)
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

func (a *adapter) updateMenu(deltaSeconds float64) bool {
	if a == nil || a.runtime == nil || a.runtime.MenuState() == nil {
		return false
	}
	width, height := currentScreenSize()
	viewport := uicore.Size{W: float64(width), H: float64(height)}
	menuFrame, directive, err := a.runtime.UpdateMenu(raylibui.InputFrame(viewport, deltaSeconds))
	a.menuFrame = menuFrame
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
	if a.ui != nil {
		a.ui.Close()
		a.ui = nil
	}
	a.menuFrame = presentationmenu.UIState{}
	a.startGame()
	a.ensureRenderTexture()
	a.ensureMinimapTexture()
	return false
}
