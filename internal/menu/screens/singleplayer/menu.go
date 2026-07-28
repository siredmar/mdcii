package singleplayer

import "github.com/siredmar/mdcii-engine/internal/menu/screens"

const (
	ID screens.ID = "singleplayer"
)

const (
	TableID      = 1001
	NewGameID    = 1002
	LoadGameID   = 1003
	ContinueID   = 1004
	MainMenuID   = 1005
	ScrollUpID   = 1011
	ScrollDownID = 1012
)

func New(lastGamePath string, mainScreenID, scenariosScreenID screens.ID) screens.Definition {
	return screens.Definition{
		ID: ID,
		Elements: []screens.Element{
			{GadgetID: TableID, Button: false},
			{GadgetID: NewGameID, Button: true, OnClick: func() screens.Command {
				return openScenarios(scenariosScreenID)
			}},
			{GadgetID: LoadGameID, Button: true, OnClick: loadGameNotImplemented},
			{GadgetID: ContinueID, Button: true, OnClick: func() screens.Command {
				return continueLastGame(lastGamePath)
			}},
			{GadgetID: MainMenuID, Button: true, OnClick: func() screens.Command {
				return returnToMainMenu(mainScreenID)
			}},
			{GadgetID: ScrollUpID, Button: true, OnClick: scrollUpNotImplemented},
			{GadgetID: ScrollDownID, Button: true, OnClick: scrollDownNotImplemented},
		},
	}
}
