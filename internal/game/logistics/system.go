package logistics

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
)

type System struct{}

func New() *System { return &System{} }

func (*System) Initialize(state *game.GameState) {
	state.RebuildRoadIndex()
	state.RefreshRoadConnections()
}

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	state.PrepareCartUpdates()
	cartIDs := ecs.Query1[game.CartComp](state.World)
	claimedTargets := make(map[ecs.EntityID]bool)
	for _, id := range cartIDs {
		cart, ok := ecs.GetComponent[game.CartComp](state.World, id)
		if !ok || cart.State == game.CartIdle || cart.TargetID == 0 {
			continue
		}
		claimedTargets[cart.TargetID] = true
	}

	for _, id := range cartIDs {
		if targetID, active := state.UpdateCart(id, deltaSeconds, claimedTargets); active {
			claimedTargets[targetID] = true
		}
	}
}

var _ game.System = (*System)(nil)
var _ game.Initializer = (*System)(nil)
