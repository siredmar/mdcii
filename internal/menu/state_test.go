package menu

import "testing"

func TestViewKeepsEveryElementRelativeToBackground(t *testing.T) {
	state := NewState(testAssets())
	native := state.View(CanvasWidth, CanvasHeight)
	larger := state.View(1280, 960)
	if len(native) != len(larger) {
		t.Fatalf("view lengths differ: %d and %d", len(native), len(larger))
	}
	for index := range native {
		if dx := larger[index].Bounds.X - native[index].Bounds.X; dx != 128 {
			t.Fatalf("element %d x delta = %d, want 128", index, dx)
		}
		if dy := larger[index].Bounds.Y - native[index].Bounds.Y; dy != 96 {
			t.Fatalf("element %d y delta = %d, want 96", index, dy)
		}
		if larger[index].Bounds.Width != native[index].Bounds.Width || larger[index].Bounds.Height != native[index].Bounds.Height {
			t.Fatalf("element %d changed size", index)
		}
	}
}

func TestMainMenuSinglePlayerAndReturn(t *testing.T) {
	state := NewState(testAssets())
	click(t, state, MainSinglePlayerID)
	if state.Screen() != ScreenSinglePlayer {
		t.Fatalf("screen = %v, want single player", state.Screen())
	}
	click(t, state, SingleMainMenuID)
	if state.Screen() != ScreenMain {
		t.Fatalf("screen = %v, want main", state.Screen())
	}
}

func TestContinueLastGameAction(t *testing.T) {
	state := NewState(testAssets())
	click(t, state, MainSinglePlayerID)
	action := click(t, state, SingleContinueID)
	if action.Kind != ActionContinueLastGame || action.Path != "/game/SAVEGAME/lastgame.gam" {
		t.Fatalf("continue action = %+v", action)
	}
}

func TestPressedGraphicAndReleaseOutside(t *testing.T) {
	state := NewState(testAssets())
	element := elementByID(t, state.View(CanvasWidth, CanvasHeight), MainSinglePlayerID)
	x, y := element.Bounds.X+1, element.Bounds.Y+1
	state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: x, CursorY: y, PrimaryDown: true, PrimaryPressed: true,
	})
	pressed := elementByID(t, state.View(CanvasWidth, CanvasHeight), MainSinglePlayerID)
	if pressed.GFX != 7 {
		t.Fatalf("pressed GFX = %d, want 7", pressed.GFX)
	}
	action := state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: 0, CursorY: 0, PrimaryReleased: true,
	})
	if action.Kind != ActionNone || state.Screen() != ScreenMain {
		t.Fatalf("release outside activated button: action=%+v screen=%v", action, state.Screen())
	}
}

func TestHoverAloneKeepsNormalGraphic(t *testing.T) {
	state := NewState(testAssets())
	element := elementByID(t, state.View(CanvasWidth, CanvasHeight), MainSinglePlayerID)
	state.Update(CanvasWidth, CanvasHeight, Input{CursorX: element.Bounds.X + 1, CursorY: element.Bounds.Y + 1})
	if state.HoveredID() != MainSinglePlayerID {
		t.Fatalf("hovered ID = %d", state.HoveredID())
	}
	if got := elementByID(t, state.View(CanvasWidth, CanvasHeight), MainSinglePlayerID).GFX; got != 2 {
		t.Fatalf("hover GFX = %d, want normal GFX 2", got)
	}
}

func click(t *testing.T, state *State, id int) Action {
	t.Helper()
	element := elementByID(t, state.View(CanvasWidth, CanvasHeight), id)
	x, y := element.Bounds.X+1, element.Bounds.Y+1
	state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: x, CursorY: y, PrimaryDown: true, PrimaryPressed: true,
	})
	return state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: x, CursorY: y, PrimaryReleased: true,
	})
}

func elementByID(t *testing.T, elements []Element, id int) Element {
	t.Helper()
	for _, element := range elements {
		if element.GadgetID == id {
			return element
		}
	}
	t.Fatalf("element %d not found", id)
	return Element{}
}

func testAssets() *Assets {
	return &Assets{
		LastGamePath: "/game/SAVEGAME/lastgame.gam",
		Gadgets: map[int]Gadget{
			MainShipID:         {ID: MainShipID, GFX: 12, Position: Point{X: 500, Y: 359}, Width: 453, Height: 367},
			MainSinglePlayerID: {ID: MainSinglePlayerID, GFX: 2, PressOff: 5, Position: Point{X: 113, Y: 382}, Width: 332, Height: 53},
			MainMultiplayerID:  {ID: MainMultiplayerID, GFX: 3, PressOff: 5, Position: Point{X: 113, Y: 434}, Width: 332, Height: 54},
			MainCreditsID:      {ID: MainCreditsID, GFX: 4, PressOff: 5, Position: Point{X: 113, Y: 488}, Width: 332, Height: 54},
			MainIntroID:        {ID: MainIntroID, GFX: 5, PressOff: 5, Position: Point{X: 113, Y: 540}, Width: 332, Height: 58},
			MainExitID:         {ID: MainExitID, GFX: 6, PressOff: 5, Position: Point{X: 113, Y: 597}, Width: 332, Height: 71},
			SingleTableID:      {ID: SingleTableID, GFX: 1, Position: Point{X: 500, Y: 359}, Width: 453, Height: 367},
			SingleNewGameID:    {ID: SingleNewGameID, GFX: 13, PressOff: 4, Position: Point{X: 120, Y: 370}, Width: 329, Height: 53},
			SingleLoadGameID:   {ID: SingleLoadGameID, GFX: 14, PressOff: 4, Position: Point{X: 120, Y: 422}, Width: 329, Height: 57},
			SingleContinueID:   {ID: SingleContinueID, GFX: 15, PressOff: 4, Position: Point{X: 120, Y: 478}, Width: 329, Height: 71},
			SingleMainMenuID:   {ID: SingleMainMenuID, GFX: 16, PressOff: 4, Position: Point{X: 120, Y: 565}, Width: 329, Height: 71},
			SingleScrollUpID:   {ID: SingleScrollUpID, GFX: 40, PressOff: 2, Position: Point{X: 956, Y: 600}, Width: 50, Height: 54},
			SingleScrollDownID: {ID: SingleScrollDownID, GFX: 41, PressOff: 2, Position: Point{X: 956, Y: 670}, Width: 50, Height: 54},
		},
	}
}
