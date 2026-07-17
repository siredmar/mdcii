package plan

import (
	"sort"

	"github.com/siredmar/mdcii-engine/internal/render"
)

// Entry pairs a scene item with the concrete data a renderer resolved for it.
// The renderer-specific value remains concrete; only collection and ordering
// are shared.
type Entry[T any] struct {
	Item       *render.DrawItem
	Drawable   T
	SceneIndex int
}

// BuildScene collects drawable scene items and stably orders them by depth and
// layer. resolve owns backend-specific sprite lookup and viewport culling.
func BuildScene[T any](dst []Entry[T], scene *render.Scene, resolve func(*render.DrawItem, render.Camera) (T, bool)) []Entry[T] {
	dst = dst[:0]
	if scene == nil {
		return dst
	}
	for index := range scene.Items {
		item := &scene.Items[index]
		drawable, ok := resolve(item, scene.Camera)
		if !ok {
			continue
		}
		dst = append(dst, Entry[T]{Item: item, Drawable: drawable, SceneIndex: index})
	}
	sort.SliceStable(dst, func(i, j int) bool {
		return DrawBefore(
			dst[i].Item.Depth, dst[i].Item.Layer,
			dst[j].Item.Depth, dst[j].Item.Layer,
		)
	})
	return dst
}
