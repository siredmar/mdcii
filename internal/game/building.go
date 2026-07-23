package game

import (
	"math"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	"github.com/siredmar/mdcii-engine/internal/game/building/occupancy"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// CanPlaceBuilding checks whether a building of the given type can be placed at (x, y).
func (gs *GameState) CanPlaceBuilding(btype core.BuildingType, x, y int) bool {
	if btype == core.Field {
		_, ok := gs.FarmForFieldAt(x, y)
		return ok && gs.footprintWithinBuildArea(x, y, 1, 1)
	}
	if btype == core.Tree {
		_, ok := gs.WoodcutterForTreeAt(x, y)
		return ok && gs.footprintWithinBuildArea(x, y, 1, 1)
	}
	def := core.BuildingDefs[btype]
	width, height := RotatedFootprint(def.Width, def.Height, gs.BuildRotation)
	placeable := true
	footprint.Rect{X: x, Y: y, Width: width, Height: height}.Tiles(func(tile mapgen.TileCoord) bool {
		if !gs.Map.InBounds(tile.X, tile.Y) || !gs.Map.IsLand(tile.X, tile.Y) {
			placeable = false
			return false
		}
		if occupant := gs.buildingAt(tile.X, tile.Y); occupant != 0 && !gs.canReplaceOccupantForBuild(occupant, btype) {
			placeable = false
			return false
		}
		return true
	})
	if !placeable {
		return false
	}

	if btype == core.Harbor {
		return gs.adjacentToWater(x, y, width, height)
	}

	return gs.footprintWithinBuildArea(x, y, width, height)
}

// PlaceBuilding creates a building entity at (x, y) and returns its ID.
func (gs *GameState) PlaceBuilding(btype core.BuildingType, x, y int) ecs.EntityID {
	return gs.PlaceBuildingRotated(btype, x, y, gs.BuildRotation)
}

func (gs *GameState) PlaceBuildingRotated(btype core.BuildingType, x, y, rot int) ecs.EntityID {
	if btype == core.Field {
		return gs.PlaceField(x, y)
	}
	if btype == core.Tree {
		return gs.PlaceCultivatedTree(x, y)
	}
	def := core.BuildingDefs[btype]
	width, height := RotatedFootprint(def.Width, def.Height, rot)

	islandID := 0
	if gs.Map.InBounds(x, y) {
		islandID = gs.IslandIDs[y][x]
	}

	// Remove any trees under the footprint.
	footprint.Rect{X: x, Y: y, Width: width, Height: height}.Tiles(func(tile mapgen.TileCoord) bool {
		if tid := gs.buildingAt(tile.X, tile.Y); tid != 0 {
			bc, ok := ecs.GetComponent[BuildingComp](gs.World, tid)
			if ok && bc.Type == core.Tree {
				gs.removeBuildingOccupancy(tid)
				gs.World.Despawn(tid)
				gs.Map.SetTile(tile.X, tile.Y, mapgen.TileGrass)
				gs.InvalidateFieldTargets()
			}
		}
		return true
	})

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
	gs.indexBuildingOccupancy(id)
	if atlasID, ok := gs.AtlasBuildingIDForType(btype); ok {
		gs.World.Set(id, BuildingVisualComp{AtlasID: atlasID})
	}

	codFieldBacked := false
	if def.CODID > 0 {
		codFieldBacked = gs.configurePlacedCODBuilding(id, def, islandID)
	}
	if AnimationMode(def.AnimationMode) == AnimationAlways {
		gs.setBuildingAnimationActive(id, true)
	}

	switch btype {
	case core.Harbor:
		gs.AddIslandCapacityProvider(islandID)
		gs.World.Set(id, StorageComp{
			Wares:    make(map[core.WareType]float64),
			Capacity: 50,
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
		cartIDs := gs.spawnCarts(id, def.MaxCarts, x, y)
		gs.World.Set(id, HarborComp{
			MaxCarts: def.MaxCarts,
			CartIDs:  cartIDs,
		})

	case core.FisherHut:
		gs.setPlacedOriginalProduction(id, placedOriginalProduction{
			codID:          1075,
			kind:           "BeachHouse",
			buildSample:    "Standard",
			productionKind: "Fishery",
			produces:       "Food",
			produceAmount:  1,
			capacity:       4,
			interval:       28,
		})

	case core.Woodcutter:
		gs.setFieldBackedResourceBuilding(id, gs.FieldConfig.WoodcutterCODID, "Building", "Plantation", gs.FieldConfig.TreeResource, gs.FieldConfig.TreeOutput, 4)

	case core.Farm:
		gs.setFieldBackedResourceBuilding(id, gs.FieldConfig.FarmCODID, "Building", "Plantation", gs.FieldConfig.Resource, gs.FieldConfig.ResourceOutput, 4)

	case core.House:
		gs.addPopulation(islandID, 5)
	}

	// Every non-Road/Tree building carries its type's cod coverage radius,
	// centered on its footprint, so the click overlay shows each building's own
	// reach — not just the hubs.
	if btype != core.Road && btype != core.Tree && def.Production.Radius > 0 {
		gs.World.Set(id, NewBuildRangeComp(def.Production.Radius, x, y, width, height))
	}

	if codFieldBacked || btype == core.Farm || btype == core.Woodcutter {
		gs.fieldBackedTilesNormalized = false
		gs.InvalidateFieldTargets()
	}
	gs.producerCollectorsDirty = true
	if btype != core.Road && def.Kind != "Street" {
		gs.requirementsBuildingPlaced(id)
	}

	return id
}

func (gs *GameState) configurePlacedCODBuilding(id ecs.EntityID, def core.BuildingDef, islandID int) bool {
	gs.World.Set(id, OriginalBuildingComp{
		CODID:          def.CODID,
		Kind:           def.Kind,
		BuildSample:    def.BuildSample,
		ProductionKind: def.ProductionKind,
		BuildingGroup:  def.BuildingGroup,
		RawMaterial:    def.RawMaterial,
		Produces:       def.Produces,
		AnimationSteps: def.AnimationSteps,
		GrowthDuration: def.GrowthDuration,
	})
	if def.ProductionKind == "Residence" {
		gs.addPopulation(islandID, 5)
	}
	if def.ProductionKind == "Plantation" && def.RawMaterial != "" {
		gs.setFieldBackedResourceBuilding(id, def.CODID, def.Kind, def.ProductionKind, def.RawMaterial, def.Produces, def.Capacity)
		return true
	}
	if def.Produces == "" || def.Interval <= 0 || originalProductionKindIsRawSource(def.ProductionKind) {
		return false
	}
	inputs := make(map[string]float64, len(def.Inputs))
	for resource, amount := range def.Inputs {
		inputs[resource] = amount
	}
	gs.setPlacedOriginalProduction(id, placedOriginalProduction{
		codID:           def.CODID,
		kind:            def.Kind,
		buildSample:     def.BuildSample,
		productionKind:  def.ProductionKind,
		rawMaterial:     def.RawMaterial,
		produces:        def.Produces,
		produceAmount:   def.ProduceAmount,
		inputs:          inputs,
		depositResource: def.DepositResource,
		capacity:        def.Capacity,
		interval:        def.Interval,
		animationMode:   AnimationMode(def.AnimationMode),
		animationSteps:  def.AnimationSteps,
		radius:          float64(def.Production.Radius),
	})
	return false
}

func originalProductionKindIsRawSource(kind string) bool {
	switch kind {
	case "RawMaterial", "RawGrowth", "RawOre":
		return true
	default:
		return false
	}
}

func (gs *GameState) setFieldBackedResourceBuilding(id ecs.EntityID, codID int, kind, productionKind, rawMaterial, produces string, capacity float64) {
	if capacity <= 0 {
		capacity = 4
	}
	gs.World.Set(id, OriginalBuildingComp{
		CODID:          codID,
		Kind:           kind,
		ProductionKind: productionKind,
		RawMaterial:    rawMaterial,
		Produces:       produces,
	})
	gs.World.Set(id, BuildingResourceComp{
		Wares:    make(map[string]float64),
		Inbox:    make(map[string]float64),
		Outbox:   make(map[string]float64),
		Capacity: capacity,
	})
}

type placedOriginalProduction struct {
	codID           int
	kind            string
	buildSample     string
	productionKind  string
	rawMaterial     string
	produces        string
	produceAmount   float64
	inputs          map[string]float64
	depositResource string
	capacity        float64
	interval        float64
	animationMode   AnimationMode
	animationSteps  int
	radius          float64
}

func (gs *GameState) setPlacedOriginalProduction(id ecs.EntityID, recipe placedOriginalProduction) {
	gs.World.Set(id, OriginalBuildingComp{
		CODID:          recipe.codID,
		Kind:           recipe.kind,
		BuildSample:    recipe.buildSample,
		ProductionKind: recipe.productionKind,
		RawMaterial:    recipe.rawMaterial,
		Produces:       recipe.produces,
		AnimationSteps: recipe.animationSteps,
	})
	inputs := recipe.inputs
	if inputs == nil {
		inputs = make(map[string]float64)
	}
	gs.World.Set(id, BuildingResourceComp{
		Wares:    make(map[string]float64),
		Inbox:    make(map[string]float64),
		Outbox:   make(map[string]float64),
		Capacity: recipe.capacity,
	})
	gs.World.Set(id, OriginalProductionComp{
		Produces:        recipe.produces,
		ProduceAmount:   recipe.produceAmount,
		Inputs:          inputs,
		DepositResource: recipe.depositResource,
		Interval:        recipe.interval,
		AnimationMode:   recipe.animationMode,
		AnimationSteps:  recipe.animationSteps,
		Radius:          recipe.radius,
	})
}

func BuildingDrawDepth(pos PositionComp, bc BuildingComp, mapW, mapH, viewRotation int) float64 {
	depth := math.Inf(-1)
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	buildingFootprint(pos, bc).Tiles(func(tile mapgen.TileCoord) bool {
		vx, vy := isometric.RotateTile(tile.X, tile.Y, mapW, mapH, (4-viewRotation)%4)
		_, sy := projection.Project(vx, vy, 0)
		if sy > depth {
			depth = sy
		}
		return true
	})
	return depth
}

func (gs *GameState) canReplaceOccupantForBuild(id ecs.EntityID, btype core.BuildingType) bool {
	if btype == core.Tree || btype == core.Road || btype == core.Field {
		return false
	}
	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	return ok && bc.Type == core.Tree
}

func (gs *GameState) FarmForFieldAt(x, y int) (ecs.EntityID, bool) {
	return gs.producerForCultivationAt(gs.FieldConfig.FarmType, x, y)
}

func (gs *GameState) WoodcutterForTreeAt(x, y int) (ecs.EntityID, bool) {
	return gs.producerForCultivationAt(core.Woodcutter, x, y)
}

func (gs *GameState) producerForCultivationAt(ownerType core.BuildingType, x, y int) (ecs.EntityID, bool) {
	if !gs.Map.InBounds(x, y) || !gs.Map.IsLand(x, y) || gs.buildingAt(x, y) != 0 {
		return 0, false
	}
	islandID := gs.IslandIDAtTile(x, y)
	if islandID <= 0 {
		return 0, false
	}
	var best ecs.EntityID
	bestDist := math.Inf(1)
	for _, id := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](gs.IslandScope(islandID)) {
		bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
		if !ok || bc.Type != ownerType {
			continue
		}
		br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
		if !ok || br.Range <= 0 {
			continue
		}
		circle, ok := buildRangeCircle(*br)
		if !ok {
			continue
		}
		point := buildingradius.Point{X: float64(x), Y: float64(y)}
		dist := circle.DistanceSquared(point)
		if circle.Contains(point) && dist < bestDist {
			best = id
			bestDist = dist
		}
	}
	return best, best != 0
}

func (gs *GameState) PlaceField(x, y int) ecs.EntityID {
	farmID, ok := gs.FarmForFieldAt(x, y)
	if !ok {
		return 0
	}
	cfg := gs.FieldConfig
	vis := BuildingVisualComp{AtlasID: cfg.FieldCODID, AnimationFrame: 0}
	if cfg.AnimationFrameID > 0 {
		vis.AtlasID = cfg.AnimationFrameID
	}
	islandID := 0
	if gs.Map.InBounds(x, y) {
		islandID = gs.IslandIDs[y][x]
	}
	id := gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{Type: core.Field, Width: 1, Height: 1, Built: true},
		vis,
		FieldComp{
			FarmID:           farmID,
			Resource:         cfg.Resource,
			State:            FieldInitial,
			Stage:            0,
			MaxStage:         cfg.MaxStage,
			GrowthDuration:   cfg.GrowthDuration,
			HarvestDuration:  cfg.HarvestDuration,
			SourceCODID:      cfg.FieldCODID,
			FarmCODID:        cfg.FarmCODID,
			AnimationFrameID: cfg.AnimationFrameID,
		},
		IslandComp{IslandID: islandID},
	)
	gs.indexBuildingOccupancy(id)
	gs.trackGrowingField(id)
	gs.InvalidateFieldTargets()
	return id
}

func (gs *GameState) PlaceCultivatedTree(x, y int) ecs.EntityID {
	woodcutterID, ok := gs.WoodcutterForTreeAt(x, y)
	if !ok {
		return 0
	}
	islandID := 0
	if gs.Map.InBounds(x, y) {
		islandID = gs.IslandIDs[y][x]
	}
	id := gs.World.Spawn(
		PositionComp{X: x, Y: y},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AnimationFrame: 0},
		FieldComp{
			FarmID:          woodcutterID,
			Resource:        gs.producerTargetResource(woodcutterID),
			State:           FieldInitial,
			Stage:           0,
			MaxStage:        gs.FieldConfig.TreeMaxStage,
			GrowthDuration:  gs.FieldConfig.TreeGrowthDuration,
			HarvestDuration: gs.FieldConfig.HarvestDuration,
		},
		IslandComp{IslandID: islandID},
	)
	gs.indexBuildingOccupancy(id)
	gs.trackGrowingField(id)
	gs.InvalidateFieldTargets()
	return id
}

