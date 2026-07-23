package game

import (
	"math/bits"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	roadpath "github.com/siredmar/mdcii-engine/internal/game/road/path"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

const (
	ConnN uint8 = 1 << iota
	ConnE
	ConnS
	ConnW
)

func (gs *GameState) CanPlaceRoad(x, y int) bool {
	return gs.CanPlaceRoadType(core.Road, x, y)
}

// CanPlaceRoadType applies normal building occupancy and build-area rules to a
// selected road material.
func (gs *GameState) CanPlaceRoadType(btype core.BuildingType, x, y int) bool {
	return gs.Map.InBounds(x, y) && gs.Map.IsLand(x, y) && !gs.HasRoad(x, y) && gs.CanPlaceBuilding(btype, x, y)
}

// PlaceRoad creates a road entity at (x, y) and updates neighbor connections.
func (gs *GameState) PlaceRoad(x, y int) ecs.EntityID {
	return gs.PlaceRoadType(core.Road, x, y)
}

// PlaceRoadType creates a road using the selected COD road material. Its
// concrete BuildingComp.Type is then derived from the live connection mask.
func (gs *GameState) PlaceRoadType(btype core.BuildingType, x, y int) ecs.EntityID {
	if !gs.Map.InBounds(x, y) || !gs.Map.IsLand(x, y) {
		return 0
	}
	if rid := gs.roadEntityAt(x, y); rid != 0 {
		return rid
	}
	if occupant := gs.buildingAt(x, y); occupant != 0 {
		building, ok := ecs.GetComponent[BuildingComp](gs.World, occupant)
		if !ok || building.Type != core.Tree {
			return 0
		}
	}

	id := gs.PlaceBuildingRotated(btype, x, y, 0)
	if id == 0 {
		return 0
	}
	baseType, _ := roadVariantFamilyBase(btype)
	gs.World.Set(id, RoadComp{BaseType: baseType})
	gs.World.Remove(id, "game.RoadConnectionComp")
	gs.World.Remove(id, "game.BuildingRequirementsComp")
	gs.World.Remove(id, "game.ServiceProviderComp")

	islandID, _ := gs.entityIslandID(id)
	if gs.roadIndex != nil {
		index := gs.roadIndex[islandID]
		if index == nil {
			index = make(map[mapgen.TileCoord]ecs.EntityID)
			gs.roadIndex[islandID] = index
		}
		index[mapgen.TileCoord{X: x, Y: y}] = id
	}
	gs.invalidateHubReach(islandID)
	gs.updateRoadConnections(x, y)
	gs.roadNetworkChanged(islandID)
	return id
}

// DeleteRoad removes the road entity at (x, y) and updates neighbors.
func (gs *GameState) DeleteRoad(x, y int) {
	id := gs.roadEntityAt(x, y)
	if id == 0 {
		return
	}
	islandID, _ := gs.entityIslandID(id)
	gs.removeBuildingOccupancy(id)
	gs.requirementsBuildingDeleted(id)
	gs.World.Despawn(id)
	if gs.roadIndex != nil {
		delete(gs.roadIndex[islandID], mapgen.TileCoord{X: x, Y: y})
	}
	gs.invalidateHubReach(islandID)
	gs.updateRoadConnections(x, y)
	gs.roadNetworkChanged(islandID)
}

// HasRoad returns true if there is a road at (x, y).
func (gs *GameState) HasRoad(x, y int) bool {
	return gs.roadEntityAt(x, y) != 0
}

// FindPath uses BFS to find a path on road tiles from start to end.
// Returns nil if no path exists.
func (gs *GameState) FindPath(from, to mapgen.TileCoord) []mapgen.TileCoord {
	if gs.IslandIDAtTile(from.X, from.Y) != gs.IslandIDAtTile(to.X, to.Y) {
		return nil
	}
	return roadpath.ShortestConnected(from, to, func(current, next mapgen.TileCoord) bool {
		if next == to && !gs.HasRoad(to.X, to.Y) {
			return gs.HasRoad(current.X, current.Y)
		}
		return gs.roadTilesConnected(current, next)
	})
}

// roadEntityAt returns the entity ID of a road at (x, y) or 0 if none.
//
// Backed by the tile's island road index for O(1) lookup when populated. A
// fallback query is restricted to that same island scope.
func (gs *GameState) roadEntityAt(x, y int) ecs.EntityID {
	islandID := gs.IslandIDAtTile(x, y)
	if islandID <= 0 {
		return 0
	}
	if gs.roadIndex != nil {
		index := gs.roadIndex[islandID]
		if id, ok := index[mapgen.TileCoord{X: x, Y: y}]; ok {
			if gs.World.Alive(id) {
				return id
			}
			delete(index, mapgen.TileCoord{X: x, Y: y})
		}
		return 0
	}
	ids := ecs.Query2In[PositionComp, RoadComp](gs.IslandScope(islandID))
	for _, id := range ids {
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok {
			continue
		}
		if pos.X == x && pos.Y == y {
			return id
		}
	}
	return 0
}

// updateRoadConnections recalculates connection flags for the road at (x, y)
// and its four cardinal neighbors.
func (gs *GameState) updateRoadConnections(x, y int) {
	gs.refreshRoadTopologyAt(x, y)
	for _, neighbor := range roadNeighbors {
		gs.refreshRoadTopologyAt(x+neighbor.dx, y+neighbor.dy)
	}
}

type roadNeighbor struct {
	dx, dy int
	flag   uint8
}

var roadNeighbors = [...]roadNeighbor{
	{dx: 0, dy: -1, flag: ConnN},
	{dx: 1, dy: 0, flag: ConnE},
	{dx: 0, dy: 1, flag: ConnS},
	{dx: -1, dy: 0, flag: ConnW},
}

func (gs *GameState) refreshRoadTopologyAt(x, y int) {
	id := gs.roadEntityAt(x, y)
	if id == 0 {
		return
	}
	road, ok := ecs.GetComponent[RoadComp](gs.World, id)
	if !ok {
		return
	}
	var connections uint8
	for _, neighbor := range roadNeighbors {
		if gs.roadEntityAt(x+neighbor.dx, y+neighbor.dy) != 0 {
			connections |= neighbor.flag
		}
	}
	road.Connections = connections

	building, hasBuilding := ecs.GetComponent[BuildingComp](gs.World, id)
	if road.BaseType == 0 && hasBuilding {
		road.BaseType, _ = roadVariantFamilyBase(building.Type)
	}
	ecs.SetComponent(gs.World, id, *road)
	if !hasBuilding {
		return
	}

	variant, rotation, supported := roadVariantForConnections(road.BaseType, connections)
	if !supported {
		return
	}
	building.Type = variant
	building.Rotation = rotation
	ecs.SetComponent(gs.World, id, *building)
	if atlasID, ok := core.CODIDForBuildingType(variant); ok {
		visual, _ := ecs.GetComponent[BuildingVisualComp](gs.World, id)
		if visual == nil {
			visual = &BuildingVisualComp{}
		}
		visual.AtlasID = atlasID
		ecs.SetComponent(gs.World, id, *visual)
	}
}

func (gs *GameState) refreshAllRoadTopologies() {
	for _, index := range gs.roadIndex {
		for tile := range index {
			gs.refreshRoadTopologyAt(tile.X, tile.Y)
		}
	}
}

func roadVariantFamilyBase(buildingType core.BuildingType) (core.BuildingType, bool) {
	if buildingType == core.Road {
		return core.Road, true
	}
	codID, ok := core.CODIDForBuildingType(buildingType)
	if !ok {
		return buildingType, false
	}
	digit := codID % 10
	if digit < 1 || digit > 4 {
		return buildingType, false
	}
	baseID := codID - digit + 1
	for offset := 0; offset < 4; offset++ {
		definition, exists := core.BuildingDefs[core.BuildingTypeForCODID(baseID+offset)]
		if !exists || definition.Kind != "Street" {
			return buildingType, false
		}
	}
	return core.BuildingTypeForCODID(baseID), true
}

func roadVariantForConnections(baseType core.BuildingType, connections uint8) (core.BuildingType, int, bool) {
	baseType, supported := roadVariantFamilyBase(baseType)
	if !supported {
		return baseType, 0, false
	}
	offset := 0
	switch bits.OnesCount8(connections & 0x0f) {
	case 2:
		if connections != ConnN|ConnS && connections != ConnE|ConnW {
			offset = 1
		}
	case 3:
		offset = 2
	case 4:
		offset = 3
	}
	if baseType != core.Road {
		codID, _ := core.CODIDForBuildingType(baseType)
		baseType = core.BuildingTypeForCODID(codID + offset)
	}
	return baseType, roadRotationForConnections(connections), true
}

func roadRotationForConnections(connections uint8) int {
	switch connections & 0x0f {
	case ConnN, ConnS, ConnN | ConnS:
		return 1
	case ConnE, ConnW, ConnE | ConnW:
		return 0
	case ConnN | ConnE:
		return 0
	case ConnE | ConnS:
		return 1
	case ConnS | ConnW:
		return 2
	case ConnW | ConnN:
		return 3
	case ConnN | ConnE | ConnS:
		return 0
	case ConnE | ConnS | ConnW:
		return 1
	case ConnS | ConnW | ConnN:
		return 2
	case ConnW | ConnN | ConnE:
		return 3
	case 0:
		return 1
	default:
		return 0
	}
}

func (gs *GameState) roadTilesConnected(from, to mapgen.TileCoord) bool {
	if !gs.Map.InBounds(from.X, from.Y) || !gs.Map.InBounds(to.X, to.Y) {
		return false
	}
	fromIsland := gs.IslandIDAtTile(from.X, from.Y)
	if fromIsland <= 0 || fromIsland != gs.IslandIDAtTile(to.X, to.Y) {
		return false
	}
	fromID := gs.roadEntityAt(from.X, from.Y)
	toID := gs.roadEntityAt(to.X, to.Y)
	if fromID == 0 || toID == 0 {
		return false
	}
	if from == to {
		return true
	}
	var flag, opposite uint8
	switch {
	case to.X == from.X && to.Y == from.Y-1:
		flag, opposite = ConnN, ConnS
	case to.X == from.X+1 && to.Y == from.Y:
		flag, opposite = ConnE, ConnW
	case to.X == from.X && to.Y == from.Y+1:
		flag, opposite = ConnS, ConnN
	case to.X == from.X-1 && to.Y == from.Y:
		flag, opposite = ConnW, ConnE
	default:
		return false
	}
	fromRoad, fromOK := ecs.GetComponent[RoadComp](gs.World, fromID)
	toRoad, toOK := ecs.GetComponent[RoadComp](gs.World, toID)
	return fromOK && toOK && fromRoad.Connections&flag != 0 && toRoad.Connections&opposite != 0
}

func (gs *GameState) roadNetworkChanged(islandID int) {
	gs.requirementsRoadChanged(islandID)
	gs.resetDisconnectedCartJobs(islandID)
}

// resetDisconnectedCartJobs releases target claims whose cargo-free route was
// invalidated by a road mutation. The cart can select the same target again as
// soon as any valid route exists. Jobs carrying or reserving wares retain their
// state so a topology change cannot duplicate or lose resources.
func (gs *GameState) resetDisconnectedCartJobs(islandID int) {
	ids := ecs.Query1[CartComp](gs.World)
	if islandID > 0 {
		ids = ecs.Query1In[CartComp](gs.IslandScope(islandID))
	}
	for _, id := range ids {
		cart, ok := ecs.GetComponent[CartComp](gs.World, id)
		if !ok || !cartJobCanRestart(cart.State) || gs.cartPathConnected(cart.Path) {
			continue
		}
		cart.State = CartIdle
		cart.TargetID = 0
		cart.Path = nil
		cart.PathIdx = 0
		cart.Progress = 0
		ecs.SetComponent(gs.World, id, *cart)
	}
}

func cartJobCanRestart(state CartState) bool {
	return state == CartGoingToProducer || state == CartReturningEmpty || state == CartFetchingInput
}

func (gs *GameState) cartPathConnected(path []mapgen.TileCoord) bool {
	if len(path) == 0 || !gs.roadTilesConnected(path[0], path[0]) {
		return false
	}
	for index := 1; index < len(path); index++ {
		if !gs.roadTilesConnected(path[index-1], path[index]) {
			return false
		}
	}
	return true
}

// buildingFootprint returns the tiles a building occupies. A building without a
// PositionComp/BuildingComp yields nil.
func (gs *GameState) buildingFootprint(id ecs.EntityID) []mapgen.TileCoord {
	pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
	if !ok {
		return nil
	}
	// Fall back to a single tile when the entity has no BuildingComp (e.g. a
	// minimal test entity or a future cart-owner that isn't a full building).
	w, h := 1, 1
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		w, h = bc.Width, bc.Height
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	tiles := make([]mapgen.TileCoord, 0, w*h)
	footprint.Rect{X: pos.X, Y: pos.Y, Width: w, Height: h}.Tiles(func(tile mapgen.TileCoord) bool {
		tiles = append(tiles, tile)
		return true
	})
	return tiles
}

// roadTilesAdjacentToFootprint returns the distinct road tiles orthogonally
// adjacent to any tile of the given footprint (excluding footprint tiles
// themselves). These are the tiles a cart can stand on to service the building.
func (gs *GameState) roadTilesAdjacentToFootprint(footprint []mapgen.TileCoord) []mapgen.TileCoord {
	if len(footprint) == 0 {
		return nil
	}
	inFootprint := make(map[mapgen.TileCoord]bool, len(footprint))
	for _, t := range footprint {
		inFootprint[t] = true
	}
	dirs := [4]mapgen.TileCoord{{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0}}
	seen := make(map[mapgen.TileCoord]bool)
	var roads []mapgen.TileCoord
	for _, t := range footprint {
		for _, d := range dirs {
			n := mapgen.TileCoord{X: t.X + d.X, Y: t.Y + d.Y}
			if inFootprint[n] || seen[n] {
				continue
			}
			if gs.HasRoad(n.X, n.Y) {
				seen[n] = true
				roads = append(roads, n)
			}
		}
	}
	return roads
}

// IsBuildingRoadConnected reports whether any tile adjacent to the building's
// footprint holds a road.
func (gs *GameState) IsBuildingRoadConnected(id ecs.EntityID) bool {
	return len(gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(id))) > 0
}

// RefreshRoadConnections is retained as a compatibility entry point. Building
// road state is now represented by event-driven service requirements.
func (gs *GameState) RefreshRoadConnections() {
	gs.RebuildBuildingRequirements()
}

func (gs *GameState) isRoadEntity(id ecs.EntityID) bool {
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok && bc.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[RoadComp](gs.World, id)
	return ok
}

// FindRoadPathBetweenBuildings finds the shortest road path connecting two
// buildings. It performs one traversal seeded in footprint order from every
// road tile adjacent to the origin and terminates at the first road tile
// adjacent to the target. Returns nil when either building lacks a road
// connection or no connecting road exists.
func (gs *GameState) FindRoadPathBetweenBuildings(fromID, toID ecs.EntityID) []mapgen.TileCoord {
	if !gs.entitiesShareIsland(fromID, toID) {
		return nil
	}
	origins := gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(fromID))
	if len(origins) == 0 {
		return nil
	}
	targetFootprint := gs.buildingFootprint(toID)
	targets := gs.roadTilesAdjacentToFootprint(targetFootprint)
	if len(targets) == 0 {
		return nil
	}
	return roadpath.ShortestBetweenConnected(origins, targets, gs.roadTilesConnected)
}
