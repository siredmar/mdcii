package requirements

import (
	"fmt"

	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

type BuildingPolicy struct {
	BuildingType model.BuildingType
	Requirements []Requirement
	Providers    []ProviderRule
}

// Catalog holds validated rules and their policies compiled by building type.
type Catalog struct {
	rules    RuleSet
	policies map[model.BuildingType]BuildingPolicy
}

func Compile(facts []BuildingFacts, rules RuleSet) (Catalog, error) {
	if err := validateRules(facts, rules); err != nil {
		return Catalog{}, err
	}
	catalog := Catalog{
		rules: RuleSet{
			Requirements: append([]RequirementRule(nil), rules.Requirements...),
			Providers:    append([]ProviderRule(nil), rules.Providers...),
		},
		policies: make(map[model.BuildingType]BuildingPolicy, len(facts)),
	}
	for _, building := range facts {
		catalog.policies[building.BuildingType] = catalog.PolicyForFacts(building)
	}
	return catalog, nil
}

func (c Catalog) Policy(buildingType model.BuildingType) (BuildingPolicy, bool) {
	policy, ok := c.policies[buildingType]
	return policy, ok
}

// PolicyForFacts also supports compatibility entities whose runtime components
// provide more specific facts than their BuildingType definition.
func (c Catalog) PolicyForFacts(facts BuildingFacts) BuildingPolicy {
	policy := BuildingPolicy{BuildingType: facts.BuildingType}
	for _, rule := range c.rules.Requirements {
		if MatchesAny(rule.AnyOf, facts) {
			policy.Requirements = append(policy.Requirements, rule.Requirements...)
		}
	}
	for _, rule := range c.rules.Providers {
		if MatchesAny(rule.ProviderAnyOf, facts) {
			policy.Providers = append(policy.Providers, rule)
		}
	}
	return policy
}

func (c Catalog) Configured() bool {
	return len(c.rules.Requirements) != 0 || len(c.rules.Providers) != 0
}

func validateRules(facts []BuildingFacts, rules RuleSet) error {
	seen := make(map[RuleID]struct{})
	for _, rule := range rules.Requirements {
		if rule.ID == "" {
			return fmt.Errorf("requirement rule has empty ID")
		}
		if _, duplicate := seen[rule.ID]; duplicate {
			return fmt.Errorf("duplicate rule ID %q", rule.ID)
		}
		seen[rule.ID] = struct{}{}
		if len(rule.AnyOf) == 0 || !selectorsMatchFacts(rule.AnyOf, facts) {
			return fmt.Errorf("requirement rule %q matches no building definitions", rule.ID)
		}
		if len(rule.Requirements) == 0 {
			return fmt.Errorf("requirement rule %q has no requirements", rule.ID)
		}
	}
	for _, rule := range rules.Providers {
		if rule.ID == "" {
			return fmt.Errorf("provider rule has empty ID")
		}
		if _, duplicate := seen[rule.ID]; duplicate {
			return fmt.Errorf("duplicate rule ID %q", rule.ID)
		}
		seen[rule.ID] = struct{}{}
		if rule.Provides == 0 {
			return fmt.Errorf("provider rule %q provides no services", rule.ID)
		}
		if len(rule.ProviderAnyOf) == 0 || !selectorsMatchFacts(rule.ProviderAnyOf, facts) {
			return fmt.Errorf("provider rule %q matches no provider definitions", rule.ID)
		}
		if len(rule.TargetAnyOf) == 0 || !selectorsMatchFacts(rule.TargetAnyOf, facts) {
			return fmt.Errorf("provider rule %q matches no target definitions", rule.ID)
		}
	}
	return nil
}

func selectorsMatchFacts(selectors []Selector, facts []BuildingFacts) bool {
	for _, building := range facts {
		if MatchesAny(selectors, building) {
			return true
		}
	}
	return false
}
