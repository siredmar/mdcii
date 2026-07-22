package radius

import "testing"

func TestFootprintDistanceToPoint(t *testing.T) {
	footprint := NewFootprint(4, 6, 2, 3)
	tests := []struct {
		name  string
		point Point
		want  float64
	}{
		{name: "inside", point: Point{X: 5, Y: 7}, want: 0},
		{name: "cardinal", point: Point{X: 8, Y: 7}, want: 9},
		{name: "diagonal", point: Point{X: 7, Y: 10}, want: 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := footprint.DistanceSquaredToPoint(tt.point); got != tt.want {
				t.Fatalf("distance squared = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCoverageContainsTileWithCornerAllowance(t *testing.T) {
	coverage, ok := NewCoverage(NewFootprint(4, 4, 2, 2), 2)
	if !ok {
		t.Fatal("coverage should be valid")
	}
	if !coverage.ContainsTile(7, 6) {
		t.Fatal("tile inside radius plus corner allowance should be covered")
	}
	if coverage.ContainsPoint(Point{X: 7, Y: 6}, 0) {
		t.Fatal("same tile should be outside the exact radius")
	}
}

func TestCoverageTileBoundsIncludeFootprintAndCornerAllowance(t *testing.T) {
	coverage, _ := NewCoverage(NewFootprint(4, 6, 2, 3), 2)
	if got := coverage.TileBounds(); got != (TileBounds{MinX: 2, MinY: 4, MaxX: 7, MaxY: 10}) {
		t.Fatalf("bounds = %+v", got)
	}
}

func TestCoverageReachesFootprintByNearestEdges(t *testing.T) {
	coverage, _ := NewCoverage(NewFootprint(1, 1, 2, 2), 3)
	if !coverage.Reaches(NewFootprint(5, 2, 2, 2), 0) {
		t.Fatal("target at exact edge-to-edge radius should be reached")
	}
	if coverage.Reaches(NewFootprint(5, 5, 1, 1), 0) {
		t.Fatal("diagonal target beyond the exact radius should not be reached")
	}
}

func TestCircleContainsPointAndBuildsBounds(t *testing.T) {
	circle, ok := NewCircle(Point{X: 5, Y: 7}, 3)
	if !ok {
		t.Fatal("circle should be valid")
	}
	if !circle.Contains(Point{X: 8, Y: 7}) || circle.Contains(Point{X: 9, Y: 7}) {
		t.Fatal("circle boundary classification is wrong")
	}
	if got := circle.TileBounds(); got != (TileBounds{MinX: 2, MinY: 4, MaxX: 8, MaxY: 10}) {
		t.Fatalf("bounds = %+v", got)
	}
}

func TestCenterTileUsesBuildRangeConvention(t *testing.T) {
	x, y := CenterTile(3, 4, 2, 3)
	if x != 4 || y != 5 {
		t.Fatalf("center = %d,%d, want 4,5", x, y)
	}
}
