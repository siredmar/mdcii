package singleplayer

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
)

func TestDefinition(t *testing.T) {
	definition := New("", mainmenu.ID)
	if definition.ID != ID {
		t.Fatalf("screen id = %v, want single-player menu", definition.ID)
	}

	want := []struct {
		gadgetID int
		button   bool
	}{
		{TableID, false},
		{NewGameID, true},
		{LoadGameID, true},
		{ContinueID, true},
		{MainMenuID, true},
		{ScrollUpID, true},
		{ScrollDownID, true},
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
	lastGamePath := "/game/SAVEGAME/lastgame.gam"
	definition := New(lastGamePath, mainmenu.ID)
	continueButton, _ := definition.FindElement(ContinueID)
	openGame, ok := continueButton.OnClick().(OpenGame)
	if !ok || openGame.Path != lastGamePath {
		t.Fatalf("continue command = %#v", openGame)
	}
	mainMenu, _ := definition.FindElement(MainMenuID)
	navigation, ok := mainMenu.OnClick().(screens.Navigate)
	if !ok || navigation.Target != mainmenu.ID {
		t.Fatalf("main-menu command = %#v", navigation)
	}
	newGame, _ := definition.FindElement(NewGameID)
	showScenarios, ok := newGame.OnClick().(ShowList)
	if !ok || showScenarios.List != ScenarioList {
		t.Fatalf("new-game command = %#v", showScenarios)
	}
	loadGame, _ := definition.FindElement(LoadGameID)
	showSavegames, ok := loadGame.OnClick().(ShowList)
	if !ok || showSavegames.List != SavegameList {
		t.Fatalf("load-game command = %#v", showSavegames)
	}
	scrollDown, _ := definition.FindElement(ScrollDownID)
	scroll, ok := scrollDown.OnClick().(Scroll)
	if !ok || scroll.Delta != 1 {
		t.Fatalf("scroll command = %#v", scroll)
	}
}
