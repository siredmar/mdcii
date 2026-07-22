package logistics

import "github.com/siredmar/mdcii-engine/internal/game"

type System struct{}

func New() *System { return &System{} }

func (*System) Initialize(state *game.GameState) {
	state.RebuildRoadIndex()
	state.RebuildBuildingRequirements()
}

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	state.UpdateCarts(deltaSeconds)
}

var _ game.System = (*System)(nil)
var _ game.Initializer = (*System)(nil)
