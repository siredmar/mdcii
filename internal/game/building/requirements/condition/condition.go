package condition

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
)

type Always struct{}

func (Always) Applies(requirements.Context) bool        { return true }
func (Always) Dependencies() requirements.DependencySet { return requirements.DependencyNone }
func (Always) Describe() string                         { return "always" }

type All []requirements.Condition

func (conditions All) Applies(context requirements.Context) bool {
	for _, item := range conditions {
		if item != nil && !item.Applies(context) {
			return false
		}
	}
	return true
}

func (conditions All) Dependencies() requirements.DependencySet {
	var dependencies requirements.DependencySet
	for _, item := range conditions {
		if item != nil {
			dependencies |= item.Dependencies()
		}
	}
	return dependencies
}

func (All) Describe() string { return "all" }

type Any []requirements.Condition

func (conditions Any) Applies(context requirements.Context) bool {
	for _, item := range conditions {
		if item != nil && item.Applies(context) {
			return true
		}
	}
	return false
}

func (conditions Any) Dependencies() requirements.DependencySet {
	var dependencies requirements.DependencySet
	for _, item := range conditions {
		if item != nil {
			dependencies |= item.Dependencies()
		}
	}
	return dependencies
}

func (Any) Describe() string { return "any" }

type Not struct{ Condition requirements.Condition }

func (n Not) Applies(context requirements.Context) bool {
	return n.Condition == nil || !n.Condition.Applies(context)
}
func (n Not) Dependencies() requirements.DependencySet {
	if n.Condition == nil {
		return requirements.DependencyNone
	}
	return n.Condition.Dependencies()
}
func (Not) Describe() string { return "not" }

type ResidenceTierAtLeast struct{ Tier int }

func (c ResidenceTierAtLeast) Applies(context requirements.Context) bool {
	return context.ResidenceTier >= c.Tier
}
func (ResidenceTierAtLeast) Dependencies() requirements.DependencySet {
	return requirements.DependencyResidenceTier
}
func (c ResidenceTierAtLeast) Describe() string { return fmt.Sprintf("residence tier >= %d", c.Tier) }

type IslandPopulationAtLeast struct{ Count int }

func (c IslandPopulationAtLeast) Applies(context requirements.Context) bool {
	return context.IslandPopulation >= c.Count
}
func (IslandPopulationAtLeast) Dependencies() requirements.DependencySet {
	return requirements.DependencyIslandPopulation
}
func (c IslandPopulationAtLeast) Describe() string {
	return fmt.Sprintf("island population >= %d", c.Count)
}

type GlobalPopulationAtLeast struct{ Count int }

func (c GlobalPopulationAtLeast) Applies(context requirements.Context) bool {
	return context.GlobalPopulation >= c.Count
}
func (GlobalPopulationAtLeast) Dependencies() requirements.DependencySet {
	return requirements.DependencyGlobalPopulation
}
func (c GlobalPopulationAtLeast) Describe() string {
	return fmt.Sprintf("global population >= %d", c.Count)
}
