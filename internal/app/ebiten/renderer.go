//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
	ebitenbackend "github.com/siredmar/mdcii-engine/internal/render/ebiten"
	ebitenui "github.com/siredmar/mdcii-engine/internal/ui/ebiten"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

type frameRenderer struct {
	backend    *ebitenbackend.Backend
	terrain    *ebitenbackend.TerrainRenderer
	terrainMap *world.GameMap
	ui         *ebitenui.Renderer
	target     *ebiten.Image
	revision   uint64
}

func (r *frameRenderer) Render(frame appcore.Frame) error {
	if r.target == nil {
		return nil
	}
	r.target.Fill(color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	r.backend.SetTarget(r.target)
	r.backend.DrawDeepWater(frame.Camera)
	if frame.DrawTerrain && frame.Map != nil {
		if r.terrainMap != frame.Map {
			r.terrain = ebitenbackend.NewTerrainRenderer(frame.Map, r.backend)
			r.terrainMap = frame.Map
			r.revision = frame.TerrainRevision
		}
		if r.revision != frame.TerrainRevision {
			r.terrain.Invalidate()
			r.revision = frame.TerrainRevision
		}
		r.terrain.Draw(r.target, frame.Camera)
	}
	r.backend.DrawScene(frame.Scene)
	r.backend.DrawOverlay(frame.Overlay)
	r.ui.Draw(r.target, frame.ImmediateUI)
	return nil
}
