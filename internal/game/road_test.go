package game

import (
	"reflect"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestBuildingFootprintUsesRectWithSingleTileFallback(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	tests := []struct {
		name       string
		components []any
		want       []mapgen.TileCoord
	}{
		{
			name:       "missing building component",
			components: []any{PositionComp{X: 2, Y: 3}},
			want:       []mapgen.TileCoord{{X: 2, Y: 3}},
		},
		{
			name: "non-positive building dimensions",
			components: []any{
				PositionComp{X: 4, Y: 5},
				BuildingComp{Type: core.House, Width: 0, Height: -2, Built: true},
			},
			want: []mapgen.TileCoord{{X: 4, Y: 5}},
		},
		{
			name: "row-major rectangle",
			components: []any{
				PositionComp{X: 1, Y: 2},
				BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
			},
			want: []mapgen.TileCoord{
				{X: 1, Y: 2}, {X: 2, Y: 2},
				{X: 1, Y: 3}, {X: 2, Y: 3},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id := gs.World.Spawn(test.components...)
			if got := gs.buildingFootprint(id); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("buildingFootprint() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestFindPathStraightLine(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	for x := 1; x <= 5; x++ {
		gs.PlaceRoad(x, 1)
	}

	path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 5, Y: 1})
	if path == nil {
		t.Fatal("expected a path along the straight road")
	}
	want := []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1}, {X: 4, Y: 1}, {X: 5, Y: 1}}
	if len(path) != len(want) {
		t.Fatalf("path length = %d, want %d (%v)", len(path), len(want), path)
	}
	for i := range want {
		if path[i] != want[i] {
			t.Fatalf("path[%d] = %v, want %v", i, path[i], want[i])
		}
	}
}

func TestFindPathPreservesDeterministicCardinalOrder(t *testing.T) {
	gs := newTestGameState(testMap(4, 4, mapgen.TileGrass))
	for _, tile := range []mapgen.TileCoord{
		{X: 1, Y: 1},
		{X: 2, Y: 1},
		{X: 1, Y: 2},
		{X: 2, Y: 2},
	} {
		gs.PlaceRoad(tile.X, tile.Y)
	}

	want := []mapgen.TileCoord{
		{X: 1, Y: 1},
		{X: 2, Y: 1},
		{X: 2, Y: 2},
	}
	for iteration := 0; iteration < 10; iteration++ {
		path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 2, Y: 2})
		if len(path) != len(want) {
			t.Fatalf("iteration %d path = %v, want %v", iteration, path, want)
		}
		for index := range want {
			if path[index] != want[index] {
				t.Fatalf("iteration %d path = %v, want cardinal-order equivalent %v", iteration, path, want)
			}
		}
	}
}

func TestFindPathLShaped(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	// Horizontal run then vertical run forming an L.
	for x := 1; x <= 4; x++ {
		gs.PlaceRoad(x, 1)
	}
	for y := 2; y <= 4; y++ {
		gs.PlaceRoad(4, y)
	}

	path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 4, Y: 4})
	if path == nil {
		t.Fatal("expected a path along the L-shaped road")
	}
	if path[0] != (mapgen.TileCoord{X: 1, Y: 1}) {
		t.Fatalf("path start = %v, want 1,1", path[0])
	}
	if path[len(path)-1] != (mapgen.TileCoord{X: 4, Y: 4}) {
		t.Fatalf("path end = %v, want 4,4", path[len(path)-1])
	}
	// Every intermediate step must be adjacent (BFS moves one cardinal tile).
	for i := 1; i < len(path); i++ {
		dx := path[i].X - path[i-1].X
		dy := path[i].Y - path[i-1].Y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx+dy != 1 {
			t.Fatalf("non-adjacent step %v -> %v", path[i-1], path[i])
		}
	}
}

func TestFindPathSameTileReturnsSingle(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	path := gs.FindPath(mapgen.TileCoord{X: 3, Y: 3}, mapgen.TileCoord{X: 3, Y: 3})
	if len(path) != 1 || path[0] != (mapgen.TileCoord{X: 3, Y: 3}) {
		t.Fatalf("same-tile path = %v, want single [3,3]", path)
	}
}

