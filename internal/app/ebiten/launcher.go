//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	presentationmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu"
	ebitenui "github.com/siredmar/mdcii-engine/internal/ui/backend/ebiten"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

type launcher struct {
	runtime      *appcore.Runtime
	menuRenderer *ebitenui.Renderer
	menuFrame    presentationmenu.UIState
	menuTarget   *ebiten.Image
	renderErr    error
	game         *gameViewport
	screenshot   string
	captured     bool

	outsideWidth  float64
	outsideHeight float64
	screenWidth   int
	screenHeight  int
}

func newLauncher(runtime *appcore.Runtime, screenshot string) (*launcher, error) {
	l := &launcher{runtime: runtime, screenshot: screenshot}
	if runtime.Mode() == appcore.SessionGame {
		game, err := newGameViewport(runtime)
		if err != nil {
			return nil, err
		}
		l.game = game
	} else {
		l.menuRenderer = ebitenui.New(func() *ebiten.Image { return l.menuTarget })
	}
	return l, nil
}

func (l *launcher) Update() error {
	if l.renderErr != nil {
		return l.renderErr
	}
	if l.captured {
		return ebiten.Termination
	}
	if l.game != nil {
		return l.game.Update()
	}
	viewport := core.Size{W: float64(l.screenWidth), H: float64(l.screenHeight)}
	menuFrame, directive, err := l.runtime.UpdateMenu(ebitenui.InputFrame(viewport, 0))
	l.menuFrame = menuFrame
	if err != nil {
		log.Printf("continue last game: %v", err)
		return nil
	}
	if directive.Exit {
		return ebiten.Termination
	}
	if !directive.GameStarted {
		return nil
	}
	l.menuRenderer = nil
	l.menuFrame = presentationmenu.UIState{}
	game, err := newGameViewport(l.runtime)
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
	defer l.captureScreenshot()
	if l.game != nil {
		l.game.Draw(screen)
		return
	}
	screen.Fill(color.Black)
	if l.menuRenderer == nil || l.runtime.MenuAssets() == nil {
		return
	}
	l.menuTarget = screen
	l.renderErr = l.menuRenderer.Render(l.menuFrame.Viewport, l.menuFrame.Draw, l.runtime.MenuAssets().Resources)
	l.menuTarget = nil
}

func (l *launcher) captureScreenshot() {
	if l.screenshot == "" || l.captured || l.renderErr != nil || l.game == nil || l.game.image == nil {
		return
	}
	target := l.game.image
	bounds := target.Bounds()
	pixels := make([]byte, bounds.Dx()*bounds.Dy()*4)
	target.ReadPixels(pixels)
	if err := appcore.WriteScreenshotRGBA(l.screenshot, bounds.Dx(), bounds.Dy(), pixels); err != nil {
		l.renderErr = err
		return
	}
	l.captured = true
	log.Printf("screenshot saved: %s", l.screenshot)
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
	return width, height
}
