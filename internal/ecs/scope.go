package ecs

import (
	"reflect"
	"sort"
)

// ScopeID identifies one logical partition inside a World. Kind namespaces the
// numeric value so unrelated systems can use scopes without collisions.
type ScopeID struct {
	Kind  string
	Value int
}

// ScopeProvider is implemented by components that assign their entity to one
// or more logical world partitions.
type ScopeProvider interface {
	ECSScopes() []ScopeID
}

// Scope is a read view over entities assigned to one partition.
type Scope struct {
	world *World
	id    ScopeID
}

// Scope returns a read view for id. The view remains valid while the World
// exists; membership follows component mutations automatically.
func (w *World) Scope(id ScopeID) Scope {
	return Scope{world: w, id: id}
}

// ScopeIDs returns active scopes of kind in stable value order.
func (w *World) ScopeIDs(kind string) []ScopeID {
	w.mu.RLock()
	ids := make([]ScopeID, 0)
	for id := range w.scopes {
		if id.Kind == kind {
			ids = append(ids, id)
		}
	}
	w.mu.RUnlock()
	sort.Slice(ids, func(i, j int) bool {
		if ids[i].Value == ids[j].Value {
			return ids[i].Kind < ids[j].Kind
		}
		return ids[i].Value < ids[j].Value
	})
	return ids
}

func (s Scope) ID() ScopeID {
	return s.id
}

func (s Scope) Contains(id EntityID) bool {
	if s.world == nil {
		return false
	}
	s.world.mu.RLock()
	defer s.world.mu.RUnlock()
	return s.world.scopes[s.id][id]
}

func (s Scope) Len() int {
	if s.world == nil {
		return 0
	}
	s.world.mu.RLock()
	defer s.world.mu.RUnlock()
	return len(s.world.scopes[s.id])
}

func (s Scope) AllEntities() []EntityID {
	if s.world == nil {
		return nil
	}
	s.world.mu.RLock()
	ids := make([]EntityID, 0, len(s.world.scopes[s.id]))
	for id := range s.world.scopes[s.id] {
		ids = append(ids, id)
	}
	s.world.mu.RUnlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (s Scope) Query(typeNames ...string) []EntityID {
	result := s.QueryUnsorted(typeNames...)
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func (s Scope) QueryUnsorted(typeNames ...string) []EntityID {
	if s.world == nil || len(typeNames) == 0 {
		return nil
	}
	s.world.mu.RLock()
	defer s.world.mu.RUnlock()

	types := make([]reflect.Type, 0, len(typeNames))
	for _, name := range typeNames {
		componentType, ok := s.world.typeByName[name]
		if !ok {
			return nil
		}
		types = append(types, componentType)
	}
	return s.world.queryTypesInLocked(s.id, types...)
}

func (w *World) queryTypesIn(scope ScopeID, types ...reflect.Type) []EntityID {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.queryTypesInLocked(scope, types...)
}

func (w *World) queryTypesInLocked(scope ScopeID, types ...reflect.Type) []EntityID {
	scopeSet := w.scopes[scope]
	if len(scopeSet) == 0 || len(types) == 0 {
		return nil
	}
	sets := make([]map[EntityID]bool, 0, len(types)+1)
	sets = append(sets, scopeSet)
	for _, componentType := range types {
		set := w.byType[componentType]
		if len(set) == 0 {
			return nil
		}
		sets = append(sets, set)
	}
	return intersectEntitySets(sets)
}

func componentScopes(component any) []ScopeID {
	provider, ok := component.(ScopeProvider)
	if !ok {
		return nil
	}
	return provider.ECSScopes()
}

// addComponentScopesLocked adds memberships contributed by component.
// The caller must hold the World write lock.
func (w *World) addComponentScopesLocked(id EntityID, component any) {
	for _, scope := range componentScopes(component) {
		if scope.Kind == "" {
			continue
		}
		counts := w.entityScopes[id]
		if counts == nil {
			counts = make(map[ScopeID]int)
			w.entityScopes[id] = counts
		}
		counts[scope]++
		if counts[scope] > 1 {
			continue
		}
		entities := w.scopes[scope]
		if entities == nil {
			entities = make(map[EntityID]bool)
			w.scopes[scope] = entities
		}
		entities[id] = true
	}
}

// removeComponentScopesLocked removes memberships contributed by component.
// The caller must hold the World write lock.
func (w *World) removeComponentScopesLocked(id EntityID, component any) {
	counts := w.entityScopes[id]
	for _, scope := range componentScopes(component) {
		if counts[scope] <= 1 {
			delete(counts, scope)
			delete(w.scopes[scope], id)
			if len(w.scopes[scope]) == 0 {
				delete(w.scopes, scope)
			}
			continue
		}
		counts[scope]--
	}
	if len(counts) == 0 {
		delete(w.entityScopes, id)
	}
}

// removeEntityScopesLocked removes every scope membership for id.
// The caller must hold the World write lock.
func (w *World) removeEntityScopesLocked(id EntityID) {
	for scope := range w.entityScopes[id] {
		delete(w.scopes[scope], id)
		if len(w.scopes[scope]) == 0 {
			delete(w.scopes, scope)
		}
	}
	delete(w.entityScopes, id)
}
