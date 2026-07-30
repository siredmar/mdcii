package mainmenu

import "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"

const (
	ID screens.ID = "main"
)

const (
	ShipID         = 101
	SinglePlayerID = 2
	MultiplayerID  = 3
	CreditsID      = 4
	IntroID        = 5
	ExitID         = 6
)

func New(singlePlayerScreenID screens.ID) screens.Definition {
	return screens.Definition{
		ID: ID,
		Elements: []screens.Element{
			{GadgetID: ShipID, Button: false},
			{GadgetID: SinglePlayerID, Button: true, OnClick: func() screens.Command {
				return openSinglePlayerMenu(singlePlayerScreenID)
			}},
			{GadgetID: MultiplayerID, Button: true, OnClick: multiplayerNotImplemented},
			{GadgetID: CreditsID, Button: true, OnClick: creditsNotImplemented},
			{GadgetID: IntroID, Button: true, OnClick: introNotImplemented},
			{GadgetID: ExitID, Button: true, OnClick: exitApplication},
		},
	}
}
