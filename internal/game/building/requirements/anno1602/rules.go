package anno1602

import (
	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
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

func Compile(definitions map[model.BuildingID]model.BuildingDef) (requirements.Catalog, error) {
	return requirements.Compile(AllFacts(definitions), DefaultRules())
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
		{BuildSamples: []string{string(buildingscod.BuildSampleWarehouse), string(buildingscod.BuildSampleMarket)}},
		{ProductionKinds: []string{string(buildingscod.ProdtypMarket)}},
	}
}
