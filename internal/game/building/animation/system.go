package animation

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
)

const defaultFrameDuration = 0.085

type timer struct {
	elapsed  float64
	duration float64
}

// System advances building visuals marked for continuous animation. Timer
// state belongs to this concrete system rather than the shared GameState.
type System struct {
	timers map[ecs.EntityID]timer
}

func New() *System {
	return &System{timers: make(map[ecs.EntityID]timer)}
}

func (s *System) Update(state *game.GameState, deltaSeconds float64) {
	if s.timers == nil {
		s.timers = make(map[ecs.EntityID]timer)
	}

	active := ecs.Query2Unsorted[game.BuildingAnimationComp, game.BuildingVisualComp](state.World)
	seen := make(map[ecs.EntityID]struct{}, len(active))
	for _, id := range active {
		visual, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			continue
		}
		seen[id] = struct{}{}

		duration := visual.AnimationFrameDuration
		if duration <= 0 {
			duration = defaultFrameDuration
		}
		current := s.timers[id]
		current.duration = duration
		current.elapsed += deltaSeconds
		if current.elapsed >= current.duration {
			advance := int(current.elapsed / current.duration)
			current.elapsed -= float64(advance) * current.duration
			visual.AnimationFrame += advance
			ecs.SetComponent(state.World, id, *visual)
		}
		s.timers[id] = current
	}

	for id := range s.timers {
		if _, ok := seen[id]; !ok {
			delete(s.timers, id)
		}
	}
}

var _ game.System = (*System)(nil)
