//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"image"
	"image/color"
	"testing"

	engine "github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/menu"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
)

func TestRendererKeepsSourceTextureSizes(t *testing.T) {
	background := image.NewRGBA(image.Rect(0, 0, menu.CanvasWidth, menu.CanvasHeight))
	background.SetRGBA(0, 0, color.RGBA{R: 0x44, A: 0xff})
	button := image.NewRGBA(image.Rect(0, 0, 2, 3))
	button.SetRGBA(0, 0, color.RGBA{G: 0x88, A: 0xff})
	assets := &menu.Assets{
		Images: map[int]image.Image{0: background, 2: button},
		Gadgets: map[int]menu.Gadget{
			mainmenu.SinglePlayerID: {
				ID: mainmenu.SinglePlayerID, GFX: 2,
				Position: menu.Point{X: 113, Y: 382}, Width: 2, Height: 3,
			},
		},
	}
	target := engine.NewImage(1280, 960)
	renderer := New(assets)
	renderer.Draw(target, menu.NewState(assets, nil))
	if got := renderer.images[0].Bounds().Size(); got.X != menu.CanvasWidth || got.Y != menu.CanvasHeight {
		t.Fatalf("background texture size = %v", got)
	}
	if got := renderer.images[2].Bounds().Size(); got.X != 2 || got.Y != 3 {
		t.Fatalf("button texture size = %v", got)
	}
}
