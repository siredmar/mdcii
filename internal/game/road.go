package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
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

// PlaceRoad creates a road entity at (x, y) and updates neighbor connections.
func (gs *GameState) PlaceRoad(x, y int) ecs.EntityID {
	if !gs.Map.InBounds(x, y) || !gs.Map.IsLand(x, y) {
		return 0
	}
	if rid := gs.roadEntityAt(x, y); rid != 0 {
		return rid
	}

	id := gs.World.Spawn(
		PositionComp{X: x, Y: y},
		RoadComp{Connections: 0},
		BuildingComp{
			Type:   core.Road,
			Width:  1,
			Height: 1,
			Built:  true,
		},
	)
	gs.indexBuildingOccupancy(id)

	if gs.roadIndex != nil {
		gs.roadIndex[mapgen.TileCoord{X: x, Y: y}] = id
	}
	gs.invalidateHubReach()
	gs.updateRoadConnections(x, y)
	gs.refreshRoadConnectionsNear(x, y)
	return id
}

// DeleteRoad removes the road entity at (x, y) and updates neighbors.
func (gs *GameState) DeleteRoad(x, y int) {
	id := gs.roadEntityAt(x, y)
	if id == 0 {
		return
	}
	gs.removeBuildingOccupancy(id)
	gs.World.Despawn(id)
	if gs.roadIndex != nil {
		delete(gs.roadIndex, mapgen.TileCoord{X: x, Y: y})
	}
	gs.invalidateHubReach()
	gs.updateRoadConnections(x, y)
	gs.refreshRoadConnectionsNear(x, y)
}

// HasRoad returns true if there is a road at (x, y).
func (gs *GameState) HasRoad(x, y int) bool {
	return gs.roadEntityAt(x, y) != 0
}

// FindPath uses BFS to find a path on road tiles from start to end.
// Returns nil if no path exists.
func (gs *GameState) FindPath(from, to mapgen.TileCoord) []mapgen.TileCoord {
	return roadpath.Shortest(from, to, func(tile mapgen.TileCoord) bool {
		return gs.Map.InBounds(tile.X, tile.Y) && (tile == to || gs.HasRoad(tile.X, tile.Y))
	})
}

// roadEntityAt returns the entity ID of a road at (x, y) or 0 if none.
//
// Backed by gs.roadIndex for O(1) lookup when the index is populated;
// falls back to an O(n) scan otherwise (e.g. a state built without the
// index, or before RebuildRoadIndex runs).
func (gs *GameState) roadEntityAt(x, y int) ecs.EntityID {
	if gs.roadIndex != nil {
		if id, ok := gs.roadIndex[mapgen.TileCoord{X: x, Y: y}]; ok {
			if gs.World.Alive(id) {
				return id
			}
			delete(gs.roadIndex, mapgen.TileCoord{X: x, Y: y})
		}
		return 0
	}
	ids := ecs.Query2[PositionComp, RoadComp](gs.World)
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
	type neighbor struct {
		dx, dy int
		flag   uint8
		opp    uint8
	}
	neighbors := [4]neighbor{
		{0, -1, ConnN, ConnS},
		{1, 0, ConnE, ConnW},
		{0, 1, ConnS, ConnN},
		{-1, 0, ConnW, ConnE},
	}

	id := gs.roadEntityAt(x, y)
	if id != 0 {
		var conn uint8
		for _, nb := range neighbors {
			if gs.roadEntityAt(x+nb.dx, y+nb.dy) != 0 {
				conn |= nb.flag
			}
		}
		ecs.SetComponent(gs.World, id, RoadComp{Connections: conn})
	}

	for _, nb := range neighbors {
		nid := gs.roadEntityAt(x+nb.dx, y+nb.dy)
		if nid == 0 {
			continue
		}
		rc, ok := ecs.GetComponent[RoadComp](gs.World, nid)
		if !ok {
			continue
		}
		if id != 0 {
			rc.Connections |= nb.opp
		} else {
			rc.Connections &^= nb.opp
		}
		ecs.SetComponent(gs.World, nid, *rc)
	}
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
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			tiles = append(tiles, mapgen.TileCoord{X: pos.X + dx, Y: pos.Y + dy})
		}
	}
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

// RefreshRoadConnections recomputes the RoadConnectionComp for every building
// (any entity with a PositionComp + BuildingComp that is not itself a road).
// Called after roads or buildings change, and after load/import.
func (gs *GameState) RefreshRoadConnections() {
	for _, id := range ecs.Query2[PositionComp, BuildingComp](gs.World) {
		if gs.isRoadEntity(id) {
			continue
		}
		connected := gs.IsBuildingRoadConnected(id)
		gs.World.Set(id, RoadConnectionComp{Connected: connected})
	}
}

// refreshRoadConnectionsNear recomputes RoadConnectionComp for buildings whose
// footprint touches a tile orthogonally adjacent to (x, y) — the only ones
// whose connectivity a road change at (x, y) can flip.
func (gs *GameState) refreshRoadConnectionsNear(x, y int) {
	dirs := [4]mapgen.TileCoord{{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0}}
	refreshed := make(map[ecs.EntityID]bool)
	for _, d := range dirs {
		nx, ny := x+d.X, y+d.Y
		id := gs.buildingAt(nx, ny)
		if id == 0 || refreshed[id] {
			continue
		}
		if gs.isRoadEntity(id) {
			continue
		}
		refreshed[id] = true
		gs.World.Set(id, RoadConnectionComp{Connected: gs.IsBuildingRoadConnected(id)})
	}
}

func (gs *GameState) isRoadEntity(id ecs.EntityID) bool {
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok && bc.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[RoadComp](gs.World, id)
	return ok
}

// FindRoadPathBetweenBuildings finds the shortest road path connecting two
// buildings. It performs a single BFS seeded from every road tile adjacent to
// the origin footprint, terminating at the first road tile adjacent to the
// target footprint — so a building with multiple road-touching edges naturally
// yields the shortest route. Returns nil when either building lacks a road
// connection or no connecting road exists.
func (gs *GameState) FindRoadPathBetweenBuildings(fromID, toID ecs.EntityID) []mapgen.TileCoord {
	origins := gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(fromID))
	if len(origins) == 0 {
		return nil
	}
	targetFootprint := gs.buildingFootprint(toID)
	targets := gs.roadTilesAdjacentToFootprint(targetFootprint)
	if len(targets) == 0 {
		return nil
	}
	passable := func(tile mapgen.TileCoord) bool {
		return gs.Map.InBounds(tile.X, tile.Y) && gs.HasRoad(tile.X, tile.Y)
	}
	var shortest []mapgen.TileCoord
	for _, origin := range origins {
		for _, target := range targets {
			candidate := roadpath.Shortest(origin, target, passable)
			if candidate != nil && (shortest == nil || len(candidate) < len(shortest)) {
				shortest = candidate
			}
		}
	}
	return shortest
}
