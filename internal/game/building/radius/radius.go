package radius

import "math"

// TileCornerAllowance preserves the half-tile tolerance used by field reach
// and radius-overlay tile classification.
const TileCornerAllowance = 0.5

type Point struct {
	X, Y float64
}

func (p Point) DistanceSquared(other Point) float64 {
	dx := p.X - other.X
	dy := p.Y - other.Y
	return dx*dx + dy*dy
}

// Footprint is an inclusive rectangle in map-tile coordinates.
type Footprint struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

func NewFootprint(x, y, width, height int) Footprint {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return Footprint{
		MinX: float64(x),
		MinY: float64(y),
		MaxX: float64(x + width - 1),
		MaxY: float64(y + height - 1),
	}
}

func NewPointFootprint(x, y float64) Footprint {
	return Footprint{MinX: x, MinY: y, MaxX: x, MaxY: y}
}

// CenterTile returns the integer center convention used by BuildRangeComp.
func CenterTile(x, y, width, height int) (int, int) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return x + width/2, y + height/2
}

func (f Footprint) DistanceSquaredToPoint(point Point) float64 {
	dx := intervalDistance(point.X, f.MinX, f.MaxX)
	dy := intervalDistance(point.Y, f.MinY, f.MaxY)
	return dx*dx + dy*dy
}

func (f Footprint) DistanceSquaredTo(target Footprint) float64 {
	dx := intervalGap(f.MinX, f.MaxX, target.MinX, target.MaxX)
	dy := intervalGap(f.MinY, f.MaxY, target.MinY, target.MaxY)
	return dx*dx + dy*dy
}

type Coverage struct {
	Source Footprint
	Radius float64
}

func NewCoverage(source Footprint, radius float64) (Coverage, bool) {
	if radius <= 0 {
		return Coverage{}, false
	}
	return Coverage{Source: source, Radius: radius}, true
}

func (c Coverage) ContainsPoint(point Point, allowance float64) bool {
	effective := c.Radius + allowance
	return effective > 0 && c.Source.DistanceSquaredToPoint(point) <= effective*effective
}

func (c Coverage) ContainsTile(x, y float64) bool {
	return c.ContainsPoint(Point{X: x, Y: y}, TileCornerAllowance)
}

func (c Coverage) Reaches(target Footprint, allowance float64) bool {
	effective := c.Radius + allowance
	return effective > 0 && c.Source.DistanceSquaredTo(target) <= effective*effective
}

func (c Coverage) TileBounds() TileBounds {
	effective := c.Radius + TileCornerAllowance
	return TileBounds{
		MinX: int(math.Ceil(c.Source.MinX - effective)),
		MinY: int(math.Ceil(c.Source.MinY - effective)),
		MaxX: int(math.Floor(c.Source.MaxX + effective)),
		MaxY: int(math.Floor(c.Source.MaxY + effective)),
	}
}

type Circle struct {
	Center Point
	Radius float64
}

func NewCircle(center Point, radius float64) (Circle, bool) {
	if radius <= 0 {
		return Circle{}, false
	}
	return Circle{Center: center, Radius: radius}, true
}

func (c Circle) Contains(point Point) bool {
	return c.Center.DistanceSquared(point) <= c.Radius*c.Radius
}

func (c Circle) DistanceSquared(point Point) float64 {
	return c.Center.DistanceSquared(point)
}

type TileBounds struct {
	MinX, MinY int
	MaxX, MaxY int
}

func (c Circle) TileBounds() TileBounds {
	return TileBounds{
		MinX: int(math.Ceil(c.Center.X - c.Radius)),
		MinY: int(math.Ceil(c.Center.Y - c.Radius)),
		MaxX: int(math.Floor(c.Center.X + c.Radius)),
		MaxY: int(math.Floor(c.Center.Y + c.Radius)),
	}
}

func intervalDistance(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue - value
	}
	if value > maxValue {
		return value - maxValue
	}
	return 0
}

func intervalGap(aMin, aMax, bMin, bMax float64) float64 {
	if aMax < bMin {
		return bMin - aMax
	}
	if bMax < aMin {
		return aMin - bMax
	}
	return 0
}
