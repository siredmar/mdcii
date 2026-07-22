package render

import "testing"

func TestRoadConnectionsForView(t *testing.T) {
	const (
		north uint8 = 1 << iota
		east
		south
		west
	)
	tests := []struct {
		mask, rotation, want uint8
	}{
		{mask: north | east, rotation: 0, want: north | east},
		{mask: north | east, rotation: 1, want: west | north},
		{mask: north | east, rotation: 2, want: south | west},
		{mask: north | east, rotation: 3, want: east | south},
	}
	for _, test := range tests {
		if got := RoadConnectionsForView(test.mask, int(test.rotation)); got != test.want {
			t.Fatalf("mask %04b rotation %d = %04b, want %04b", test.mask, test.rotation, got, test.want)
		}
	}
}
