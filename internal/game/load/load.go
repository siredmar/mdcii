package load

import "github.com/siredmar/mdcii-engine/internal/game"

// Loader translates an external save into game state.
type Loader interface {
	Load(path string) (*game.GameState, error)
}