// DeleteBuilding removes a building entity and cleans up related state.
func (gs *GameState) DeleteBuilding(id ecs.EntityID) {
	if !gs.World.Alive(id) {
		return
	}
	if _, isRoad := ecs.GetComponent[RoadComp](gs.World, id); isRoad {
		if position, ok := ecs.GetComponent[PositionComp](gs.World, id); ok {
			gs.DeleteRoad(position.X, position.Y)
		}
		return
	}
	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		return
	}
	isTree := gs.isTreeEntity(id)
	if _, isField := ecs.GetComponent[FieldComp](gs.World, id); isField || isTree {
		gs.removeFieldTarget(id)
	}
	gs.producerCollectorsDirty = true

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

	if isTree {
		if pos, ok := ecs.GetComponent[PositionComp](gs.World, id); ok {
			width, height := bc.Width, bc.Height
			if width <= 0 {
				width = 1
			}
			if height <= 0 {
				height = 1
			}
			footprint.Rect{X: pos.X, Y: pos.Y, Width: width, Height: height}.Tiles(func(tile mapgen.TileCoord) bool {
				gs.Map.SetTile(tile.X, tile.Y, mapgen.TileGrass)
				return true
			})
		}
	}

	gs.requirementsBuildingDeleted(id)
	gs.removeBuildingOccupancy(id)
	gs.World.Despawn(id)
}

