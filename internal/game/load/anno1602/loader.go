package anno1602

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	"github.com/siredmar/mdcii-engine/internal/game"
	gameload "github.com/siredmar/mdcii-engine/internal/game/load"
)

type Loader struct {
	gameDir string
	catalog *buildings.Buildings
}

func NewLoader(gameDir string, catalog *buildings.Buildings) *Loader {
	return &Loader{gameDir: gameDir, catalog: catalog}
}

func (l *Loader) Load(path string) (*game.GameState, error) {
	if l.catalog == nil {
		return LoadGameState(Options{GameDir: l.gameDir, GamPath: path})
	}
	return LoadGameStateWithCatalog(Options{GameDir: l.gameDir, GamPath: path}, l.catalog)
}

var _ gameload.Loader = (*Loader)(nil)
