package theme

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Drawable interface {
	Paint(*draw.List, core.Rect)
}

type Solid struct {
	Color draw.Color
}

func (solid Solid) Paint(list *draw.List, bounds core.Rect) {
	list.Add(draw.FillRect{Rect: bounds, Color: solid.Color})
}

type Border struct {
	Color draw.Color
	Width float64
}

func (border Border) Paint(list *draw.List, bounds core.Rect) {
	width := border.Width
	if width <= 0 {
		width = 1
	}
	list.Add(draw.StrokeRect{Rect: bounds, Color: border.Color, Width: width})
}

type Sprite struct {
	Ref   draw.ImageRef
	Tint  draw.Color
	FlipY bool
}

func (sprite Sprite) Paint(list *draw.List, bounds core.Rect) {
	tint := sprite.Tint
	if tint == (draw.Color{}) {
		tint = draw.White
	}
	list.Add(draw.Image{Ref: sprite.Ref, Rect: bounds, Tint: tint, FlipY: sprite.FlipY})
}

type Layer []Drawable

func (layer Layer) Paint(list *draw.List, bounds core.Rect) {
	for _, drawable := range layer {
		if drawable != nil {
			drawable.Paint(list, bounds)
		}
	}
}
