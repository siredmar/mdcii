// Package scenetest supplies backend-neutral scene expectations to concrete
// renderer tests.
package scenetest

import (
	"github.com/siredmar/mdcii-engine/internal/render"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
)

const (
	AtlasID       = 42
	SpriteWidth   = 40
	SpriteHeight  = 30
	SpritePivotX  = 8
	SpritePivotY  = 12
	ShipWidth     = 20
	ShipHeight    = 10
	BuildingIndex = 1
)

var (
	ExpectedOrder          = []int{1, 2, 3, 0, 4, 5}
	ExpectedBuildingAnchor = screenplan.Point{X: 184, Y: 136}
	ExpectedDiamond        = [4]screenplan.Point{
		{X: 136, Y: 96},
		{X: 200, Y: 128},
		{X: 136, Y: 160},
		{X: 72, Y: 128},
	}
	ExpectedBuildingColor = screenplan.RGBA{R: 70, G: 110, B: 35, A: 192}
)

// Scene returns a mixed fixture with stable sort ties and off-screen examples
// for every item kind.
func Scene() render.Scene {
	return render.Scene{
		Camera: render.Camera{
			X: -100, Y: 0, Zoom: 2,
			Rotation: 0, TileWidth: 64, TileHeight: 32,
			ScreenW: 320, ScreenH: 200,
		},
		Items: []render.DrawItem{
			{
				Kind: render.ItemMarker, Depth: 20, Layer: 2,
				WorldX: -50, WorldY: 30,
				MR: 1, MG: 2, MB: 3, MA: 255, Radius: 4, MinRadius: 3,
			},
			{
				Kind: render.ItemBuilding, Depth: 10, Layer: 1,
				TileVX: 3, TileVY: 2, AtlasID: AtlasID, HasVisual: true,
				TintR: 128, TintG: 200, TintB: 64, TintA: 192,
				Shadowed: true,
			},
			{
				Kind: render.ItemShip, Depth: 20, Layer: 1,
				WorldX: 0, WorldY: 50,
			},
			{
				Kind: render.ItemMarker, Depth: 20, Layer: 1,
				WorldX: -40, WorldY: 40,
				MR: 4, MG: 5, MB: 6, MA: 255, Radius: 3, MinRadius: 5,
			},
			{
				Kind: render.ItemMarker, Depth: 25, Layer: 1,
				WorldX: 62, WorldY: 30,
				MR: 7, MA: 255, Radius: 4, MinRadius: 3,
			},
			{
				Kind: render.ItemShip, Depth: 25, Layer: 2,
				WorldX: 65, WorldY: 30,
			},
			{
				Kind: render.ItemBuilding, Depth: 5, Layer: 0,
				TileVX: -20, TileVY: 20, AtlasID: AtlasID, HasVisual: true,
			},
			{
				Kind: render.ItemMarker, Depth: 5, Layer: 0,
				WorldX: -400, WorldY: 0,
				MR: 8, MA: 255, Radius: 4, MinRadius: 3,
			},
			{
				Kind: render.ItemShip, Depth: 30, Layer: 2,
				WorldX: 400, WorldY: 0,
			},
		},
	}
}

func Diamond(scene render.Scene) [4]screenplan.Point {
	return screenplan.TileDiamond(1, 2, 5, 4, scene.Camera)
}

func BuildingColor(scene render.Scene) screenplan.RGBA {
	return screenplan.DrawItemRGBA(
		screenplan.RGBA{R: 255, G: 255, B: 255, A: 255},
		scene.Items[BuildingIndex],
	)
}
