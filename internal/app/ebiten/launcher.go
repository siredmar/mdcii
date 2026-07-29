//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menuebiten "github.com/siredmar/mdcii-engine/internal/menu/renderer/ebiten"
)

type launcher struct {
	runtime      *appcore.Runtime
	menuRenderer *menuebiten.Renderer
	game         *gameViewport

	outsideWidth  float64
	outsideHeight float64
	screenWidth   int
	screenHeight  int
}

func newLauncher(runtime *appcore.Runtime) (*launcher, error) {
	l := &launcher{runtime: runtime}
	if runtime.Mode() == appcore.SessionGame {
		game, err := newGameViewport(runtime)
		if err != nil {
			return nil, err
		}
		l.game = game
	} else {
		l.menuRenderer = menuebiten.New(runtime.MenuAssets())
	}
	return l, nil
}

func (l *launcher) Update() error {
	if l.game != nil {
		return l.game.Update()
	}
	mouseX, mouseY := ebiten.CursorPosition()
	_, wheelY := ebiten.Wheel()
	directive, err := l.runtime.UpdateMenu(l.screenWidth, l.screenHeight, menu.Input{
		CursorX:         mouseX,
		CursorY:         mouseY,
		WheelY:          wheelY,
		PrimaryDown:     ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		PrimaryPressed:  inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		PrimaryReleased: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
	})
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
	if l.game != nil {
		l.game.Draw(screen)
		return
	}
	l.menuRenderer.Draw(screen, l.runtime.MenuState())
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
