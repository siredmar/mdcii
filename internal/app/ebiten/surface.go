//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2"

	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func (v *gameViewport) Layout(outsideWidth, outsideHeight int) (int, int) {
	width, height := v.LayoutF(float64(outsideWidth), float64(outsideHeight))
	return int(width), int(height)
}

func (v *gameViewport) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	scale := ebiten.Monitor().DeviceScaleFactor()
	if scale <= 0 {
		scale = 1
	}
	v.uiScale = scale
	width, height := outsideWidth*scale, outsideHeight*scale
	v.uiSize = core.Size{W: width, H: height}
	layout := presentationgame.CalculateShellLayout(width, height, scale)
	v.resizeGame(imageDimension(layout.Game.W), imageDimension(layout.Game.H))
	return width, height
}

func (v *gameViewport) resizeGame(width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	v.resize(width, height)
	v.runtime.Resize(width, height, v.uiScale)
}

func (v *gameViewport) resize(width, height int) {
	if v.image != nil {
		currentWidth, currentHeight := v.image.Size()
		if currentWidth == width && currentHeight == height {
			return
		}
	}
	v.image = ebiten.NewImage(width, height)
}

func imageDimension[T ~float32 | ~float64](value T) int {
	if value < 1 {
		return 1
	}
	return int(value + 0.5)
}
