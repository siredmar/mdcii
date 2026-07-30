package requirements_test

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements/condition"
	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestCompileBuildsPoliciesFromFacts(t *testing.T) {
	const (
		providerType model.BuildingID = "test:provider"
		targetType   model.BuildingID = "test:target"
	)
	facts := []requirements.BuildingFacts{
		{BuildingID: providerType, ProductionKind: "FireStation"},
		{BuildingID: targetType, BuildingGroup: 1},
	}
	rules := requirements.RuleSet{
		Requirements: []requirements.RequirementRule{{
			ID:    "residence-fire-protection",
			AnyOf: []requirements.Selector{{BuildingGroups: []int{1}}},
			Requirements: []requirements.Requirement{{
				Service: requirements.ServiceFireProtection,
				When:    condition.ResidenceTierAtLeast{Tier: 2},
			}},
		}},
		Providers: []requirements.ProviderRule{{
			ID:            "fire-station",
			ProviderAnyOf: []requirements.Selector{{ProductionKinds: []string{"FireStation"}}},
			TargetAnyOf:   []requirements.Selector{{BuildingGroups: []int{1}}},
			Provides:      requirements.SetOf(requirements.ServiceFireProtection),
			Reachability:  requirements.ReachabilityRangeAndRoad,
		}},
	}

	catalog, err := requirements.Compile(facts, rules)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	target, ok := catalog.Policy(targetType)
	if !ok || len(target.Requirements) != 1 {
		t.Fatalf("target policy = %#v, found = %t", target, ok)
	}
	if target.Requirements[0].Applies(requirements.Context{ResidenceTier: 1}) {
		t.Fatal("tier-gated requirement applied before its threshold")
	}
	if !target.Requirements[0].Applies(requirements.Context{ResidenceTier: 2}) {
		t.Fatal("tier-gated requirement did not apply at its threshold")
	}
	provider, ok := catalog.Policy(providerType)
	if !ok || len(provider.Providers) != 1 {
		t.Fatalf("provider policy = %#v, found = %t", provider, ok)
	}
}

func TestCompileRejectsDuplicateRuleIDs(t *testing.T) {
	facts := []requirements.BuildingFacts{{BuildingID: "test:building"}}
	selector := []requirements.Selector{{BuildingIDs: []model.BuildingID{facts[0].BuildingID}}}
	_, err := requirements.Compile(facts, requirements.RuleSet{
		Requirements: []requirements.RequirementRule{{
			ID:           "duplicate",
			AnyOf:        selector,
			Requirements: []requirements.Requirement{{Service: requirements.ServiceWorship}},
		}},
		Providers: []requirements.ProviderRule{{
			ID:            "duplicate",
			ProviderAnyOf: selector,
			TargetAnyOf:   selector,
			Provides:      requirements.SetOf(requirements.ServiceWorship),
		}},
	})
	if err == nil {
		t.Fatal("Compile accepted duplicate rule IDs")
	}
}
