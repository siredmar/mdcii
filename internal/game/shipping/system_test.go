package shipping

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/world"
)

func TestSystemMovesShipToTarget(t *testing.T) {
	state := game.NewGameState(&world.Map{
		Width:  1,
		Height: 1,
		Tiles:  [][]world.TileType{{world.TileWater}},
	})
	id := state.World.Spawn(
		game.ShipComp{Speed: 5, TargetX: 3, TargetY: 4, Moving: true},
		game.WorldPosComp{},
	)

	New().Update(state, 1)

	position, ok := ecs.GetComponent[game.WorldPosComp](state.World, id)
	if !ok || position.X != 3 || position.Y != 4 {
		t.Fatalf("position = %#v, %v; want (3,4), true", position, ok)
	}
	ship, ok := ecs.GetComponent[game.ShipComp](state.World, id)
	if !ok || ship.Moving {
		t.Fatalf("ship = %#v, %v; want stopped, true", ship, ok)
	}
}
