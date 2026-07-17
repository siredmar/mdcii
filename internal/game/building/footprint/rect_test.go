package footprint

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/world"
)

func TestRectContainsUsesHalfOpenBounds(t *testing.T) {
	rect := Rect{X: 3, Y: 5, Width: 2, Height: 3}
	tests := []struct {
		tile world.TileCoord
		want bool
	}{
		{tile: world.TileCoord{X: 3, Y: 5}, want: true},
		{tile: world.TileCoord{X: 4, Y: 7}, want: true},
		{tile: world.TileCoord{X: 2, Y: 5}, want: false},
		{tile: world.TileCoord{X: 5, Y: 5}, want: false},
		{tile: world.TileCoord{X: 3, Y: 8}, want: false},
	}
	for _, test := range tests {
		if got := rect.Contains(test.tile); got != test.want {
			t.Errorf("Contains(%v) = %t, want %t", test.tile, got, test.want)
		}
	}
}

func TestRectTilesVisitsRowMajorAndCanStop(t *testing.T) {
	rect := Rect{X: 2, Y: 4, Width: 3, Height: 2}
	var got []world.TileCoord
	rect.Tiles(func(tile world.TileCoord) bool {
		got = append(got, tile)
		return len(got) < 4
	})
	want := []world.TileCoord{
		{X: 2, Y: 4}, {X: 3, Y: 4}, {X: 4, Y: 4}, {X: 2, Y: 5},
	}
	if len(got) != len(want) {
		t.Fatalf("Tiles() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Tiles() = %v, want %v", got, want)
		}
	}
}

func TestRectCenter(t *testing.T) {
	if got, want := (Rect{X: 3, Y: 5, Width: 4, Height: 3}).Center(), (world.TileCoord{X: 5, Y: 6}); got != want {
		t.Fatalf("Center() = %v, want %v", got, want)
	}
}
