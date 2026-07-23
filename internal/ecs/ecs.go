package ecs

import (
	"reflect"
	"sort"
	"sync"
)

// EntityID is a unique identifier for an entity.
type EntityID uint64

// World is a lightweight ECS container. Components are stored by their
// reflect type name (e.g. "game.PositionComp").
type World struct {
	mu       sync.RWMutex
	nextID   EntityID
	entities map[EntityID]map[reflect.Type]any
	byType   map[reflect.Type]map[EntityID]bool
	scopes   map[ScopeID]map[EntityID]bool
	// entityScopes reference-counts scope membership supplied by components.
	// Counts allow independent components to contribute the same scope.
	entityScopes map[EntityID]map[ScopeID]int
	// typeByName caches reflect.Type lookups by their reflect string name so
	// queries don't linearly scan byType on every call.
	typeByName map[string]reflect.Type
}

// NewWorld creates a new empty ECS world.
func NewWorld() *World {
	return &World{
		nextID:       1,
		entities:     make(map[EntityID]map[reflect.Type]any),
		byType:       make(map[reflect.Type]map[EntityID]bool),
		scopes:       make(map[ScopeID]map[EntityID]bool),
		entityScopes: make(map[EntityID]map[ScopeID]int),
		typeByName:   make(map[string]reflect.Type),
	}
}

// registerType ensures a byType index and name cache entry exist for t.
// Callers must hold the write lock.
func (w *World) registerType(t reflect.Type) map[EntityID]bool {
	set := w.byType[t]
	if set == nil {
		set = make(map[EntityID]bool)
		w.byType[t] = set
		w.typeByName[t.String()] = t
	}
	return set
}

// Spawn creates a new entity. Any components passed are attached using their
// reflected type as the key.
func (w *World) Spawn(components ...any) EntityID {
	w.mu.Lock()
	defer w.mu.Unlock()

	id := w.nextID
	w.nextID++
	comps := make(map[reflect.Type]any, len(components))
	w.entities[id] = comps

	for _, component := range components {
		comps[reflect.TypeOf(component)] = component
	}
	for componentType, component := range comps {
		w.registerType(componentType)[id] = true
		w.addComponentScopesLocked(id, component)
	}

	return id
}

// SpawnWith creates an entity with a specific ID (used for deserialization).
func (w *World) SpawnWith(id EntityID) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, exists := w.entities[id]; !exists {
		w.entities[id] = make(map[reflect.Type]any)
	}
	if id >= w.nextID {
		w.nextID = id + 1
	}
}

// Despawn removes an entity and all its components.
func (w *World) Despawn(id EntityID) {
	w.mu.Lock()
	defer w.mu.Unlock()

	comps, ok := w.entities[id]
	if !ok {
		return
	}
	for t := range comps {
		delete(w.byType[t], id)
	}
	w.removeEntityScopesLocked(id)
	delete(w.entities, id)
}

// Set attaches or replaces a component on an entity, keyed by reflected type.
func (w *World) Set(id EntityID, comp any) {
	w.mu.Lock()
	defer w.mu.Unlock()

	comps, ok := w.entities[id]
	if !ok {
		return
	}
	t := reflect.TypeOf(comp)
	if previous, exists := comps[t]; exists {
		w.removeComponentScopesLocked(id, previous)
	}
	comps[t] = comp
	w.registerType(t)[id] = true
	w.addComponentScopesLocked(id, comp)
}

// Remove detaches a component from an entity by reflected type name.
func (w *World) Remove(id EntityID, typeName string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	comps, ok := w.entities[id]
	if !ok {
		return
	}
	for t := range comps {
		if t.String() == typeName {
			w.removeComponentScopesLocked(id, comps[t])
			delete(comps, t)
			delete(w.byType[t], id)
			return
		}
	}
}

