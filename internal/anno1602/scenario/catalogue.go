package scenario

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
	codscenario "github.com/siredmar/mdcii-engine/internal/anno1602/cod/scenario"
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

	saveStems := make(map[string]struct{})
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".szs") && !skipScenario(entry.Name()) {
			saveStems[scenarioStem(entry.Name())] = struct{}{}
		}
	}

	result := make([]Scenario, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || skipScenario(entry.Name()) {
			continue
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension != ".szs" && extension != ".cod" {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		if extension == ".cod" {
			if _, exists := saveStems[scenarioStem(entry.Name())]; exists {
				continue
			}
			definition, parseErr := loadCODScenario(path)
			if parseErr != nil {
				return nil, fmt.Errorf("parse scenario %q: %w", path, parseErr)
			}
			description := strings.Join(definition.Text, "\n")
			if len(definition.SpecialText) > 0 {
				if description != "" {
					description += "\n\n"
				}
				description += strings.Join(definition.SpecialText, "\n")
			}
			result = append(result, Scenario{
				Name: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
				Path: path, Category: CODDefinition, Stars: definition.Difficulty,
				Campaign: -1, Mission: -1, Description: description, Source: CODSource,
			})
			continue
		}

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

func loadCODScenario(path string) (*codscenario.Scenario, error) {
	parsed, err := cod.NewCod(path, true)
	if err != nil {
		return nil, err
	}
	if err := parsed.Parse(); err != nil {
		return nil, err
	}
	return codscenario.New(parsed)
}

func skipScenario(name string) bool {
	return strings.Contains(strings.ToLower(name), "rungsspiel")
}

func scenarioStem(name string) string {
	return strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))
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
	case CODDefinition:
		return 4
	default:
		return 5
	}
}
