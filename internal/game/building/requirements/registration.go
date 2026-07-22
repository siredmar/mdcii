package requirements

import "github.com/siredmar/mdcii-engine/internal/ecs"

type Registration struct {
	InRange   bool
	Reachable bool
	Satisfied bool
}

type ProviderCounts struct {
	InRange   int
	Reachable int
	Satisfied int
}

type Entry struct {
	Provider     ecs.EntityID
	Target       ecs.EntityID
	Service      Service
	Registration Registration
}

type Change struct {
	Target  ecs.EntityID
	Service Service
}

// RegistrationIndex stores the provider-target relation in both directions.
type RegistrationIndex struct {
	byProvider map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration
	byTarget   map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration
	counts     map[ecs.EntityID]map[Service]ProviderCounts
}

func NewRegistrationIndex() *RegistrationIndex {
	return &RegistrationIndex{
		byProvider: make(map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration),
		byTarget:   make(map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration),
		counts:     make(map[ecs.EntityID]map[Service]ProviderCounts),
	}
}

func (i *RegistrationIndex) Set(provider, target ecs.EntityID, service Service, registration Registration) bool {
	if i == nil || provider == 0 || target == 0 || provider == target {
		return false
	}
	old, existed := i.registration(provider, target, service)
	if existed && old == registration {
		return false
	}
	if existed {
		i.adjust(target, service, old, -1)
	}
	ensureRegistrationMap(i.byProvider, provider, service)[target] = registration
	ensureRegistrationMap(i.byTarget, target, service)[provider] = registration
	if !existed || old != registration {
		i.adjust(target, service, registration, 1)
	}
	return true
}

func (i *RegistrationIndex) RemoveProvider(provider ecs.EntityID) []Change {
	if i == nil {
		return nil
	}
	services := i.byProvider[provider]
	changes := make([]Change, 0)
	for service, targets := range services {
		for target, registration := range targets {
			delete(i.byTarget[target][service], provider)
			i.cleanupTargetMaps(target, service)
			i.adjust(target, service, registration, -1)
			changes = append(changes, Change{Target: target, Service: service})
		}
	}
	delete(i.byProvider, provider)
	return changes
}

func (i *RegistrationIndex) Remove(provider, target ecs.EntityID, service Service) bool {
	if i == nil {
		return false
	}
	registration, ok := i.registration(provider, target, service)
	if !ok {
		return false
	}
	delete(i.byProvider[provider][service], target)
	i.cleanupProviderMaps(provider, service)
	delete(i.byTarget[target][service], provider)
	i.cleanupTargetMaps(target, service)
	i.adjust(target, service, registration, -1)
	return true
}

func (i *RegistrationIndex) RemoveTarget(target ecs.EntityID) []Change {
	if i == nil {
		return nil
	}
	services := i.byTarget[target]
	changes := make([]Change, 0)
	for service, providers := range services {
		for provider := range providers {
			delete(i.byProvider[provider][service], target)
			i.cleanupProviderMaps(provider, service)
			changes = append(changes, Change{Target: target, Service: service})
		}
	}
	delete(i.byTarget, target)
	delete(i.counts, target)
	return changes
}

func (i *RegistrationIndex) Counts(target ecs.EntityID, service Service) ProviderCounts {
	if i == nil {
		return ProviderCounts{}
	}
	return i.counts[target][service]
}

func (i *RegistrationIndex) Entries() []Entry {
	if i == nil {
		return nil
	}
	entries := make([]Entry, 0)
	for provider, services := range i.byProvider {
		for service, targets := range services {
			for target, registration := range targets {
				entries = append(entries, Entry{Provider: provider, Target: target, Service: service, Registration: registration})
			}
		}
	}
	return entries
}

func (i *RegistrationIndex) Providers(target ecs.EntityID, service Service, satisfiedOnly bool) []ecs.EntityID {
	if i == nil {
		return nil
	}
	providers := make([]ecs.EntityID, 0)
	for provider, registration := range i.byTarget[target][service] {
		if !satisfiedOnly || registration.Satisfied {
			providers = append(providers, provider)
		}
	}
	return providers
}

func (i *RegistrationIndex) ProviderCanServe(provider, target ecs.EntityID, service Service) bool {
	registration, ok := i.registration(provider, target, service)
	return ok && registration.Satisfied
}

func (i *RegistrationIndex) registration(provider, target ecs.EntityID, service Service) (Registration, bool) {
	services, ok := i.byProvider[provider]
	if !ok {
		return Registration{}, false
	}
	targets, ok := services[service]
	if !ok {
		return Registration{}, false
	}
	registration, ok := targets[target]
	return registration, ok
}

func (i *RegistrationIndex) adjust(target ecs.EntityID, service Service, registration Registration, delta int) {
	services := i.counts[target]
	if services == nil {
		services = make(map[Service]ProviderCounts)
		i.counts[target] = services
	}
	counts := services[service]
	if registration.InRange {
		counts.InRange += delta
	}
	if registration.Reachable {
		counts.Reachable += delta
	}
	if registration.Satisfied {
		counts.Satisfied += delta
	}
	if counts == (ProviderCounts{}) {
		delete(services, service)
		if len(services) == 0 {
			delete(i.counts, target)
		}
		return
	}
	services[service] = counts
}

func (i *RegistrationIndex) cleanupTargetMaps(target ecs.EntityID, service Service) {
	if len(i.byTarget[target][service]) == 0 {
		delete(i.byTarget[target], service)
	}
	if len(i.byTarget[target]) == 0 {
		delete(i.byTarget, target)
	}
}

func (i *RegistrationIndex) cleanupProviderMaps(provider ecs.EntityID, service Service) {
	if len(i.byProvider[provider][service]) == 0 {
		delete(i.byProvider[provider], service)
	}
	if len(i.byProvider[provider]) == 0 {
		delete(i.byProvider, provider)
	}
}

func ensureRegistrationMap(index map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration, owner ecs.EntityID, service Service) map[ecs.EntityID]Registration {
	services := index[owner]
	if services == nil {
		services = make(map[Service]map[ecs.EntityID]Registration)
		index[owner] = services
	}
	entities := services[service]
	if entities == nil {
		entities = make(map[ecs.EntityID]Registration)
		services[service] = entities
	}
	return entities
}
