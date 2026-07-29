package core

type PointerButton int

const (
	PointerPrimary PointerButton = iota
	PointerMiddle
	PointerSecondary
	PointerButtonCount
)

type Key string

const (
	KeyEnter  Key = "enter"
	KeySpace  Key = "space"
	KeyEscape Key = "escape"
	KeyUp     Key = "up"
	KeyDown   Key = "down"
	KeyLeft   Key = "left"
	KeyRight  Key = "right"
	KeyTab    Key = "tab"
)

type InputFrame struct {
	Pointer         Point
	PointerDown     [PointerButtonCount]bool
	PointerPressed  [PointerButtonCount]bool
	PointerReleased [PointerButtonCount]bool
	WheelY          float64
	KeysDown        map[Key]bool
	KeysPressed     map[Key]bool
	Text            []rune
	DeltaSeconds    float64
	Viewport        Size
}
