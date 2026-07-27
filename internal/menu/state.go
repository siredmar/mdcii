package menu

import (
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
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
	assets      *Assets
	screen      screens.Definition
	hoveredID   int
	pressedID   int
	primaryDown bool
}

func NewState(assets *Assets) *State {
	return &State{assets: assets, screen: mainmenu.New(singleplayer.ID)}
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
		gfx := gadget.GFX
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
	element, ok := s.screen.FindElement(pressedID)
	if !ok || element.OnClick == nil {
		return nil
	}
	command := element.OnClick()
	navigation, ok := command.(screens.Navigate)
	if !ok {
		return command
	}
	s.openScreen(navigation.Target)
	return nil
}

func (s *State) openScreen(id screens.ID) {
	switch id {
	case mainmenu.ID:
		s.screen = mainmenu.New(singleplayer.ID)
	case singleplayer.ID:
		s.screen = singleplayer.New(s.assets.LastGamePath, mainmenu.ID)
	}
}
