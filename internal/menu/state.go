package menu

import (
	"image/color"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenarios"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/singleplayer"
)

type Input struct {
	CursorX         int
	CursorY         int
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
	scenarioOffset int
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
		if screenElement.Button && screenElement.GadgetID == s.pressedID && s.primaryDown {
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
		s.screen = scenariodetail.New(selection.Scenario, scenarios.ID)
		return nil
	}
	if scroll, ok := command.(scenarios.Scroll); ok {
		s.scenarioOffset = scenarios.MoveOffset(s.catalogue, s.scenarioOffset, scroll.Delta)
		s.screen = scenarios.New(s.catalogue, singleplayer.ID, s.scenarioOffset)
		return nil
	}
	if navigation, ok := command.(screens.Navigate); ok {
		s.openScreen(navigation.Target)
		return nil
	} else {
		return command
	}
}

func (s *State) openScreen(id screens.ID) {
	switch id {
	case mainmenu.ID:
		s.screen = mainmenu.New(singleplayer.ID)
	case singleplayer.ID:
		s.scenarioOffset = 0
		s.screen = singleplayer.New(s.assets.LastGamePath, mainmenu.ID, scenarios.ID)
	case scenarios.ID:
		s.screen = scenarios.New(s.catalogue, singleplayer.ID, s.scenarioOffset)
	}
}
