package layout

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
)

type Grid struct {
	widget.Base
	Columns    int
	GapX       float64
	GapY       float64
	Padding    core.Insets
	ChildNodes []widget.Widget
}

func NewGrid(id core.ID, bounds core.Rect, columns int, children ...widget.Widget) *Grid {
	grid := &Grid{Base: widget.Base{WidgetID: id, Rect: bounds}, Columns: columns, ChildNodes: children}
	grid.layout()
	return grid
}

func (grid *Grid) SetBounds(bounds core.Rect) {
	grid.Base.SetBounds(bounds)
	grid.layout()
}

func (grid *Grid) Children() []widget.Widget { return grid.ChildNodes }

func (grid *Grid) layout() {
	columns := max(1, grid.Columns)
	rows := (len(grid.ChildNodes) + columns - 1) / columns
	if rows == 0 {
		return
	}
	content := grid.Padding.Shrink(grid.Bounds())
	cellWidth := max(0, (content.W-grid.GapX*float64(columns-1))/float64(columns))
	cellHeight := max(0, (content.H-grid.GapY*float64(rows-1))/float64(rows))
	for index, child := range grid.ChildNodes {
		column := index % columns
		row := index / columns
		child.SetBounds(core.Rect{
			X: content.X + float64(column)*(cellWidth+grid.GapX),
			Y: content.Y + float64(row)*(cellHeight+grid.GapY),
			W: cellWidth,
			H: cellHeight,
		})
	}
}
