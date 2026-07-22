package anno1602

import (
	"sort"

	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func Facts(def model.BuildingDef) requirements.BuildingFacts {
	return requirements.BuildingFacts{
		BuildingType:   def.Type,
		CODID:          def.CODID,
		Kind:           def.Kind,
		BuildSample:    def.BuildSample,
		ProductionKind: def.ProductionKind,
		BuildingGroup:  def.BuildingGroup,
		Produces:       def.Produces,
		HasInputs:      len(def.Inputs) != 0,
		Radius:         def.Production.Radius,
	}
}

func AllFacts(definitions map[model.BuildingType]model.BuildingDef) []requirements.BuildingFacts {
	types := make([]model.BuildingType, 0, len(definitions))
	for buildingType := range definitions {
		types = append(types, buildingType)
	}
	sort.Slice(types, func(i, j int) bool { return types[i] < types[j] })
	facts := make([]requirements.BuildingFacts, 0, len(types))
	for _, buildingType := range types {
		facts = append(facts, Facts(definitions[buildingType]))
	}
	return facts
}
