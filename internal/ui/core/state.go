package core

type VisualState uint16

const (
	Hovered VisualState = 1 << iota
	Pressed
	Disabled
	Checked
	Selected
	Focused
)

func (state VisualState) Has(flag VisualState) bool {
	return state&flag != 0
}
