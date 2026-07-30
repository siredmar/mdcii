package scenarios

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
)

type ShowDetails struct {
	Scenario scenario.Scenario
}

func (ShowDetails) IsMenuCommand() {}

type Scroll struct {
	Delta int
}

func (Scroll) IsMenuCommand() {}

func showDetails(selected scenario.Scenario) screens.Command {
	return ShowDetails{Scenario: selected}
}

func goBack(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}

func scroll(delta int) screens.Command {
	return Scroll{Delta: delta}
}
