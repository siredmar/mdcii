package anno1602

import (
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements/condition"
	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func DefaultRules() requirements.RuleSet {
	producers := producerSelectors()
	return requirements.RuleSet{
		Requirements: []requirements.RequirementRule{
			{
				ID:    "producer-goods-transport",
				AnyOf: producers,
				Requirements: []requirements.Requirement{
					{Service: requirements.ServiceGoodsTransport, When: condition.Always{}},
				},
			},
		},
		Providers: []requirements.ProviderRule{
			{
				ID:            "market-and-harbor-goods-transport",
				ProviderAnyOf: marketAndHarborSelectors(),
				TargetAnyOf:   producers,
				Provides:      requirements.SetOf(requirements.ServiceGoodsTransport),
				Reachability:  requirements.ReachabilityRangeAndRoad,
			},
		},
	}
}

func Compile(catalog *building.Catalog) (requirements.Catalog, error) {
	facts := AllFacts(catalog)
	rules := DefaultRules()
	producersPresent := selectorsMatchAny(producerSelectors(), facts)
	providersPresent := selectorsMatchAny(marketAndHarborSelectors(), facts)
	if !producersPresent {
		rules.Requirements = nil
	}
	if !producersPresent || !providersPresent {
		rules.Providers = nil
	}
	return requirements.Compile(facts, rules)
}

func selectorsMatchAny(selectors []requirements.Selector, facts []requirements.BuildingFacts) bool {
	for _, fact := range facts {
		if requirements.MatchesAny(selectors, fact) {
			return true
		}
	}
	return false
}

func producerSelectors() []requirements.Selector {
	return []requirements.Selector{
		{ProducesGoods: requirements.BoolTrue},
		{BuildingIDs: []model.BuildingID{model.FisherHut, model.Woodcutter, model.Farm}},
	}
}

func marketAndHarborSelectors() []requirements.Selector {
	return []requirements.Selector{
		{BuildingIDs: []model.BuildingID{model.Harbor, model.Marketplace}},
		{ProductionKinds: []string{string(building.ProductionMarket)}},
	}
}