func TestFindPathNoRoadReturnsNil(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	// No roads placed; the target is not adjacent to the start.
	if path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 5, Y: 5}); path != nil {
		t.Fatalf("expected nil path without roads, got %v", path)
	}
}

func TestFindPathStepsOntoTarget(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	// Road leads up to but not onto the target (a building tile has no road).
	gs.PlaceRoad(1, 1)
	gs.PlaceRoad(2, 1)

	path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 3, Y: 1})
	if path == nil {
		t.Fatal("expected the cart to step onto the roadless target tile")
	}
	if path[len(path)-1] != (mapgen.TileCoord{X: 3, Y: 1}) {
		t.Fatalf("path end = %v, want target 3,1", path[len(path)-1])
	}
}

func TestFindPathDisconnectedReturnsNil(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	// Two road segments with a gap between them.
	gs.PlaceRoad(1, 1)
	gs.PlaceRoad(2, 1)
	gs.PlaceRoad(6, 1)
	gs.PlaceRoad(7, 1)

	if path := gs.FindPath(mapgen.TileCoord{X: 1, Y: 1}, mapgen.TileCoord{X: 7, Y: 1}); path != nil {
		t.Fatalf("expected nil path across the gap, got %v", path)
	}
}

func TestBuildingRoadConnectivityByEdge(t *testing.T) {
	gs := newTestGameState(testMap(12, 12, mapgen.TileGrass))

	// Marketplace footprint at (4,4): 4 wide x 3 high -> x=4..7, y=4..6.
	id := gs.PlaceBuildingRotated(core.Marketplace, 4, 4, 0)
	bc, _ := ecs.GetComponent[BuildingComp](gs.World, id)

	if gs.IsBuildingRoadConnected(id) {
		t.Fatal("building should not be road-connected before any road exists")
	}

	// Place a road on the tile just south of the footprint's first column.
	gs.PlaceRoad(4, 4+bc.Height) // (4, 7) is orthogonally adjacent to (4, 6)
	if !gs.IsBuildingRoadConnected(id) {
		t.Fatal("building should be road-connected once a road touches an edge")
	}

	if _, legacy := ecs.GetComponent[RoadConnectionComp](gs.World, id); legacy {
		t.Fatal("new building retained legacy RoadConnectionComp")
	}
}

func TestBuildingNotConnectedWhenRoadOnlyDiagonal(t *testing.T) {
	gs := newTestGameState(testMap(10, 10, mapgen.TileGrass))
	id := gs.PlaceBuilding(core.Woodcutter, 4, 4) // 2x2 at (4,4)-(5,5)

	// Diagonal-only road at (6,6): touches the corner (5,5) diagonally, not an edge.
	gs.PlaceRoad(6, 6)
	if gs.IsBuildingRoadConnected(id) {
		t.Fatal("diagonal-only adjacency must not count as road-connected")
	}

	// Now an edge-adjacent road.
	gs.PlaceRoad(6, 5)
	if !gs.IsBuildingRoadConnected(id) {
		t.Fatal("edge-adjacent road should connect the building")
	}
}

