package production

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

func TestSystemOrchestratesProducerQueriesAndFieldPhases(t *testing.T) {
	state := game.NewGameStateWithOptions(grassMap(8, 8), game.GameStateOptions{})
	legacyID := state.World.Spawn(game.ProducerComp{Rate: 2, MaxStock: 10})
	originalID := state.World.Spawn(
		game.OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 1},
		game.BuildingResourceComp{Capacity: 10},
	)
	fieldID := state.World.Spawn(
		game.FieldComp{State: game.FieldInitial, MaxStage: 2, GrowthDuration: 1},
		game.BuildingVisualComp{},
		game.IslandComp{IslandID: 1},
	)

	New().Update(state, 1)

	legacy, ok := ecs.GetComponent[game.ProducerComp](state.World, legacyID)
	if !ok || legacy.Stock != 2 {
		t.Fatalf("legacy producer = %+v ok=%v, want stock 2", legacy, ok)
	}
	resources, ok := ecs.GetComponent[game.BuildingResourceComp](state.World, originalID)
	if !ok || resources.Outbox["Wood"] != 1 {
		t.Fatalf("original producer resources = %+v ok=%v, want one Wood", resources, ok)
	}
	field, ok := ecs.GetComponent[game.FieldComp](state.World, fieldID)
	if !ok || field.Stage != 1 || field.State != game.FieldGrowing {
		t.Fatalf("field = %+v ok=%v, want growing stage 1", field, ok)
	}
}

func TestSystemIndexesForestTreesSpawnedDuringFieldPreparation(t *testing.T) {
	gameMap := grassMap(8, 8)
	gameMap.SetTile(4, 4, world.TileForest)
	state := game.NewGameStateWithOptions(gameMap, game.GameStateOptions{})
	state.World.Spawn(
		game.PositionComp{X: 2, Y: 2},
		game.BuildingComp{Type: core.Woodcutter, Width: 1, Height: 1, Built: true},
		game.BuildRangeComp{Range: 4, CenterX: 2, CenterY: 2},
	)

	New().Update(state, 0)

	treeID, ok := state.GetBuildingAtTile(4, 4)
	if !ok {
		t.Fatal("forest tree was not added to building occupancy")
	}
	building, ok := ecs.GetComponent[game.BuildingComp](state.World, treeID)
	if !ok || building.Type != core.Tree {
		t.Fatalf("forest occupant = %+v ok=%v, want tree", building, ok)
	}
}

func grassMap(width, height int) *world.GameMap {
	gameMap := &world.GameMap{Width: width, Height: height, Tiles: make([][]world.TileType, height)}
	for y := range gameMap.Tiles {
		gameMap.Tiles[y] = make([]world.TileType, width)
		for x := range gameMap.Tiles[y] {
			gameMap.Tiles[y][x] = world.TileGrass
		}
	}
	return gameMap
}
