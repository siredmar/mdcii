package controls

import (
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

type Action struct {
	Output *core.Output
	Signal *core.Signal
}

type Button struct {
	widget.Base
	Skin   theme.Skin
	Label  string
	Text   TextStyle
	Action Action
}

func NewButton(id core.ID, bounds core.Rect, skin theme.Skin, action Action) *Button {
	return &Button{
		Base:   widget.Base{WidgetID: id, Rect: bounds, Hit: true},
		Skin:   skin,
		Action: action,
	}
}

func (button *Button) Paint(context widget.PaintContext) {
	if drawable := button.Skin.Resolve(context.State); drawable != nil {
		drawable.Paint(context.Draw, button.Bounds())
	}
	button.Text.paint(context.Draw, button.Bounds(), button.Label)
}

func (button *Button) Activate(context *widget.EventContext) {
	if button.Action.Output != nil {
		output := *button.Action.Output
		if output.Source == "" {
			output.Source = button.ID()
		}
		context.Emit(output)
	}
	if button.Action.Signal != nil {
		context.Signal(*button.Action.Signal)
	}
}
