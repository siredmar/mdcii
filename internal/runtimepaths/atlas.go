package runtimepaths

import (
	"fmt"
	"os"
	"path/filepath"
)

// CacheDir returns the per-user generated asset cache directory.
func CacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".mdcii", "assets"), nil
}
