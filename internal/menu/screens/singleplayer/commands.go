package singleplayer

import "github.com/siredmar/mdcii-engine/internal/menu/screens"

type OpenGame struct {
	Path string
}

func (OpenGame) IsMenuCommand() {}

func continueLastGame(lastGamePath string) screens.Command {
	if lastGamePath == "" {
		return nil
	}
	return OpenGame{Path: lastGamePath}
}

func returnToMainMenu(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}

func openScenarios(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}

func loadGameNotImplemented() screens.Command {
	return nil
}

func scrollUpNotImplemented() screens.Command {
	return nil
}

func scrollDownNotImplemented() screens.Command {
	return nil
}
