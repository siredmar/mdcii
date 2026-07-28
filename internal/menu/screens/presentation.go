package screens

import "image/color"

// Text is backend-neutral menu text positioned within the 1024x768 menu canvas.
type Text struct {
	ID         int
	Value      string
	X          int
	Y          int
	Size       int
	Color      color.RGBA
	HoverColor color.RGBA
}

// Region makes dynamic screen content clickable without inventing fake GAD gadgets.
type Region struct {
	ID      int
	X       int
	Y       int
	Width   int
	Height  int
	OnClick func() Command
}
