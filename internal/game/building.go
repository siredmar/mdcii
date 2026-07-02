package game

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

// CanPlaceBuilding checks whether a building of the given type can be placed at (x, y).
func (gs *GameState) CanPlaceBuilding(btype core.BuildingType, x, y int) bool {
	def := core.BuildingDefs[btype]
	width, height := RotatedFootprint(def.Width, def.Height, gs.BuildRotation)

	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			tx, ty := x+dx, y+dy
			if !gs.Map.InBounds(tx, ty) || !gs.Map.IsLand(tx, ty) {
				return false
			}
			if occupant := gs.buildingAt(tx, ty); occupant != 0 && !gs.canReplaceOccupantForBuild(occupant, btype) {
				return false
			}
		}
	}

	if btype == core.Harbor {
		return gs.adjacentToWater(x, y, width, height)
	}

	if btype != core.Tree && btype != core.Road {
		if !gs.IsInBuildRange(x, y) {
			return false
		}
	}

	return true
}

// PlaceBuilding creates a building entity at (x, y) and returns its ID.
func (gs *GameState) PlaceBuilding(btype core.BuildingType, x, y int) ecs.EntityID {
	return gs.PlaceBuildingRotated(btype, x, y, gs.BuildRotation)
}

func (gs *GameState) PlaceBuildingRotated(btype core.BuildingType, x, y, rot int) ecs.EntityID {
	def := core.BuildingDefs[btype]
	width, height := RotatedFootprint(def.Width, def.Height, rot)

	islandID := 0
	if gs.Map.InBounds(x, y) {
		islandID = gs.IslandIDs[y][x]
	}

	// Remove any trees under the footprint.
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			tx, ty := x+dx, y+dy
			if tid := gs.buildingAt(tx, ty); tid != 0 {
				bc, ok := ecs.GetComponent[BuildingComp](gs.World, tid)
				if ok && bc.Type == core.Tree {
					gs.World.Despawn(tid)
					gs.Map.SetTile(tx, ty, mapgen.TileGrass)
				}
			}
		}
	}

	id := gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{
			Type:     btype,
			Width:    width,
			Height:   height,
			Rotation: rot,
			Built:    true,
		},
		IslandComp{IslandID: islandID},
	)
	if atlasID, ok := gs.AtlasBuildingIDForType(btype); ok {
		gs.World.Set(id, BuildingVisualComp{AtlasID: atlasID})
	}

	switch btype {
	case core.Harbor:
		gs.AddIslandCapacityProvider(islandID)
		gs.World.Set(id, StorageComp{
			Wares:    make(map[core.WareType]float64),
			Capacity: 50,
		})
		gs.World.Set(id, BuildRangeComp{
			Range:   def.BuildRange,
			CenterX: x + width/2,
			CenterY: y + height/2,
		})
		cartIDs := gs.spawnCarts(id, def.MaxCarts, x, y)
		gs.World.Set(id, HarborComp{
			MaxCarts: def.MaxCarts,
			CartIDs:  cartIDs,
		})

		if info, ok := gs.Islands[islandID]; ok {
			info.HasHarbor = true
			info.HarborID = id
		}

	case core.Marketplace:
		gs.AddIslandCapacityProvider(islandID)
		gs.World.Set(id, StorageComp{
			Wares:    make(map[core.WareType]float64),
			Capacity: 50,
		})
		gs.World.Set(id, BuildRangeComp{
			Range:   def.BuildRange,
			CenterX: x + width/2,
			CenterY: y + height/2,
		})
		cartIDs := gs.spawnCarts(id, def.MaxCarts, x, y)
		gs.World.Set(id, HarborComp{
			MaxCarts: def.MaxCarts,
			CartIDs:  cartIDs,
		})

	case core.FisherHut:
		gs.setPlacedOriginalProduction(id, placedOriginalProduction{
			codID:                  1075,
			kind:                   "BeachHouse",
			buildSample:            "Standard",
			produces:               "Food",
			produceAmount:          1,
			capacity:               4,
			interval:               28,
			animationFrameDuration: 0,
		})

	case core.Woodcutter:
		gs.setPlacedOriginalProduction(id, placedOriginalProduction{
			codID:       2001,
			kind:        "Building",
			buildSample: "Standard",
			produces:    "Wood",
			produceAmount: 1,
			// Atlas 2001 has 4 animation frames; in OnProduce mode the sprite
			// advances one frame per produced unit, so cap stock at the frame
			// count to keep the fill level and the sprite in lockstep.
			capacity:               4,
			interval:               8,
			animationFrameDuration: 2,
			animationMode:          AnimationOnProduce,
		})

	case core.House:
		gs.addPopulation(islandID, 5)
	}

	// Record whether the freshly placed building already touches a road.
	if btype != core.Road && btype != core.Tree {
		gs.World.Set(id, RoadConnectionComp{Connected: gs.IsBuildingRoadConnected(id)})
	}

	return id
}

