package ecs

import "testing"

type typedQueryA struct{}
type typedQueryB struct{}
type typedQueryC struct{}

func TestTypedQueriesMatchComponentsInStableOrder(t *testing.T) {
	world := NewWorld()
	first := world.Spawn(typedQueryA{}, typedQueryB{}, typedQueryC{})
	second := world.Spawn(typedQueryA{})
	third := world.Spawn(typedQueryA{}, typedQueryB{})

	tests := []struct {
		name string
		got  []EntityID
		want []EntityID
	}{
		{name: "one", got: Query1[typedQueryA](world), want: []EntityID{first, second, third}},
		{name: "two", got: Query2[typedQueryA, typedQueryB](world), want: []EntityID{first, third}},
		{name: "three", got: Query3[typedQueryA, typedQueryB, typedQueryC](world), want: []EntityID{first}},
		{name: "unknown", got: Query1[struct{ Missing bool }](world), want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if len(test.got) != len(test.want) {
				t.Fatalf("got %v, want %v", test.got, test.want)
			}
			for i := range test.want {
				if test.got[i] != test.want[i] {
					t.Fatalf("got %v, want %v", test.got, test.want)
				}
			}
		})
	}
}

func TestTypedUnsortedQueriesReturnMatchingEntities(t *testing.T) {
	world := NewWorld()
	first := world.Spawn(typedQueryA{}, typedQueryB{})
	second := world.Spawn(typedQueryA{}, typedQueryB{})
	world.Spawn(typedQueryA{})

	got := Query2Unsorted[typedQueryA, typedQueryB](world)
	if len(got) != 2 {
		t.Fatalf("got %v, want two entities", got)
	}
	seen := map[EntityID]bool{}
	for _, id := range got {
		seen[id] = true
	}
	if !seen[first] || !seen[second] {
		t.Fatalf("got %v, want %d and %d", got, first, second)
	}
}
