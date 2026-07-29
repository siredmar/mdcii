//go:build raylib

package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	presentationgame "github.com/siredmar/mdcii-engine/internal/presentation/game"
)

func (a *adapter) renderGame() {
	if a == nil || a.core == nil || a.backend == nil || a.ui == nil || a.renderErr != nil {
		return
	}
	a.ensureRenderTexture()
	if a.renderTexture.Texture.Width <= 0 || a.renderTexture.Texture.Height <= 0 {
		return
	}
	if err := a.runtime.Render(a); err != nil {
		a.renderErr = err
	}
}

func (a *adapter) Render(frame appcore.Frame) error {
	if a == nil || a.backend == nil || a.ui == nil {
		return nil
	}
	rl.BeginTextureMode(a.renderTexture)
	rl.DisableDepthTest()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAlpha)
	rl.ClearBackground(rl.NewColor(0x11, 0x22, 0x33, 0xFF))
	a.backend.DrawDeepWater(frame.Camera)
	if frame.DrawTerrain && frame.Map != nil {
		a.backend.DrawTerrain(frame.Map, frame.Camera)
	}
	a.backend.DrawScene(frame.Scene)
	a.backend.DrawOverlay(frame.Overlay)
	rl.EndBlendMode()
	rl.EndTextureMode()
	return nil
}

func (a *adapter) drawUI() {
	if a == nil || a.ui == nil || a.uiResources == nil || a.renderErr != nil {
		return
	}
	a.ui.BindImage(presentationgame.GameImageRef, a.renderTexture.Texture)
	if rl.IsTextureValid(a.minimapTexture) {
		a.ui.BindImage(presentationgame.MinimapImageRef, a.minimapTexture)
	} else {
		a.ui.UnbindImage(presentationgame.MinimapImageRef)
	}
	if err := a.ui.Render(a.uiState.Viewport, a.uiState.Draw, a.uiResources); err != nil {
		a.renderErr = err
	}
}

var _ appcore.Renderer = (*adapter)(nil)
