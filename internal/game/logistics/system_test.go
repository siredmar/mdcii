package logistics

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

func TestSystemInitializeRebuildsRoadState(t *testing.T) {
	state := game.NewGameStateWithOptions(grassMap(8, 8), game.GameStateOptions{})
	buildingID := state.World.Spawn(
		game.PositionComp{X: 3, Y: 2},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	state.World.Spawn(
		game.PositionComp{X: 2, Y: 2},
		game.RoadComp{},
	)

	New().Initialize(state)

	if !state.HasRoad(2, 2) {
		t.Fatal("road spawned outside PlaceRoad was not indexed")
	}
	if !state.IsBuildingRoadConnected(buildingID) {
		t.Fatal("building should be physically adjacent to rebuilt road")
	}
	if _, legacy := ecs.GetComponent[game.RoadConnectionComp](state.World, buildingID); legacy {
		t.Fatal("initializer retained legacy RoadConnectionComp")
	}
}

func TestSystemClaimsTargetsInSortedCartOrder(t *testing.T) {
	state := game.NewGameStateWithOptions(grassMap(20, 12), game.GameStateOptions{})
	state.DebugInfiniteResources = false

	harborID := state.PlaceBuildingRotated(core.Harbor, 1, 4, 0)
	if harborID == 0 {
		t.Fatal("failed to place harbor")
	}
	producerID := state.World.Spawn(
		game.PositionComp{X: 8, Y: 5},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: 1},
		game.BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		game.OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	for x := 1; x <= 8; x++ {
		state.PlaceRoad(x, 5)
	}
	state.RefreshRoadConnections()

	New().Update(state, 0.01)

	var hubCarts []ecs.EntityID
	for _, id := range ecs.Query1[game.CartComp](state.World) {
		cart, ok := ecs.GetComponent[game.CartComp](state.World, id)
		if ok && cart.Kind == game.CartHub && cart.OwnerID == harborID {
			hubCarts = append(hubCarts, id)
		}
	}
	if len(hubCarts) != 2 {
		t.Fatalf("hub cart count = %d, want 2", len(hubCarts))
	}

	first, _ := ecs.GetComponent[game.CartComp](state.World, hubCarts[0])
	second, _ := ecs.GetComponent[game.CartComp](state.World, hubCarts[1])
	if first.State != game.CartGoingToProducer || first.TargetID != producerID {
		t.Fatalf("first cart = %+v, want assigned to producer %d", first, producerID)
	}
	if second.State != game.CartIdle || second.TargetID != 0 {
		t.Fatalf("second cart = %+v, want idle after first cart claimed sole target", second)
	}
}

func TestSystemPreparesAndAdvancesProducerCollector(t *testing.T) {
	state := game.NewGameStateWithOptions(grassMap(16, 8), game.GameStateOptions{})
	state.DebugInfiniteResources = false

	ownerID := state.World.Spawn(
		game.PositionComp{X: 2, Y: 3},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: 1},
		game.BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 20},
		game.OriginalProductionComp{
			Produces: "Cloth",
			Inputs:   map[string]float64{"Wool": 1},
			Radius:   20,
		},
	)
	sourceID := state.World.Spawn(
		game.PositionComp{X: 8, Y: 3},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.IslandComp{IslandID: 1},
		game.BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{"Wool": 5}, Capacity: 20},
		game.OriginalProductionComp{Produces: "Wool"},
	)
	for x := 2; x <= 8; x++ {
		state.PlaceRoad(x, 4)
	}
	state.RefreshRoadConnections()

	New().Update(state, 0)

	var collector *game.CartComp
	for _, id := range ecs.Query1[game.CartComp](state.World) {
		cart, ok := ecs.GetComponent[game.CartComp](state.World, id)
		if ok && cart.Kind == game.CartProducerCollector && cart.OwnerID == ownerID {
			collector = cart
			break
		}
	}
	if collector == nil {
		t.Fatal("producer collector was not created during cart preparation")
	}
	if collector.State != game.CartFetchingInput || collector.TargetID != sourceID {
		t.Fatalf("collector = %+v, want fetching from source %d", collector, sourceID)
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
