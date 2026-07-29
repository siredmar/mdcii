//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/ebiten/animation"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	"github.com/siredmar/mdcii-engine/internal/render/plan/scenetest"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

func TestScenePlanMatchesSharedFixture(t *testing.T) {
	scene := scenetest.Scene()
	backend := &Backend{atlas: fixtureSpriteAtlas()}
	entries := backend.planScene(&scene)

	indices := make([]int, len(entries))
	for index := range entries {
		indices[index] = entries[index].SceneIndex
	}
	if !reflect.DeepEqual(indices, scenetest.ExpectedOrder) {
		t.Fatalf("planned scene order = %v, want %v", indices, scenetest.ExpectedOrder)
	}

	building := entries[0].Drawable
	anchor := screenplan.Point{X: building.drawX, Y: building.drawY}
	if anchor != scenetest.ExpectedBuildingAnchor {
		t.Fatalf("building anchor = %+v, want %+v", anchor, scenetest.ExpectedBuildingAnchor)
	}
	if diamond := scenetest.Diamond(scene); diamond != scenetest.ExpectedDiamond {
		t.Fatalf("tile diamond = %+v, want %+v", diamond, scenetest.ExpectedDiamond)
	}
	expectedColor := scenetest.BuildingColor(scene)
	if expectedColor != scenetest.ExpectedBuildingColor {
		t.Fatalf("shared building color = %+v, want %+v", expectedColor, scenetest.ExpectedBuildingColor)
	}
	if color := drawItemRGBA(whiteRGBA, entries[0].Item); color != expectedColor {
		t.Fatalf("building color = %+v, want %+v", color, expectedColor)
	}
}

func fixtureSpriteAtlas() *gfx.SpriteAtlas {
	building := ebiten.NewImage(scenetest.SpriteWidth, scenetest.SpriteHeight)
	ship := ebiten.NewImage(scenetest.ShipWidth, scenetest.ShipHeight)
	atlasByRotation := map[rotation.Rotation]*animation.Animation{
		rotation.Rotation(0): {
			Frames: []*ebiten.Image{building},
			FrameMeta: []atlas.Metadata{{
				Width: scenetest.SpriteWidth, Height: scenetest.SpriteHeight,
				PivotX: scenetest.SpritePivotX, PivotY: scenetest.SpritePivotY,
			}},
		},
	}
	return &gfx.SpriteAtlas{
		Ship: [4]*ebiten.Image{ship},
		Animations: &animation.Animations{
			Animations: map[int]map[rotation.Rotation]*animation.Animation{
				scenetest.AtlasID: atlasByRotation,
			},
		},
	}
}

var whiteRGBA = screenplan.RGBA{R: 255, G: 255, B: 255, A: 255}
