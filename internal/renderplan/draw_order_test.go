package renderplan

import "testing"

func TestDrawBeforeUsesLayerForEqualDepth(t *testing.T) {
	if !DrawBefore(128, 0, 128, 1) {
		t.Fatal("lower layer should draw before higher layer at equal depth")
	}
	if DrawBefore(128, 1, 128, 0) {
		t.Fatal("higher layer should not draw before lower layer at equal depth")
	}
}

func TestDrawBeforeUsesDepthBeforeLayer(t *testing.T) {
	if !DrawBefore(127, 2, 128, 0) {
		t.Fatal("lower depth should draw before higher depth regardless of layer")
	}
}
