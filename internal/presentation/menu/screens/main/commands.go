package mainmenu

import "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"

type Quit struct{}

func (Quit) IsMenuCommand() {}

func openSinglePlayerMenu(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}

func exitApplication() screens.Command {
	return Quit{}
}

func multiplayerNotImplemented() screens.Command {
	return nil
}

func creditsNotImplemented() screens.Command {
	return nil
}

func introNotImplemented() screens.Command {
	return nil
}
