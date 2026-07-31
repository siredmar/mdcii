//go:build (!raylib || allrenderers) && !headless

// Package ebiten adapts the renderer-neutral application to Ebiten.
package ebiten

import (
	"fmt"
	"image/color"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	animations "github.com/siredmar/mdcii-engine/internal/asset/ebiten/animation"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	ebitenbackend "github.com/siredmar/mdcii-engine/internal/render/ebiten"
	ebitenui "github.com/siredmar/mdcii-engine/internal/ui/backend/ebiten"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	uiresources "github.com/siredmar/mdcii-engine/internal/ui/widget/resources"
)

type Options = appcore.Options
type RunOptions = appcore.Options
type GameOptions = appcore.Options

type gameViewport struct {
	runtime     *appcore.Runtime
	app         *appcore.App
	renderer    *frameRenderer
	presenter   presentationgame.Presenter
	uiRenderer  *ebitenui.Renderer
	uiResources *uiresources.Catalog
	uiState     presentationgame.UIState
	uiTarget    *ebiten.Image
	uiSize      core.Size

	image        *ebiten.Image
	minimapImage *ebiten.Image

	uiScale    float64
	lastTime   time.Time
	dragging   bool
	lastMouseX float64
	lastMouseY float64
	renderErr  error
}

func newGameViewport(runtime *appcore.Runtime) (*gameViewport, error) {
	application := runtime.Game()
	animationSet, err := animations.New(application.Atlas())
	if err != nil {
		return nil, fmt.Errorf("load animations: %w", err)
	}
	spriteAtlas := gfx.NewSpriteAtlas(animationSet)
	backend := ebitenbackend.New(spriteAtlas, application.Atlas())
	viewport := &gameViewport{
		runtime:      runtime,
		app:          application,
		minimapImage: ebiten.NewImageFromImage(application.Minimap().RGBA()),
		uiResources:  uiresources.NewDefaultCatalog(),
		uiScale:      1,
		lastTime:     time.Now(),
		uiSize:       core.Size{W: appcore.DefaultScreenWidth, H: appcore.DefaultScreenHeight},
	}
	viewport.renderer = &frameRenderer{backend: backend}
	viewport.uiRenderer = ebitenui.New(func() *ebiten.Image { return viewport.uiTarget })
	viewport.resize(appcore.DefaultScreenWidth, appcore.DefaultScreenHeight)
	runtime.Resize(appcore.DefaultScreenWidth, appcore.DefaultScreenHeight, 1)
	return viewport, nil
}

func (v *gameViewport) Update() error {
	if v.renderErr != nil {
		return v.renderErr
	}
	now := time.Now()
	dt := now.Sub(v.lastTime).Seconds()
	v.lastTime = now
	state, err := v.presenter.Frame(ebitenui.InputFrame(v.uiSize, dt), presentationgame.UIFrame{
		Viewport: v.uiSize,
		Model:    v.runtime.ShellModel(float32(v.uiScale), v.minimapImage != nil),
	})
	if err != nil {
		return err
	}
	v.uiState = state
	v.resizeGame(imageDimension(state.GameBounds.W), imageDimension(state.GameBounds.H))
	v.runtime.UpdateGame(dt, v.inputFrame())
	return nil
}

func (v *gameViewport) Draw(screen *ebiten.Image) {
	v.renderer.target = v.image
	if v.renderErr == nil {
		v.renderErr = v.runtime.Render(v.renderer)
	}
	screen.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	v.uiTarget = screen
	v.uiRenderer.BindImage(presentationgame.GameImageRef, v.image)
	v.uiRenderer.BindImage(presentationgame.MinimapImageRef, v.minimapImage)
	if v.renderErr == nil {
		v.renderErr = v.uiRenderer.Render(v.uiState.Viewport, v.uiState.Draw, v.uiResources)
	}
}

func Run(opts RunOptions) error {
	if opts.ScreenshotPath != "" {
		if err := appcore.PrepareScreenshot(opts.ScreenshotPath); err != nil {
			return err
		}
	}
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	runtime, err := appcore.NewRuntime(opts)
	if err != nil {
		return err
	}
	launcher, err := newLauncher(runtime, opts.ScreenshotPath)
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
