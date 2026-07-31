package shipping

import (
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func newTestGameState(gameMap *mapgen.GameMap) *game.GameState {
	return game.NewGameStateWithOptions(gameMap, game.GameStateOptions{SpawnForestTrees: true, BuildingCatalog: testsupport.GameDataCatalog()})
}
