package gadget

import (
	"image"
	"image/color"

	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/zei"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

// ZEIFont adapts Anno's decoded bitmap font to the renderer-neutral catalog.
// ZEI files have a fixed pixel size, so the requested size is intentionally
// ignored.
type ZEIFont struct {
	Font   *zei.Font
	Shadow color.RGBA
}

func NewZEIFont(font *zei.Font) ZEIFont {
	return ZEIFont{Font: font, Shadow: color.RGBA{A: 180}}
}

func (font ZEIFont) Render(value string, _ int32, foreground draw.Color) image.Image {
	if font.Font == nil {
		return nil
	}
	return font.Font.Render(value, color.RGBA{
		R: foreground.R,
		G: foreground.G,
		B: foreground.B,
		A: foreground.A,
	}, font.Shadow)
}

var _ draw.Font = ZEIFont{}
