package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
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

func TestShipHarborTransfersMirrorIslandResources(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	shipID := gs.World.Spawn(StorageComp{
		Wares:    map[core.WareType]float64{core.Wood: 40},
		Capacity: 100,
	})
	harborID := gs.World.Spawn(
		IslandComp{IslandID: 1},
		StorageComp{Wares: map[core.WareType]float64{}, Capacity: 50},
	)
	gs.AddIslandCapacityProvider(1)

	gs.TransferWaresToHarbor(shipID, harborID, core.Wood, 30)

	islandRes, _, ok := gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources")
	}
	if got := islandRes.Wares["Wood"]; got != 30 {
		t.Fatalf("island wood after unload = %.0f, want 30", got)
	}
	shipStore, ok := ecs.GetComponent[StorageComp](gs.World, shipID)
	if !ok {
		t.Fatal("missing ship storage")
	}
	if got := shipStore.Wares[core.Wood]; got != 10 {
		t.Fatalf("ship wood after unload = %.0f, want 10", got)
	}

	gs.TransferWaresFromHarbor(shipID, harborID, core.Wood, 20)

	islandRes, _, ok = gs.IslandResources(1)
	if !ok {
		t.Fatal("missing island resources after load")
	}
	if got := islandRes.Wares["Wood"]; got != 10 {
		t.Fatalf("island wood after loading ship = %.0f, want 10", got)
	}
	shipStore, ok = ecs.GetComponent[StorageComp](gs.World, shipID)
	if !ok {
		t.Fatal("missing ship storage after load")
	}
	if got := shipStore.Wares[core.Wood]; got != 30 {
		t.Fatalf("ship wood after load = %.0f, want 30", got)
	}
}

func TestTransferWaresDoesNotDiscardWhenDestinationFull(t *testing.T) {
	src := &StorageComp{Wares: map[core.WareType]float64{core.Wood: 10}}
	dst := &StorageComp{Wares: map[core.WareType]float64{core.Wood: 50}, Capacity: 50}

	moved := transferWares(src, dst, core.Wood, 10)

	if moved != 0 {
		t.Fatalf("moved = %.0f, want 0", moved)
	}
	if src.Wares[core.Wood] != 10 || dst.Wares[core.Wood] != 50 {
		t.Fatalf("wares changed despite full destination: src=%v dst=%v", src.Wares, dst.Wares)
	}
}
