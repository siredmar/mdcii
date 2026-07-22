package requirements

import "fmt"

// Service identifies a building service. Values are append-only because sets
// may appear in native saves even though their derived state is rebuilt.
type Service uint8

const (
	ServiceGoodsTransport Service = iota
	ServiceFireProtection
	ServiceWorship
	ServiceBathhouse
	ServiceSchool
	ServiceDoctor
)

var serviceNames = map[Service]string{
	ServiceGoodsTransport: "goods-transport",
	ServiceFireProtection: "fire-protection",
	ServiceWorship:        "worship",
	ServiceBathhouse:      "bathhouse",
	ServiceSchool:         "school",
	ServiceDoctor:         "doctor",
}

func (s Service) String() string {
	if name, ok := serviceNames[s]; ok {
		return name
	}
	return fmt.Sprintf("service-%d", s)
}

// ServiceSet is a typed set of services.
type ServiceSet uint64

func SetOf(services ...Service) ServiceSet {
	var set ServiceSet
	for _, service := range services {
		set.Add(service)
	}
	return set
}

func (s ServiceSet) Has(service Service) bool {
	return service < 64 && s&(1<<service) != 0
}

func (s *ServiceSet) Add(service Service) {
	if service < 64 {
		*s |= 1 << service
	}
}

func (s *ServiceSet) Remove(service Service) {
	if service < 64 {
		*s &^= 1 << service
	}
}

func (s ServiceSet) Services() []Service {
	services := make([]Service, 0)
	for service := Service(0); service < 64; service++ {
		if s.Has(service) {
			services = append(services, service)
		}
	}
	return services
}
