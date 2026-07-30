package menu

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/savegames"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenarios"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

type State struct {
	assets         *Assets
	catalogue      []scenario.Scenario
	screen         screens.Definition
	list           singleplayer.List
	scenarioOffset int
	savegameOffset int
}

func NewState(assets *Assets, catalogue []scenario.Scenario) *State {
	return &State{assets: assets, catalogue: catalogue, screen: mainmenu.New(singleplayer.ID)}
}

func (state *State) Assets() *Assets {
	if state == nil {
		return nil
	}
	return state.assets
}

func (state *State) Definition() screens.Definition {
	if state == nil {
		return screens.Definition{}
	}
	return state.screen
}

func (state *State) Screen() screens.ID {
	return state.Definition().ID
}

// Apply updates presentation-owned navigation state and returns commands that
// the application session must handle.
func (state *State) Apply(command screens.Command) screens.Command {
	if state == nil || command == nil {
		return nil
	}
	if selection, ok := command.(scenarios.ShowDetails); ok {
		state.screen = scenariodetail.New(selection.Scenario, singleplayer.ID)
		return nil
	}
	if show, ok := command.(singleplayer.ShowList); ok {
		state.list = show.List
		if state.list == singleplayer.ScenarioList {
			state.scenarioOffset = 0
		} else {
			state.savegameOffset = 0
		}
		state.rebuildSingleplayer()
		return nil
	}
	if scroll, ok := command.(singleplayer.Scroll); ok {
		state.Scroll(scroll.Delta)
		return nil
	}
	if navigation, ok := command.(screens.Navigate); ok {
		state.openScreen(navigation.Target)
		return nil
	}
	return command
}

func (state *State) Scroll(delta int) {
	if state == nil || delta == 0 {
		return
	}
	if state.list == singleplayer.ScenarioList {
		state.scenarioOffset = scenarios.MoveOffset(state.catalogue, state.scenarioOffset, delta)
	} else if state.assets != nil {
		state.savegameOffset = savegames.MoveOffset(state.assets.Savegames, state.savegameOffset, delta)
	}
	state.rebuildSingleplayer()
}

func (state *State) openScreen(id screens.ID) {
	switch id {
	case mainmenu.ID:
		state.screen = mainmenu.New(singleplayer.ID)
	case singleplayer.ID:
		state.list = singleplayer.ScenarioList
		state.scenarioOffset = 0
		state.savegameOffset = 0
		state.rebuildSingleplayer()
	}
}

func (state *State) rebuildSingleplayer() {
	if state == nil || state.assets == nil {
		return
	}
	state.screen = singleplayer.New(state.assets.LastGamePath, mainmenu.ID)
	if state.list == singleplayer.SavegameList {
		state.screen = savegames.Populate(state.screen, state.assets.Savegames, state.savegameOffset)
		return
	}
	state.screen = scenarios.Populate(state.screen, state.catalogue, state.scenarioOffset)
}
