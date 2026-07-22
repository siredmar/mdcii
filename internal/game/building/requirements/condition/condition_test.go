package condition

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
)

func TestPopulationAndTierConditions(t *testing.T) {
	context := requirements.Context{
		ResidenceTier:    2,
		IslandPopulation: 500,
		GlobalPopulation: 1_200,
	}
	condition := All{
		ResidenceTierAtLeast{Tier: 2},
		IslandPopulationAtLeast{Count: 500},
		GlobalPopulationAtLeast{Count: 1_000},
	}
	if !condition.Applies(context) {
		t.Fatal("combined condition did not apply at all thresholds")
	}
	wantDependencies := requirements.DependencyResidenceTier |
		requirements.DependencyIslandPopulation |
		requirements.DependencyGlobalPopulation
	if got := condition.Dependencies(); got != wantDependencies {
		t.Fatalf("dependencies = %b, want %b", got, wantDependencies)
	}
	if condition.Applies(requirements.Context{ResidenceTier: 1, IslandPopulation: 500, GlobalPopulation: 1_200}) {
		t.Fatal("combined condition applied below the residence tier threshold")
	}
}

func TestAnyAndNotConditions(t *testing.T) {
	context := requirements.Context{IslandPopulation: 100}
	condition := Any{
		IslandPopulationAtLeast{Count: 500},
		Not{Condition: GlobalPopulationAtLeast{Count: 1}},
	}
	if !condition.Applies(context) {
		t.Fatal("Any did not accept its satisfied Not branch")
	}
}
