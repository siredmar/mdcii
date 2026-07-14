//go:build rgfw

package raylibapp

import (
	"image"
	"testing"

	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"
)

func TestHasDrawableAtlasIDRequiresUsableFrame(t *testing.T) {
	pred := hasDrawableAtlasID(&atlas.TextureAtlas{
		Images: []*image.RGBA{image.NewRGBA(image.Rect(0, 0, 4, 4))},
		ImagesMeta: map[int]*atlas.ImageSetRotation{
			1: nil,
			2: {Animations: map[rotation.Rotation]*atlas.Animation{
				rotation.DEG0: nil,
			}},
			3: {Animations: map[rotation.Rotation]*atlas.Animation{
				rotation.DEG0: {Images: []atlas.Image{{Metadata: atlas.Metadata{PNGIndex: 1, Width: 4, Height: 4}}}},
			}},
			4: {Animations: map[rotation.Rotation]*atlas.Animation{
				rotation.DEG0: {Images: []atlas.Image{{Metadata: atlas.Metadata{PNGIndex: 0, Width: 0, Height: 4}}}},
			}},
			5: {Animations: map[rotation.Rotation]*atlas.Animation{
				rotation.DEG0: {Images: []atlas.Image{{Metadata: atlas.Metadata{PNGIndex: 0, Width: 4, Height: 4}}}},
			}},
		},
	})

	for _, id := range []int{0, 1, 2, 3, 4} {
		if pred(id) {
			t.Fatalf("atlas id %d reported drawable", id)
		}
	}
	if !pred(5) {
		t.Fatalf("valid atlas id reported not drawable")
	}
}
