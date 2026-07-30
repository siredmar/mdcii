package singleplayer

import "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"

type OpenGame struct {
	Path string
}

func (OpenGame) IsMenuCommand() {}

type List int

const (
	ScenarioList List = iota
	SavegameList
)

type ShowList struct {
	List List
}

func (ShowList) IsMenuCommand() {}

type Scroll struct {
	Delta int
}

func (Scroll) IsMenuCommand() {}

func continueLastGame(lastGamePath string) screens.Command {
	if lastGamePath == "" {
		return nil
	}
	return OpenGame{Path: lastGamePath}
}

func returnToMainMenu(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}

func showList(list List) screens.Command {
	return ShowList{List: list}
}

func scroll(delta int) screens.Command {
	return Scroll{Delta: delta}
}
