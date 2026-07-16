package shipping

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
)

type System struct{}

func New() *System { return &System{} }

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	ids := state.World.Query("game.ShipComp", "game.WorldPosComp")
	for _, id := range ids {
		ship, ok := ecs.GetComponent[game.ShipComp](state.World, id)
		if !ok || !ship.Moving {
			continue
		}

		position, ok := ecs.GetComponent[game.WorldPosComp](state.World, id)
		if !ok {
			continue
		}

		deltaX := ship.TargetX - position.X
		deltaY := ship.TargetY - position.Y
		distance := math.Sqrt(deltaX*deltaX + deltaY*deltaY)
		movement := ship.Speed * deltaSeconds

		if distance < 1 || movement >= distance {
			position.X = ship.TargetX
			position.Y = ship.TargetY
			ship.Moving = false
		} else {
			position.X += deltaX / distance * movement
			position.Y += deltaY / distance * movement
		}

		ecs.SetComponent(state.World, id, *position)
		ecs.SetComponent(state.World, id, *ship)
	}
}

var _ game.System = (*System)(nil)
