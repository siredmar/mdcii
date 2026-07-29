package core

type Point struct {
	X float64
	Y float64
}

type Size struct {
	W float64
	H float64
}

type Rect struct {
	X float64
	Y float64
	W float64
	H float64
}

func (r Rect) Contains(point Point) bool {
	return point.X >= r.X && point.X < r.X+r.W && point.Y >= r.Y && point.Y < r.Y+r.H
}

func (r Rect) Intersect(other Rect) Rect {
	left := max(r.X, other.X)
	top := max(r.Y, other.Y)
	right := min(r.X+r.W, other.X+other.W)
	bottom := min(r.Y+r.H, other.Y+other.H)
	if right <= left || bottom <= top {
		return Rect{}
	}
	return Rect{X: left, Y: top, W: right - left, H: bottom - top}
}

func (r Rect) Empty() bool {
	return r.W <= 0 || r.H <= 0
}

type Insets struct {
	Top    float64
	Right  float64
	Bottom float64
	Left   float64
}

func (i Insets) Shrink(rect Rect) Rect {
	return Rect{
		X: rect.X + i.Left,
		Y: rect.Y + i.Top,
		W: max(0, rect.W-i.Left-i.Right),
		H: max(0, rect.H-i.Top-i.Bottom),
	}
}

type Constraints struct {
	Min Size
	Max Size
}

func (c Constraints) Constrain(size Size) Size {
	size.W = max(c.Min.W, size.W)
	size.H = max(c.Min.H, size.H)
	if c.Max.W > 0 {
		size.W = min(c.Max.W, size.W)
	}
	if c.Max.H > 0 {
		size.H = min(c.Max.H, size.H)
	}
	return size
}
