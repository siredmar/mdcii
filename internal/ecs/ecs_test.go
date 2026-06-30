package ecs

import "testing"

type queryPosition struct {
	X int
}

type queryRenderable struct{}

func TestQueryReturnsEntityIDsInStableOrder(t *testing.T) {
	w := NewWorld()
	first := w.Spawn(queryPosition{X: 1})
	second := w.Spawn(queryPosition{X: 2})
	third := w.Spawn(queryPosition{X: 3})

	w.Set(third, queryRenderable{})
	w.Set(first, queryRenderable{})
	w.Set(second, queryRenderable{})

	got := w.Query("ecs.queryPosition", "ecs.queryRenderable")
	want := []EntityID{first, second, third}
	if len(got) != len(want) {
		t.Fatalf("query returned %d ids, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("query[%d] = %d, want %d; full result %v", i, got[i], want[i], got)
		}
	}
}

func TestQueryUnsortedReturnsMatchingEntities(t *testing.T) {
	w := NewWorld()
	first := w.Spawn(queryPosition{X: 1})
	second := w.Spawn(queryPosition{X: 2})
	_ = w.Spawn(queryRenderable{})
	w.Set(first, queryRenderable{})
	w.Set(second, queryRenderable{})

	got := w.QueryUnsorted("ecs.queryPosition", "ecs.queryRenderable")
	if len(got) != 2 {
		t.Fatalf("query returned %d ids, want 2: %v", len(got), got)
	}
	seen := map[EntityID]bool{}
	for _, id := range got {
		seen[id] = true
	}
	if !seen[first] || !seen[second] {
		t.Fatalf("query returned %v, want %d and %d", got, first, second)
	}
}
