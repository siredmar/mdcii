package fs

import (
	"fmt"
	stdfs "io/fs"
	"path/filepath"
	"strings"
)

// Resolver performs case-insensitive file lookup within one Anno installation.
// Each installation gets its own instance; no process-wide directory is cached.
type Resolver struct {
	root string
	tree []string
}

func New(root string) (*Resolver, error) {
	tree := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, _ stdfs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		tree = append(tree, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("index %q: %w", root, err)
	}
	return &Resolver{root: root, tree: tree}, nil
}

func (r *Resolver) Root() string {
	return r.root
}

func (r *Resolver) FindPathForFile(file string) (string, error) {
	wanted := strings.ToLower(filepath.ToSlash(file))
	for _, candidate := range r.tree {
		if strings.Contains(strings.ToLower(filepath.ToSlash(candidate)), wanted) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("cannot find %q below %q", file, r.root)
}
