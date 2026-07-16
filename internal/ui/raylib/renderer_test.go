//go:build raylib

package raylib

import (
	"testing"

	immediate "github.com/siredmar/mdcii-engine/internal/ui"
)

func TestRaylibColor(t *testing.T) {
	got := raylibColor(immediate.Color{R: 1, G: 2, B: 3, A: 4})
	if got.R != 1 || got.G != 2 || got.B != 3 || got.A != 4 {
		t.Fatalf("color = %#v", got)
	}
}