// Query returns all entity IDs that have ALL of the listed component types.
// Type names use reflect format, e.g. "game.PositionComp".
func (w *World) Query(typeNames ...string) []EntityID {
	result := w.QueryUnsorted(typeNames...)
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// QueryUnsorted returns all entity IDs that have ALL of the listed component
// types without sorting the result.
func (w *World) QueryUnsorted(typeNames ...string) []EntityID {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if len(typeNames) == 0 {
		return nil
	}

	// Resolve type names to their byType index sets via the name cache. If any
	// requested type is unknown, no entity can match.
	types := make([]reflect.Type, 0, len(typeNames))
	for _, name := range typeNames {
		t, ok := w.typeByName[name]
		if !ok {
			return nil // unknown type → no matches
		}
		types = append(types, t)
	}
	return w.queryTypesLocked(types...)
}

// queryTypes returns all entity IDs that have every supplied component type.
func (w *World) queryTypes(types ...reflect.Type) []EntityID {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.queryTypesLocked(types...)
}

// queryTypesLocked performs a typed query. Callers must hold the read lock.
func (w *World) queryTypesLocked(types ...reflect.Type) []EntityID {
	if len(types) == 0 {
		return nil
	}

	sets := make([]map[EntityID]bool, 0, len(types))
	for _, componentType := range types {
		set := w.byType[componentType]
		if len(set) == 0 {
			return nil
		}
		sets = append(sets, set)
	}
	return intersectEntitySets(sets)
}

func intersectEntitySets(sets []map[EntityID]bool) []EntityID {
	if len(sets) == 0 {
		return nil
	}
	smallest := 0
	for i := 1; i < len(sets); i++ {
		if len(sets[i]) < len(sets[smallest]) {
			smallest = i
		}
	}
	// Iterate the smallest set and keep entities present in every other set.
	// Membership is a single map lookup per set (no per-entity component map).
	result := make([]EntityID, 0, len(sets[smallest]))
	for id := range sets[smallest] {
		hasAll := true
		for i, set := range sets {
			if i == smallest {
				continue
			}
			if !set[id] {
				hasAll = false
				break
			}
		}
		if hasAll {
			result = append(result, id)
		}
	}
	return result
}

// Alive returns true if the entity exists.
func (w *World) Alive(id EntityID) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	_, ok := w.entities[id]
	return ok
}

// AllEntities returns a slice of all live entity IDs.
func (w *World) AllEntities() []EntityID {
	w.mu.RLock()
	defer w.mu.RUnlock()

	ids := make([]EntityID, 0, len(w.entities))
	for id := range w.entities {
		ids = append(ids, id)
	}
	return ids
}

// ComponentTypes returns the reflect.Type of every component on an entity.
func (w *World) ComponentTypes(id EntityID) []reflect.Type {
	w.mu.RLock()
	defer w.mu.RUnlock()

	comps, ok := w.entities[id]
	if !ok {
		return nil
	}
	types := make([]reflect.Type, 0, len(comps))
	for t := range comps {
		types = append(types, t)
	}
	return types
}

// Get retrieves a component by reflect.Type.
func (w *World) Get(id EntityID, t reflect.Type) any {
	w.mu.RLock()
	defer w.mu.RUnlock()

	comps, ok := w.entities[id]
	if !ok {
		return nil
	}
	return comps[t]
}

// ComponentTypeName returns the string name for a reflect.Type.
func ComponentTypeName(t reflect.Type) string {
	return t.String()
}

// --- Generic helpers ---

// GetComponent retrieves a typed component. Returns (nil, false) if
// the entity doesn't have the component.
func GetComponent[T any](w *World, id EntityID) (*T, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	comps, ok := w.entities[id]
	if !ok {
		return nil, false
	}
	var zero T
	t := reflect.TypeOf(zero)
	v, ok := comps[t]
	if !ok {
		return nil, false
	}
	typed := v.(T)
	return &typed, true
}

// SetComponent sets a typed component value.
func SetComponent[T any](w *World, id EntityID, comp T) {
	w.Set(id, comp)
}

// Each iterates over all entities that have component type T, calling fn
// with a pointer to the component. The pointer is valid only during the call.
func Each[T any](w *World, fn func(EntityID, *T)) {
	var zero T
	t := reflect.TypeOf(zero)

	w.mu.RLock()
	ids := make([]EntityID, 0, len(w.byType[t]))
	for id := range w.byType[t] {
		ids = append(ids, id)
	}
	w.mu.RUnlock()

	for _, id := range ids {
		w.mu.RLock()
		comps, ok := w.entities[id]
		if !ok {
			w.mu.RUnlock()
			continue
		}
		v, exists := comps[t]
		w.mu.RUnlock()
		if !exists {
			continue
		}
		typed := v.(T)
		fn(id, &typed)
		// Write back in case fn mutated the value.
		w.Set(id, typed)
	}
}
