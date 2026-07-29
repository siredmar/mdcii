package menu

import (
	"image/color"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/savegames"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenarios"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/singleplayer"
)

type Input struct {
	CursorX         int
	CursorY         int
	WheelY          float64
	PrimaryDown     bool
	PrimaryPressed  bool
	PrimaryReleased bool
}

type State struct {
	assets         *Assets
	catalogue      []scenario.Scenario
	screen         screens.Definition
	hoveredID      int
	pressedID      int
	primaryDown    bool
	list           singleplayer.List
	scenarioOffset int
	savegameOffset int
}

func NewState(assets *Assets, catalogue []scenario.Scenario) *State {
	return &State{assets: assets, catalogue: catalogue, screen: mainmenu.New(singleplayer.ID)}
}

func (s *State) Texts(windowWidth, windowHeight int) []screens.Text {
	if s == nil {
		return nil
	}
	origin := Origin(windowWidth, windowHeight)
	texts := make([]screens.Text, len(s.screen.Texts))
	for index, source := range s.screen.Texts {
		text := source
		text.X += origin.X
		text.Y += origin.Y
		if text.ID != 0 && text.ID == s.hoveredID && text.HoverColor != (color.RGBA{}) {
			text.Color = text.HoverColor
		}
		texts[index] = text
	}
	return texts
}

func (s *State) Screen() screens.ID {
	return s.screen.ID
}

func (s *State) HoveredID() int {
	return s.hoveredID
}

func (s *State) PressedID() int {
	return s.pressedID
}

func (s *State) View(windowWidth, windowHeight int) []Element {
	if s == nil || s.assets == nil {
		return nil
	}
	origin := Origin(windowWidth, windowHeight)
	elements := []Element{{
		GFX:    0,
		Bounds: Rect{X: origin.X, Y: origin.Y, Width: CanvasWidth, Height: CanvasHeight},
	}}
	for _, screenElement := range s.screen.Elements {
		gadget, ok := s.assets.Gadgets[screenElement.GadgetID]
		if !ok {
			continue
		}
		gfx := gadget.GFX + screenElement.GFXOffset
		if screenElement.Button && (screenElement.GadgetID == s.hoveredID ||
			screenElement.GadgetID == s.pressedID && s.primaryDown) {
			gfx += gadget.PressOff
		}
		elements = append(elements, Element{
			GadgetID: screenElement.GadgetID,
			GFX:      gfx,
			Bounds: Rect{
				X:      origin.X + gadget.Position.X,
				Y:      origin.Y + gadget.Position.Y,
				Width:  gadget.Width,
				Height: gadget.Height,
			},
			Button: screenElement.Button,
		})
	}
	return elements
}

func (s *State) Update(windowWidth, windowHeight int, input Input) screens.Command {
	if s == nil {
		return nil
	}
	s.primaryDown = input.PrimaryDown
	if input.WheelY != 0 && s.screen.ID == singleplayer.ID {
		for _, element := range s.View(windowWidth, windowHeight) {
			if element.GadgetID != singleplayer.TableID || !element.Bounds.Contains(input.CursorX, input.CursorY) {
				continue
			}
			delta := 1
			if input.WheelY > 0 {
				delta = -1
			}
			s.scrollList(delta)
			break
		}
	}
	s.hoveredID = 0
	for _, element := range s.View(windowWidth, windowHeight) {
		if element.Button && element.Bounds.Contains(input.CursorX, input.CursorY) {
			s.hoveredID = element.GadgetID
			break
		}
	}
	if s.hoveredID == 0 {
		origin := Origin(windowWidth, windowHeight)
		for _, region := range s.screen.Regions {
			bounds := Rect{
				X: origin.X + region.X, Y: origin.Y + region.Y,
				Width: region.Width, Height: region.Height,
			}
			if bounds.Contains(input.CursorX, input.CursorY) {
				s.hoveredID = region.ID
				break
			}
		}
	}
	if input.PrimaryPressed {
		s.pressedID = s.hoveredID
	}
	if !input.PrimaryReleased {
		if !input.PrimaryDown && !input.PrimaryPressed {
			s.pressedID = 0
		}
		return nil
	}

	pressedID := s.pressedID
	s.pressedID = 0
	s.primaryDown = false
	if pressedID == 0 || pressedID != s.hoveredID {
		return nil
	}
	var command screens.Command
	if element, ok := s.screen.FindElement(pressedID); ok && element.OnClick != nil {
		command = element.OnClick()
	} else if region, ok := s.screen.FindRegion(pressedID); ok && region.OnClick != nil {
		command = region.OnClick()
	}
	if command == nil {
		return nil
	}
	if selection, ok := command.(scenarios.ShowDetails); ok {
		s.screen = scenariodetail.New(selection.Scenario, singleplayer.ID)
		return nil
	}
	if show, ok := command.(singleplayer.ShowList); ok {
		s.list = show.List
		if s.list == singleplayer.ScenarioList {
			s.scenarioOffset = 0
		} else {
			s.savegameOffset = 0
		}
		s.rebuildSingleplayer()
		return nil
	}
	if scroll, ok := command.(singleplayer.Scroll); ok {
		s.scrollList(scroll.Delta)
		return nil
	}
	if navigation, ok := command.(screens.Navigate); ok {
		s.openScreen(navigation.Target)
		return nil
	} else {
		return command
	}
}

func (s *State) scrollList(delta int) {
	if s.list == singleplayer.ScenarioList {
		s.scenarioOffset = scenarios.MoveOffset(s.catalogue, s.scenarioOffset, delta)
	} else {
		s.savegameOffset = savegames.MoveOffset(s.assets.Savegames, s.savegameOffset, delta)
	}
	s.rebuildSingleplayer()
}

func (s *State) openScreen(id screens.ID) {
	switch id {
	case mainmenu.ID:
		s.screen = mainmenu.New(singleplayer.ID)
	case singleplayer.ID:
		s.list = singleplayer.ScenarioList
		s.scenarioOffset = 0
		s.savegameOffset = 0
		s.rebuildSingleplayer()
	}
}

func (s *State) rebuildSingleplayer() {
	s.screen = singleplayer.New(s.assets.LastGamePath, mainmenu.ID)
	if s.list == singleplayer.SavegameList {
		s.screen = savegames.Populate(s.screen, s.assets.Savegames, s.savegameOffset)
		return
	}
	s.screen = scenarios.Populate(s.screen, s.catalogue, s.scenarioOffset)
}
