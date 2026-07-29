//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
)

func (a *adapter) ensureRenderTexture() {
	if a == nil || a.core == nil {
		return
	}
	windowWidth, windowHeight := currentScreenSize()
	deviceScale := currentDeviceScale()
	width, height := shellRenderSize(windowWidth, windowHeight, deviceScale)
	if width <= 0 || height <= 0 {
		return
	}
	if int(a.renderTexture.Texture.Width) == width &&
		int(a.renderTexture.Texture.Height) == height &&
		a.renderDeviceScale == deviceScale {
		return
	}

	oldTexture := a.renderTexture
	newTexture := rl.LoadRenderTexture(int32(width), int32(height))
	if oldTexture.Texture.Width > 0 {
		rl.UnloadRenderTexture(oldTexture)
	}
	a.renderTexture = newTexture
	a.renderDeviceScale = deviceScale
	a.runtime.Resize(width, height, float64(deviceScale))
}

func (a *adapter) ensureMinimapTexture() {
	if a == nil || a.core == nil {
		return
	}
	minimap := a.core.Minimap()
	if rl.IsTextureValid(a.minimapTexture) || minimap == nil || minimap.Width <= 0 || minimap.Height <= 0 {
		return
	}
	imageData := rl.GenImageColor(minimap.Width, minimap.Height, rl.Blank)
	a.minimapTexture = rl.LoadTextureFromImage(imageData)
	rl.UnloadImage(imageData)
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UpdateTexture(a.minimapTexture, minimap.Pixels)
		rl.SetTextureFilter(a.minimapTexture, rl.FilterBilinear)
		rl.SetTextureWrap(a.minimapTexture, rl.WrapClamp)
	}
}

func (a *adapter) releaseGraphicsResources() {
	if a.menuRenderer != nil {
		a.menuRenderer.Unload()
	}
	if a.renderTexture.Texture.Width > 0 {
		rl.UnloadRenderTexture(a.renderTexture)
		a.renderTexture = rl.RenderTexture2D{}
	}
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UnloadTexture(a.minimapTexture)
		a.minimapTexture = rl.Texture2D{}
	}
	if a.backend != nil {
		a.backend.Unload()
	}
	if a.ui != nil {
		a.ui.Close()
	}
}

func (a *adapter) renderSize() (int, int) {
	width := int(a.renderTexture.Texture.Width)
	height := int(a.renderTexture.Texture.Height)
	if width > 0 && height > 0 {
		return width, height
	}
	windowWidth, windowHeight := currentScreenSize()
	return shellRenderSize(windowWidth, windowHeight, currentDeviceScale())
}

func currentScreenSize() (int, int) {
	width, height := int(rl.GetScreenWidth()), int(rl.GetScreenHeight())
	if width <= 0 {
		width = screenW
	}
	if height <= 0 {
		height = screenH
	}
	return width, height
}

func currentDeviceScale() float32 {
	scale := rl.GetWindowScaleDPI().X
	if scale <= 0 {
		return 1
	}
	return scale
}

func shellRenderSize(windowWidth, windowHeight int, deviceScale float32) (int, int) {
	if deviceScale <= 0 {
		deviceScale = 1
	}
	layout := presentationgame.CalculateShellLayout(float64(windowWidth), float64(windowHeight), 1)
	width := int(layout.Game.W*float64(deviceScale) + 0.5)
	height := int(layout.Game.H*float64(deviceScale) + 0.5)
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return width, height
}
