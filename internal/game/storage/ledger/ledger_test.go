package ledger

import (
	"math"
	"testing"
)

func TestSpace(t *testing.T) {
	items := map[string]float64{"wood": 4}
	tests := []struct {
		name     string
		capacity float64
		want     float64
	}{
		{name: "remaining", capacity: 10, want: 6},
		{name: "full", capacity: 4, want: 0},
		{name: "over capacity", capacity: 2, want: 0},
		{name: "zero capacity", capacity: 0, want: 0},
		{name: "unlimited", capacity: math.Inf(1), want: math.Inf(1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Space(items, test.capacity, "wood"); got != test.want {
				t.Fatalf("Space() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestAddClampsToSpace(t *testing.T) {
	items := map[string]float64{"wood": 4}
	if got := Add(items, 10, "wood", 8); got != 6 {
		t.Fatalf("Add() = %v, want 6", got)
	}
	if items["wood"] != 10 {
		t.Fatalf("wood = %v, want 10", items["wood"])
	}
	if got := Add(items, 10, "wood", -1); got != 0 {
		t.Fatalf("negative Add() = %v, want 0", got)
	}
}

func TestRemoveClampsToAvailability(t *testing.T) {
	items := map[string]float64{"wood": 4}
	if got := Remove(items, "wood", 7); got != 4 {
		t.Fatalf("Remove() = %v, want 4", got)
	}
	if items["wood"] != 0 {
		t.Fatalf("wood = %v, want 0", items["wood"])
	}
}

func TestTransferClampsWithoutLosingItems(t *testing.T) {
	source := map[string]float64{"wood": 8}
	target := map[string]float64{"wood": 7}
	if got := Transfer(source, target, 10, "wood", 6); got != 3 {
		t.Fatalf("Transfer() = %v, want 3", got)
	}
	if source["wood"] != 5 || target["wood"] != 10 {
		t.Fatalf("source/target = %v/%v, want 5/10", source["wood"], target["wood"])
	}
	if got := Transfer(source, target, 10, "wood", 2); got != 0 {
		t.Fatalf("full Transfer() = %v, want 0", got)
	}
}
