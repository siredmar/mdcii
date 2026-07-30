package mainmenu

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

func TestDefinition(t *testing.T) {
	definition := New(singleplayer.ID)
	if definition.ID != ID {
		t.Fatalf("screen id = %v, want main menu", definition.ID)
	}

	want := []struct {
		gadgetID int
		button   bool
	}{
		{ShipID, false},
		{SinglePlayerID, true},
		{MultiplayerID, true},
		{CreditsID, true},
		{IntroID, true},
		{ExitID, true},
	}
	if len(definition.Elements) != len(want) {
		t.Fatalf("element count = %d, want %d", len(definition.Elements), len(want))
	}
	for index, element := range definition.Elements {
		if element.GadgetID != want[index].gadgetID || element.Button != want[index].button {
			t.Fatalf("element %d = %+v, want gadget %d button %v", index, element, want[index].gadgetID, want[index].button)
		}
		if element.Button && element.OnClick == nil {
			t.Fatalf("button %d has no click command", element.GadgetID)
		}
	}
}

func TestCommands(t *testing.T) {
	definition := New(singleplayer.ID)
	singlePlayer, _ := definition.FindElement(SinglePlayerID)
	navigation, ok := singlePlayer.OnClick().(screens.Navigate)
	if !ok || navigation.Target != singleplayer.ID {
		t.Fatalf("single-player command = %#v", navigation)
	}
	exit, _ := definition.FindElement(ExitID)
	if _, ok := exit.OnClick().(Quit); !ok {
		t.Fatalf("exit command = %#v", exit.OnClick())
	}
	multiplayer, _ := definition.FindElement(MultiplayerID)
	if command := multiplayer.OnClick(); command != nil {
		t.Fatalf("multiplayer command = %#v", command)
	}
}
