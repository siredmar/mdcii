package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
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

func TestHubServicesRoadConnectedProducerRegardlessOfDistance(t *testing.T) {
	gs := NewGameState(testMap(40, 10, mapgen.TileGrass))
	gs.DebugInfiniteResources = false

	// Marketplace hub at (1,4) with build range 8 (from core.BuildingDefs).
	marketID := gs.PlaceBuildingRotated(core.Marketplace, 1, 4, 0)
	marketPos, _ := ecs.GetComponent[PositionComp](gs.World, marketID)

	// Producer well outside the hub's Euclidean range (x=30) but wired into the
	// hub's road network. Carts travel on roads, so it must be serviced.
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
	if res.Outbox["Wood"] >= 5 {
		t.Fatalf("road-connected producer should be serviced by hub, outbox = %.0f, want < 5", res.Outbox["Wood"])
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
