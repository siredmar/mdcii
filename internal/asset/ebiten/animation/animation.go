package animation

import (
	"errors"
	"image"

	ebiten "github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

type Animations struct {
	Animations map[int]map[rotation.Rotation]*Animation
}

type Animation struct {
	Frames        []*ebiten.Image
	FrameMeta     []atlas.Metadata
	Steps         int
	Animated      bool
	FrameDuration int
}

func (a *Animations) GetAnimation(buildingId int, rot rotation.Rotation) *Animation {
	return a.Animations[buildingId][rot]
}

func New(atlasObj *atlas.TextureAtlas) (*Animations, error) {
	a := &Animations{
		Animations: make(map[int]map[rotation.Rotation]*Animation),
	}
	if atlasObj == nil {
		return nil, errors.New("atlas is nil")
	}
	if a.Animations == nil {
		a.Animations = make(map[int]map[rotation.Rotation]*Animation)
	}

	sheets := make([]*ebiten.Image, len(atlasObj.Images))
	for i, sheet := range atlasObj.Images {
		sheets[i] = ebiten.NewImageFromImage(sheet)
	}

	for buildingId, imageSetForRotation := range atlasObj.ImagesMeta {
		a.Animations[buildingId] = make(map[rotation.Rotation]*Animation)
		for _, rot := range rotation.AllRotations {
			animation := imageSetForRotation.Animations[rot]
			a.Animations[buildingId][rot] = &Animation{
				Frames: func() []*ebiten.Image {
					out := []*ebiten.Image{}
					for _, img := range animation.Images {
						meta := img.Metadata
						if meta.PNGIndex >= 0 && meta.PNGIndex < len(sheets) && sheets[meta.PNGIndex] != nil {
							rect := image.Rect(meta.X, meta.Y, meta.X+meta.Width, meta.Y+meta.Height)
							if sub, ok := sheets[meta.PNGIndex].SubImage(rect).(*ebiten.Image); ok {
								out = append(out, sub)
								continue
							}
						}
						out = append(out, ebiten.NewImageFromImage(img.Sprite))
					}
					return out
				}(),
				FrameMeta: func() []atlas.Metadata {
					out := make([]atlas.Metadata, 0, len(animation.Images))
					for _, img := range animation.Images {
						out = append(out, img.Metadata)
					}
					return out
				}(),
				Steps:         animation.Steps,
				Animated:      func() bool { return animation.Steps > 1 }(),
				FrameDuration: 85,
			}
		}
	}
	return a, nil
}
