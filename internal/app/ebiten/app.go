//go:build (!raylib || allrenderers) && !headless

// Package ebiten adapts the renderer-neutral application to Ebiten.
package ebiten

import (
	"errors"
	"fmt"
	"image/color"
	"time"

	imguibackend "github.com/AllenDang/cimgui-go/backend"
	imguiebiten "github.com/AllenDang/cimgui-go/backend/ebiten-backend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/hajimehoshi/ebiten/v2"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	animations "github.com/siredmar/mdcii-engine/internal/asset/ebiten/animation"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	"github.com/siredmar/mdcii-engine/internal/profileutil"
	ebitenbackend "github.com/siredmar/mdcii-engine/internal/render/ebiten"
	ebitenui "github.com/siredmar/mdcii-engine/internal/ui/ebiten"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
)

type Options = appcore.Options
type RunOptions = appcore.Options
type GameOptions = appcore.Options

type gameViewport struct {
	runtime      *appcore.Runtime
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

	uiScale    float64
	lastTime   time.Time
	dragging   bool
	lastMouseX float64
	lastMouseY float64
	renderErr  error
}

func newGameViewport(runtime *appcore.Runtime, uiBackend *imguiebiten.EbitenBackend) (*gameViewport, error) {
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
	runtime.Resize(appcore.DefaultScreenWidth, appcore.DefaultScreenHeight, 1)
	return viewport, nil
}

func (v *gameViewport) Update() error {
	if v.renderErr != nil {
		return v.renderErr
	}
	v.uiBackend.BeginFrame()
	v.ensureMinimapTexture()
	state := imguiview.Draw(imguiview.Frame{
		Textures: imguiview.TextureConfig{
			Game:    v.texture,
			Minimap: v.minimapTexture,
		},
		Model: v.runtime.ShellModel(float32(v.uiScale), v.minimapTextureID != 0),
	})
	v.imguiViewport = state
	v.resizeGame(imageDimension(state.ImageSize.X), imageDimension(state.ImageSize.Y))
	v.uiBackend.EndFrame()

	now := time.Now()
	dt := now.Sub(v.lastTime).Seconds()
	v.lastTime = now
	v.runtime.UpdateGame(dt, v.inputFrame())
	return nil
}

func (v *gameViewport) Draw(screen *ebiten.Image) {
	v.renderer.target = v.image
	if v.renderErr == nil {
		v.renderErr = v.runtime.Render(v.renderer)
	}
	screen.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	imgui.Render()
	imguiebiten.Render(screen, imgui.CurrentDrawData(), v.textureCache, ebiten.FilterLinear)
}

func Run(opts RunOptions) error {
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	runtime, err := appcore.NewRuntime(opts)
	if err != nil {
		return err
	}
	uiBackend := imguiebiten.NewEbitenBackend()
	if _, err := imguibackend.CreateBackend(uiBackend); err != nil && !errors.Is(err, imguibackend.CExposerError) {
		return fmt.Errorf("create ImGui backend: %w", err)
	}
	uiBackend.CreateWindow("Isometric City Builder - Anno 1602 Style", appcore.DefaultScreenWidth, appcore.DefaultScreenHeight)
	launcher, err := newLauncher(runtime, uiBackend)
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
