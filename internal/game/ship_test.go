package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

func TestEnsureStartingShipCreatesOneNearCenterWater(t *testing.T) {
	m := testMap(9, 9, mapgen.TileWater)
	m.SetTile(4, 4, mapgen.TileGrass)
	gs := NewGameState(m)

	id := gs.EnsureStartingShip()
	if id == 0 {
		t.Fatal("missing starter ship")
	}
	if countShips(gs) != 1 {
		t.Fatalf("ship count = %d, want 1", countShips(gs))
	}

	x, y := FindStartingWater(m)
	if !m.IsWater(x, y) {
		t.Fatalf("starting tile = %d,%d, want water", x, y)
	}
	if got, ok := gs.GetShipAtTile(x, y); !ok || got != id {
		t.Fatalf("ship at starting tile = %d,%v, want %d,true", got, ok, id)
	}

	if got := gs.EnsureStartingShip(); got != id {
		t.Fatalf("second ensure returned %d, want existing ship %d", got, id)
	}
	if countShips(gs) != 1 {
		t.Fatalf("ship count after second ensure = %d, want 1", countShips(gs))
	}
}

func countShips(gs *GameState) int {
	return len(gs.World.Query("game.ShipComp", "game.WorldPosComp"))
}
