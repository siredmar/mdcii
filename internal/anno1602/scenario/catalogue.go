package scenario

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

func Load(originalGameDir string) ([]Scenario, error) {
	directory, err := findScenariosDirectory(originalGameDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("read scenario directory %q: %w", directory, err)
	}

	result := make([]Scenario, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".szs") {
			continue
		}
		if strings.Contains(strings.ToLower(entry.Name()), "rungsspiel") {
			continue
		}

		path := filepath.Join(directory, entry.Name())
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, fmt.Errorf("read scenario %q: %w", path, readErr)
		}
		info, parseErr := readMetadata(data)
		if parseErr != nil {
			return nil, fmt.Errorf("parse scenario %q: %w", path, parseErr)
		}
		result = append(result, Scenario{
			Name: displayName(entry.Name()), Path: path, Category: info.category(),
			Stars: info.stars, Campaign: info.campaign, Mission: info.mission,
			Description: info.description,
		})
	}

	sort.Slice(result, func(left, right int) bool {
		if categoryOrder(result[left].Category) != categoryOrder(result[right].Category) {
			return categoryOrder(result[left].Category) < categoryOrder(result[right].Category)
		}
		if result[left].Campaign != result[right].Campaign {
			return result[left].Campaign < result[right].Campaign
		}
		if result[left].Mission != result[right].Mission {
			return result[left].Mission < result[right].Mission
		}
		return strings.ToLower(result[left].Name) < strings.ToLower(result[right].Name)
	})
	return result, nil
}

func findScenariosDirectory(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.EqualFold(entry.Name(), "szenes") {
			return filepath.Join(root, entry.Name()), nil
		}
	}
	return "", os.ErrNotExist
}

func displayName(filename string) string {
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	name = strings.Map(func(value rune) rune {
		if unicode.IsDigit(value) {
			return -1
		}
		return value
	}, name)
	return strings.TrimSpace(name)
}

func categoryOrder(category Category) int {
	switch category {
	case Endless:
		return 0
	case Original:
		return 1
	case Addon:
		return 2
	case Campaign:
		return 3
	default:
		return 4
	}
}