func TestFindRoadPathBetweenBuildingsChoosesShortestEdge(t *testing.T) {
	gs := newTestGameState(testMap(20, 12, mapgen.TileGrass))

	// Owner 1x1 building at (2,5) (spawn minimal, like a hub).
	ownerID := gs.World.Spawn(
		PositionComp{X: 2, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
	)
	// Target 1x1 at (10,5).
	targetID := gs.World.Spawn(
		PositionComp{X: 10, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
	)

	// A short direct road on row 5 from owner to target.
	for x := 3; x <= 9; x++ {
		gs.PlaceRoad(x, 5)
	}

	path := gs.FindRoadPathBetweenBuildings(ownerID, targetID)
	if path == nil {
		t.Fatal("expected a road path between the two buildings")
	}
	// The direct row-5 corridor is 7 tiles (x=3..9).
	if len(path) != 7 {
		t.Fatalf("shortest path length = %d, want 7 (direct corridor)", len(path))
	}
	if path[0] != (mapgen.TileCoord{X: 3, Y: 5}) || path[len(path)-1] != (mapgen.TileCoord{X: 9, Y: 5}) {
		t.Fatalf("path endpoints = %v..%v, want (3,5)..(9,5)", path[0], path[len(path)-1])
	}
}

func TestFindRoadPathBetweenBuildingsPreservesFootprintSeedOrderOnTies(t *testing.T) {
	gs := newTestGameState(testMap(8, 5, mapgen.TileGrass))
	originID := gs.World.Spawn(
		PositionComp{X: 1, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	targetID := gs.World.Spawn(
		PositionComp{X: 6, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	for x := 1; x <= 6; x++ {
		gs.PlaceRoad(x, 1)
		gs.PlaceRoad(x, 3)
	}

	want := []mapgen.TileCoord{
		{X: 1, Y: 1},
		{X: 2, Y: 1},
		{X: 3, Y: 1},
		{X: 4, Y: 1},
		{X: 5, Y: 1},
		{X: 6, Y: 1},
	}
	got := gs.FindRoadPathBetweenBuildings(originID, targetID)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equal-length building path = %v, want first footprint seed path %v", got, want)
	}
}

func TestFindRoadPathReturnsNilWhenDisconnected(t *testing.T) {
	gs := newTestGameState(testMap(14, 10, mapgen.TileGrass))
	ownerID := gs.World.Spawn(
		PositionComp{X: 2, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	targetID := gs.World.Spawn(
		PositionComp{X: 10, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	// Roads adjacent to each but with a gap between the two segments.
	gs.PlaceRoad(3, 5)
	gs.PlaceRoad(9, 5)

	if path := gs.FindRoadPathBetweenBuildings(ownerID, targetID); path != nil {
		t.Fatalf("expected nil path across gap, got %v", path)
	}
}

func TestTwoCartsDoNotTargetSameProducer(t *testing.T) {
	gs := newTestGameState(testMap(24, 12, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Harbor operates 2 carts.
	harborID := gs.PlaceBuildingRotated(core.Harbor, 1, 4, 0)
	harborPos, _ := ecs.GetComponent[PositionComp](gs.World, harborID)
	hc, _ := ecs.GetComponent[HarborComp](gs.World, harborID)
	if len(hc.CartIDs) != 2 {
		t.Fatalf("harbor cart count = %d, want 2", len(hc.CartIDs))
	}

	// Two connected producers with collectable output.
	prodA := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	prodB := gs.World.Spawn(
		PositionComp{X: 12, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)

	// Road spine linking the harbor to both producers.
	for x := harborPos.X; x <= 12; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	// One tick: both carts pick a job from idle.
	gs.UpdateCarts(0.01)

	targets := make(map[ecs.EntityID]int)
	for _, cid := range hc.CartIDs {
		c, _ := ecs.GetComponent[CartComp](gs.World, cid)
		if c.State != CartIdle && c.TargetID != 0 {
			targets[c.TargetID]++
		}
	}
	for tgt, n := range targets {
		if n > 1 {
			t.Fatalf("target %d claimed by %d carts, want at most 1", tgt, n)
		}
	}
	// With two available producers, both carts should have found distinct work.
	if len(targets) == 2 {
		if !((targetsHas(targets, prodA)) && targetsHas(targets, prodB)) {
			t.Fatalf("expected carts split across prodA(%d)/prodB(%d), got %v", prodA, prodB, targets)
		}
	}
}

func targetsHas(m map[ecs.EntityID]int, id ecs.EntityID) bool {
	_, ok := m[id]
	return ok
}

func TestCartOnlyServicesRoadConnectedProducers(t *testing.T) {
	gs := newTestGameState(testMap(20, 12, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Hub with carts.
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Connected producer: reachable via a road spine.
	connectedID := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	// Disconnected producer: has output but NO road touches it.
	disconnectedID := gs.World.Spawn(
		PositionComp{X: 15, Y: 9},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		ProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)

	// Road spine along row 5 from the market to the connected producer.
	for x := marketPos.X; x <= 8; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	if !gs.IsBuildingRoadConnected(connectedID) {
		t.Fatal("connected producer should be road-connected")
	}
	if gs.IsBuildingRoadConnected(disconnectedID) {
		t.Fatal("disconnected producer must not be road-connected")
	}

	for i := 0; i < 400; i++ {
		gs.UpdateCarts(0.5)
	}

	connRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, connectedID)
	discRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, disconnectedID)

	if connRes.Outbox["Wood"] >= 5 {
		t.Fatalf("connected producer's outbox should have been collected, still %.0f", connRes.Outbox["Wood"])
	}
	if discRes.Outbox["Wood"] != 5 {
		t.Fatalf("disconnected producer must never be serviced, outbox = %.0f, want 5", discRes.Outbox["Wood"])
	}
}

func TestRebuildRoadIndexRestoresLookup(t *testing.T) {
	gs := newTestGameState(testMap(6, 6, mapgen.TileGrass))
	// Spawn road entities directly, bypassing PlaceRoad's index maintenance.
	first := gs.World.Spawn(
		PositionComp{X: 2, Y: 2},
		RoadComp{},
		BuildingComp{Type: core.Road, Width: 1, Height: 1, Built: true},
	)
	gs.World.Spawn(
		PositionComp{X: 3, Y: 2},
		RoadComp{},
		BuildingComp{Type: core.Road, Width: 1, Height: 1, Built: true},
	)
	if gs.HasRoad(2, 2) {
		t.Fatal("directly spawned road should not be in the index yet")
	}

	gs.RebuildRoadIndex()
	if !gs.HasRoad(2, 2) {
		t.Fatal("RebuildRoadIndex should have indexed the spawned road")
	}
	road, _ := ecs.GetComponent[RoadComp](gs.World, first)
	if road.Connections != ConnE {
		t.Fatalf("rebuilt road connections = %04b, want east", road.Connections)
	}
}

func TestRoadTopologyPromotesAndDemotesCODVariants(t *testing.T) {
	const baseVisualID = 9411
	roadVariants := [4]core.BuildingID{}
	for offset := range roadVariants {
		roadVariants[offset] = core.NewBuildingID("test", baseVisualID+offset)
	}
	definitions := make([]building.Definition, 0, 4)
	for offset := 0; offset < 4; offset++ {
		buildingID := roadVariants[offset]
		definitions = append(definitions, building.Definition{
			ID: buildingID, Name: "test road", Kind: building.KindRoad, Width: 1, Height: 1,
			VisualID: baseVisualID + offset, RoadVariants: roadVariants,
		})
	}

	gs := NewGameStateWithOptions(testMap(10, 10, mapgen.TileGrass), GameStateOptions{SpawnForestTrees: true, BuildingCatalog: testsupport.GameDataCatalog(definitions...)})
	baseType := core.NewBuildingID("test", baseVisualID)
	center := gs.PlaceRoadType(baseType, 4, 4)
	gs.PlaceRoadType(baseType, 3, 4)
	gs.PlaceRoadType(baseType, 5, 4)
	assertRoadTopology(t, gs, center, ConnE|ConnW, baseVisualID, 0)

	gs.PlaceRoadType(baseType, 4, 3)
	assertRoadTopology(t, gs, center, ConnN|ConnE|ConnW, baseVisualID+2, 3)

	gs.PlaceRoadType(baseType, 4, 5)
	assertRoadTopology(t, gs, center, ConnN|ConnE|ConnS|ConnW, baseVisualID+3, 0)

	gs.DeleteRoad(4, 5)
	assertRoadTopology(t, gs, center, ConnN|ConnE|ConnW, baseVisualID+2, 3)

	gs.DeleteRoad(4, 3)
	assertRoadTopology(t, gs, center, ConnE|ConnW, baseVisualID, 0)

	gs.DeleteRoad(5, 4)
	assertRoadTopology(t, gs, center, ConnW, baseVisualID, 0)
	westID := gs.roadEntityAt(3, 4)
	westRoad, _ := ecs.GetComponent[RoadComp](gs.World, westID)
	if westRoad.Connections != ConnE {
		t.Fatalf("west neighbor connections = %04b, want east", westRoad.Connections)
	}
}

func TestRoadPathUsesReciprocalConnectionMasks(t *testing.T) {
	gs := newTestGameState(testMap(8, 4, mapgen.TileGrass))
	left := gs.PlaceRoad(1, 1)
	middle := gs.PlaceRoad(2, 1)
	gs.PlaceRoad(3, 1)
	from := mapgen.TileCoord{X: 1, Y: 1}
	to := mapgen.TileCoord{X: 3, Y: 1}
	if path := gs.FindPath(from, to); len(path) != 3 {
		t.Fatalf("connected road path = %v, want three tiles", path)
	}

	middleRoad, _ := ecs.GetComponent[RoadComp](gs.World, middle)
	middleRoad.Connections &^= ConnW
	ecs.SetComponent(gs.World, middle, *middleRoad)
	if path := gs.FindPath(from, to); path != nil {
		t.Fatalf("one-way stale connection produced path %v", path)
	}
	leftRoad, _ := ecs.GetComponent[RoadComp](gs.World, left)
	if leftRoad.Connections != ConnE {
		t.Fatalf("left road connections changed unexpectedly: %04b", leftRoad.Connections)
	}
}

func TestCartStopsBeforeDeletedRoadSegment(t *testing.T) {
	gs := newTestGameState(testMap(8, 4, mapgen.TileGrass))
	gs.PlaceRoad(1, 1)
	gs.PlaceRoad(2, 1)
	gs.PlaceRoad(3, 1)
	cartID := gs.World.Spawn(WorldPosComp{})
	cart := &CartComp{
		Path:  []mapgen.TileCoord{{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1}},
		Speed: 1,
	}
	gs.cartMoveAlongPath(cartID, cart, 0.5)
	gs.DeleteRoad(2, 1)
	gs.cartMoveAlongPath(cartID, cart, 1)
	if cart.PathIdx != 0 || cart.Progress != 0 {
		t.Fatalf("cart advanced onto deleted road: index=%d progress=%v", cart.PathIdx, cart.Progress)
	}
}

func TestRoadMutationInvalidatesHubReachability(t *testing.T) {
	gs := newTestGameState(testMap(8, 5, mapgen.TileGrass))
	hub := gs.World.Spawn(
		PositionComp{X: 1, Y: 2},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	for x := 1; x <= 5; x++ {
		gs.PlaceRoad(x, 1)
	}
	targetRoad := mapgen.TileCoord{X: 5, Y: 1}
	if !gs.hubReachableRoadTiles(hub)[targetRoad] {
		t.Fatal("connected branch missing from hub reachability")
	}

	gs.DeleteRoad(3, 1)
	if gs.hubReachableRoadTiles(hub)[targetRoad] {
		t.Fatal("hub reachability crossed demolished road")
	}
	gs.PlaceRoad(3, 1)
	if !gs.hubReachableRoadTiles(hub)[targetRoad] {
		t.Fatal("hub reachability did not recover after reconnecting road")
	}
}

func TestRoadDemolitionRefreshesAdjacentBuildingConnection(t *testing.T) {
	gs := newTestGameState(testMap(8, 8, mapgen.TileGrass))
	house := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
	)
	gs.indexBuildingOccupancy(house)
	gs.PlaceRoad(4, 3)
	if !gs.IsBuildingRoadConnected(house) {
		t.Fatal("adjacent road did not connect building")
	}
	gs.DeleteRoad(4, 3)
	if gs.IsBuildingRoadConnected(house) {
		t.Fatal("building stayed connected after adjacent road demolition")
	}
}

func assertRoadTopology(t *testing.T, gs *GameState, id ecs.EntityID, connections uint8, visualID, rotation int) {
	t.Helper()
	road, ok := ecs.GetComponent[RoadComp](gs.World, id)
	if !ok || road.Connections != connections {
		t.Fatalf("RoadComp = %+v ok=%v, want connections %04b", road, ok, connections)
	}
	building, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	wantType := core.NewBuildingID("test", visualID)
	if !ok || building.Type != wantType || building.Rotation != rotation {
		t.Fatalf("BuildingComp = %+v ok=%v, want ID %q rotation %d", building, ok, wantType, rotation)
	}
	visual, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok || visual.AtlasID != visualID {
		t.Fatalf("BuildingVisualComp = %+v ok=%v, want atlas %d", visual, ok, visualID)
	}
}
