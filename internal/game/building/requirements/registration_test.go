package requirements

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
)

func TestRegistrationIndexKeepsOverlappingProviderCounts(t *testing.T) {
	index := NewRegistrationIndex()
	const (
		providerA ecs.EntityID = 1
		providerB ecs.EntityID = 2
		target    ecs.EntityID = 3
	)
	registration := Registration{InRange: true, Satisfied: true}
	index.Set(providerA, target, ServiceWorship, registration)
	index.Set(providerB, target, ServiceWorship, registration)

	if got := index.Counts(target, ServiceWorship); got != (ProviderCounts{InRange: 2, Satisfied: 2}) {
		t.Fatalf("counts with overlapping providers = %+v", got)
	}
	index.RemoveProvider(providerA)
	if got := index.Counts(target, ServiceWorship); got != (ProviderCounts{InRange: 1, Satisfied: 1}) {
		t.Fatalf("counts after first provider removal = %+v", got)
	}
	if !index.ProviderCanServe(providerB, target, ServiceWorship) {
		t.Fatal("remaining provider lost its registration")
	}
	index.RemoveProvider(providerB)
	if got := index.Counts(target, ServiceWorship); got != (ProviderCounts{}) {
		t.Fatalf("counts after all providers removed = %+v", got)
	}
}

func TestRegistrationIndexUpdatesReachabilityWithoutChangingRange(t *testing.T) {
	index := NewRegistrationIndex()
	const (
		provider ecs.EntityID = 1
		target   ecs.EntityID = 2
	)
	index.Set(provider, target, ServiceFireProtection, Registration{InRange: true})
	index.Set(provider, target, ServiceFireProtection, Registration{InRange: true, Reachable: true, Satisfied: true})

	if got := index.Counts(target, ServiceFireProtection); got != (ProviderCounts{InRange: 1, Reachable: 1, Satisfied: 1}) {
		t.Fatalf("updated counts = %+v", got)
	}
}
