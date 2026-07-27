package menu

type ActionKind uint8

const (
	ActionNone ActionKind = iota
	ActionExit
	ActionContinueLastGame
)

type Action struct {
	Kind ActionKind
	Path string
}

type Input struct {
	CursorX         int
	CursorY         int
	PrimaryDown     bool
	PrimaryPressed  bool
	PrimaryReleased bool
}

type State struct {
	assets      *Assets
	screen      Screen
	hoveredID   int
	pressedID   int
	primaryDown bool
}

func NewState(assets *Assets) *State {
	return &State{assets: assets, screen: ScreenMain}
}

func (s *State) Screen() Screen {
	return s.screen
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
	for _, id := range s.elementIDs() {
		gadget, ok := s.assets.Gadgets[id]
		if !ok {
			continue
		}
		gfx := gadget.GFX
		button := s.isButton(id)
		if button && id == s.pressedID && s.primaryDown {
			gfx += gadget.PressOff
		}
		elements = append(elements, Element{
			GadgetID: id,
			GFX:      gfx,
			Bounds: Rect{
				X:      origin.X + gadget.Position.X,
				Y:      origin.Y + gadget.Position.Y,
				Width:  gadget.Width,
				Height: gadget.Height,
			},
			Button: button,
		})
	}
	return elements
}

func (s *State) Update(windowWidth, windowHeight int, input Input) Action {
	if s == nil {
		return Action{}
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
		return Action{}
	}

	pressedID := s.pressedID
	s.pressedID = 0
	s.primaryDown = false
	if pressedID == 0 || pressedID != s.hoveredID {
		return Action{}
	}
	return s.activate(pressedID)
}

func (s *State) activate(id int) Action {
	switch s.screen {
	case ScreenMain:
		switch id {
		case MainSinglePlayerID:
			s.screen = ScreenSinglePlayer
		case MainExitID:
			return Action{Kind: ActionExit}
		}
	case ScreenSinglePlayer:
		switch id {
		case SingleMainMenuID:
			s.screen = ScreenMain
		case SingleContinueID:
			if s.assets != nil && s.assets.LastGamePath != "" {
				return Action{Kind: ActionContinueLastGame, Path: s.assets.LastGamePath}
			}
		}
	}
	return Action{}
}

func (s *State) elementIDs() []int {
	if s.screen == ScreenSinglePlayer {
		return singlePlayerGadgetIDs
	}
	return mainGadgetIDs
}

func (s *State) isButton(id int) bool {
	switch s.screen {
	case ScreenMain:
		return id != MainShipID
	case ScreenSinglePlayer:
		return id != SingleTableID
	default:
		return false
	}
}
