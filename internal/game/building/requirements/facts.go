package requirements

import model "github.com/siredmar/mdcii-engine/internal/game/model"

// BoolMatch is a three-state selector value.
type BoolMatch uint8

const (
	BoolAny BoolMatch = iota
	BoolFalse
	BoolTrue
)

type BuildingFacts struct {
	BuildingID     model.BuildingID
	VisualID       int
	Kind           string
	Archetype      string
	ProductionKind string
	BuildingGroup  int
	Produces       string
	HasInputs      bool
	Radius         int
}

func (f BuildingFacts) ProducesGoods() bool { return f.Produces != "" }

// Selector ANDs its populated fields. Multiple selectors in a rule are ORed.
type Selector struct {
	BuildingIDs     []model.BuildingID
	VisualIDs       []int
	Kinds           []string
	Archetypes      []string
	ProductionKinds []string
	BuildingGroups  []int
	ProducesGoods   BoolMatch
}

func (s Selector) Matches(f BuildingFacts) bool {
	return matchesComparable(s.BuildingIDs, f.BuildingID) &&
		matchesComparable(s.VisualIDs, f.VisualID) &&
		matchesComparable(s.Kinds, f.Kind) &&
		matchesComparable(s.Archetypes, f.Archetype) &&
		matchesComparable(s.ProductionKinds, f.ProductionKind) &&
		matchesComparable(s.BuildingGroups, f.BuildingGroup) &&
		matchesBool(s.ProducesGoods, f.ProducesGoods())
}

func MatchesAny(selectors []Selector, facts BuildingFacts) bool {
	for _, selector := range selectors {
		if selector.Matches(facts) {
			return true
		}
	}
	return false
}

func matchesComparable[T comparable](allowed []T, value T) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if candidate == value {
			return true
		}
	}
	return false
}

func matchesBool(match BoolMatch, value bool) bool {
	switch match {
	case BoolTrue:
		return value
	case BoolFalse:
		return !value
	default:
		return true
	}
}
