package anno1602

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildingdata "github.com/siredmar/mdcii-engine/internal/game/building"
	gameload "github.com/siredmar/mdcii-engine/internal/game/load"
)

type Loader struct {
	gameDir  string
	catalog  *buildings.Buildings
	gameData *buildingdata.Catalog
}

// NewLoader creates the Anno 1602 adapter for the format-neutral load.Loader
// interface.
func NewLoader(gameDir string, catalog *buildings.Buildings) *Loader {
	return &Loader{gameDir: gameDir, catalog: catalog}
}

// NewLoaderWithCatalog reuses both sides of the import boundary: decoded
// source data for parsing and the exact neutral catalog retained by game state.
func NewLoaderWithCatalog(gameDir string, catalog *buildings.Buildings, gameData *buildingdata.Catalog) *Loader {
	return &Loader{gameDir: gameDir, catalog: catalog, gameData: gameData}
}

func (l *Loader) Load(path string) (*game.GameState, error) {
	if l.catalog == nil {
		return LoadGameState(Options{GameDir: l.gameDir, GamPath: path})
	}
	if l.gameData != nil {
		return loadGameStateWithCatalogs(Options{GameDir: l.gameDir, GamPath: path}, l.catalog, l.gameData)
	}
	return LoadGameStateWithCatalog(Options{GameDir: l.gameDir, GamPath: path}, l.catalog)
}

var _ gameload.Loader = (*Loader)(nil)
