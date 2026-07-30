package load

import "github.com/siredmar/mdcii-engine/internal/game"

// Loader is the format-neutral savegame boundary. Implementations translate
// source-specific data into a self-contained game state; callers never depend
// on source-format types after Load returns.
type Loader interface {
	Load(path string) (*game.GameState, error)
}
