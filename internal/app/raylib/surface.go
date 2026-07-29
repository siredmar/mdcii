//go:build raylib

package raylib

import (
	imguiraylib "github.com/AllenDang/cimgui-go/backend/raylibbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"

	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
)

func (a *adapter) ensureRenderTexture(uiBackend *imguiraylib.RaylibBackend) {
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
	oldReference := a.imguiTexture
	newTexture := rl.LoadRenderTexture(int32(width), int32(height))
	newReference := uiBackend.CreateTextureFromTexture2D(newTexture.Texture)
	if oldTexture.Texture.Width > 0 {
		uiBackend.DeleteTexture(oldReference)
		rl.UnloadRenderTexture(oldTexture)
	}
	a.renderTexture = newTexture
	a.imguiTexture = newReference
	a.renderDeviceScale = deviceScale
	a.runtime.Resize(width, height, float64(deviceScale))
}

func (a *adapter) ensureMinimapTexture(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.core == nil {
		return
	}
	minimap := a.core.Minimap()
	if rl.IsTextureValid(a.minimapTexture) || minimap == nil || minimap.Width <= 0 || minimap.Height <= 0 {
		if rl.IsTextureValid(a.minimapTexture) && !a.hasMinimapImguiTexture {
			a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
			a.hasMinimapImguiTexture = true
		}
		return
	}
	imageData := rl.GenImageColor(minimap.Width, minimap.Height, rl.Blank)
	a.minimapTexture = rl.LoadTextureFromImage(imageData)
	rl.UnloadImage(imageData)
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UpdateTexture(a.minimapTexture, minimap.Pixels)
		rl.SetTextureFilter(a.minimapTexture, rl.FilterBilinear)
		rl.SetTextureWrap(a.minimapTexture, rl.WrapClamp)
		a.minimapImguiTexture = uiBackend.CreateTextureFromTexture2D(a.minimapTexture)
		a.hasMinimapImguiTexture = true
	}
}

func (a *adapter) releaseGraphicsResources(uiBackend *imguiraylib.RaylibBackend) {
	if a.menuRenderer != nil {
		a.menuRenderer.Unload()
	}
	if a.renderTexture.Texture.Width > 0 {
		uiBackend.DeleteTexture(a.imguiTexture)
		rl.UnloadRenderTexture(a.renderTexture)
		a.renderTexture = rl.RenderTexture2D{}
		a.imguiTexture = imgui.TextureRef{}
	}
	if a.hasMinimapImguiTexture {
		uiBackend.DeleteTexture(a.minimapImguiTexture)
		a.minimapImguiTexture = imgui.TextureRef{}
		a.hasMinimapImguiTexture = false
	}
	if rl.IsTextureValid(a.minimapTexture) {
		rl.UnloadTexture(a.minimapTexture)
		a.minimapTexture = rl.Texture2D{}
	}
	if a.backend != nil {
		a.backend.Unload()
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
	layout := imguiview.CalculateShellLayout(float32(windowWidth), float32(windowHeight), 1)
	width := int(layout.Game.Width*deviceScale + 0.5)
	height := int(layout.Game.Height*deviceScale + 0.5)
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return width, height
}
