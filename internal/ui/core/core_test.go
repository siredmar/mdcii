package core

import "testing"

func TestRectContainsUsesHalfOpenBounds(t *testing.T) {
	rect := Rect{X: 10, Y: 20, W: 30, H: 40}
	if !rect.Contains(Point{X: 10, Y: 20}) || !rect.Contains(Point{X: 39, Y: 59}) {
		t.Fatal("expected points inside rectangle")
	}
	if rect.Contains(Point{X: 40, Y: 20}) || rect.Contains(Point{X: 10, Y: 60}) {
		t.Fatal("right or bottom edge must be outside")
	}
}

func TestRectIntersection(t *testing.T) {
	got := (Rect{X: 10, Y: 10, W: 20, H: 20}).Intersect(Rect{X: 20, Y: 5, W: 20, H: 20})
	want := Rect{X: 20, Y: 10, W: 10, H: 15}
	if got != want {
		t.Fatalf("intersection = %+v, want %+v", got, want)
	}
}

func TestHierarchicalID(t *testing.T) {
	id := ID("menu").Child("single-player").Child("scenario")
	if id != "menu/single-player/scenario" || !id.Valid() {
		t.Fatalf("id = %q", id)
	}
}
