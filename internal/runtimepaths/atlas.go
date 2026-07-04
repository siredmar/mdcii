package runtimepaths

import (
	"fmt"
	"os"
	"path/filepath"
)

// AtlasCacheDir returns the per-user atlas cache directory used by the game.
// Generated atlases live under ~/.mdcii/assets so they survive across runs.
func AtlasCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".mdcii", "assets"), nil
}
