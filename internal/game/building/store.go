package building

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	directory string
}

func NewStore(directory string) Store {
	return Store{directory: directory}
}

func (s Store) Save(catalog *Catalog) error {
	if err := catalog.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return fmt.Errorf("create building catalog directory: %w", err)
	}
	path, err := s.path(catalog.ID)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal building catalog: %w", err)
	}
	if existing, err := os.ReadFile(path); err == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("building catalog %q already exists with different content", catalog.ID)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read existing building catalog: %w", err)
	}
	temporary, err := os.CreateTemp(s.directory, ".catalog-*.json")
	if err != nil {
		return fmt.Errorf("create temporary building catalog: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return fmt.Errorf("write building catalog: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close building catalog: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("install building catalog: %w", err)
	}
	return nil
}

func (s Store) Load(id CatalogID) (*Catalog, error) {
	path, err := s.path(id)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read building catalog %q: %w", id, err)
	}
	var catalog Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return nil, fmt.Errorf("decode building catalog %q: %w", id, err)
	}
	if catalog.ID != id {
		return nil, fmt.Errorf("building catalog file %q contains id %q", id, catalog.ID)
	}
	return &catalog, nil
}

func (s Store) path(id CatalogID) (string, error) {
	digest := strings.TrimPrefix(string(id), CatalogIDPrefix)
	if len(digest) != 64 {
		return "", fmt.Errorf("invalid building catalog id %q", id)
	}
	for _, character := range digest {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return "", fmt.Errorf("invalid building catalog id %q", id)
		}
	}
	return filepath.Join(s.directory, digest+".json"), nil
}
