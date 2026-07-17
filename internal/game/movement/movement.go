// Package movement contains renderer- and ECS-independent movement policy.
package movement

import "math"

// Point is a position in a two-dimensional continuous coordinate space.
type Point struct {
	X, Y float64
}

// AdvanceToward moves current toward target by at most maxDistance.
//
// An already reached target reports arrival even when maxDistance is not
// positive. A non-positive maxDistance otherwise leaves current unchanged.
func AdvanceToward(current, target Point, maxDistance float64) (next Point, arrived bool) {
	deltaX := target.X - current.X
	deltaY := target.Y - current.Y
	distance := math.Hypot(deltaX, deltaY)
	if distance == 0 {
		return target, true
	}
	if maxDistance <= 0 {
		return current, false
	}
	if maxDistance >= distance {
		return target, true
	}
	scale := maxDistance / distance
	return Point{
		X: current.X + deltaX*scale,
		Y: current.Y + deltaY*scale,
	}, false
}
