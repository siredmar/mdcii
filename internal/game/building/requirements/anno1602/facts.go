package anno1602

import (
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
)

func Facts(def building.Definition) requirements.BuildingFacts {
	return requirements.BuildingFacts{
		BuildingID:     def.ID,
		VisualID:       def.VisualID,
		Archetype:      def.Archetype,
		Kind:           string(def.Kind),
		ProductionKind: string(def.Production.Kind),
		BuildingGroup:  def.ResidenceGroup,
		Produces:       def.Production.Produces,
		HasInputs:      len(def.Production.Inputs) != 0,
		Radius:         def.Production.Radius,
	}
}

func AllFacts(catalog *building.Catalog) []requirements.BuildingFacts {
	if catalog == nil {
		return nil
	}
	definitions := catalog.All()
	facts := make([]requirements.BuildingFacts, 0, len(definitions))
	for _, definition := range definitions {
		facts = append(facts, Facts(definition))
	}
	return facts
}
