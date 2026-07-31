package game

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/game/building"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func newTestGameState(gameMap *mapgen.GameMap) *GameState {
	return NewGameStateWithOptions(gameMap, GameStateOptions{SpawnForestTrees: true, BuildingCatalog: testsupport.GameDataCatalog()})
}

func newTestGameStateWithDefinitions(gameMap *mapgen.GameMap, definitions []building.Definition) *GameState {
	return NewGameStateWithOptions(gameMap, GameStateOptions{SpawnForestTrees: true, BuildingCatalog: testsupport.GameDataCatalog(definitions...)})
}

func newTestGameStateWithOptions(gameMap *mapgen.GameMap, opts GameStateOptions) *GameState {
	opts.BuildingCatalog = testsupport.GameDataCatalog()
	return NewGameStateWithOptions(gameMap, opts)
}

type testCatalogLoader struct{}

type animationTestDefinition struct {
	ProductionKind string
	AnimationTime  int
	AnimationSteps int
	AnimationMode  building.AnimationMode
}

func animationTestCatalog(definitions map[core.BuildingID]animationTestDefinition) *building.Catalog {
	items := make([]building.Definition, 0, len(definitions))
	for id, definition := range definitions {
		productionKind := building.ProductionNone
		if id == core.Marketplace || definition.ProductionKind == "Market" {
			productionKind = building.ProductionMarket
		}
		items = append(items, building.Definition{
			ID: id, Name: string(id), Kind: building.KindBuilding, Width: 1, Height: 1,
			Production: building.Production{Kind: productionKind},
			Animation:  building.Animation{Time: definition.AnimationTime, Steps: definition.AnimationSteps, Mode: definition.AnimationMode},
		})
	}
	catalog, err := building.NewCatalog("animation-test", building.Source{Format: "test", SHA256: "test", ParsedSHA256: "test"}, items)
	if err != nil {
		panic(err)
	}
	return catalog
}

func (testCatalogLoader) Load(id building.CatalogID) (*building.Catalog, error) {
	catalog := testsupport.GameDataCatalog()
	if catalog.ID != id {
		return nil, fmt.Errorf("unknown test catalog %q", id)
	}
	return catalog, nil
}

func loadTestGame(filename string) (*GameState, error) {
	return LoadGameWithCatalogs(filename, testCatalogLoader{}, nil)
}
