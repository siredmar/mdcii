package immediate

type MouseButton int

const (
	MouseButtonLeft MouseButton = iota
	MouseButtonMiddle
	MouseButtonRight
	MouseButtonCount
)

type InputFrame struct {
	MouseX, MouseY float64
	MouseDown      [MouseButtonCount]bool
	MousePressed   [MouseButtonCount]bool
	MouseWheelY    float64
	DeltaSeconds   float64
	ScreenW        int
	ScreenH        int
}
