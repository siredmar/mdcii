package text

import "testing"

func TestLayoutScalesTextWithoutScalingItsPosition(t *testing.T) {
	tests := []struct {
		name      string
		size      int32
		wantScale float64
	}{
		{name: "default", size: 0, wantScale: 1},
		{name: "native", size: 13, wantScale: 1},
		{name: "double", size: 26, wantScale: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scale, x, y := layout(17, 23, tt.size)
			if scale != tt.wantScale {
				t.Fatalf("scale = %v, want %v", scale, tt.wantScale)
			}
			if x != 17 || y != 23 {
				t.Fatalf("translation = (%v, %v), want (17, 23)", x, y)
			}
		})
	}
}
