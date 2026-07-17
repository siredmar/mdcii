package shipping

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/game/movement"
)

type System struct{}

func New() *System { return &System{} }

func (*System) Update(state *game.GameState, deltaSeconds float64) {
	ids := ecs.Query2[game.ShipComp, game.WorldPosComp](state.World)
	for _, id := range ids {
		ship, ok := ecs.GetComponent[game.ShipComp](state.World, id)
		if !ok || !ship.Moving {
			continue
		}

		position, ok := ecs.GetComponent[game.WorldPosComp](state.World, id)
		if !ok {
			continue
		}

		step := ship.Speed * deltaSeconds
		if distance := math.Hypot(ship.TargetX-position.X, ship.TargetY-position.Y); distance < 1 {
			step = distance
		}
		next, arrived := movement.AdvanceToward(
			movement.Point{X: position.X, Y: position.Y},
			movement.Point{X: ship.TargetX, Y: ship.TargetY},
			step,
		)
		position.X = next.X
		position.Y = next.Y
		if arrived {
			ship.Moving = false
		}

		ecs.SetComponent(state.World, id, *position)
		ecs.SetComponent(state.World, id, *ship)
	}
}

var _ game.System = (*System)(nil)
