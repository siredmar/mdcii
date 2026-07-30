package scenarios

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

func TestScenarioRowOpensItsDetails(t *testing.T) {
	selected := scenario.Scenario{Name: "Grunder", Path: "/game/SZENES/Grunder01.szs", Category: scenario.Campaign}
	definition := New([]scenario.Scenario{selected}, singleplayer.ID, 0)

	if definition.ID != ID || len(definition.Regions) != 1 {
		t.Fatalf("definition = %+v", definition)
	}
	command, ok := definition.Regions[0].OnClick().(ShowDetails)
	if !ok || command.Scenario != selected {
		t.Fatalf("row command = %#v", command)
	}
	if definition.Regions[0].Y != definition.Texts[0].Y {
		t.Fatalf("row hitbox Y = %d, text Y = %d", definition.Regions[0].Y, definition.Texts[0].Y)
	}
	back, _ := definition.FindElement(BackID)
	navigation, ok := back.OnClick().(screens.Navigate)
	if !ok || navigation.Target != singleplayer.ID {
		t.Fatalf("back command = %#v", navigation)
	}
}

func TestScenarioListScrollsAndClamps(t *testing.T) {
	entries := make([]scenario.Scenario, 12)
	for index := range entries {
		entries[index] = scenario.Scenario{Name: string(rune('A' + index)), Category: scenario.Original}
	}

	if got := MoveOffset(entries, 0, -1); got != 0 {
		t.Fatalf("offset above start = %d", got)
	}
	if got := MoveOffset(entries, 0, 100); got != 2 {
		t.Fatalf("offset after end = %d, want 2", got)
	}
	definition := New(entries, singleplayer.ID, 2)
	if len(definition.Regions) != 10 {
		t.Fatalf("visible scenario rows = %d, want 10", len(definition.Regions))
	}
}

func TestEmptyScenarioListExplainsWhyItIsEmpty(t *testing.T) {
	definition := New(nil, singleplayer.ID, 0)
	if len(definition.Regions) != 0 {
		t.Fatalf("empty list has %d click regions", len(definition.Regions))
	}
	if len(definition.Texts) != 1 || definition.Texts[0].Value != "Keine Szenarien gefunden" {
		t.Fatalf("empty-list texts = %+v", definition.Texts)
	}
}
