package ecs

import (
	"reflect"
	"sort"
)

func componentType[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

func sorted(ids []EntityID) []EntityID {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// Query1 returns entity IDs that have component A in stable ID order.
func Query1[A any](world *World) []EntityID {
	return sorted(Query1Unsorted[A](world))
}

// Query2 returns entity IDs that have components A and B in stable ID order.
func Query2[A, B any](world *World) []EntityID {
	return sorted(Query2Unsorted[A, B](world))
}

// Query3 returns entity IDs that have components A, B, and C in stable ID order.
func Query3[A, B, C any](world *World) []EntityID {
	return sorted(Query3Unsorted[A, B, C](world))
}

// Query1Unsorted returns entity IDs that have component A without sorting.
func Query1Unsorted[A any](world *World) []EntityID {
	return world.queryTypes(componentType[A]())
}

// Query2Unsorted returns entity IDs that have components A and B without sorting.
func Query2Unsorted[A, B any](world *World) []EntityID {
	return world.queryTypes(componentType[A](), componentType[B]())
}

// Query3Unsorted returns entity IDs that have components A, B, and C without sorting.
func Query3Unsorted[A, B, C any](world *World) []EntityID {
	return world.queryTypes(componentType[A](), componentType[B](), componentType[C]())
}

// Query1In returns scoped entity IDs that have component A in stable ID order.
func Query1In[A any](scope Scope) []EntityID {
	return sorted(Query1UnsortedIn[A](scope))
}

// Query2In returns scoped entity IDs that have components A and B in stable ID
// order.
func Query2In[A, B any](scope Scope) []EntityID {
	return sorted(Query2UnsortedIn[A, B](scope))
}

// Query3In returns scoped entity IDs that have components A, B, and C in stable
// ID order.
func Query3In[A, B, C any](scope Scope) []EntityID {
	return sorted(Query3UnsortedIn[A, B, C](scope))
}

func Query1UnsortedIn[A any](scope Scope) []EntityID {
	if scope.world == nil {
		return nil
	}
	return scope.world.queryTypesIn(scope.id, componentType[A]())
}

func Query2UnsortedIn[A, B any](scope Scope) []EntityID {
	if scope.world == nil {
		return nil
	}
	return scope.world.queryTypesIn(scope.id, componentType[A](), componentType[B]())
}

func Query3UnsortedIn[A, B, C any](scope Scope) []EntityID {
	if scope.world == nil {
		return nil
	}
	return scope.world.queryTypesIn(scope.id, componentType[A](), componentType[B](), componentType[C]())
}

// GetComponentIn returns a component only when id belongs to scope.
func GetComponentIn[T any](scope Scope, id EntityID) (*T, bool) {
	if scope.world == nil {
		return nil, false
	}
	scope.world.mu.RLock()
	defer scope.world.mu.RUnlock()
	if !scope.world.scopes[scope.id][id] {
		return nil, false
	}
	comps, ok := scope.world.entities[id]
	if !ok {
		return nil, false
	}
	componentType := componentType[T]()
	value, ok := comps[componentType]
	if !ok {
		return nil, false
	}
	typed := value.(T)
	return &typed, true
}
