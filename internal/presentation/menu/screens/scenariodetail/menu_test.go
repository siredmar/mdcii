package scenariodetail

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenarios"
)

func TestDefinitionMatchesMissionLayout(t *testing.T) {
	selected := scenario.Scenario{
		Name: "Grunder", Path: "/game/SZENES/Grunder01.szs", Category: scenario.Campaign,
		Stars: 1, Description: "Erste Zeile.\n\n* Zweite Zeile.",
	}
	definition := New(selected, scenarios.ID)

	wantIDs := []int{
		StartID, BackID, MissionID, HighscoreID, HighscoreTableID,
		ScrollUpID, ScrollDownID, EasyID, AverageID, DemandingID, HardID,
	}
	if len(definition.Elements) != len(wantIDs) {
		t.Fatalf("element count = %d, want %d", len(definition.Elements), len(wantIDs))
	}
	for index, id := range wantIDs {
		if definition.Elements[index].GadgetID != id {
			t.Fatalf("element %d = %+v, want gadget %d", index, definition.Elements[index], id)
		}
	}
	if definition.Elements[8].GFXOffset != 1 {
		t.Fatalf("average difficulty offset = %d, want selected graphic", definition.Elements[8].GFXOffset)
	}

	start, _ := definition.FindElement(StartID)
	command, ok := start.OnClick().(StartScenario)
	if !ok || command.Path != selected.Path {
		t.Fatalf("start command = %#v", command)
	}
	back, _ := definition.FindElement(BackID)
	navigation, ok := back.OnClick().(screens.Navigate)
	if !ok || navigation.Target != scenarios.ID {
		t.Fatalf("back command = %#v", navigation)
	}
}

func TestStartIsDisabledWithoutScenarioPath(t *testing.T) {
	definition := New(scenario.Scenario{}, scenarios.ID)
	start, _ := definition.FindElement(StartID)
	if start.Button {
		t.Fatal("start button is enabled")
	}
	if command := start.OnClick(); command != nil {
		t.Fatalf("start command = %#v, want nil", command)
	}
}

func TestStartIsDisabledForCODDefinition(t *testing.T) {
	definition := New(scenario.Scenario{Path: "/game/SZENES/Endless0.cod", Source: scenario.CODSource}, scenarios.ID)
	start, _ := definition.FindElement(StartID)
	if start.Button {
		t.Fatal("start button is enabled")
	}
	if command := start.OnClick(); command != nil {
		t.Fatalf("start command = %#v, want nil", command)
	}
}
