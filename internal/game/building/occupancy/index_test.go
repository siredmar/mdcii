package occupancy

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	"github.com/siredmar/mdcii-engine/internal/world"
)

func TestIndexAddsAndRemovesFootprints(t *testing.T) {
	index := New()
	index.Add(4, footprint.Rect{X: 2, Y: 3, Width: 2, Height: 2})

	for _, tile := range []world.TileCoord{{X: 2, Y: 3}, {X: 3, Y: 3}, {X: 2, Y: 4}, {X: 3, Y: 4}} {
		if got := index.At(tile); got != 4 {
			t.Fatalf("At(%v) = %d, want 4", tile, got)
		}
	}
	if got := index.At(world.TileCoord{X: 4, Y: 4}); got != 0 {
		t.Fatalf("vacant tile = %d, want 0", got)
	}

	index.Remove(4)
	if got := index.At(world.TileCoord{X: 2, Y: 3}); got != 0 {
		t.Fatalf("tile after Remove = %d, want 0", got)
	}
}

func TestIndexPreservesStableEntityOrderForOverlaps(t *testing.T) {
	index := New()
	rect := footprint.Rect{X: 1, Y: 1, Width: 1, Height: 1}
	index.Add(ecs.EntityID(9), rect)
	index.Add(ecs.EntityID(3), rect)

	tile := world.TileCoord{X: 1, Y: 1}
	if got := index.At(tile); got != 3 {
		t.Fatalf("At() = %d, want lowest entity 3", got)
	}
	index.Remove(3)
	if got := index.At(tile); got != 9 {
		t.Fatalf("At() after Remove = %d, want remaining entity 9", got)
	}
}

func TestIndexReplacesEntityPreviousFootprint(t *testing.T) {
	index := New()
	index.Add(5, footprint.Rect{X: 1, Y: 1, Width: 1, Height: 1})
	index.Add(5, footprint.Rect{X: 7, Y: 8, Width: 1, Height: 1})

	if got := index.At(world.TileCoord{X: 1, Y: 1}); got != 0 {
		t.Fatalf("old footprint = %d, want 0", got)
	}
	if got := index.At(world.TileCoord{X: 7, Y: 8}); got != 5 {
		t.Fatalf("new footprint = %d, want 5", got)
	}

	index.Reset()
	if got := index.At(world.TileCoord{X: 7, Y: 8}); got != 0 {
		t.Fatalf("after Reset = %d, want 0", got)
	}
}