// ConfigureCapacityProviderBuilding attaches storage, build-range, and carts to a
// building that contributes island capacity.
func (gs *GameState) ConfigureCapacityProviderBuilding(id ecs.EntityID, islandID, x, y, width, height int, btype core.BuildingType, radius int) {
	def, ok := core.BuildingDefs[btype]
	if !ok {
		return
	}
	gs.AddIslandCapacityProvider(islandID)
	gs.World.Set(id, StorageComp{
		Wares:    make(map[core.WareType]float64),
		Capacity: 50,
	})
	// The original Kontor/Markt carry Radius 0 in haeuser.cod; fall back to the
	// type-level default so the imported hub still projects a build range.
	if radius <= 0 {
		radius = def.Production.Radius
	}
	gs.World.Set(id, NewBuildRangeComp(radius, x, y, width, height))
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
	if _, hasStorage := ecs.GetComponent[StorageComp](world, id); hasStorage {
		if _, hasCarts := ecs.GetComponent[HarborComp](world, id); hasCarts {
			return true
		}
	}
	orig, ok := ecs.GetComponent[OriginalBuildingComp](world, id)
	if !ok {
		return false
	}
	return orig.Kind == "Headquarters" || orig.ProductionKind == "Market"
}

func buildingProvidesPopulation(bc *BuildingComp, id ecs.EntityID, world *ecs.World) bool {
	orig, ok := ecs.GetComponent[OriginalBuildingComp](world, id)
	if !ok {
		return bc.Type == core.House
	}
	return orig.ProductionKind == "Residence"
}

