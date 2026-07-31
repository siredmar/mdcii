package game

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

type MapGenerator func(width, height int, seed int64) *mapgen.Map

// SaveData is the top-level serialization format.
type SaveData struct {
	CatalogID       building.CatalogID    `json:"catalog_id,omitempty"`
	MapSeed         int64                 `json:"map_seed"`
	MapWidth        int                   `json:"map_width"`
	MapHeight       int                   `json:"map_height"`
	MapTiles        []mapgen.TileType     `json:"map_tiles,omitempty"`
	Rotation        int                   `json:"rotation"`
	BuildRot        int                   `json:"build_rotation"`
	AnimationTimers []SavedAnimationTimer `json:"animation_timers,omitempty"`
	Entities        []SavedEntity         `json:"entities"`
}

type SavedAnimationTimer struct {
	ID           AnimationTimerID `json:"id"`
	Tick         uint64           `json:"tick"`
	ElapsedNanos int64            `json:"elapsed_nanos,omitempty"`
}

// SavedEntity stores one entity and all its components.
type SavedEntity struct {
	ID         uint64                     `json:"id"`
	Components map[string]json.RawMessage `json:"components"`
}

// SaveGame serializes the full game state to a JSON file.
func (gs *GameState) SaveGame(filename string) error {
	sd := SaveData{
		MapSeed:         gs.Map.Seed,
		MapWidth:        gs.Map.Width,
		MapHeight:       gs.Map.Height,
		MapTiles:        flattenMapTiles(gs.Map),
		Rotation:        gs.Rotation,
		BuildRot:        gs.BuildRotation,
		AnimationTimers: gs.savedAnimationTimers(),
	}
	if gs.Buildings != nil {
		sd.CatalogID = gs.Buildings.ID
	}

	for _, id := range gs.World.AllEntities() {
		se := SavedEntity{
			ID:         uint64(id),
			Components: make(map[string]json.RawMessage),
		}

		for _, t := range gs.World.ComponentTypes(id) {
			name := ecs.ComponentTypeName(t)
			comp := gs.World.Get(id, t)
			if comp == nil {
				continue
			}
			data, err := json.Marshal(comp)
			if err != nil {
				return fmt.Errorf("marshal %s for entity %d: %w", name, id, err)
			}
			se.Components[name] = data
		}

		sd.Entities = append(sd.Entities, se)
	}

	data, err := json.MarshalIndent(sd, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save data: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

// LoadGame reconstructs a GameState from a JSON save file.
func LoadGame(filename string) (*GameState, error) {
	return LoadGameWithCatalogs(filename, nil, nil)
}

// LoadGameWithGenerator supports legacy saves that predate embedded map tiles.
// The composition layer supplies the concrete generator; the game package does
// not choose a world-generation implementation.
func LoadGameWithGenerator(filename string, generator MapGenerator) (*GameState, error) {
	return LoadGameWithCatalogs(filename, nil, generator)
}

// BuildingCatalogLoader resolves immutable catalogs by the ID referenced from
// native saves. building.Store implements this interface.
type BuildingCatalogLoader interface {
	Load(building.CatalogID) (*building.Catalog, error)
}

// LoadGameWithCatalogs reconstructs a native save using its exact game-data
// catalog. Legacy saves without a catalog ID remain readable.
func LoadGameWithCatalogs(filename string, catalogs BuildingCatalogLoader, generator MapGenerator) (*GameState, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}

	var sd SaveData
	if err := json.Unmarshal(data, &sd); err != nil {
		return nil, fmt.Errorf("unmarshal save data: %w", err)
	}
	var gameData *building.Catalog
	if sd.CatalogID != "" {
		if catalogs == nil {
			return nil, fmt.Errorf("save references building catalog %q but no catalog loader was provided", sd.CatalogID)
		}
		gameData, err = catalogs.Load(sd.CatalogID)
		if err != nil {
			return nil, fmt.Errorf("load building catalog %q: %w", sd.CatalogID, err)
		}
	}

	m, err := mapFromSaveData(sd, generator)
	if err != nil {
		return nil, err
	}
	gs := NewGameStateWithOptions(m, GameStateOptions{SpawnForestTrees: false, BuildingCatalog: gameData})
	gs.Rotation = sd.Rotation
	gs.BuildRotation = sd.BuildRot
	gs.restoreAnimationTimers(sd.AnimationTimers)

	for _, se := range sd.Entities {
		id := ecs.EntityID(se.ID)
		gs.World.SpawnWith(id)

		for name, raw := range se.Components {
			comp, err := unmarshalComponent(name, raw)
			if err != nil {
				return nil, fmt.Errorf("unmarshal %s for entity %d: %w", name, se.ID, err)
			}
			gs.World.Set(id, comp)
		}
	}

	// Entities were spawned directly rather than through placement methods, so
	// repopulate their derived indexes before computing road connectivity.
	gs.RebuildBuildingOccupancy()
	gs.RebuildRoadIndex()
	gs.RebuildBuildingRequirements()
	gs.normalizeLoadedBuildingAnimations()

	return gs, nil
}

func flattenMapTiles(m *mapgen.GameMap) []mapgen.TileType {
	tiles := make([]mapgen.TileType, 0, m.Width*m.Height)
	for y := 0; y < m.Height; y++ {
		tiles = append(tiles, m.Tiles[y]...)
	}
	return tiles
}

func mapFromSaveData(sd SaveData, generator MapGenerator) (*mapgen.GameMap, error) {
	if len(sd.MapTiles) == 0 {
		if generator == nil {
			return nil, fmt.Errorf("legacy save has no map tiles and requires a map generator")
		}
		return generator(sd.MapWidth, sd.MapHeight, sd.MapSeed), nil
	}
	if len(sd.MapTiles) != sd.MapWidth*sd.MapHeight {
		return nil, fmt.Errorf("invalid map tile count: got %d, want %d", len(sd.MapTiles), sd.MapWidth*sd.MapHeight)
	}
	m := &mapgen.GameMap{
		Width:  sd.MapWidth,
		Height: sd.MapHeight,
		Seed:   sd.MapSeed,
		Tiles:  make([][]mapgen.TileType, sd.MapHeight),
	}
	for y := 0; y < sd.MapHeight; y++ {
		m.Tiles[y] = make([]mapgen.TileType, sd.MapWidth)
		copy(m.Tiles[y], sd.MapTiles[y*sd.MapWidth:(y+1)*sd.MapWidth])
	}
	return m, nil
}

// componentRegistry maps serialized type names to their reflect.Type for deserialization.
var componentRegistry = map[string]reflect.Type{
	"game.PositionComp":             reflect.TypeOf(PositionComp{}),
	"game.WorldPosComp":             reflect.TypeOf(WorldPosComp{}),
	"game.BuildingComp":             reflect.TypeOf(BuildingComp{}),
	"game.BuildingVisualComp":       reflect.TypeOf(BuildingVisualComp{}),
	"game.FieldComp":                reflect.TypeOf(FieldComp{}),
	"game.FieldWorkerComp":          reflect.TypeOf(FieldWorkerComp{}),
	"game.FieldTargetComp":          reflect.TypeOf(FieldTargetComp{}),
	"game.ProducerReadyQueueComp":   reflect.TypeOf(ProducerReadyQueueComp{}),
	"game.NonBlockingComp":          reflect.TypeOf(NonBlockingComp{}),
	"game.BuildingAnimationComp":    reflect.TypeOf(BuildingAnimationComp{}),
	"game.BuildingBehaviorComp":     reflect.TypeOf(BuildingBehaviorComp{}),
	"game.OriginalBuildingComp":     reflect.TypeOf(BuildingBehaviorComp{}),
	"game.IslandResourceComp":       reflect.TypeOf(IslandResourceComp{}),
	"game.BuildingResourceComp":     reflect.TypeOf(BuildingResourceComp{}),
	"game.ProductionComp":           reflect.TypeOf(ProductionComp{}),
	"game.OriginalProductionComp":   reflect.TypeOf(ProductionComp{}),
	"game.IslandComp":               reflect.TypeOf(IslandComp{}),
	"game.BuildRangeComp":           reflect.TypeOf(BuildRangeComp{}),
	"game.ProducerComp":             reflect.TypeOf(ProducerComp{}),
	"game.StorageComp":              reflect.TypeOf(StorageComp{}),
	"game.CartComp":                 reflect.TypeOf(CartComp{}),
	"game.HarborComp":               reflect.TypeOf(HarborComp{}),
	"game.ShipComp":                 reflect.TypeOf(ShipComp{}),
	"game.SelectableComp":           reflect.TypeOf(SelectableComp{}),
	"game.RoadComp":                 reflect.TypeOf(RoadComp{}),
	"game.RoadConnectionComp":       reflect.TypeOf(RoadConnectionComp{}),
	"game.BuildingRequirementsComp": reflect.TypeOf(BuildingRequirementsComp{}),
	"game.ServiceProviderComp":      reflect.TypeOf(ServiceProviderComp{}),
	"game.SettlementComp":           reflect.TypeOf(SettlementComp{}),
}

// unmarshalComponent deserializes a component by its type name.
func unmarshalComponent(name string, data json.RawMessage) (any, error) {
	t, ok := componentRegistry[name]
	if !ok {
		return nil, fmt.Errorf("unknown component type: %s", name)
	}
	ptr := reflect.New(t)
	if err := json.Unmarshal(data, ptr.Interface()); err != nil {
		return nil, err
	}
	component := ptr.Elem().Interface()
	if name == "game.OriginalBuildingComp" {
		behavior := component.(BuildingBehaviorComp)
		var legacy struct {
			CODID       int
			BuildSample string
		}
		if err := json.Unmarshal(data, &legacy); err != nil {
			return nil, err
		}
		behavior.VisualID = legacy.CODID
		behavior.Archetype = legacy.BuildSample
		return behavior, nil
	}
	if field, ok := component.(FieldComp); ok {
		var legacy struct {
			SourceCODID int
			FarmCODID   int
		}
		if err := json.Unmarshal(data, &legacy); err != nil {
			return nil, err
		}
		if field.SourceVisualID == 0 {
			field.SourceVisualID = legacy.SourceCODID
		}
		if field.FarmVisualID == 0 {
			field.FarmVisualID = legacy.FarmCODID
		}
		return field, nil
	}
	return component, nil
}
