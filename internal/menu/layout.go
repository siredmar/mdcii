package menu

const (
	CanvasWidth  = 1024
	CanvasHeight = 768
)

type Screen uint8

const (
	ScreenMain Screen = iota
	ScreenSinglePlayer
)

type Point struct {
	X int
	Y int
}

type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

func Origin(windowWidth, windowHeight int) Point {
	return Point{
		X: (windowWidth - CanvasWidth) / 2,
		Y: (windowHeight - CanvasHeight) / 2,
	}
}

type Element struct {
	GadgetID int
	GFX      int
	Bounds   Rect
	Button   bool
}
