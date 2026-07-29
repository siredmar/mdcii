package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type Toggle struct {
	widget.Base
	Skin    theme.Skin
	Label   string
	Text    TextStyle
	Checked bool
}

func NewToggle(id core.ID, bounds core.Rect, checked bool, skin theme.Skin) *Toggle {
	return &Toggle{
		Base:    widget.Base{WidgetID: id, Rect: bounds, Hit: true},
		Checked: checked,
		Skin:    skin,
	}
}

func (toggle *Toggle) VisualState() core.VisualState {
	if toggle.Checked {
		return core.Checked
	}
	return 0
}

func (toggle *Toggle) Paint(context widget.PaintContext) {
	if drawable := toggle.Skin.Resolve(context.State); drawable != nil {
		drawable.Paint(context.Draw, toggle.Bounds())
	}
	toggle.Text.paint(context.Draw, toggle.Bounds(), toggle.Label)
}

func (toggle *Toggle) Activate(context *widget.EventContext) {
	context.Emit(core.Output{Source: toggle.ID(), Kind: core.Toggle, Value: core.Bool(!toggle.Checked)})
}

type RadioOption struct {
	widget.Base
	Skin     theme.Skin
	Label    string
	Text     TextStyle
	Key      string
	Selected bool
	GroupID  core.ID
}

func NewRadioOption(id, groupID core.ID, bounds core.Rect, key string, selected bool, skin theme.Skin) *RadioOption {
	return &RadioOption{
		Base:     widget.Base{WidgetID: id, Rect: bounds, Hit: true},
		GroupID:  groupID,
		Key:      key,
		Selected: selected,
		Skin:     skin,
	}
}

func (option *RadioOption) VisualState() core.VisualState {
	if option.Selected {
		return core.Selected
	}
	return 0
}

func (option *RadioOption) Paint(context widget.PaintContext) {
	if drawable := option.Skin.Resolve(context.State); drawable != nil {
		drawable.Paint(context.Draw, option.Bounds())
	}
	option.Text.paint(context.Draw, option.Bounds(), option.Label)
}

func (option *RadioOption) Activate(context *widget.EventContext) {
	source := option.GroupID
	if source == "" {
		source = option.ID()
	}
	context.Emit(core.Output{Source: source, Kind: core.Select, Value: core.String(option.Key)})
}

type RadioGroup struct {
	widget.Base
	Options []*RadioOption
}

func NewRadioGroup(id core.ID, bounds core.Rect, selected string, options ...*RadioOption) *RadioGroup {
	group := &RadioGroup{Base: widget.Base{WidgetID: id, Rect: bounds}, Options: options}
	for _, option := range group.Options {
		option.GroupID = id
		option.Selected = option.Key == selected
	}
	return group
}

func (group *RadioGroup) Children() []widget.Widget {
	children := make([]widget.Widget, len(group.Options))
	for index, option := range group.Options {
		children[index] = option
	}
	return children
}
