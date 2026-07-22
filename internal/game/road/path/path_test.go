package path

import (
	"reflect"
	"testing"

	world "github.com/siredmar/mdcii-engine/internal/world"
)

func TestShortestPreservesCardinalPathOrder(t *testing.T) {
	from := world.TileCoord{X: 1, Y: 1}
	to := world.TileCoord{X: 2, Y: 2}
	passable := boundedGrid(0, 0, 3, 3, nil)

	want := []world.TileCoord{
		{X: 1, Y: 1},
		{X: 2, Y: 1},
		{X: 2, Y: 2},
	}
	for iteration := 0; iteration < 10; iteration++ {
		if got := Shortest(from, to, passable); !reflect.DeepEqual(got, want) {
			t.Fatalf("iteration %d path = %v, want deterministic %v", iteration, got, want)
		}
	}
}

func TestShortestEdgeCases(t *testing.T) {
	point := world.TileCoord{X: 3, Y: 4}
	if got := Shortest(point, point, nil); !reflect.DeepEqual(got, []world.TileCoord{point}) {
		t.Fatalf("same-point path = %v", got)
	}
	blocked := map[world.TileCoord]bool{{X: 1, Y: 0}: true}
	if got := Shortest(world.TileCoord{}, world.TileCoord{X: 2}, boundedGrid(0, 0, 3, 1, blocked)); got != nil {
		t.Fatalf("blocked path = %v, want nil", got)
	}
	if got := Shortest(world.TileCoord{}, world.TileCoord{X: 1}, nil); got != nil {
		t.Fatalf("nil-passable path = %v, want nil", got)
	}
}

func TestConnectedTraversalUsesEdges(t *testing.T) {
	from := world.TileCoord{X: 0, Y: 0}
	middle := world.TileCoord{X: 1, Y: 0}
	to := world.TileCoord{X: 2, Y: 0}
	connected := func(left, right world.TileCoord) bool {
		return (left == from && right == middle) || (left == middle && right == from)
	}
	if got := ShortestConnected(from, to, connected); got != nil {
		t.Fatalf("path crossed rejected edge: %v", got)
	}
	reachable := ReachableConnected([]world.TileCoord{from}, connected)
	if _, ok := reachable[middle]; !ok || len(reachable) != 2 {
		t.Fatalf("reachable = %v, want from and middle", reachable)
	}
}

func TestShortestBetweenPreservesSeedAndCardinalTieOrder(t *testing.T) {
	starts := []world.TileCoord{
		{X: 0, Y: 1},
		{X: 4, Y: 1},
		{X: 0, Y: 1}, // duplicate must not alter seed order
	}
	targets := []world.TileCoord{
		{X: 2, Y: 2},
		{X: 2, Y: 0},
		{X: 2, Y: 2}, // duplicate must not alter target membership
	}
	want := []world.TileCoord{
		{X: 0, Y: 1},
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 2, Y: 0},
	}

	for iteration := 0; iteration < 10; iteration++ {
		got := ShortestBetween(starts, targets, boundedGrid(0, 0, 5, 3, nil))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("iteration %d path = %v, want seed/cardinal-order path %v", iteration, got, want)
		}
	}
}

func TestShortestBetweenNavigatesObstaclesWithDuplicateEndpoints(t *testing.T) {
	blocked := map[world.TileCoord]bool{
		{X: 1, Y: 1}: true,
		{X: 2, Y: 1}: true,
		{X: 3, Y: 1}: true,
	}
	want := []world.TileCoord{
		{X: 0, Y: 1},
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 2, Y: 0},
		{X: 3, Y: 0},
		{X: 4, Y: 0},
		{X: 4, Y: 1},
	}
	got := ShortestBetween(
		[]world.TileCoord{{X: 0, Y: 1}, {X: 0, Y: 1}},
		[]world.TileCoord{{X: 4, Y: 1}, {X: 4, Y: 1}},
		boundedGrid(0, 0, 5, 3, blocked),
	)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("obstacle path = %v, want %v", got, want)
	}
}

func TestShortestBetweenNoPathAndEmptyInputs(t *testing.T) {
	blocked := map[world.TileCoord]bool{
		{X: 1, Y: 0}: true,
		{X: 1, Y: 1}: true,
		{X: 1, Y: 2}: true,
	}
	passable := boundedGrid(0, 0, 3, 3, blocked)
	if got := ShortestBetween(
		[]world.TileCoord{{X: 0, Y: 1}},
		[]world.TileCoord{{X: 2, Y: 1}},
		passable,
	); got != nil {
		t.Fatalf("disconnected path = %v, want nil", got)
	}
	if got := ShortestBetween(nil, []world.TileCoord{{X: 0, Y: 0}}, passable); got != nil {
		t.Fatalf("empty-start path = %v, want nil", got)
	}
	if got := ShortestBetween([]world.TileCoord{{X: 0, Y: 0}}, nil, passable); got != nil {
		t.Fatalf("empty-target path = %v, want nil", got)
	}
	point := world.TileCoord{X: 7, Y: 9}
	if got := ShortestBetween([]world.TileCoord{point}, []world.TileCoord{point}, nil); !reflect.DeepEqual(got, []world.TileCoord{point}) {
		t.Fatalf("seed-target path = %v, want [%v]", got, point)
	}
}

func TestReachableCardinalComponent(t *testing.T) {
	blocked := map[world.TileCoord]bool{
		{X: 1, Y: 0}: true,
		{X: 1, Y: 1}: true,
		{X: 1, Y: 2}: true,
	}
	got := Reachable(
		[]world.TileCoord{{X: 0, Y: 1}, {X: 0, Y: 1}, {X: 2, Y: 1}},
		boundedGrid(0, 0, 3, 3, blocked),
	)
	want := map[world.TileCoord]struct{}{
		{X: 0, Y: 0}: {}, {X: 0, Y: 1}: {}, {X: 0, Y: 2}: {},
		{X: 2, Y: 0}: {}, {X: 2, Y: 1}: {}, {X: 2, Y: 2}: {},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("reachable = %v, want %v", got, want)
	}
}

func boundedGrid(minX, minY, width, height int, blocked map[world.TileCoord]bool) Passable {
	return func(tile world.TileCoord) bool {
		return tile.X >= minX && tile.Y >= minY &&
			tile.X < minX+width && tile.Y < minY+height &&
			!blocked[tile]
	}
}