type placedOriginalProduction struct {
	codID                  int
	kind                   string
	buildSample            string
	produces               string
	produceAmount          float64
	capacity               float64
	interval               float64
	animationFrameDuration float64
	animationMode          AnimationMode
	radius                 float64
}

func (gs *GameState) setPlacedOriginalProduction(id ecs.EntityID, recipe placedOriginalProduction) {
	if recipe.animationFrameDuration > 0 {
		if vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok {
			vis.AnimationFrameDuration = recipe.animationFrameDuration
			ecs.SetComponent(gs.World, id, *vis)
		}
	}
	gs.World.Set(id, OriginalBuildingComp{
		CODID:       recipe.codID,
		Kind:        recipe.kind,
		BuildSample: recipe.buildSample,
	})
	gs.World.Set(id, BuildingResourceComp{
		Wares:    make(map[string]float64),
		Inbox:    make(map[string]float64),
		Outbox:   make(map[string]float64),
		Capacity: recipe.capacity,
	})
	gs.World.Set(id, OriginalProductionComp{
		Produces:      recipe.produces,
		ProduceAmount: recipe.produceAmount,
		Inputs:        make(map[string]float64),
		Interval:      recipe.interval,
		AnimationMode: recipe.animationMode,
		Radius:        recipe.radius,
	})
}

func BuildingDrawDepth(pos PositionComp, bc BuildingComp, mapW, mapH, viewRotation int) float64 {
	depth := math.Inf(-1)
	for dy := 0; dy < bc.Height; dy++ {
		for dx := 0; dx < bc.Width; dx++ {
			vx, vy := iso.RotateTile(pos.X+dx, pos.Y+dy, mapW, mapH, (4-viewRotation)%4)
			_, sy := iso.TileToScreen(vx, vy, 0)
			if sy > depth {
				depth = sy
			}
		}
	}
	return depth
}

func (gs *GameState) canReplaceOccupantForBuild(id ecs.EntityID, btype core.BuildingType) bool {
	if btype == core.Tree || btype == core.Road {
		return false
	}
	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	return ok && bc.Type == core.Tree
}

// DeleteBuilding removes a building entity and cleans up related state.
func (gs *GameState) DeleteBuilding(id ecs.EntityID) {
	if !gs.World.Alive(id) {
		return
	}

	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		return
	}

	ic, hasIsland := ecs.GetComponent[IslandComp](gs.World, id)

	if buildingProvidesPopulation(bc, id, gs.World) && hasIsland {
		gs.addPopulation(ic.IslandID, -5)
	}

	if buildingProvidesIslandCapacity(bc, id, gs.World) && hasIsland {
		gs.RemoveIslandCapacityProvider(ic.IslandID)
		if info, ok := gs.Islands[ic.IslandID]; ok && info.HarborID == id {
			info.HasHarbor = false
			info.HarborID = 0
		}
	}

	hc, hasHarbor := ecs.GetComponent[HarborComp](gs.World, id)
	if hasHarbor {
		for _, cid := range hc.CartIDs {
			gs.World.Despawn(cid)
		}
	}

	gs.World.Despawn(id)
}

// ConfigureCapacityProviderBuilding attaches storage, build-range, and carts to a
// building that contributes island capacity.
func (gs *GameState) ConfigureCapacityProviderBuilding(id ecs.EntityID, islandID, x, y, width, height int, btype core.BuildingType) {
	def, ok := core.BuildingDefs[btype]
	if !ok {
		return
	}
	gs.AddIslandCapacityProvider(islandID)
	gs.World.Set(id, StorageComp{
		Wares:    make(map[core.WareType]float64),
		Capacity: 50,
	})
	gs.World.Set(id, BuildRangeComp{
		Range:   def.BuildRange,
		CenterX: x + width/2,
		CenterY: y + height/2,
	})
	cartIDs := gs.spawnCarts(id, def.MaxCarts, x, y)
	gs.World.Set(id, HarborComp{
		MaxCarts: def.MaxCarts,
		CartIDs:  cartIDs,
	})
	if btype == core.Harbor {
		if info, ok := gs.Islands[islandID]; ok {
			info.HasHarbor = true
			info.HarborID = id
		}
	}
}

