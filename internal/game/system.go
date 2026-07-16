package game

// System advances one simulation concern. Concrete systems live below game and
// are injected by the application so the parent never imports its children.
type System interface {
	Update(state *GameState, deltaSeconds float64)
}

// Initializer rebuilds derived state after construction, loading, or import.
type Initializer interface {
	Initialize(state *GameState)
}

type Schedule struct {
	systems []System
}

func NewSchedule(systems ...System) *Schedule {
	return &Schedule{systems: append([]System(nil), systems...)}
}

func (s *Schedule) Initialize(state *GameState) {
	for _, system := range s.systems {
		if initializer, ok := system.(Initializer); ok {
			initializer.Initialize(state)
		}
	}
}

func (s *Schedule) Update(state *GameState, deltaSeconds float64) {
	for _, system := range s.systems {
		system.Update(state, deltaSeconds)
	}
}
