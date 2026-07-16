//go:build raylib

package raylib

import (
	"image"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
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

func TestShellRenderSizeUsesGameRegionAndDeviceScale(t *testing.T) {
	for _, test := range []struct {
		name                  string
		windowWidth           int
		windowHeight          int
		deviceScale           float32
		wantWidth, wantHeight int
	}{
		{name: "standard", windowWidth: 1280, windowHeight: 720, deviceScale: 1, wantWidth: 1020, wantHeight: 678},
		{name: "hidpi", windowWidth: 1280, windowHeight: 720, deviceScale: 2, wantWidth: 2040, wantHeight: 1356},
		{name: "invalid scale", windowWidth: 1280, windowHeight: 720, wantWidth: 1020, wantHeight: 678},
	} {
		t.Run(test.name, func(t *testing.T) {
			width, height := shellRenderSize(test.windowWidth, test.windowHeight, test.deviceScale)
			if width != test.wantWidth || height != test.wantHeight {
				t.Fatalf("shell render size = %dx%d, want %dx%d", width, height, test.wantWidth, test.wantHeight)
			}
		})
	}
}
