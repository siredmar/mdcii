package movement

import (
	"math"
	"testing"
)

func TestAdvanceToward(t *testing.T) {
	tests := []struct {
		name        string
		current     Point
		target      Point
		maxDistance float64
		want        Point
		arrived     bool
	}{
		{
			name:    "zero distance",
			current: Point{X: 2, Y: -3}, target: Point{X: 2, Y: -3},
			maxDistance: 0, want: Point{X: 2, Y: -3}, arrived: true,
		},
		{
			name:    "zero step",
			current: Point{X: 1, Y: 1}, target: Point{X: 4, Y: 5},
			maxDistance: 0, want: Point{X: 1, Y: 1},
		},
		{
			name:    "negative step",
			current: Point{X: 1, Y: 1}, target: Point{X: 4, Y: 5},
			maxDistance: -2, want: Point{X: 1, Y: 1},
		},
		{
			name:    "overshoot clamps",
			current: Point{}, target: Point{X: 3, Y: 4},
			maxDistance: 6, want: Point{X: 3, Y: 4}, arrived: true,
		},
		{
			name:    "exact arrival",
			current: Point{}, target: Point{X: 3, Y: 4},
			maxDistance: 5, want: Point{X: 3, Y: 4}, arrived: true,
		},
		{
			name:    "diagonal advance",
			current: Point{}, target: Point{X: 3, Y: 4},
			maxDistance: 2.5, want: Point{X: 1.5, Y: 2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, arrived := AdvanceToward(test.current, test.target, test.maxDistance)
			if !samePoint(got, test.want) || arrived != test.arrived {
				t.Fatalf("AdvanceToward(%+v, %+v, %v) = (%+v, %v), want (%+v, %v)",
					test.current, test.target, test.maxDistance, got, arrived, test.want, test.arrived)
			}
		})
	}
}

func samePoint(left, right Point) bool {
	return math.Abs(left.X-right.X) < 1e-12 && math.Abs(left.Y-right.Y) < 1e-12
}
