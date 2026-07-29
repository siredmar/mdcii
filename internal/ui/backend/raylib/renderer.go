//go:build raylib

package raylib

import (
	"fmt"
	"image"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Renderer struct {
	images         map[draw.ImageRef]rl.Texture2D
	externalImages map[draw.ImageRef]rl.Texture2D
	texts          map[textKey]rl.Texture2D
}

var _ draw.Renderer = (*Renderer)(nil)

type textKey struct {
	Font  draw.FontRef
	Text  string
	Size  int32
	Color draw.Color
}

func New() *Renderer {
	return &Renderer{
		images:         make(map[draw.ImageRef]rl.Texture2D),
		externalImages: make(map[draw.ImageRef]rl.Texture2D),
		texts:          make(map[textKey]rl.Texture2D),
	}
}

// BindImage exposes an externally owned texture without transferring
// ownership to the UI renderer.
func (renderer *Renderer) BindImage(reference draw.ImageRef, texture rl.Texture2D) {
	if renderer != nil {
		renderer.externalImages[reference] = texture
	}
}

func (renderer *Renderer) UnbindImage(reference draw.ImageRef) {
	if renderer != nil {
		delete(renderer.externalImages, reference)
	}
}

func (renderer *Renderer) Render(viewport draw.Viewport, list draw.List, resources draw.ResourceCatalog) error {
	if renderer == nil {
		return fmt.Errorf("widget raylib renderer is nil")
	}
	if resources == nil {
		return fmt.Errorf("widget raylib renderer has no resource catalog")
	}
	if err := list.Validate(); err != nil {
		return err
	}

	clips := []core.Rect{{W: viewport.Size.W, H: viewport.Size.H}}
	scissorActive := false
	defer func() {
		if scissorActive {
			rl.EndScissorMode()
		}
	}()
	for _, command := range list.Commands {
		clip := clips[len(clips)-1]
		switch command := command.(type) {
		case draw.PushClip:
			clips = append(clips, clip.Intersect(command.Rect))
			setScissor(clips[len(clips)-1], &scissorActive)
		case draw.PopClip:
			clips = clips[:len(clips)-1]
			setScissor(clips[len(clips)-1], &scissorActive)
		case draw.FillRect:
			if !clip.Empty() {
				rl.DrawRectangleRec(rectangle(command.Rect), rgba(command.Color))
			}
		case draw.StrokeRect:
			if !clip.Empty() {
				rl.DrawRectangleLinesEx(rectangle(command.Rect), float32(command.Width), rgba(command.Color))
			}
		case draw.Image:
			if !clip.Empty() {
				if err := renderer.drawImage(command, resources); err != nil {
					return err
				}
			}
		case draw.Text:
			if !clip.Empty() {
				if err := renderer.drawText(command, resources); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (renderer *Renderer) Close() {
	if renderer == nil {
		return
	}
	for _, texture := range renderer.images {
		if rl.IsTextureValid(texture) {
			rl.UnloadTexture(texture)
		}
	}
	for _, texture := range renderer.texts {
		if rl.IsTextureValid(texture) {
			rl.UnloadTexture(texture)
		}
	}
	renderer.images = make(map[draw.ImageRef]rl.Texture2D)
	renderer.externalImages = make(map[draw.ImageRef]rl.Texture2D)
	renderer.texts = make(map[textKey]rl.Texture2D)
}

func (renderer *Renderer) drawImage(command draw.Image, resources draw.ResourceCatalog) error {
	texture, ok := renderer.externalImages[command.Ref]
	if !ok {
		texture, ok = renderer.images[command.Ref]
	}
	if !ok {
		if resources == nil {
			return fmt.Errorf("widget image resource %+v not found", command.Ref)
		}
		source, found := resources.Image(command.Ref)
		if !found || source == nil {
			return fmt.Errorf("widget image resource %+v not found", command.Ref)
		}
		texture = upload(source)
		if !rl.IsTextureValid(texture) {
			return fmt.Errorf("upload widget image resource %+v", command.Ref)
		}
		renderer.images[command.Ref] = texture
	}
	if command.Rect.Empty() {
		return nil
	}
	sourceHeight := float32(texture.Height)
	if command.FlipY {
		sourceHeight = -sourceHeight
	}
	source := rl.NewRectangle(0, 0, float32(texture.Width), sourceHeight)
	rl.DrawTexturePro(texture, source, rectangle(command.Rect), rl.Vector2Zero(), 0, rgba(command.Tint))
	return nil
}

func (renderer *Renderer) drawText(command draw.Text, resources draw.ResourceCatalog) error {
	key := textKey{Font: command.Font, Text: command.Value, Size: command.Size, Color: command.Color}
	texture, ok := renderer.texts[key]
	if !ok {
		font, found := resources.Font(command.Font)
		if !found || font == nil {
			return fmt.Errorf("widget font resource %q not found", command.Font)
		}
		source := font.Render(command.Value, command.Size, command.Color)
		if source == nil {
			return nil
		}
		texture = upload(source)
		if !rl.IsTextureValid(texture) {
			return fmt.Errorf("upload widget text using font %q", command.Font)
		}
		renderer.texts[key] = texture
	}
	destination := rl.NewRectangle(float32(command.Position.X), float32(command.Position.Y), float32(texture.Width), float32(texture.Height))
	source := rl.NewRectangle(0, 0, float32(texture.Width), float32(texture.Height))
	rl.DrawTexturePro(texture, source, destination, rl.Vector2Zero(), 0, rl.White)
	return nil
}

func upload(source image.Image) rl.Texture2D {
	converted := rl.NewImageFromImage(source)
	if converted == nil {
		return rl.Texture2D{}
	}
	defer rl.UnloadImage(converted)
	texture := rl.LoadTextureFromImage(converted)
	if rl.IsTextureValid(texture) {
		rl.SetTextureFilter(texture, rl.FilterPoint)
		rl.SetTextureWrap(texture, rl.WrapClamp)
	}
	return texture
}

func setScissor(rect core.Rect, active *bool) {
	if *active {
		rl.EndScissorMode()
	}
	x := int32(math.Floor(rect.X))
	y := int32(math.Floor(rect.Y))
	right := int32(math.Ceil(rect.X + rect.W))
	bottom := int32(math.Ceil(rect.Y + rect.H))
	rl.BeginScissorMode(x, y, max(0, right-x), max(0, bottom-y))
	*active = true
}

func rectangle(rect core.Rect) rl.Rectangle {
	return rl.NewRectangle(float32(rect.X), float32(rect.Y), float32(rect.W), float32(rect.H))
}

func rgba(value draw.Color) color.RGBA {
	return color.RGBA{R: value.R, G: value.G, B: value.B, A: value.A}
}
