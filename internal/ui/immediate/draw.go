package immediate

type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && y >= r.Y && x <= r.X+r.W && y <= r.Y+r.H
}

type Color struct {
	R, G, B, A uint8
}

type ColoredRect struct {
	Rect  Rect
	Color Color
}

type TextRun struct {
	X, Y  float64
	Text  string
	Size  int32
	Color Color
}

type DrawData struct {
	Rects []ColoredRect
	Text  []TextRun
}
