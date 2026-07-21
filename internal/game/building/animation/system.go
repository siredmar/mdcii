package animation

import "github.com/siredmar/mdcii-engine/internal/game"

// System advances the small set of catalog-derived global animation timers.
// Individual phases live in BuildingAnimationComp and frames are resolved only
// for visible buildings by the renderer.
type System struct{}

func New() *System {
	return &System{}
}

func (s *System) Update(state *game.GameState, deltaSeconds float64) {
	state.AdvanceAnimationTimers(deltaSeconds)
}

// FrameAt resolves a continuously animated visual against its global timer.
func FrameAt(timerTick uint64, visual game.BuildingVisualComp, animation game.BuildingAnimationComp) int {
	if timerTick <= animation.StartedTick {
		return visual.AnimationFrame
	}
	return visual.AnimationFrame + int(timerTick-animation.StartedTick)
}

var _ game.System = (*System)(nil)
