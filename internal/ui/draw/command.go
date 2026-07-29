package draw

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

type Command interface {
	isCommand()
}

type FillRect struct {
	Rect  core.Rect
	Color Color
}

func (FillRect) isCommand() {}

type StrokeRect struct {
	Rect  core.Rect
	Color Color
	Width float64
}

func (StrokeRect) isCommand() {}

type Image struct {
	Ref   ImageRef
	Rect  core.Rect
	Tint  Color
	FlipY bool
}

func (Image) isCommand() {}

type Text struct {
	Font     FontRef
	Position core.Point
	Value    string
	Size     int32
	Color    Color
}

func (Text) isCommand() {}

type PushClip struct {
	Rect core.Rect
}

func (PushClip) isCommand() {}

type PopClip struct{}

func (PopClip) isCommand() {}

type List struct {
	Commands []Command
}

func (list *List) Add(command Command) {
	list.Commands = append(list.Commands, command)
}

func (list List) Validate() error {
	depth := 0
	for index, command := range list.Commands {
		switch command.(type) {
		case PushClip:
			depth++
		case PopClip:
			depth--
			if depth < 0 {
				return fmt.Errorf("draw command %d pops an empty clip stack", index)
			}
		}
	}
	if depth != 0 {
		return fmt.Errorf("draw list has %d unclosed clip rectangles", depth)
	}
	return nil
}
