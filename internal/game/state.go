package game

import (
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

// GameMode represents the current interaction mode.
type GameMode int

const (
	ModeNormal GameMode = iota
	ModeBuild
	ModeDelete
	ModeRoad
)

// IslandInfo holds metadata about a detected island.
type IslandInfo struct {
	ID        int
	HasHarbor bool
	HarborID  ecs.EntityID
	Name      string
}

// GameState is the central game state manager.
type GameState struct {
	World                *ecs.World
	Map                  *mapgen.GameMap
	Mode                 GameMode
	SelectedBuildingType core.BuildingType
	SelectedShip         ecs.EntityID
	SelectedBuilding     ecs.EntityID
	Rotation             int
	BuildRotation        int
	BuildingVisuals      BuildingVisualCatalog
	Islands              map[int]*IslandInfo
	IslandIDs            [][]int
}

// GameStateOptions controls optional world bootstrap behavior.
type GameStateOptions struct {
	SpawnForestTrees bool
}

// NewGameState creates a new game state from a generated map.
func NewGameState(gameMap *mapgen.GameMap) *GameState {
	return NewGameStateWithOptions(gameMap, GameStateOptions{SpawnForestTrees: true})
}

// NewGameStateWithOptions creates a new game state from a map.
func NewGameStateWithOptions(gameMap *mapgen.GameMap, opts GameStateOptions) *GameState {
	gs := &GameState{
		World:           ecs.NewWorld(),
		Map:             gameMap,
		BuildingVisuals: DefaultBuildingVisualCatalog(),
		Islands:         make(map[int]*IslandInfo),
	}

	gs.IslandIDs = make([][]int, gameMap.Height)
	for y := range gs.IslandIDs {
		gs.IslandIDs[y] = make([]int, gameMap.Width)
	}

	gs.DetectIslands()

	if opts.SpawnForestTrees {
		for y := 0; y < gameMap.Height; y++ {
			for x := 0; x < gameMap.Width; x++ {
				if gameMap.Tiles[y][x] == mapgen.TileForest {
					gs.World.Spawn(
						PositionComp{X: x, Y: y},
						BuildingComp{
							Type:   core.Tree,
							Width:  1,
							Height: 1,
							Built:  true,
						},
						IslandComp{IslandID: gs.IslandIDs[y][x]},
					)
				}
			}
		}
	}

	return gs
}

// DetectIslands uses flood fill to identify connected land masses
// and assigns each an island ID stored in IslandIDs.
func (gs *GameState) DetectIslands() {
	w := gs.Map.Width
	h := gs.Map.Height

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			gs.IslandIDs[y][x] = 0
		}
	}

	islandCounter := 0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if gs.IslandIDs[y][x] != 0 || !gs.Map.IsLand(x, y) {
				continue
			}

			islandCounter++
			id := islandCounter

			gs.Islands[id] = &IslandInfo{
				ID:   id,
				Name: islandName(id),
			}

			queue := []core.TileCoord{{X: x, Y: y}}
			gs.IslandIDs[y][x] = id

			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]

				for _, d := range [4]core.TileCoord{
					{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0},
				} {
					nx, ny := cur.X+d.X, cur.Y+d.Y
					if nx < 0 || nx >= w || ny < 0 || ny >= h {
						continue
					}
					if gs.IslandIDs[ny][nx] != 0 || !gs.Map.IsLand(nx, ny) {
						continue
					}
					gs.IslandIDs[ny][nx] = id
					queue = append(queue, core.TileCoord{X: nx, Y: ny})
				}
			}
		}
	}
}

func islandName(id int) string {
	names := []string{
		"", "Alpha", "Bravo", "Charlie", "Delta", "Echo",
		"Foxtrot", "Golf", "Hotel", "India", "Juliet",
		"Kilo", "Lima", "Mike", "November", "Oscar",
	}
	if id > 0 && id < len(names) {
		return names[id]
	}
	return "Island"
}
