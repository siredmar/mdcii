package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/building/occupancy"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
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
	World              *ecs.World
	Map                *mapgen.GameMap
	Buildings          *building.Catalog
	Mode               GameMode
	SelectedBuildingID core.BuildingID
	SelectedShip       ecs.EntityID
	SelectedBuilding   ecs.EntityID
	Rotation           int
	BuildRotation      int
	BuildingVisuals    BuildingVisualCatalog
	FieldConfig        FieldConfig
	Islands            map[int]*IslandInfo
	IslandIDs          [][]int

	// DebugInfiniteResources keeps every original producer supplied with its
	// inputs and drains its output each tick, so production (and the bound
	// animation) never stalls waiting on the resource-transport chain. Debug
	// aid only; off by default.
	DebugInfiniteResources   bool
	animationTimers          []animationTimer
	animationTimerIndex      map[AnimationTimerID]int
	animationTimerByBuilding map[core.BuildingID]AnimationTimerID
	animationModeByBuilding  map[core.BuildingID]AnimationMode

	// roadIndex maps island then tile to its road entity, giving O(1) scoped
	// lookups for pathfinding. Maintained in PlaceRoad/DeleteRoad and rebuilt
	// after a load or import via RebuildRoadIndex.
	roadIndex map[int]map[mapgen.TileCoord]ecs.EntityID

	// buildingOccupancy maps island then tile to the blocking buildings whose
	// footprints occupy it. It is maintained by building mutation paths and
	// rebuilt after loading or importing entities directly.
	buildingOccupancy map[int]*occupancy.Index

	producerCollectorsDirty bool
	cartDispatchCursor      map[int]int
	lastCartServiceTarget   map[int]ecs.EntityID

	// hubReach caches, per hub building, the set of road tiles reachable from
	// that hub's footprint. Used to decide which producers a hub's carts can
	// service (road connectivity, not a Euclidean radius). Invalidated whenever
	// the road network changes; rebuilt lazily.
	hubReach map[ecs.EntityID]map[mapgen.TileCoord]bool

	requirementCatalog       requirements.Catalog
	requirementRegistrations map[int]*requirements.RegistrationIndex
	roadNetworks             map[int]map[mapgen.TileCoord]uint32

	fieldBackedTilesNormalized bool
	fieldTargetIndexDirty      bool
	growingFields              []ecs.EntityID
	growingFieldsInitialized   bool
}

type FieldConfig struct {
	FarmType           core.BuildingID
	FarmVisualID       int
	WoodcutterVisualID int
	FieldVisualID      int
	Resource           string
	ResourceOutput     string
	TreeResource       string
	TreeOutput         string
	MaxStage           int
	GrowthDuration     float64
	TreeMaxStage       int
	TreeGrowthDuration float64
	HarvestDuration    float64
	AnimationFrameID   int
}

// GameStateOptions controls optional world bootstrap behavior.
type GameStateOptions struct {
	SpawnForestTrees bool
	BuildingCatalog  *building.Catalog
}

// NewGameState creates a new game state from a generated map.
func NewGameState(gameMap *mapgen.GameMap) *GameState {
	return NewGameStateWithOptions(gameMap, GameStateOptions{SpawnForestTrees: true})
}

// NewGameStateWithOptions creates a new game state from a map.
func NewGameStateWithOptions(gameMap *mapgen.GameMap, opts GameStateOptions) *GameState {
	gs := &GameState{
		World:                    ecs.NewWorld(),
		Map:                      gameMap,
		Buildings:                opts.BuildingCatalog,
		BuildingVisuals:          DefaultBuildingVisualCatalog(),
		FieldConfig:              DefaultFieldConfig(),
		Islands:                  make(map[int]*IslandInfo),
		roadIndex:                make(map[int]map[mapgen.TileCoord]ecs.EntityID),
		requirementRegistrations: make(map[int]*requirements.RegistrationIndex),
		roadNetworks:             make(map[int]map[mapgen.TileCoord]uint32),
		buildingOccupancy:        make(map[int]*occupancy.Index),
		fieldTargetIndexDirty:    true,
		producerCollectorsDirty:  true,
		cartDispatchCursor:       make(map[int]int),
		lastCartServiceTarget:    make(map[int]ecs.EntityID),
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
	gs.RebuildBuildingOccupancy()
	gs.ConfigureBuildingAnimationTimers(gs.Buildings)
	if gs.Buildings != nil {
		if err := gs.ConfigureDefaultBuildingRequirements(); err != nil {
			panic(err)
		}
	}

	return gs
}

// BuildingDefinition resolves one neutral definition from this state's exact
// catalog version.
func (gs *GameState) BuildingDefinition(id core.BuildingID) (building.Definition, bool) {
	if gs == nil || gs.Buildings == nil {
		return building.Definition{}, false
	}
	return gs.Buildings.Definition(id)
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

			queue := []mapgen.TileCoord{{X: x, Y: y}}
			gs.IslandIDs[y][x] = id

			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]

				for _, d := range [4]mapgen.TileCoord{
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
					queue = append(queue, mapgen.TileCoord{X: nx, Y: ny})
				}
			}
		}
	}
}

// RebuildRoadIndex rescans road entities and repopulates the road tile index.
// Call after LoadGame or an original-save import, where roads are spawned
// directly rather than through PlaceRoad.
func (gs *GameState) RebuildRoadIndex() {
	gs.RebuildIslandOwnership()
	gs.invalidateHubReach(0)
	gs.roadIndex = make(map[int]map[mapgen.TileCoord]ecs.EntityID)
	for _, islandID := range gs.islandScopeIDs() {
		index := make(map[mapgen.TileCoord]ecs.EntityID)
		gs.roadIndex[islandID] = index
		for _, id := range ecs.Query2In[PositionComp, RoadComp](gs.IslandScope(islandID)) {
			pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
			if !ok {
				continue
			}
			index[mapgen.TileCoord{X: pos.X, Y: pos.Y}] = id
		}
	}
	gs.refreshAllRoadTopologies()
	gs.roadNetworkChanged(0)
}

// IslandName returns the display name of the given island, or "" if unknown.
func (gs *GameState) IslandName(islandID int) string {
	if info, ok := gs.Islands[islandID]; ok {
		return info.Name
	}
	return ""
}

// IslandIDAtTile returns the island ID occupying map tile (x, y), or 0 if the
// tile is out of bounds or open water.
func (gs *GameState) IslandIDAtTile(x, y int) int {
	if y < 0 || y >= len(gs.IslandIDs) {
		return 0
	}
	if x < 0 || x >= len(gs.IslandIDs[y]) {
		return 0
	}
	return gs.IslandIDs[y][x]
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
