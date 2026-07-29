package controls

import (
	"strconv"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type ListItem struct {
	Key      string
	Label    string
	Selected bool
}

type List struct {
	widget.Base
	Items      []ListItem
	Offset     int
	RowHeight  float64
	RowSkin    theme.Skin
	RowText    TextStyle
	EmptyText  string
	Background theme.Drawable
	children   []widget.Widget
}

func NewList(id core.ID, bounds core.Rect, items []ListItem, offset int) *List {
	list := &List{
		Base:      widget.Base{WidgetID: id, Rect: bounds, Hit: true},
		Items:     items,
		Offset:    offset,
		RowHeight: 28,
	}
	list.rebuild()
	return list
}

func (list *List) SetBounds(bounds core.Rect) {
	list.Base.SetBounds(bounds)
	list.rebuild()
}

func (list *List) Children() []widget.Widget {
	return list.children
}

func (list *List) ClipChildren() bool { return true }

func (list *List) Paint(context widget.PaintContext) {
	if list.Background != nil {
		list.Background.Paint(context.Draw, list.Bounds())
	}
	if len(list.Items) == 0 {
		list.RowText.paint(context.Draw, list.Bounds(), list.EmptyText)
	}
}

func (list *List) Wheel(context *widget.EventContext, wheelY float64) bool {
	delta := 1
	if wheelY > 0 {
		delta = -1
	}
	list.scroll(context, delta)
	return true
}

func (list *List) Signal(context *widget.EventContext, signal core.Signal) bool {
	switch signal.Kind {
	case core.ScrollBy:
		list.scroll(context, signal.Int)
		return true
	case core.ScrollTo:
		list.setOffset(context, signal.Int)
		return true
	default:
		return false
	}
}

func (list *List) scroll(context *widget.EventContext, delta int) {
	list.setOffset(context, list.Offset+delta)
}

func (list *List) setOffset(context *widget.EventContext, offset int) {
	offset = list.clamp(offset)
	if offset == list.Offset {
		return
	}
	context.Emit(core.Output{Source: list.ID(), Kind: core.ValueChanged, Value: core.Int(offset)})
}

func (list *List) clamp(offset int) int {
	if offset < 0 {
		return 0
	}
	maximum := len(list.Items) - list.visibleRows()
	if maximum < 0 {
		maximum = 0
	}
	if offset > maximum {
		return maximum
	}
	return offset
}

func (list *List) visibleRows() int {
	if list.RowHeight <= 0 || list.Bounds().H <= 0 {
		return 0
	}
	return max(1, int(list.Bounds().H/list.RowHeight))
}

func (list *List) rebuild() {
	if list.RowHeight <= 0 {
		list.RowHeight = 28
	}
	list.Offset = list.clamp(list.Offset)
	visible := list.visibleRows()
	end := min(len(list.Items), list.Offset+visible)
	list.children = list.children[:0]
	for index := list.Offset; index < end; index++ {
		item := list.Items[index]
		row := &listRow{
			Base: widget.Base{
				WidgetID: list.ID().Child(strconv.Itoa(index)).Child(item.Key),
				Rect: core.Rect{
					X: list.Bounds().X,
					Y: list.Bounds().Y + float64(index-list.Offset)*list.RowHeight,
					W: list.Bounds().W,
					H: list.RowHeight,
				},
				Hit: true,
			},
			ListID:    list.ID(),
			Item:      item,
			Skin:      list.RowSkin,
			TextStyle: list.RowText,
		}
		list.children = append(list.children, row)
	}
}

type listRow struct {
	widget.Base
	ListID    core.ID
	Item      ListItem
	Skin      theme.Skin
	TextStyle TextStyle
}

func (row *listRow) VisualState() core.VisualState {
	if row.Item.Selected {
		return core.Selected
	}
	return 0
}

func (row *listRow) Paint(context widget.PaintContext) {
	if drawable := row.Skin.Resolve(context.State); drawable != nil {
		drawable.Paint(context.Draw, row.Bounds())
	}
	row.TextStyle.paint(context.Draw, row.Bounds(), row.Item.Label)
}

func (row *listRow) Activate(context *widget.EventContext) {
	context.Emit(core.Output{Source: row.ListID, Kind: core.Select, Value: core.String(row.Item.Key)})
}
