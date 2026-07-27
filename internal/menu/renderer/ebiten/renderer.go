//go:build !raylib && !headless

package ebiten

import (
	"image/color"

	engine "github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/menu"
	menurenderer "github.com/siredmar/mdcii-engine/internal/menu/renderer"
)

type Renderer struct {
	images map[int]*engine.Image
}

func New(assets *menu.Assets) *Renderer {
	renderer := &Renderer{images: make(map[int]*engine.Image)}
	if assets == nil {
		return renderer
	}
	for index, source := range assets.Images {
		if source != nil {
			renderer.images[index] = engine.NewImageFromImage(source)
		}
	}
	return renderer
}

func (r *Renderer) Draw(target *engine.Image, state *menu.State) {
	if r == nil || target == nil || state == nil {
		return
	}
	target.Fill(color.Black)
	width, height := target.Size()
	frame := menurenderer.BuildFrame(state, width, height)
	for _, element := range frame.Elements {
		img := r.images[element.GFX]
		if img == nil {
			continue
		}
		opts := &engine.DrawImageOptions{}
		opts.Filter = engine.FilterNearest
		opts.GeoM.Translate(float64(element.Bounds.X), float64(element.Bounds.Y))
		target.DrawImage(img, opts)
	}
}
