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
	BuildingType   model.BuildingType
	CODID          int
	Kind           string
	BuildSample    string
	ProductionKind string
	BuildingGroup  int
	Produces       string
	HasInputs      bool
	Radius         int
}

func (f BuildingFacts) ProducesGoods() bool { return f.Produces != "" }

// Selector ANDs its populated fields. Multiple selectors in a rule are ORed.
type Selector struct {
	BuildingTypes   []model.BuildingType
	CODIDs          []int
	Kinds           []string
	BuildSamples    []string
	ProductionKinds []string
	BuildingGroups  []int
	ProducesGoods   BoolMatch
}

func (s Selector) Matches(f BuildingFacts) bool {
	return matchesComparable(s.BuildingTypes, f.BuildingType) &&
		matchesComparable(s.CODIDs, f.CODID) &&
		matchesComparable(s.Kinds, f.Kind) &&
		matchesComparable(s.BuildSamples, f.BuildSample) &&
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
