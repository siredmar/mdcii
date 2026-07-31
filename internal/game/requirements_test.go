package game

import (
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements/condition"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestGoodsTransportRequirementsFollowRoadEvents(t *testing.T) {
	gs := newTestGameState(testMap(24, 12, mapgen.TileGrass))
	market := gs.PlaceBuildingRotated(core.Marketplace, 1, 2, 0)
	producer := spawnRequirementProducer(gs, 8, 4)

	assertRequirementState(t, gs, producer, requirements.ServiceGoodsTransport, true, true, false, false)
	for x := 1; x <= 8; x++ {
		gs.PlaceRoad(x, 5)
	}
	assertRequirementState(t, gs, producer, requirements.ServiceGoodsTransport, true, true, true, true)
	if !gs.ProviderCanServe(market, producer, requirements.ServiceGoodsTransport) {
		t.Fatal("market registration did not become serviceable after final road")
	}

	gs.DeleteRoad(5, 5)
	assertRequirementState(t, gs, producer, requirements.ServiceGoodsTransport, true, true, false, false)
	gs.PlaceRoad(5, 5)
	assertRequirementState(t, gs, producer, requirements.ServiceGoodsTransport, true, true, true, true)
}

func TestGoodsTransportRegistersEveryReachableHub(t *testing.T) {
	gs := newTestGameState(testMap(30, 12, mapgen.TileGrass))
	market := gs.PlaceBuildingRotated(core.Marketplace, 1, 2, 0)
	harbor := gs.PlaceBuildingRotated(core.Harbor, 16, 2, 0)
	producer := spawnRequirementProducer(gs, 10, 4)
	for x := 1; x <= 20; x++ {
		gs.PlaceRoad(x, 5)
	}

	result := gs.EvaluateBuildingService(producer, requirements.ServiceGoodsTransport)
	providers := make(map[ecs.EntityID]bool, len(result.Providers))
	for _, provider := range result.Providers {
		providers[provider] = true
	}
	if !providers[market] || !providers[harbor] || len(providers) != 2 {
		t.Fatalf("goods transport providers = %v, want market %d and harbor %d", result.Providers, market, harbor)
	}
}

func TestRequirementRoadMayLeaveAndReenterProviderRange(t *testing.T) {
	const (
		fireStationType core.BuildingID = "test:fire-station"
		targetType      core.BuildingID = "test:target"
	)
	gs := newTestGameState(testMap(16, 12, mapgen.TileGrass))
	gs.ConfigureBuildingRequirements(testRequirementCatalog(t,
		fireStationType, targetType, requirements.ServiceFireProtection,
		requirements.ReachabilityRangeAndRoad))
	provider := spawnRequirementBuilding(gs, fireStationType, 5, 5, 3)
	target := spawnRequirementBuilding(gs, targetType, 8, 5, 0)
	gs.RebuildBuildingOccupancy()
	gs.RebuildBuildingRequirements()

	assertRequirementState(t, gs, target, requirements.ServiceFireProtection, true, true, false, false)
	for y := 1; y <= 4; y++ {
		gs.PlaceRoad(5, y)
	}
	for x := 6; x <= 8; x++ {
		gs.PlaceRoad(x, 1)
	}
	for y := 2; y <= 4; y++ {
		gs.PlaceRoad(8, y)
	}

	// The target is within radius three, but the route reaches y=1, four tiles
	// from the provider. Reachability must not clip the road to provider range.
	assertRequirementState(t, gs, target, requirements.ServiceFireProtection, true, true, true, true)
	if !gs.ProviderCanServe(provider, target, requirements.ServiceFireProtection) {
		t.Fatal("detour road outside provider radius was rejected")
	}
	gs.DeleteRoad(6, 1)
	assertRequirementState(t, gs, target, requirements.ServiceFireProtection, true, true, false, false)
}

func TestRangeOnlyRequirementTracksOverlappingProviders(t *testing.T) {
	const (
		churchType    core.BuildingID = "test:church"
		residenceType core.BuildingID = "test:residence"
	)
	gs := newTestGameState(testMap(16, 12, mapgen.TileGrass))
	gs.ConfigureBuildingRequirements(testRequirementCatalog(t,
		churchType, residenceType, requirements.ServiceWorship,
		requirements.ReachabilityRange))
	churchA := spawnRequirementBuilding(gs, churchType, 5, 5, 3)
	churchB := spawnRequirementBuilding(gs, churchType, 9, 5, 3)
	residence := spawnRequirementBuilding(gs, residenceType, 7, 5, 0)
	gs.RebuildBuildingOccupancy()
	gs.RebuildBuildingRequirements()

	assertRequirementState(t, gs, residence, requirements.ServiceWorship, true, true, false, true)
	gs.DeleteBuilding(churchA)
	assertRequirementState(t, gs, residence, requirements.ServiceWorship, true, true, false, true)
	gs.DeleteBuilding(churchB)
	assertRequirementState(t, gs, residence, requirements.ServiceWorship, true, false, false, false)
}

