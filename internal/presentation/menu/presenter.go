package menu

import (
	"fmt"
	"image/color"
	"strconv"

	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/gadget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/layout"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

var backgroundReference = draw.ImageRef{Collection: imageCollection, Frame: 0}

type UIState struct {
	Draw           draw.List
	Viewport       draw.Viewport
	CapturePointer bool
	CaptureKeys    bool
	Command        screens.Command
}

type Presenter struct {
	runtime widget.Runtime
}

func (presenter *Presenter) Frame(state *State, input core.InputFrame) (UIState, error) {
	if state == nil || state.Assets() == nil {
		return UIState{}, nil
	}
	viewport := input.Viewport
	viewport.W = max(1, viewport.W)
	viewport.H = max(1, viewport.H)
	input.Viewport = viewport

	root, actions, wheelID, err := buildWidgetTree(state, viewport)
	if err != nil {
		return UIState{}, fmt.Errorf("build menu UI: %w", err)
	}
	result, err := presenter.runtime.Frame(root, input)
	if err != nil {
		return UIState{}, fmt.Errorf("render menu UI: %w", err)
	}

	before := stateRenderKey(state)
	var command screens.Command
	for _, output := range result.Outputs {
		if output.Source == wheelID && output.Kind == core.ValueChanged && output.Value.Kind == core.IntValue {
			state.Scroll(output.Value.Int)
			continue
		}
		action := actions[output.Source]
		if action == nil || output.Kind != core.Activate {
			continue
		}
		if next := state.Apply(action()); next != nil {
			command = next
		}
	}
	if stateRenderKey(state) != before {
		root, _, _, err = buildWidgetTree(state, viewport)
		if err != nil {
			return UIState{}, fmt.Errorf("rebuild menu UI: %w", err)
		}
		result, err = presenter.runtime.Frame(root, repaintInput(input))
		if err != nil {
			return UIState{}, fmt.Errorf("repaint menu UI: %w", err)
		}
	}
	return UIState{
		Draw:           result.Draw,
		Viewport:       draw.Viewport{Size: viewport, Scale: 1},
		CapturePointer: result.CapturePointer,
		CaptureKeys:    result.CaptureKeys,
		Command:        command,
	}, nil
}

type renderKey struct {
	screen         screens.ID
	list           singleplayer.List
	scenarioOffset int
	savegameOffset int
}

func stateRenderKey(state *State) renderKey {
	return renderKey{
		screen:         state.screen.ID,
		list:           state.list,
		scenarioOffset: state.scenarioOffset,
		savegameOffset: state.savegameOffset,
	}
}

func repaintInput(input core.InputFrame) core.InputFrame {
	input.PointerPressed = [core.PointerButtonCount]bool{}
	input.PointerReleased = [core.PointerButtonCount]bool{}
	input.WheelY = 0
	input.KeysPressed = nil
	input.Text = nil
	return input
}

func buildWidgetTree(state *State, viewport core.Size) (widget.Widget, map[core.ID]func() screens.Command, core.ID, error) {
	assets := state.Assets()
	definition := state.Definition()
	origin := Origin(viewport)
	prefix := core.ID("menu").Child(string(definition.ID))
	actions := make(map[core.ID]func() screens.Command)
	children := []widget.Widget{&controls.Image{
		Base: widget.Base{
			WidgetID: prefix.Child("background"),
			Rect:     core.Rect{X: origin.X, Y: origin.Y, W: CanvasWidth, H: CanvasHeight},
		},
		Drawable: theme.Sprite{Ref: backgroundReference},
	}}
	builder := gadget.Builder{Catalog: assets.Catalog, Prefix: prefix, Offset: origin}
	for _, element := range definition.Elements {
		var child widget.Widget
		if element.Button {
			blueprint, ok := assets.Catalog.Lookup(element.GadgetID)
			if !ok {
				return nil, nil, "", fmt.Errorf("gadget %d not found", element.GadgetID)
			}
			frames := gadget.StateFrames{0: element.GFXOffset}
			if blueprint.PressOff != 0 {
				pressed := element.GFXOffset + blueprint.PressOff
				frames[core.Hovered] = pressed
				frames[core.Pressed] = pressed
				frames[core.Hovered|core.Pressed] = pressed
			}
			output := core.Output{Kind: core.Activate}
			button, buildErr := builder.Button(element.GadgetID, frames, controls.Action{Output: &output})
			if buildErr != nil {
				return nil, nil, "", buildErr
			}
			child = button
			actions[button.ID()] = element.OnClick
		} else {
			imageWidget, buildErr := builder.ImageFrame(element.GadgetID, element.GFXOffset)
			if buildErr != nil {
				return nil, nil, "", buildErr
			}
			child = imageWidget
		}
		children = append(children, child)
	}

	textsByRegion := make(map[int][]screens.Text)
	for _, text := range definition.Texts {
		if text.ID != 0 {
			textsByRegion[text.ID] = append(textsByRegion[text.ID], text)
			continue
		}
		children = append(children, staticText(prefix, origin, len(children), text))
	}

	var rowWidgets []widget.Widget
	for _, region := range definition.Regions {
		id := prefix.Child("region-" + strconv.Itoa(region.ID))
		row := &actionRegion{
			Base: widget.Base{
				WidgetID: id,
				Rect: core.Rect{
					X: origin.X + float64(region.X),
					Y: origin.Y + float64(region.Y),
					W: float64(region.Width),
					H: float64(region.Height),
				},
				Hit: true,
			},
			Origin: origin,
			Texts:  textsByRegion[region.ID],
		}
		rowWidgets = append(rowWidgets, row)
		actions[id] = region.OnClick
		delete(textsByRegion, region.ID)
	}
	for _, texts := range textsByRegion {
		for _, text := range texts {
			children = append(children, staticText(prefix, origin, len(children), text))
		}
	}

	var wheelID core.ID
	if definition.ID == singleplayer.ID {
		blueprint, ok := assets.Catalog.Lookup(singleplayer.TableID)
		if ok {
			wheelID = prefix.Child("scroll-area")
			bounds := blueprint.Bounds
			bounds.X += origin.X
			bounds.Y += origin.Y
			children = append(children, &scrollArea{
				Base:       widget.Base{WidgetID: wheelID, Rect: bounds},
				ChildNodes: rowWidgets,
			})
		} else {
			children = append(children, rowWidgets...)
		}
	} else {
		children = append(children, rowWidgets...)
	}

	root := layout.NewCanvas("menu/root", core.Rect{W: viewport.W, H: viewport.H}, children...)
	return root, actions, wheelID, nil
}

func staticText(prefix core.ID, origin core.Point, index int, text screens.Text) widget.Widget {
	return &controls.Text{
		Base: widget.Base{
			WidgetID: prefix.Child("text-" + strconv.Itoa(index)),
			Rect: core.Rect{
				X: origin.X + float64(text.X),
				Y: origin.Y + float64(text.Y),
				W: 1,
				H: 1,
			},
		},
		Value: text.Value,
		Style: controls.TextStyle{
			Font:  fontReference,
			Size:  int32(text.Size),
			Color: drawColor(text.Color),
		},
	}
}

type actionRegion struct {
	widget.Base
	Origin core.Point
	Texts  []screens.Text
}

func (region *actionRegion) Paint(context widget.PaintContext) {
	for _, text := range region.Texts {
		textColor := text.Color
		if context.State.Has(core.Hovered) && text.HoverColor != (color.RGBA{}) {
			textColor = text.HoverColor
		}
		context.Draw.Add(draw.Text{
			Font:     fontReference,
			Position: core.Point{X: region.Origin.X + float64(text.X), Y: region.Origin.Y + float64(text.Y)},
			Value:    text.Value,
			Size:     int32(text.Size),
			Color:    drawColor(textColor),
		})
	}
}

func (region *actionRegion) Activate(context *widget.EventContext) {
	context.Emit(core.Output{Source: region.ID(), Kind: core.Activate})
}

type scrollArea struct {
	widget.Base
	ChildNodes []widget.Widget
}

func (area *scrollArea) Children() []widget.Widget { return area.ChildNodes }

func (area *scrollArea) Wheel(context *widget.EventContext, wheelY float64) bool {
	delta := 1
	if wheelY > 0 {
		delta = -1
	}
	context.Emit(core.Output{Source: area.ID(), Kind: core.ValueChanged, Value: core.Int(delta)})
	return true
}

func drawColor(value color.RGBA) draw.Color {
	return draw.Color{R: value.R, G: value.G, B: value.B, A: value.A}
}
