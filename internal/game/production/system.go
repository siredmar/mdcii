package production

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
)

type System struct{}

func New() *System { return &System{} }

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	for _, id := range ecs.Query1Unsorted[game.ProducerComp](state.World) {
		state.UpdateLegacyProducer(id, deltaSeconds)
	}
	for _, id := range ecs.Query2Unsorted[game.OriginalProductionComp, game.BuildingResourceComp](state.World) {
		state.UpdateOriginalProducer(id, deltaSeconds)
	}

	state.PrepareFields()
	state.AdvanceFieldGrowth(deltaSeconds)
	state.DispatchFieldWorkers()
	state.AdvanceFieldWorkers(deltaSeconds)
}

var _ game.System = (*System)(nil)
