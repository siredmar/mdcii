package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// spawnCollectorTestProducer spawns a producing building with the given recipe.
func spawnCollectorTestProducer(gs *GameState, x, y int, produces string, inputs map[string]float64, radius float64, outbox map[string]float64) ecs.EntityID {
	if outbox == nil {
		outbox = map[string]float64{}
	}
	return gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Inbox: map[string]float64{}, Outbox: outbox, Capacity: 20},
		OriginalProductionComp{
			Produces:      produces,
			ProduceAmount: 1,
			Inputs:        inputs,
			Interval:      2,
			Radius:        radius,
		},
	)
}

func TestProducerCollectorFetchesInputFromInRadiusSource(t *testing.T) {
	gs := NewGameState(testMap(24, 8, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Weaver (needs Wool -> produces Cloth) at (2,3).
	weaver := spawnCollectorTestProducer(gs, 2, 3, "Cloth", map[string]float64{"Wool": 1}, 20, nil)
	// Wool source at (8,3) with stock in its outbox.
	woolSource := spawnCollectorTestProducer(gs, 8, 3, "Wool", nil, 0, map[string]float64{"Wool": 8})

	// Road connecting the two along row 3 (edges at y=3, road just below).
	for x := 2; x <= 8; x++ {
		gs.PlaceRoad(x, 4)
	}
	gs.RefreshRoadConnections()

	// A collector must be created for the weaver.
	gs.ensureProducerCollectors()
	found := false
	for _, cid := range gs.World.Query("game.CartComp") {
		c, _ := ecs.GetComponent[CartComp](gs.World, cid)
		if c.Kind == CartProducerCollector && c.OwnerID == weaver {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a producer collector cart for the weaver")
	}

	// Run the sim: collector fetches wool into weaver inbox, weaver makes cloth.
	for i := 0; i < 600; i++ {
		gs.UpdateOriginalProduction(0.5)
		gs.UpdateCarts(0.5)
	}

	weaverRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, weaver)
	_ = woolSource

	// The weaver should have received wool (fetched by its collector) and
	// produced some cloth — the whole collector chain working end to end.
	producedCloth := weaverRes.Outbox["Cloth"]
	if producedCloth <= 0 {
		t.Fatalf("weaver produced no cloth; collector chain did not work (inbox wool=%.0f)", weaverRes.Inbox["Wool"])
	}
}

func TestProducerCollectorFetchesInputFromMarketplaceStock(t *testing.T) {
	gs := NewGameState(testMap(20, 8, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Marketplace hub at (1,3) providing island storage.
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 3, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)
	// Stock the island with the input the smelter needs.
	gs.AddIslandWareName(1, "IronOre", 30)

	// Smelter (IronOre -> Iron) near the marketplace, in radius.
	smelter := spawnCollectorTestProducer(gs, 6, 3, "Iron", map[string]float64{"IronOre": 1}, 20, nil)

	// Road spine linking market to smelter.
	for x := marketPos.X; x <= 6; x++ {
		gs.PlaceRoad(x, 4)
	}
	gs.RefreshRoadConnections()

	for i := 0; i < 600; i++ {
		gs.UpdateOriginalProduction(0.5)
		gs.UpdateCarts(0.5)
	}

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, smelter)
	islandRes, _, _ := gs.IslandResources(1)
	// Iron was produced from marketplace-sourced ore: it's either still in the
	// smelter's outbox or already collected back to island storage by the hub.
	producedIron := res.Outbox["Iron"] + islandRes.Wares["Iron"]
	if producedIron <= 0 {
		t.Fatalf("smelter should have produced iron from marketplace-sourced ore (inbox ore=%.0f)", res.Inbox["IronOre"])
	}
	if islandRes.Wares["IronOre"] >= 30 {
		t.Fatalf("island ore should have been drawn down, still %.0f", islandRes.Wares["IronOre"])
	}
}

// Acceptance: out-of-range production buildings are ignored. A producer that is
// road-connected to the market but lies outside the market's coverage radius
// must not have a cart dispatched to it.
func TestHubIgnoresOutOfRadiusRoadConnectedProducer(t *testing.T) {
	gs := NewGameState(testMap(40, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Marketplace hub at (1,4) with coverage radius 15 (from core.BuildingDefs).
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Producer well outside the hub's coverage radius (x=30, ~29 tiles away) but
	// wired into the hub's road network. Road connectivity alone must not make it
	// serviceable — coverage radius gates collection.
	farProducer := gs.World.Spawn(
		PositionComp{X: 30, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	for x := marketPos.X; x <= 30; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	for i := 0; i < 300; i++ {
		gs.UpdateCarts(0.5)
	}

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, farProducer)
	if res.Outbox["Wood"] != 5 {
		t.Fatalf("out-of-radius producer should not be serviced by hub, outbox = %.0f, want 5", res.Outbox["Wood"])
	}
}

// Acceptance: a cart collects goods for its home market. A producer inside the
// market's coverage radius and road-connected has its finished goods collected
// and deposited into the colony (island) storage.
func TestHubCollectsInRadiusProducerToColonyStorage(t *testing.T) {
	gs := NewGameState(testMap(20, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Producer a few tiles east, comfortably inside the radius-15 coverage.
	producer := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	for x := marketPos.X; x <= 8; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	for i := 0; i < 300; i++ {
		gs.UpdateCarts(0.5)
	}

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, producer)
	islandRes, _, _ := gs.IslandResources(1)
	if res.Outbox["Wood"] >= 5 {
		t.Fatalf("in-radius producer should be serviced, outbox = %.0f, want < 5", res.Outbox["Wood"])
	}
	if islandRes.Wares["Wood"] <= 0 {
		t.Fatalf("collected goods should be added to colony storage, got %.0f", islandRes.Wares["Wood"])
	}
}

func TestHubResumesCollectionAfterRoadReconnect(t *testing.T) {
	gs := NewGameState(testMap(20, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)
	producer := gs.World.Spawn(
		PositionComp{X: 8, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	for x := marketPos.X; x <= 8; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	// Let the market cart claim the producer, then break its active route.
	gs.UpdateCarts(0.5)
	var cartID ecs.EntityID
	for _, id := range ecs.Query1[CartComp](gs.World) {
		cart, _ := ecs.GetComponent[CartComp](gs.World, id)
		if cart.OwnerID == marketID && cart.TargetID == producer {
			cartID = id
			break
		}
	}
	if cartID == 0 {
		t.Fatal("market cart did not claim the producer before disconnect")
	}
	gs.DeleteRoad(5, 5)
	disconnectedCart, _ := ecs.GetComponent[CartComp](gs.World, cartID)
	if disconnectedCart.State != CartIdle || disconnectedCart.TargetID != 0 {
		t.Fatalf("disconnected cargo-free cart retained stale claim: state %d target %d", disconnectedCart.State, disconnectedCart.TargetID)
	}
	for range 40 {
		gs.UpdateCarts(0.5)
	}

	beforeReconnect, _ := ecs.GetComponent[BuildingResourceComp](gs.World, producer)
	stockBeforeReconnect := beforeReconnect.Outbox["Wood"]
	// Reconnect through a different route. The cart's original path still points
	// at the deleted tile and must not keep the producer claimed forever.
	gs.PlaceRoad(4, 6)
	gs.PlaceRoad(5, 6)
	gs.PlaceRoad(6, 6)
	for range 300 {
		gs.UpdateCarts(0.5)
	}

	afterReconnect, _ := ecs.GetComponent[BuildingResourceComp](gs.World, producer)
	if got := afterReconnect.Outbox["Wood"]; got >= stockBeforeReconnect {
		t.Fatalf("market did not resume collection after road reconnect: outbox %.0f, before reconnect %.0f", got, stockBeforeReconnect)
	}
}

// Acceptance: a cart does not deliver goods to another market. A cart owned by
// market A collects from an in-range producer and returns the goods to A's own
// storage, never to market B — even when B is within reach.
func TestCartReturnsGoodsToHomeMarketNotOtherMarket(t *testing.T) {
	gs := NewGameState(testMap(24, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Market A at (1,4); market B further east at (16,4). Both on island 1.
	marketA := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketB := gs.PlaceBuildingRotated(core.Marketplace, 16, 4, 0)

	// Producer near market A (in A's radius), road-connected to A.
	gs.World.Spawn(
		PositionComp{X: 6, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	for x := 1; x <= 6; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()

	for i := 0; i < 400; i++ {
		gs.UpdateCarts(0.5)
	}

	// Market A's own storage mirror must hold the collected wood; market B's must
	// not — A's cart returned home to A, not to B.
	stA, _ := ecs.GetComponent[StorageComp](gs.World, marketA)
	stB, _ := ecs.GetComponent[StorageComp](gs.World, marketB)
	if stA.Wares[core.Wood] <= 0 {
		t.Fatalf("home market A should hold collected wood, got %.0f", stA.Wares[core.Wood])
	}
	if stB.Wares[core.Wood] != 0 {
		t.Fatalf("other market B must not receive the goods, got %.0f", stB.Wares[core.Wood])
	}
}

// Acceptance: every reachable market is registered for a production building,
// while one shared claim prevents two carts collecting the same output batch.
// Successive batches rotate across eligible carts instead of always favoring
// the lowest entity ID.
func TestProducerInRangeOfTwoMarketsSharesServiceAcrossTrips(t *testing.T) {
	gs := NewGameState(testMap(24, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Two markets whose radii both cover the producer at (9,5): A at (1,4),
	// B at (14,4). Producer is ~8 tiles from A and ~5 from B — inside radius 15
	// of both.
	marketA := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketB := gs.PlaceBuildingRotated(core.Marketplace, 14, 4, 0)

	producer := gs.World.Spawn(
		PositionComp{X: 9, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	// One continuous road spine connects both markets and the producer.
	for x := 1; x <= 17; x++ {
		gs.PlaceRoad(x, 5)
	}
	gs.RefreshRoadConnections()
	providers := gs.EvaluateBuildingService(producer, requirements.ServiceGoodsTransport).Providers
	if !containsEntity(providers, marketA) || !containsEntity(providers, marketB) || len(providers) != 2 {
		t.Fatalf("goods transport providers = %v, want both markets %d and %d", providers, marketA, marketB)
	}

	for i := 0; i < 400; i++ {
		gs.UpdateCarts(0.5)
	}

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, producer)
	if res.Outbox["Wood"] >= 5 {
		t.Fatalf("producer in range of two markets should be serviced, outbox = %.0f", res.Outbox["Wood"])
	}
	// Exactly one market collected the goods; whichever cart ran returned them to
	// its own home storage. Their combined mirror equals what left the producer,
	// and no market received goods it didn't collect.
	stA, _ := ecs.GetComponent[StorageComp](gs.World, marketA)
	stB, _ := ecs.GetComponent[StorageComp](gs.World, marketB)
	collected := stA.Wares[core.Wood] + stB.Wares[core.Wood]
	if collected <= 0 {
		t.Fatalf("one market should have collected the goods into its home storage, got A=%.0f B=%.0f",
			stA.Wares[core.Wood], stB.Wares[core.Wood])
	}

	res.Outbox["Wood"] = 5
	ecs.SetComponent(gs.World, producer, *res)
	for i := 0; i < 400; i++ {
		gs.UpdateCarts(0.5)
	}
	stA, _ = ecs.GetComponent[StorageComp](gs.World, marketA)
	stB, _ = ecs.GetComponent[StorageComp](gs.World, marketB)
	if stA.Wares[core.Wood] <= 0 || stB.Wares[core.Wood] <= 0 {
		t.Fatalf("eligible markets did not share successive trips: A=%.0f B=%.0f",
			stA.Wares[core.Wood], stB.Wares[core.Wood])
	}
}

func TestHubCollectionRotatesAcrossContinuouslyStockedBuildings(t *testing.T) {
	gs := NewGameStateWithOptions(testMap(16, 8, mapgen.TileGrass), GameStateOptions{})
	gs.DebugInfiniteResources = false

	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
		BuildRangeComp{Range: 20, CenterX: 1, CenterY: 1},
	)
	gs.AddIslandCapacityProvider(1)

	var producers []ecs.EntityID
	for _, x := range []int{3, 6, 9} {
		producers = append(producers, gs.World.Spawn(
			PositionComp{X: x, Y: 1},
			BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
			IslandComp{IslandID: 1},
			BuildingResourceComp{Outbox: map[string]float64{"Wood": 100}, Capacity: 100},
			OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
		))
	}
	for x := 1; x <= 9; x++ {
		gs.PlaceRoad(x, 2)
	}
	gs.RefreshRoadConnections()

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)
	for i, want := range producers {
		gs.cartFindProducer(cartID, cart)
		if cart.TargetID != want {
			t.Fatalf("collection assignment %d targeted %d, want next building %d", i, cart.TargetID, want)
		}
		cart.State = CartIdle
		cart.TargetID = 0
		cart.Path = nil
	}
}

func TestHubDeliveryRotatesAcrossContinuouslyNeedyBuildings(t *testing.T) {
	gs := NewGameStateWithOptions(testMap(16, 8, mapgen.TileGrass), GameStateOptions{})
	gs.DebugInfiniteResources = false

	ownerID := gs.World.Spawn(
		PositionComp{X: 1, Y: 1},
		IslandComp{IslandID: 1},
		BuildRangeComp{Range: 20, CenterX: 1, CenterY: 1},
	)
	gs.AddIslandCapacityProvider(1)
	gs.AddIslandWareName(1, "IronOre", 100)

	var producers []ecs.EntityID
	for _, x := range []int{3, 6, 9} {
		producers = append(producers, gs.World.Spawn(
			PositionComp{X: x, Y: 1},
			BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
			IslandComp{IslandID: 1},
			BuildingResourceComp{Inbox: map[string]float64{}, Outbox: map[string]float64{}, Capacity: 100},
			OriginalProductionComp{
				Produces:      "Iron",
				ProduceAmount: 1,
				Inputs:        map[string]float64{"IronOre": 1},
				Interval:      8,
			},
		))
	}
	for x := 1; x <= 9; x++ {
		gs.PlaceRoad(x, 2)
	}
	gs.RefreshRoadConnections()

	cart := &CartComp{OwnerID: ownerID}
	cartID := gs.World.Spawn(*cart)
	for i, want := range producers {
		if !gs.cartFindDelivery(cartID, cart) {
			t.Fatalf("delivery assignment %d found no target", i)
		}
		if cart.TargetID != want {
			t.Fatalf("delivery assignment %d targeted %d, want next building %d", i, cart.TargetID, want)
		}
		cart.State = CartIdle
		cart.TargetID = 0
		cart.DeliverWare = ""
		cart.DeliverAmount = 0
		cart.Path = nil
	}
}

func TestHubDoesNotServiceRoadDisconnectedProducer(t *testing.T) {
	gs := NewGameState(testMap(40, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Marketplace hub at (1,4), wired to its own road stub so the hub itself is
	// on the road network and can dispatch carts.
	gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	gs.PlaceRoad(5, 5) // adjacent to the marketplace footprint (x1..4,y4..6)
	gs.PlaceRoad(5, 6)

	// Producer with its own road stub that is NOT linked to the hub's network
	// (a gap between x6 and x28 leaves the two road segments disconnected).
	isolated := gs.World.Spawn(
		PositionComp{X: 30, Y: 5},
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		IslandComp{IslandID: 1},
		BuildingResourceComp{Outbox: map[string]float64{"Wood": 5}, Capacity: 20},
		OriginalProductionComp{Produces: "Wood", ProduceAmount: 1, Interval: 8},
	)
	gs.PlaceRoad(29, 5) // adjacent to the producer but its own island of road
	gs.RefreshRoadConnections()

	for i := 0; i < 300; i++ {
		gs.UpdateCarts(0.5)
	}

	res, _ := ecs.GetComponent[BuildingResourceComp](gs.World, isolated)
	if res.Outbox["Wood"] != 5 {
		t.Fatalf("road-disconnected producer should not be serviced by hub, outbox = %.0f, want 5", res.Outbox["Wood"])
	}
}

func TestProducerCollectorIgnoresOutOfRadiusSource(t *testing.T) {
	gs := NewGameState(testMap(40, 8, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Weaver with a tiny radius at (2,3).
	weaver := spawnCollectorTestProducer(gs, 2, 3, "Cloth", map[string]float64{"Wool": 1}, 3, nil)
	// Wool source far away at (30,3), road-connected but out of radius.
	spawnCollectorTestProducer(gs, 30, 3, "Wool", nil, 0, map[string]float64{"Wool": 8})

	for x := 2; x <= 30; x++ {
		gs.PlaceRoad(x, 4)
	}
	gs.RefreshRoadConnections()

	for i := 0; i < 200; i++ {
		gs.UpdateOriginalProduction(0.5)
		gs.UpdateCarts(0.5)
	}

	weaverRes, _ := ecs.GetComponent[BuildingResourceComp](gs.World, weaver)
	if weaverRes.Inbox["Wool"] > 0 || weaverRes.Outbox["Cloth"] > 0 {
		t.Fatalf("weaver should not be served by an out-of-radius source: inbox=%.0f cloth=%.0f",
			weaverRes.Inbox["Wool"], weaverRes.Outbox["Cloth"])
	}
}
