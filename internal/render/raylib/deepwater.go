//go:build raylib

package raylib

import (
	"image"
	"image/color"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/internal/render/plan/deepwater"
)

type deepWaterRenderer struct {
	frames   []*image.RGBA
	textures []rl.Texture2D
	started  time.Time
}

func newDeepWaterRenderer(atlasObj *atlas.TextureAtlas) *deepWaterRenderer {
	return &deepWaterRenderer{
		frames:  deepwater.AtlasFrames(atlasObj),
		started: time.Now(),
	}
}

func (d *deepWaterRenderer) ensureTextures() {
	if d == nil || len(d.textures) != 0 || len(d.frames) == 0 {
		return
	}
	d.textures = make([]rl.Texture2D, len(d.frames))
	for index, frame := range d.frames {
		texture := loadTexture(frame)
		if rl.IsTextureValid(texture) {
			rl.SetTextureFilter(texture, rl.FilterPoint)
			rl.SetTextureWrap(texture, rl.WrapRepeat)
		}
		d.textures[index] = texture
	}
	d.frames = nil
}

func (d *deepWaterRenderer) draw(cam render.Camera) {
	if d == nil || cam.Zoom <= 0 || cam.ScreenW <= 0 || cam.ScreenH <= 0 {
		return
	}
	d.ensureTextures()
	if len(d.textures) == 0 {
		return
	}
	texture := d.textures[deepwater.FrameIndex(time.Since(d.started), len(d.textures))]
	if !rl.IsTextureValid(texture) {
		return
	}
	viewportX := raylibViewportOrigin(cam.X, cam.Zoom, cam.ScreenW)
	viewportY := raylibViewportOrigin(cam.Y, cam.Zoom, cam.ScreenH)
	source := deepwater.ViewSource(viewportX, viewportY, cam.Zoom, cam.ScreenW, cam.ScreenH, int(texture.Width), int(texture.Height))
	rl.DrawTexturePro(
		texture,
		rl.NewRectangle(float32(source.X), float32(source.Y), float32(source.Width), float32(source.Height)),
		rl.NewRectangle(0, 0, float32(cam.ScreenW), float32(cam.ScreenH)),
		rl.Vector2{},
		0,
		rl.White,
	)
}

func raylibViewportOrigin(camera, zoom float64, screenSize int) float64 {
	return camera + float64(screenSize)/2*(1-1/zoom)
}

func (d *deepWaterRenderer) unload() {
	if d == nil {
		return
	}
	for _, texture := range d.textures {
		if rl.IsTextureValid(texture) {
			rl.UnloadTexture(texture)
		}
	}
	d.textures = nil
}

func loadTexture(source image.Image) rl.Texture2D {
	bounds := source.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return rl.Texture2D{}
	}
	pixels := make([]color.RGBA, bounds.Dx()*bounds.Dy())
	index := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			red, green, blue, alpha := source.At(x, y).RGBA()
			pixels[index] = color.RGBA{R: uint8(red >> 8), G: uint8(green >> 8), B: uint8(blue >> 8), A: uint8(alpha >> 8)}
			index++
		}
	}
	imageData := rl.GenImageColor(bounds.Dx(), bounds.Dy(), rl.Blank)
	texture := rl.LoadTextureFromImage(imageData)
	rl.UnloadImage(imageData)
	if rl.IsTextureValid(texture) {
		rl.UpdateTexture(texture, pixels)
	}
	return texture
}
