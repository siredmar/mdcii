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
