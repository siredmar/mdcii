package zei

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
)

const firstCharacter = ' '

type Font struct {
	glyphs []bsh.Image
}

func Load(path string) (*Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 3 || string(data[:3]) != "ZEI" {
		return nil, fmt.Errorf("%s is not a ZEI font", path)
	}
	glyphs, err := bsh.ParseBsh(data)
	if err != nil {
		return nil, err
	}
	return New(glyphs), nil
}

func New(glyphs []bsh.Image) *Font {
	return &Font{glyphs: glyphs}
}

func (font *Font) Render(value string, foreground, shadow color.RGBA) *image.RGBA {
	width, height := font.measure(value)
	if width == 0 || height == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}

	result := image.NewRGBA(image.Rect(0, 0, width, height))
	x := 0
	for _, character := range value {
		glyph, ok := font.glyph(character)
		if !ok {
			continue
		}
		drawGlyph(result, glyph, x, foreground, shadow)
		x += glyph.Header.Width
	}
	return result
}

func (font *Font) measure(value string) (width, height int) {
	if font == nil {
		return 0, 0
	}
	for _, character := range value {
		glyph, ok := font.glyph(character)
		if !ok {
			continue
		}
		width += glyph.Header.Width
		if glyph.Header.Height > height {
			height = glyph.Header.Height
		}
	}
	return width, height
}

func (font *Font) glyph(character rune) (bsh.Image, bool) {
	index := int(character - firstCharacter)
	if index < 0 || index >= len(font.glyphs) {
		return bsh.Image{}, false
	}
	return font.glyphs[index], true
}

func drawGlyph(target *image.RGBA, glyph bsh.Image, originX int, foreground, shadow color.RGBA) {
	x, y := 0, 0
	data := glyph.Data
	for cursor := 0; cursor < len(data); {
		marker := data[cursor]
		cursor++
		switch marker {
		case 0xFF:
			return
		case 0xFE:
			x = 0
			y++
		default:
			x += int(marker)
			if cursor >= len(data) {
				return
			}
			count := int(data[cursor])
			cursor++
			for pixel := 0; pixel < count && cursor < len(data); pixel++ {
				value := data[cursor]
				cursor++
				switch value {
				case 1:
					target.SetRGBA(originX+x, y, foreground)
				case 7:
					target.SetRGBA(originX+x, y, shadow)
				}
				x++
			}
		}
	}
}
