package app

import (
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func newTestGameState(gameMap *mapgen.GameMap) *game.GameState {
	return newTestGameStateWithDefinitions(gameMap, nil)
}

func newTestGameStateWithDefinitions(gameMap *mapgen.GameMap, definitions []building.Definition) *game.GameState {
	return game.NewGameStateWithOptions(gameMap, game.GameStateOptions{SpawnForestTrees: true, BuildingCatalog: testsupport.GameDataCatalog(definitions...)})
}

type animationTestDefinition struct {
	AnimationTime  int
	AnimationSteps int
	AnimationMode  building.AnimationMode
}

func animationTestCatalog(definitions map[model.BuildingID]animationTestDefinition) *building.Catalog {
	items := make([]building.Definition, 0, len(definitions))
	for id, definition := range definitions {
		items = append(items, building.Definition{ID: id, Name: string(id), Kind: building.KindBuilding, Width: 1, Height: 1, Animation: building.Animation{Time: definition.AnimationTime, Steps: definition.AnimationSteps, Mode: definition.AnimationMode}})
	}
	catalog, err := building.NewCatalog("animation-test", building.Source{Format: "test", SHA256: "test", ParsedSHA256: "test"}, items)
	if err != nil {
		panic(err)
	}
	return catalog
}
