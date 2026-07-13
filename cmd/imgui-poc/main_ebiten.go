//go:build !raylib

package main

import (
	"errors"
	"log"

	"github.com/AllenDang/cimgui-go/backend"
	ebitenbackend "github.com/AllenDang/cimgui-go/backend/ebiten-backend"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ebitenWidth  = 960
	ebitenHeight = 640
)

type ebitenGame struct {
	backend *ebitenbackend.EbitenBackend
	state   demoState
}

func (game *ebitenGame) Update() error {
	game.backend.BeginFrame()
	drawDemo(&game.state)
	game.backend.EndFrame()
	return nil
}

func (game *ebitenGame) Draw(screen *ebiten.Image) {
	game.backend.Draw(screen)
}

func (game *ebitenGame) Layout(outsideWidth, outsideHeight int) (int, int) {
	game.backend.Layout(outsideWidth, outsideHeight)
	return ebitenWidth, ebitenHeight
}

func main() {
	imguiBackend := ebitenbackend.NewEbitenBackend()
	if _, err := backend.CreateBackend(imguiBackend); err != nil && !errors.Is(err, backend.CExposerError) {
		log.Fatal(err)
	}

	game := &ebitenGame{
		backend: imguiBackend,
		state: demoState{
			choices: []string{"First", "Second", "Third"},
		},
	}
	imguiBackend.CreateWindow("ImGui POC - Ebiten", ebitenWidth, ebitenHeight)
	ebiten.SetWindowSize(ebitenWidth, ebitenHeight)
	ebiten.SetWindowTitle("ImGui POC - Ebiten")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