func buildingProvidesIslandCapacity(bc *BuildingComp, id ecs.EntityID, world *ecs.World) bool {
	if bc.Type == core.Harbor || bc.Type == core.Marketplace {
		return true
	}
	orig, ok := ecs.GetComponent[OriginalBuildingComp](world, id)
	if !ok {
		return false
	}
	return orig.BuildSample == "Warehouse" || orig.BuildSample == "Market"
}

func buildingProvidesPopulation(bc *BuildingComp, id ecs.EntityID, world *ecs.World) bool {
	if bc.Type != core.House {
		return false
	}
	orig, ok := ecs.GetComponent[OriginalBuildingComp](world, id)
	if !ok {
		return true
	}
	return orig.BuildSample == "ResidentialHouse"
}

// IsInBuildRange checks if tile (x, y) is within range of any harbor or marketplace.
func (gs *GameState) IsInBuildRange(x, y int) bool {
	ids := gs.World.Query("game.BuildRangeComp")
	for _, id := range ids {
		br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
		if !ok {
			continue
		}
		dx := x - br.CenterX
		dy := y - br.CenterY
		if dx*dx+dy*dy <= br.Range*br.Range {
			return true
		}
	}
	return false
}

// buildingAt returns the entity ID of a building occupying tile (x, y), or 0 if none.
func (gs *GameState) buildingAt(x, y int) ecs.EntityID {
	ids := gs.World.Query("game.PositionComp", "game.BuildingComp")
	for _, id := range ids {
		if _, nonBlocking := ecs.GetComponent[NonBlockingComp](gs.World, id); nonBlocking {
			continue
		}
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
		if !ok {
			continue
		}
		if x >= pos.X && x < pos.X+bc.Width && y >= pos.Y && y < pos.Y+bc.Height {
			return id
		}
	}
	return 0
}

// GetBuildingAtTile returns the building occupying tile (x, y), if any.
func (gs *GameState) GetBuildingAtTile(x, y int) (ecs.EntityID, bool) {
	id := gs.buildingAt(x, y)
	return id, id != 0
}

// adjacentToWater checks if any tile along the perimeter of the building footprint
// is adjacent to a water tile.
func (gs *GameState) adjacentToWater(x, y, w, h int) bool {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			tx, ty := x+dx, y+dy
			for _, d := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
				nx, ny := tx+d[0], ty+d[1]
				if nx >= x && nx < x+w && ny >= y && ny < y+h {
					continue
				}
				if !gs.Map.InBounds(nx, ny) || gs.Map.IsWater(nx, ny) {
					return true
				}
			}
		}
	}
	return false
}

// maxCartsPerHub caps the carriages a single marketplace/harbor operates.
const maxCartsPerHub = 2

// spawnCarts creates n cart entities owned by the given building entity,
// clamped to maxCartsPerHub.
func (gs *GameState) spawnCarts(ownerID ecs.EntityID, n, x, y int) []ecs.EntityID {
	if n > maxCartsPerHub {
		n = maxCartsPerHub
	}
	if n < 0 {
		n = 0
	}
	ids := make([]ecs.EntityID, 0, n)
	for i := 0; i < n; i++ {
		cid := gs.World.Spawn(
			WorldPosComp{X: float64(x), Y: float64(y)},
			PositionComp{X: x, Y: y},
			CartComp{
				OwnerID: ownerID,
				State:   CartIdle,
				Speed:   2.0,
			},
		)
		ids = append(ids, cid)
	}
	return ids
}

// addPopulation adjusts the population for the settlement on the given island.
func (gs *GameState) addPopulation(islandID, delta int) {
	ids := gs.World.Query("game.SettlementComp")
	for _, id := range ids {
		sc, ok := ecs.GetComponent[SettlementComp](gs.World, id)
		if !ok {
			continue
		}
		if sc.IslandID == islandID {
			sc.Population += delta
			if sc.Population < 0 {
				sc.Population = 0
			}
			ecs.SetComponent(gs.World, id, *sc)
			return
		}
	}

	if delta > 0 {
		gs.World.Spawn(SettlementComp{
			IslandID:   islandID,
			Population: delta,
		})
	}
}
