package ecs

import "testing"

type scopeTestPosition struct {
	X int
}

type scopeTestIsland struct {
	ID int
}

type scopeTestSettlement struct {
	IslandID int
}

func (c scopeTestIsland) ECSScopes() []ScopeID {
	if c.ID <= 0 {
		return nil
	}
	return []ScopeID{{Kind: "island", Value: c.ID}}
}

func (c scopeTestSettlement) ECSScopes() []ScopeID {
	if c.IslandID <= 0 {
		return nil
	}
	return []ScopeID{{Kind: "island", Value: c.IslandID}}
}

func TestScopedQueriesFollowComponentLifecycle(t *testing.T) {
	world := NewWorld()
	island1 := ScopeID{Kind: "island", Value: 1}
	island2 := ScopeID{Kind: "island", Value: 2}

	first := world.Spawn(scopeTestPosition{X: 1}, scopeTestIsland{ID: 1})
	second := world.Spawn(scopeTestPosition{X: 2}, scopeTestIsland{ID: 2})
	unscoped := world.Spawn(scopeTestPosition{X: 3})

	if got := Query1In[scopeTestPosition](world.Scope(island1)); len(got) != 1 || got[0] != first {
		t.Fatalf("island 1 query = %v, want [%d]", got, first)
	}
	if got := Query1In[scopeTestPosition](world.Scope(island2)); len(got) != 1 || got[0] != second {
		t.Fatalf("island 2 query = %v, want [%d]", got, second)
	}
	if world.Scope(island1).Contains(unscoped) {
		t.Fatal("unscoped entity appeared in island scope")
	}
	if got := world.ScopeIDs("island"); len(got) != 2 || got[0] != island1 || got[1] != island2 {
		t.Fatalf("scope IDs = %v, want [%v %v]", got, island1, island2)
	}

	world.Set(first, scopeTestIsland{ID: 2})
	if world.Scope(island1).Contains(first) {
		t.Fatal("replaced scope component retained old membership")
	}
	if got := Query1In[scopeTestPosition](world.Scope(island2)); len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("island 2 query after move = %v, want [%d %d]", got, first, second)
	}

	world.Remove(first, "ecs.scopeTestIsland")
	if world.Scope(island2).Contains(first) {
		t.Fatal("removed scope component retained membership")
	}

	world.Despawn(second)
	if world.Scope(island2).Len() != 0 {
		t.Fatal("despawned entity retained scope membership")
	}
	if got := world.ScopeIDs("island"); len(got) != 0 {
		t.Fatalf("empty scope IDs = %v, want none", got)
	}
}

func TestScopeMembershipIsReferenceCountedAcrossComponents(t *testing.T) {
	world := NewWorld()
	island := ScopeID{Kind: "island", Value: 1}
	entity := world.Spawn(
		scopeTestIsland{ID: 1},
		scopeTestSettlement{IslandID: 1},
	)

	world.Remove(entity, "ecs.scopeTestIsland")
	if !world.Scope(island).Contains(entity) {
		t.Fatal("removing one provider removed another component's scope membership")
	}

	world.Remove(entity, "ecs.scopeTestSettlement")
	if world.Scope(island).Contains(entity) {
		t.Fatal("scope membership remained after removing every provider")
	}
}

func TestGetComponentInRejectsEntityFromAnotherScope(t *testing.T) {
	world := NewWorld()
	entity := world.Spawn(scopeTestPosition{X: 7}, scopeTestIsland{ID: 2})

	if _, ok := GetComponentIn[scopeTestPosition](world.Scope(ScopeID{Kind: "island", Value: 1}), entity); ok {
		t.Fatal("cross-scope component lookup succeeded")
	}
	position, ok := GetComponentIn[scopeTestPosition](world.Scope(ScopeID{Kind: "island", Value: 2}), entity)
	if !ok || position.X != 7 {
		t.Fatalf("same-scope lookup = %+v, %v; want X=7", position, ok)
	}
}
