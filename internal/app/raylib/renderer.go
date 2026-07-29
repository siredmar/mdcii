//go:build raylib

package raylib

import (
	imguiraylib "github.com/AllenDang/cimgui-go/backend/raylibbackend"
	rl "github.com/gen2brain/raylib-go/raylib"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
)

func (a *adapter) renderGame(uiBackend *imguiraylib.RaylibBackend) {
	if a == nil || a.core == nil || a.backend == nil || a.ui == nil || a.renderErr != nil {
		return
	}
	a.ensureRenderTexture(uiBackend)
	if a.renderTexture.Texture.Width <= 0 || a.renderTexture.Texture.Height <= 0 {
		return
	}
	if err := a.runtime.Render(a); err != nil {
		a.renderErr = err
		uiBackend.SetShouldClose(true)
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
	a.ui.Draw(frame.ImmediateUI)
	rl.EndBlendMode()
	rl.EndTextureMode()
	return nil
}

var _ appcore.Renderer = (*adapter)(nil)
