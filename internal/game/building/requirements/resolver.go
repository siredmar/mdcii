package requirements

import "github.com/siredmar/mdcii-engine/internal/ecs"

type Result struct {
	InRange   bool
	Reachable bool
	Satisfied bool
	Providers []ecs.EntityID
}

type Resolver interface {
	Evaluate(target ecs.EntityID, service Service) Result
	ProviderCanServe(provider, target ecs.EntityID, service Service) bool
}