func TestNativeLoadRebuildsGoodsTransportRegistrations(t *testing.T) {
	gs := newTestGameState(testMap(24, 12, mapgen.TileGrass))
	gs.PlaceBuildingRotated(core.Marketplace, 1, 2, 0)
	producer := spawnRequirementProducer(gs, 8, 4)
	for x := 1; x <= 8; x++ {
		gs.PlaceRoad(x, 5)
	}
	assertRequirementState(t, gs, producer, requirements.ServiceGoodsTransport, true, true, true, true)

	filename := filepath.Join(t.TempDir(), "requirements.json")
	if err := gs.SaveGame(filename); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := loadTestGame(filename)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	assertRequirementState(t, loaded, producer, requirements.ServiceGoodsTransport, true, true, true, true)
	if _, legacy := ecs.GetComponent[RoadConnectionComp](loaded.World, producer); legacy {
		t.Fatal("legacy RoadConnectionComp survived derived-state rebuild")
	}
}

func testRequirementCatalog(t *testing.T, providerType, targetType core.BuildingID, service requirements.Service, reachability requirements.Reachability) requirements.Catalog {
	t.Helper()
	facts := []requirements.BuildingFacts{
		{BuildingID: providerType, Kind: "Provider"},
		{BuildingID: targetType, Kind: "Target"},
	}
	catalog, err := requirements.Compile(facts, requirements.RuleSet{
		Requirements: []requirements.RequirementRule{{
			ID:    "target-requirement",
			AnyOf: []requirements.Selector{{BuildingIDs: []core.BuildingID{targetType}}},
			Requirements: []requirements.Requirement{{
				Service: service,
				When:    condition.Always{},
			}},
		}},
		Providers: []requirements.ProviderRule{{
			ID:            "provider-rule",
			ProviderAnyOf: []requirements.Selector{{BuildingIDs: []core.BuildingID{providerType}}},
			TargetAnyOf:   []requirements.Selector{{BuildingIDs: []core.BuildingID{targetType}}},
			Provides:      requirements.SetOf(service),
			Reachability:  reachability,
		}},
	})
	if err != nil {
		t.Fatalf("compile test requirement catalog: %v", err)
	}
	return catalog
}

func spawnRequirementBuilding(gs *GameState, buildingType core.BuildingID, x, y, radius int) ecs.EntityID {
	components := []any{
		PositionComp{X: x, Y: y},
		BuildingComp{Type: buildingType, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: gs.IslandIDAtTile(x, y)},
	}
	if radius > 0 {
		components = append(components, NewBuildRangeComp(radius, x, y, 1, 1))
	}
	return gs.World.Spawn(components...)
}

func spawnRequirementProducer(gs *GameState, x, y int) ecs.EntityID {
	id := gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: gs.IslandIDAtTile(x, y)},
		BuildingBehaviorComp{Produces: "Wood"},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
	)
	gs.indexBuildingOccupancy(id)
	gs.requirementsBuildingPlaced(id)
	return id
}

func assertRequirementState(t *testing.T, gs *GameState, id ecs.EntityID, service requirements.Service, required, inRange, reachable, satisfied bool) {
	t.Helper()
	state, ok := ecs.GetComponent[BuildingRequirementsComp](gs.World, id)
	if !ok {
		t.Fatalf("entity %d has no BuildingRequirementsComp", id)
	}
	if got := state.Required.Has(service); got != required {
		t.Fatalf("%s required = %t, want %t; state=%+v", service, got, required, *state)
	}
	if got := state.InRange.Has(service); got != inRange {
		t.Fatalf("%s in-range = %t, want %t; state=%+v", service, got, inRange, *state)
	}
	if got := state.Reachable.Has(service); got != reachable {
		t.Fatalf("%s reachable = %t, want %t; state=%+v", service, got, reachable, *state)
	}
	if got := state.Satisfied.Has(service); got != satisfied {
		t.Fatalf("%s satisfied = %t, want %t; state=%+v", service, got, satisfied, *state)
	}
}
