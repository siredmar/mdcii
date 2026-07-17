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
