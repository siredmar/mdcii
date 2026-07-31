package logistics

import (
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func newTestGameStateWithOptions(gameMap *mapgen.GameMap, opts game.GameStateOptions) *game.GameState {
	opts.BuildingCatalog = testsupport.GameDataCatalog()
	return game.NewGameStateWithOptions(gameMap, opts)
}
