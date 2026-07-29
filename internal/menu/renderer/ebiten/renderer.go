//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"image/color"

	engine "github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/zei"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menurenderer "github.com/siredmar/mdcii-engine/internal/menu/renderer"
	rendertext "github.com/siredmar/mdcii-engine/internal/render/ebiten/text"
)

type Renderer struct {
	images     map[int]*engine.Image
	font       *zei.Font
	textImages map[textKey]*engine.Image
}

type textKey struct {
	Value string
	Color color.RGBA
}

func New(assets *menu.Assets) *Renderer {
	renderer := &Renderer{
		images: make(map[int]*engine.Image), textImages: make(map[textKey]*engine.Image),
	}
	if assets == nil {
		return renderer
	}
	renderer.font = assets.Font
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
	for _, text := range frame.Texts {
		if r.font != nil {
			img := r.textImage(text.Value, text.Color)
			opts := &engine.DrawImageOptions{}
			opts.Filter = engine.FilterNearest
			opts.GeoM.Translate(float64(text.X), float64(text.Y))
			target.DrawImage(img, opts)
			continue
		}
		rendertext.Draw(target, text.Value, float64(text.X), float64(text.Y), int32(text.Size), text.Color)
	}
}

func (r *Renderer) textImage(value string, clr color.RGBA) *engine.Image {
	key := textKey{Value: value, Color: clr}
	if cached := r.textImages[key]; cached != nil {
		return cached
	}
	img := engine.NewImageFromImage(r.font.Render(value, clr, color.RGBA{A: 180}))
	r.textImages[key] = img
	return img
}