func buildingFootprint(position PositionComp, building BuildingComp) footprint.Rect {
	return footprint.Rect{
		X:      position.X,
		Y:      position.Y,
		Width:  building.Width,
		Height: building.Height,
	}
}

// indexBuildingOccupancy adds or refreshes a building in the derived tile
// index. Non-blocking imported visuals intentionally remain selectable by
// entity queries but do not prevent construction.
func (gs *GameState) indexBuildingOccupancy(id ecs.EntityID) {
	if gs.buildingOccupancy == nil {
		gs.buildingOccupancy = make(map[int]*occupancy.Index)
	}
	for _, index := range gs.buildingOccupancy {
		index.Remove(id)
	}
	if _, nonBlocking := ecs.GetComponent[NonBlockingComp](gs.World, id); nonBlocking {
		return
	}
	position, hasPosition := ecs.GetComponent[PositionComp](gs.World, id)
	building, hasBuilding := ecs.GetComponent[BuildingComp](gs.World, id)
	if !hasPosition || !hasBuilding {
		return
	}
	islandID, ok := gs.entityIslandID(id)
	if !ok {
		return
	}
	index := gs.buildingOccupancy[islandID]
	if index == nil {
		index = occupancy.New()
		gs.buildingOccupancy[islandID] = index
	}
	index.Add(id, buildingFootprint(*position, *building))
}

