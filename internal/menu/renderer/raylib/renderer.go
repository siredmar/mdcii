//go:build raylib

package raylib

import (
	"image"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/zei"
	"github.com/siredmar/mdcii-engine/internal/menu"
	menurenderer "github.com/siredmar/mdcii-engine/internal/menu/renderer"
)

type Renderer struct {
	assets       *menu.Assets
	font         *zei.Font
	textures     map[int]rl.Texture2D
	textTextures map[textKey]rl.Texture2D
	uploaded     bool
}

type textKey struct {
	Value string
	Color color.RGBA
}

func New(assets *menu.Assets) *Renderer {
	renderer := &Renderer{assets: assets}
	if assets != nil {
		renderer.font = assets.Font
	}
	return renderer
}

func (r *Renderer) EnsureTextures() {
	if r == nil || r.uploaded || r.assets == nil {
		return
	}
	r.textures = make(map[int]rl.Texture2D, len(r.assets.Images))
	r.textTextures = make(map[textKey]rl.Texture2D)
	for index, source := range r.assets.Images {
		if source == nil {
			continue
		}
		if texture, ok := uploadTexture(source); ok {
			r.textures[index] = texture
		}
	}
	r.uploaded = true
}

func (r *Renderer) Draw(state *menu.State, windowWidth, windowHeight int) {
	if r == nil || state == nil {
		return
	}
	r.EnsureTextures()
	rl.DrawRenderBatchActive()
	rl.MatrixMode(rl.Projection)
	rl.PushMatrix()
	rl.LoadIdentity()
	rl.Ortho(0, float64(windowWidth), float64(windowHeight), 0, -1, 1)
	rl.MatrixMode(rl.Modelview)
	rl.PushMatrix()
	rl.LoadIdentity()
	rl.DisableDepthTest()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAlpha)
	rl.ClearBackground(rl.Black)
	frame := menurenderer.BuildFrame(state, windowWidth, windowHeight)
	for _, element := range frame.Elements {
		texture, ok := r.textures[element.GFX]
		if !ok || !rl.IsTextureValid(texture) {
			continue
		}
		rl.DrawTexture(texture, int32(element.Bounds.X), int32(element.Bounds.Y), rl.White)
	}
	for _, text := range frame.Texts {
		if r.font != nil {
			texture, ok := r.textTexture(text.Value, text.Color)
			if ok {
				rl.DrawTexture(texture, int32(text.X), int32(text.Y), rl.White)
			}
			continue
		}
		clr := rl.Color{R: text.Color.R, G: text.Color.G, B: text.Color.B, A: text.Color.A}
		rl.DrawText(text.Value, int32(text.X), int32(text.Y), int32(text.Size), clr)
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthTest()
	rl.MatrixMode(rl.Modelview)
	rl.PopMatrix()
	rl.MatrixMode(rl.Projection)
	rl.PopMatrix()
}

func (r *Renderer) Unload() {
	if r == nil {
		return
	}
	for _, texture := range r.textures {
		if rl.IsTextureValid(texture) {
			rl.UnloadTexture(texture)
		}
	}
	for _, texture := range r.textTextures {
		if rl.IsTextureValid(texture) {
			rl.UnloadTexture(texture)
		}
	}
	r.textures = nil
	r.textTextures = nil
	r.uploaded = false
}

func (r *Renderer) textTexture(value string, clr color.RGBA) (rl.Texture2D, bool) {
	key := textKey{Value: value, Color: clr}
	if texture, ok := r.textTextures[key]; ok {
		return texture, true
	}
	texture, ok := uploadTexture(r.font.Render(value, clr, color.RGBA{A: 180}))
	if ok {
		r.textTextures[key] = texture
	}
	return texture, ok
}

func uploadTexture(source image.Image) (rl.Texture2D, bool) {
	bounds := source.Bounds()
	pixels := rgbaPixels(source)
	generated := rl.GenImageColor(bounds.Dx(), bounds.Dy(), rl.Blank)
	texture := rl.LoadTextureFromImage(generated)
	rl.UnloadImage(generated)
	if !rl.IsTextureValid(texture) {
		return rl.Texture2D{}, false
	}
	rl.UpdateTexture(texture, pixels)
	rl.SetTextureFilter(texture, rl.FilterPoint)
	rl.SetTextureWrap(texture, rl.WrapClamp)
	return texture, true
}

func rgbaPixels(source image.Image) []color.RGBA {
	bounds := source.Bounds()
	pixels := make([]color.RGBA, bounds.Dx()*bounds.Dy())
	index := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			red, green, blue, alpha := source.At(x, y).RGBA()
			pixels[index] = color.RGBA{
				R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: uint8(alpha >> 8),
			}
			index++
		}
	}
	return pixels
}
