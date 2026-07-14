package minimap

import (
	"image"
	"image/color"

	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

var (
	waterColor = color.RGBA{R: 0x0B, G: 0x1D, B: 0x2A, A: 0xFF}
	landColor  = color.RGBA{R: 0xD8, G: 0xDD, B: 0xD2, A: 0xFF}
)

type Image struct {
	Width  int
	Height int
	Pixels []color.RGBA
}

func New(gameMap *mapgen.GameMap) *Image {
	if gameMap == nil || gameMap.Width <= 0 || gameMap.Height <= 0 {
		return &Image{}
	}

	result := &Image{
		Width:  gameMap.Width,
		Height: gameMap.Height,
		Pixels: make([]color.RGBA, gameMap.Width*gameMap.Height),
	}
	for y := 0; y < gameMap.Height; y++ {
		for x := 0; x < gameMap.Width; x++ {
			pixel := waterColor
			if gameMap.GetTile(x, y) != mapgen.TileWater {
				pixel = landColor
			}
			result.Pixels[y*gameMap.Width+x] = pixel
		}
	}
	return result
}

func (m *Image) RGBA() *image.RGBA {
	if m == nil || m.Width <= 0 || m.Height <= 0 {
		return image.NewRGBA(image.Rectangle{})
	}
	result := image.NewRGBA(image.Rect(0, 0, m.Width, m.Height))
	for index, pixel := range m.Pixels {
		offset := index * 4
		result.Pix[offset] = pixel.R
		result.Pix[offset+1] = pixel.G
		result.Pix[offset+2] = pixel.B
		result.Pix[offset+3] = pixel.A
	}
	return result
}
