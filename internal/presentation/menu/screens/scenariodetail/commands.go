package scenariodetail

import (
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
)

type StartScenario struct {
	Path string
}

func (StartScenario) IsMenuCommand() {}

func startScenario(path string) screens.Command {
	if path == "" {
		return nil
	}
	return StartScenario{Path: path}
}

func goBack(target screens.ID) screens.Command {
	return screens.Navigate{Target: target}
}
