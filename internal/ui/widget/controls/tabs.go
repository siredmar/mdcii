package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
)

type Tab struct {
	Key     string
	Option  *RadioOption
	Content widget.Widget
}

type Tabs struct {
	widget.Base
	Selected string
	Header   *RadioGroup
	Tabs     []Tab
}

func NewTabs(id core.ID, bounds core.Rect, selected string, tabs ...Tab) *Tabs {
	options := make([]*RadioOption, 0, len(tabs))
	for index := range tabs {
		tabs[index].Option.Key = tabs[index].Key
		options = append(options, tabs[index].Option)
	}
	return &Tabs{
		Base:     widget.Base{WidgetID: id, Rect: bounds},
		Selected: selected,
		Header:   NewRadioGroup(id.Child("header"), bounds, selected, options...),
		Tabs:     tabs,
	}
}

func (tabs *Tabs) Children() []widget.Widget {
	children := []widget.Widget{tabs.Header}
	for _, tab := range tabs.Tabs {
		if tab.Key == tabs.Selected && tab.Content != nil {
			children = append(children, tab.Content)
			break
		}
	}
	return children
}
