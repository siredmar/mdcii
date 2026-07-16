package animation

import "github.com/siredmar/mdcii-engine/internal/game"

type System struct{}

func New() *System { return &System{} }

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	state.UpdateBuildingAnimations(deltaSeconds)
}

var _ game.System = (*System)(nil)
