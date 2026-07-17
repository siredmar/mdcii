package plan

import (
	"reflect"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/render"
)

func TestBuildSceneCollectsAndStablySortsResolvedItems(t *testing.T) {
	scene := &render.Scene{
		Items: []render.DrawItem{
			{Depth: 20, Layer: 2},
			{Depth: 10, Layer: 1},
			{Depth: 20, Layer: 1},
			{Depth: 20, Layer: 1},
			{Depth: 5, Layer: 0},
		},
	}
	entries := BuildScene([]Entry[int](nil), scene, func(_ *render.DrawItem, _ render.Camera) (int, bool) {
		index := len(scene.Items)
		return index, true
	})

	indices := make([]int, len(entries))
	for i := range entries {
		indices[i] = entries[i].SceneIndex
	}
	want := []int{4, 1, 2, 3, 0}
	if !reflect.DeepEqual(indices, want) {
		t.Fatalf("scene order = %v, want %v", indices, want)
	}
}

func TestBuildSceneOmitsUnresolvedItemsAndHandlesNilScene(t *testing.T) {
	scene := &render.Scene{Items: []render.DrawItem{{Depth: 1}, {Depth: 2}}}
	entries := BuildScene([]Entry[struct{}](nil), scene, func(item *render.DrawItem, _ render.Camera) (struct{}, bool) {
		return struct{}{}, item.Depth == 2
	})
	if len(entries) != 1 || entries[0].SceneIndex != 1 {
		t.Fatalf("entries = %+v, want only scene item 1", entries)
	}
	if got := BuildScene(entries, nil, func(*render.DrawItem, render.Camera) (struct{}, bool) {
		return struct{}{}, true
	}); len(got) != 0 {
		t.Fatalf("nil scene entries = %+v, want empty", got)
	}
}
