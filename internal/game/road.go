package game

import (
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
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

	gs.updateRoadConnections(x, y)
	return id
}

// DeleteRoad removes the road entity at (x, y) and updates neighbors.
func (gs *GameState) DeleteRoad(x, y int) {
	id := gs.roadEntityAt(x, y)
	if id == 0 {
		return
	}
	gs.World.Despawn(id)
	gs.updateRoadConnections(x, y)
}

// HasRoad returns true if there is a road at (x, y).
func (gs *GameState) HasRoad(x, y int) bool {
	return gs.roadEntityAt(x, y) != 0
}

// FindPath uses BFS to find a path on road tiles from start to end.
// Returns nil if no path exists.
func (gs *GameState) FindPath(from, to core.TileCoord) []core.TileCoord {
	if from == to {
		return []core.TileCoord{from}
	}

	type node struct {
		pos  core.TileCoord
		prev int
	}

	visited := make(map[core.TileCoord]bool)
	queue := []node{{pos: from, prev: -1}}
	visited[from] = true

	dirs := [4]core.TileCoord{
		{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0},
	}

	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		for _, d := range dirs {
			next := core.TileCoord{X: cur.pos.X + d.X, Y: cur.pos.Y + d.Y}
			if visited[next] {
				continue
			}
			if !gs.Map.InBounds(next.X, next.Y) {
				continue
			}
			if !gs.HasRoad(next.X, next.Y) && next != to {
				continue
			}
			visited[next] = true
			queue = append(queue, node{pos: next, prev: i})
			if next == to {
				var path []core.TileCoord
				for idx := len(queue) - 1; idx >= 0; idx = queue[idx].prev {
					path = append(path, queue[idx].pos)
					if queue[idx].prev < 0 {
						break
					}
				}
				for l, r := 0, len(path)-1; l < r; l, r = l+1, r-1 {
					path[l], path[r] = path[r], path[l]
				}
				return path
			}
		}
	}

	return nil
}

// roadEntityAt returns the entity ID of a road at (x, y) or 0 if none.
func (gs *GameState) roadEntityAt(x, y int) ecs.EntityID {
	ids := gs.World.Query("game.PositionComp", "game.RoadComp")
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
