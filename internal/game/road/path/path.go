// Package path contains pure cardinal-grid traversal policy.
package path

import world "github.com/siredmar/mdcii-engine/internal/world"

// Passable reports whether traversal may enter a tile.
type Passable func(world.TileCoord) bool

var cardinalDirections = [...]world.TileCoord{
	{X: 0, Y: -1},
	{X: 1, Y: 0},
	{X: 0, Y: 1},
	{X: -1, Y: 0},
}

type node struct {
	position world.TileCoord
	previous int
}

// Shortest returns the shortest cardinal path from from to to, including both
// endpoints. Equal-length paths are resolved deterministically in north, east,
// south, west exploration order.
func Shortest(from, to world.TileCoord, passable Passable) []world.TileCoord {
	return ShortestBetween([]world.TileCoord{from}, []world.TileCoord{to}, passable)
}

// ShortestBetween returns the shortest cardinal path from any start to any
// target in one traversal. Starts seed the queue in caller order; duplicate
// starts and targets are ignored. Equal-length paths are resolved first by
// seed order, then by north, east, south, west exploration order.
//
// Starts are accepted without consulting passable, matching Shortest's
// historical behavior. Every tile entered after a start must be passable.
func ShortestBetween(starts, targets []world.TileCoord, passable Passable) []world.TileCoord {
	if len(starts) == 0 || len(targets) == 0 {
		return nil
	}
	targetSet := make(map[world.TileCoord]struct{}, len(targets))
	for _, target := range targets {
		targetSet[target] = struct{}{}
	}

	visited := make(map[world.TileCoord]struct{}, len(starts))
	queue := make([]node, 0, len(starts))
	for _, start := range starts {
		if _, seen := visited[start]; seen {
			continue
		}
		visited[start] = struct{}{}
		queue = append(queue, node{position: start, previous: -1})
	}
	for index := range queue {
		if _, reached := targetSet[queue[index].position]; reached {
			return reconstruct(queue, index)
		}
	}
	if passable == nil {
		return nil
	}

	for index := 0; index < len(queue); index++ {
		current := queue[index]
		for _, direction := range cardinalDirections {
			next := world.TileCoord{
				X: current.position.X + direction.X,
				Y: current.position.Y + direction.Y,
			}
			if _, seen := visited[next]; seen || !passable(next) {
				continue
			}
			visited[next] = struct{}{}
			queue = append(queue, node{position: next, previous: index})
			if _, reached := targetSet[next]; reached {
				return reconstruct(queue, len(queue)-1)
			}
		}
	}
	return nil
}

// Reachable returns every passable tile reachable by cardinal traversal from
// the passable starts.
func Reachable(starts []world.TileCoord, passable Passable) map[world.TileCoord]struct{} {
	reachable := make(map[world.TileCoord]struct{})
	if passable == nil {
		return reachable
	}
	queue := make([]world.TileCoord, 0, len(starts))
	for _, start := range starts {
		if _, seen := reachable[start]; seen || !passable(start) {
			continue
		}
		reachable[start] = struct{}{}
		queue = append(queue, start)
	}
	for index := 0; index < len(queue); index++ {
		current := queue[index]
		for _, direction := range cardinalDirections {
			next := world.TileCoord{X: current.X + direction.X, Y: current.Y + direction.Y}
			if _, seen := reachable[next]; seen || !passable(next) {
				continue
			}
			reachable[next] = struct{}{}
			queue = append(queue, next)
		}
	}
	return reachable
}

func reconstruct(queue []node, end int) []world.TileCoord {
	result := make([]world.TileCoord, 0)
	for index := end; index >= 0; index = queue[index].previous {
		result = append(result, queue[index].position)
		if queue[index].previous < 0 {
			break
		}
	}
	for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
		result[left], result[right] = result[right], result[left]
	}
	return result
}
