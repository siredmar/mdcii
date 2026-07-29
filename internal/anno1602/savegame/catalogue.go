package savegame

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func Load(originalGameDir string) ([]Savegame, error) {
	directory := filepath.Join(originalGameDir, "SAVEGAME")
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	result := make([]Savegame, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".gam") {
			continue
		}
		result = append(result, Savegame{
			Name: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
			Path: filepath.Join(directory, entry.Name()),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result, nil
}
