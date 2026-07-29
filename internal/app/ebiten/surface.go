//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/hajimehoshi/ebiten/v2"

	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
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
	v.uiBackend.Layout(int(width), int(height))
	layout := imguiview.CalculateShellLayout(float32(width), float32(height), float32(scale))
	v.resizeGame(imageDimension(layout.Game.Width), imageDimension(layout.Game.Height))
	v.ensureMinimapTexture()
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
	if v.textureID == 0 {
		v.textureID = imgui.TextureID(v.textureCache.NextId())
		v.texture = *imgui.NewTextureRefTextureID(v.textureID)
	}
	v.textureCache.SetTexture(v.textureID, v.image)
}

func (v *gameViewport) ensureMinimapTexture() {
	if v.minimapTextureID != 0 || v.minimapImage == nil {
		return
	}
	v.minimapTextureID = imgui.TextureID(v.textureCache.NextId())
	v.minimapTexture = *imgui.NewTextureRefTextureID(v.minimapTextureID)
	v.textureCache.SetTexture(v.minimapTextureID, v.minimapImage)
}

func imageDimension(value float32) int {
	if value < 1 {
		return 1
	}
	return int(value + 0.5)
}
