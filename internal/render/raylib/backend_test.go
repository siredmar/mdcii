//go:build raylib

package raylib

import (
	"reflect"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render/plan/scenetest"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

func TestScenePlanMatchesSharedFixture(t *testing.T) {
	scene := scenetest.Scene()
	backend := &Backend{atlas: fixtureTextureAtlas()}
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
	color := drawItemTint(rl.White, entries[0].Item)
	gotColor := screenplan.RGBA{R: color.R, G: color.G, B: color.B, A: color.A}
	expectedColor := scenetest.BuildingColor(scene)
	if expectedColor != scenetest.ExpectedBuildingColor {
		t.Fatalf("shared building color = %+v, want %+v", expectedColor, scenetest.ExpectedBuildingColor)
	}
	if gotColor != expectedColor {
		t.Fatalf("building color = %+v, want %+v", gotColor, expectedColor)
	}
}

func fixtureTextureAtlas() *atlas.TextureAtlas {
	return &atlas.TextureAtlas{
		ImagesMeta: map[int]*atlas.ImageSetRotation{
			scenetest.AtlasID: {
				Animations: map[rotation.Rotation]*atlas.Animation{
					rotation.Rotation(0): {
						Images: []atlas.Image{{Metadata: atlas.Metadata{
							Width: scenetest.SpriteWidth, Height: scenetest.SpriteHeight,
							PivotX: scenetest.SpritePivotX, PivotY: scenetest.SpritePivotY,
						}}},
					},
				},
			},
		},
	}
}
