package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements/condition"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestRebuildIslandOwnershipMigratesOwnedEntities(t *testing.T) {
	gs := newTestGameState(twoIslandTestMap())
	buildingID := gs.World.Spawn(
		PositionComp{X: 6, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	cartID := gs.World.Spawn(CartComp{OwnerID: buildingID})
	workerID := gs.World.Spawn(FieldWorkerComp{FarmID: buildingID})

	gs.RebuildIslandOwnership()

	scope := gs.IslandScope(2)
	for _, id := range []ecs.EntityID{buildingID, cartID, workerID} {
		island, ok := ecs.GetComponent[IslandComp](gs.World, id)
		if !ok || island.IslandID != 2 {
			t.Fatalf("entity %d island = %+v, ok=%t; want island 2", id, island, ok)
		}
		if !scope.Contains(id) {
			t.Fatalf("island 2 scope does not contain entity %d", id)
		}
	}
}

func TestIslandScopePreventsCrossIslandRequirementRegistration(t *testing.T) {
	const (
		providerType core.BuildingID = "test:provider"
		targetType   core.BuildingID = "test:target"
	)
	gs := newTestGameState(twoIslandTestMap())
	catalog, err := requirements.Compile(
		[]requirements.BuildingFacts{
			{BuildingID: providerType, Kind: "Provider"},
			{BuildingID: targetType, Kind: "Target"},
		},
		requirements.RuleSet{
			Requirements: []requirements.RequirementRule{{
				ID:    "cross-island-target",
				AnyOf: []requirements.Selector{{BuildingIDs: []core.BuildingID{targetType}}},
				Requirements: []requirements.Requirement{{
					Service: requirements.ServiceWorship,
					When:    condition.Always{},
				}},
			}},
			Providers: []requirements.ProviderRule{{
				ID:            "cross-island-provider",
				ProviderAnyOf: []requirements.Selector{{BuildingIDs: []core.BuildingID{providerType}}},
				TargetAnyOf:   []requirements.Selector{{BuildingIDs: []core.BuildingID{targetType}}},
				Provides:      requirements.SetOf(requirements.ServiceWorship),
				Reachability:  requirements.ReachabilityRange,
			}},
		},
	)
	if err != nil {
		t.Fatalf("compile requirements: %v", err)
	}
	gs.ConfigureBuildingRequirements(catalog)
	providerID := spawnRequirementBuilding(gs, providerType, 3, 2, 10)
	targetID := spawnRequirementBuilding(gs, targetType, 5, 2, 0)
	gs.RebuildBuildingOccupancy()
	gs.RebuildBuildingRequirements()

	result := gs.EvaluateBuildingService(targetID, requirements.ServiceWorship)
	if result.InRange || result.Reachable || result.Satisfied || len(result.Providers) != 0 {
		t.Fatalf("cross-island requirement registered provider %d: %+v", providerID, result)
	}
}

func TestIslandScopePreventsCrossIslandFieldTargets(t *testing.T) {
	gs := newTestGameState(twoIslandTestMap())
	gs.SetFieldConfig(FieldConfig{
		FarmType:        core.Farm,
		Resource:        "Grain",
		MaxStage:        3,
		GrowthDuration:  2,
		HarvestDuration: 1,
	})
	farmID := gs.World.Spawn(
		PositionComp{X: 3, Y: 2},
		BuildingComp{Type: core.Farm, Width: 1, Height: 1, Built: true},
		NewBuildRangeComp(10, 3, 2, 1, 1),
		IslandComp{IslandID: 1},
	)
	fieldID := gs.World.Spawn(
		PositionComp{X: 5, Y: 2},
		BuildingComp{Type: core.Field, Width: 1, Height: 1, Built: true},
		FieldComp{FarmID: farmID, Resource: "Grain", State: FieldReady, MaxStage: 3, Stage: 3},
		IslandComp{IslandID: 2},
	)

	gs.RebuildFieldTargetIndex()

	if targets := gs.FieldTargetsForProducer(farmID); len(targets) != 0 {
		t.Fatalf("farm targets across islands = %v, want none (field %d)", targets, fieldID)
	}
	if gs.CanProducerHarvestField(farmID, fieldID) {
		t.Fatal("farm can harvest a field on another island")
	}
}

func TestIslandScopePreventsCrossIslandLogisticsCandidates(t *testing.T) {
	gs := newTestGameState(twoIslandTestMap())
	hubID := gs.World.Spawn(
		PositionComp{X: 3, Y: 2},
		BuildRangeComp{Range: 20, CenterX: 3, CenterY: 2},
		IslandComp{IslandID: 1},
	)
	producerID := gs.World.Spawn(
		PositionComp{X: 5, Y: 2},
		BuildingResourceComp{Outbox: map[string]float64{"Tools": 5}, Capacity: 10},
		ProductionComp{Produces: "Tools", ProduceAmount: 1, Interval: 8},
		IslandComp{IslandID: 2},
	)

	if targets := gs.cartCollectionTargets(gs.IslandScope(1)); len(targets) != 0 {
		t.Fatalf("island 1 logistics candidates = %v, want none (producer %d)", targets, producerID)
	}
	if gs.hubReaches(hubID, producerID) {
		t.Fatal("hub reaches a producer on another island")
	}
}

func TestIslandScopedRoadAndOccupancyIndexes(t *testing.T) {
	gs := newTestGameState(twoIslandTestMap())
	left := gs.World.Spawn(
		PositionComp{X: 3, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
	)
	right := gs.World.Spawn(
		PositionComp{X: 5, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 2},
	)
	gs.RebuildBuildingOccupancy()
	gs.PlaceRoad(2, 2)
	gs.PlaceRoad(6, 2)

	if got := gs.buildingAt(3, 2); got != left {
		t.Fatalf("left island occupancy = %d, want %d", got, left)
	}
	if got := gs.buildingAt(5, 2); got != right {
		t.Fatalf("right island occupancy = %d, want %d", got, right)
	}
	if path := gs.FindPath(mapgen.TileCoord{X: 2, Y: 2}, mapgen.TileCoord{X: 6, Y: 2}); path != nil {
		t.Fatalf("cross-island road path = %v, want nil", path)
	}
}

func twoIslandTestMap() *mapgen.GameMap {
	gameMap := testMap(9, 5, mapgen.TileGrass)
	for y := 0; y < gameMap.Height; y++ {
		gameMap.SetTile(4, y, mapgen.TileWater)
	}
	return gameMap
}
