package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type TextStyle struct {
	Font  draw.FontRef
	Size  int32
	Color draw.Color
	Inset core.Point
}

func (style TextStyle) paint(list *draw.List, bounds core.Rect, value string) {
	if value == "" {
		return
	}
	size := style.Size
	if size <= 0 {
		size = 12
	}
	color := style.Color
	if color == (draw.Color{}) {
		color = draw.White
	}
	list.Add(draw.Text{
		Font: style.Font,
		Position: core.Point{
			X: bounds.X + style.Inset.X,
			Y: bounds.Y + style.Inset.Y,
		},
		Value: value,
		Size:  size,
		Color: color,
	})
}
