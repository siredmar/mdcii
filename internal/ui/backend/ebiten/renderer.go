//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"fmt"
	"image"
	"image/color"
	"math"

	engine "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

// Target supplies the current Ebiten render target. Keeping it injected lets
// the same renderer follow swap-chain or render-texture changes.
type Target func() *engine.Image

type Renderer struct {
	target         Target
	images         map[draw.ImageRef]*engine.Image
	externalImages map[draw.ImageRef]*engine.Image
	texts          map[textKey]*engine.Image
}

var _ draw.Renderer = (*Renderer)(nil)

type textKey struct {
	Font  draw.FontRef
	Text  string
	Size  int32
	Color draw.Color
}

func New(target Target) *Renderer {
	return &Renderer{
		target:         target,
		images:         make(map[draw.ImageRef]*engine.Image),
		externalImages: make(map[draw.ImageRef]*engine.Image),
		texts:          make(map[textKey]*engine.Image),
	}
}

// BindImage exposes an externally owned, potentially changing image to the
// display-list renderer without copying or transferring ownership.
func (renderer *Renderer) BindImage(reference draw.ImageRef, source *engine.Image) {
	if renderer == nil {
		return
	}
	if source == nil {
		delete(renderer.externalImages, reference)
		return
	}
	renderer.externalImages[reference] = source
}

func (renderer *Renderer) UnbindImage(reference draw.ImageRef) {
	if renderer != nil {
		delete(renderer.externalImages, reference)
	}
}

func (renderer *Renderer) Render(_ draw.Viewport, list draw.List, resources draw.ResourceCatalog) error {
	if renderer == nil || renderer.target == nil || renderer.target() == nil {
		return fmt.Errorf("widget ebiten renderer has no target")
	}
	if resources == nil {
		return fmt.Errorf("widget ebiten renderer has no resource catalog")
	}
	if err := list.Validate(); err != nil {
		return err
	}

	targets := []*engine.Image{renderer.target()}
	for _, command := range list.Commands {
		target := targets[len(targets)-1]
		switch command := command.(type) {
		case draw.FillRect:
			vector.DrawFilledRect(target, float32(command.Rect.X), float32(command.Rect.Y), float32(command.Rect.W), float32(command.Rect.H), rgba(command.Color), false)
		case draw.StrokeRect:
			vector.StrokeRect(target, float32(command.Rect.X), float32(command.Rect.Y), float32(command.Rect.W), float32(command.Rect.H), float32(command.Width), rgba(command.Color), false)
		case draw.Image:
			if err := renderer.drawImage(target, command, resources); err != nil {
				return err
			}
		case draw.Text:
			if err := renderer.drawText(target, command, resources); err != nil {
				return err
			}
		case draw.PushClip:
			rect := imageRect(command.Rect).Intersect(target.Bounds())
			targets = append(targets, target.SubImage(rect).(*engine.Image))
		case draw.PopClip:
			targets = targets[:len(targets)-1]
		}
	}
	return nil
}

func (renderer *Renderer) drawImage(target *engine.Image, command draw.Image, resources draw.ResourceCatalog) error {
	source, ok := renderer.externalImages[command.Ref]
	if !ok {
		source, ok = renderer.images[command.Ref]
	}
	if !ok {
		if resources == nil {
			return fmt.Errorf("widget image resource %+v not found", command.Ref)
		}
		decoded, found := resources.Image(command.Ref)
		if !found || decoded == nil {
			return fmt.Errorf("widget image resource %+v not found", command.Ref)
		}
		source = engine.NewImageFromImage(decoded)
		renderer.images[command.Ref] = source
	}
	bounds := source.Bounds()
	if bounds.Dx() == 0 || bounds.Dy() == 0 || command.Rect.Empty() {
		return nil
	}
	op := &engine.DrawImageOptions{}
	op.Filter = engine.FilterNearest
	scaleY := command.Rect.H / float64(bounds.Dy())
	translateY := command.Rect.Y
	if command.FlipY {
		scaleY = -scaleY
		translateY += command.Rect.H
	}
	op.GeoM.Scale(command.Rect.W/float64(bounds.Dx()), scaleY)
	op.GeoM.Translate(command.Rect.X, translateY)
	op.ColorScale.ScaleWithColor(rgba(command.Tint))
	target.DrawImage(source, op)
	return nil
}

func (renderer *Renderer) drawText(target *engine.Image, command draw.Text, resources draw.ResourceCatalog) error {
	key := textKey{Font: command.Font, Text: command.Value, Size: command.Size, Color: command.Color}
	textImage, ok := renderer.texts[key]
	if !ok {
		font, found := resources.Font(command.Font)
		if !found || font == nil {
			return fmt.Errorf("widget font resource %q not found", command.Font)
		}
		raster := font.Render(command.Value, command.Size, command.Color)
		if raster == nil {
			return nil
		}
		textImage = engine.NewImageFromImage(raster)
		renderer.texts[key] = textImage
	}
	op := &engine.DrawImageOptions{}
	op.Filter = engine.FilterNearest
	op.GeoM.Translate(command.Position.X, command.Position.Y)
	target.DrawImage(textImage, op)
	return nil
}

func imageRect(rect core.Rect) image.Rectangle {
	return image.Rect(
		int(math.Floor(rect.X)),
		int(math.Floor(rect.Y)),
		int(math.Ceil(rect.X+rect.W)),
		int(math.Ceil(rect.Y+rect.H)),
	)
}

func rgba(value draw.Color) color.RGBA {
	return color.RGBA{R: value.R, G: value.G, B: value.B, A: value.A}
}