func (gs *GameState) removeBuildingOccupancy(id ecs.EntityID) {
	for _, index := range gs.buildingOccupancy {
		index.Remove(id)
	}
}

// RebuildBuildingOccupancy reconstructs the derived tile index after entities
// have been loaded or imported directly into the ECS world.
func (gs *GameState) RebuildBuildingOccupancy() {
	gs.RebuildIslandOwnership()
	gs.buildingOccupancy = make(map[int]*occupancy.Index)
	for _, islandID := range gs.islandScopeIDs() {
		for _, id := range ecs.Query2In[PositionComp, BuildingComp](gs.IslandScope(islandID)) {
			gs.indexBuildingOccupancy(id)
		}
	}
}

// buildingAt returns the lowest entity ID of a blocking building occupying
// tile (x, y), or 0 if none.
func (gs *GameState) buildingAt(x, y int) ecs.EntityID {
	if gs.buildingOccupancy == nil {
		gs.RebuildBuildingOccupancy()
	}
	index := gs.buildingOccupancy[gs.IslandIDAtTile(x, y)]
	if index == nil {
		return 0
	}
	return index.At(mapgen.TileCoord{X: x, Y: y})
}

// GetBuildingAtTile returns the building occupying tile (x, y), if any.
func (gs *GameState) GetBuildingAtTile(x, y int) (ecs.EntityID, bool) {
	id := gs.buildingAt(x, y)
	return id, id != 0
}

// adjacentToWater checks if any tile along the perimeter of the building footprint
// is adjacent to a water tile.
func (gs *GameState) adjacentToWater(x, y, w, h int) bool {
	rect := footprint.Rect{X: x, Y: y, Width: w, Height: h}
	adjacent := false
	rect.Tiles(func(tile mapgen.TileCoord) bool {
		for _, d := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			neighbor := mapgen.TileCoord{X: tile.X + d[0], Y: tile.Y + d[1]}
			if rect.Contains(neighbor) {
				continue
			}
			if !gs.Map.InBounds(neighbor.X, neighbor.Y) || gs.Map.IsWater(neighbor.X, neighbor.Y) {
				adjacent = true
				return false
			}
		}
		return true
	})
	return adjacent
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
	islandID, hasIsland := gs.entityIslandID(ownerID)
	for i := 0; i < n; i++ {
		components := []any{
			WorldPosComp{X: float64(x), Y: float64(y)},
			PositionComp{X: x, Y: y},
			CartComp{
				OwnerID: ownerID,
				State:   CartIdle,
				Speed:   2.0,
			},
		}
		if hasIsland {
			components = append(components, IslandComp{IslandID: islandID})
		}
		cid := gs.World.Spawn(components...)
		ids = append(ids, cid)
	}
	return ids
}

// addPopulation adjusts the population for the settlement on the given island.
func (gs *GameState) addPopulation(islandID, delta int) {
	ids := ecs.Query1[SettlementComp](gs.World)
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
