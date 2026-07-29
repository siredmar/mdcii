package menu

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/savegame"
	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/singleplayer"
)

func TestViewKeepsEveryElementRelativeToBackground(t *testing.T) {
	state := NewState(testAssets(), nil)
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

func TestPressedGraphicAndReleaseOutside(t *testing.T) {
	state := NewState(testAssets(), nil)
	element := elementByID(t, state.View(CanvasWidth, CanvasHeight), mainmenu.SinglePlayerID)
	x, y := element.Bounds.X+1, element.Bounds.Y+1
	state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: x, CursorY: y, PrimaryDown: true, PrimaryPressed: true,
	})
	pressed := elementByID(t, state.View(CanvasWidth, CanvasHeight), mainmenu.SinglePlayerID)
	if pressed.GFX != 7 {
		t.Fatalf("pressed GFX = %d, want 7", pressed.GFX)
	}
	command := state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: 0, CursorY: 0, PrimaryReleased: true,
	})
	if command != nil || state.Screen() != mainmenu.ID {
		t.Fatalf("release outside activated button: command=%#v screen=%v", command, state.Screen())
	}
}

func TestHoverUsesAlternateGraphic(t *testing.T) {
	state := NewState(testAssets(), nil)
	element := elementByID(t, state.View(CanvasWidth, CanvasHeight), mainmenu.SinglePlayerID)
	state.Update(CanvasWidth, CanvasHeight, Input{CursorX: element.Bounds.X + 1, CursorY: element.Bounds.Y + 1})
	if state.HoveredID() != mainmenu.SinglePlayerID {
		t.Fatalf("hovered ID = %d", state.HoveredID())
	}
	if got := elementByID(t, state.View(CanvasWidth, CanvasHeight), mainmenu.SinglePlayerID).GFX; got != 7 {
		t.Fatalf("hover GFX = %d, want alternate GFX 7", got)
	}
}

func TestScenarioHoverMatchesRenderedTextY(t *testing.T) {
	selected := scenario.Scenario{Name: "Grunder", Path: "/game/SZENES/Grunder01.szs", Category: scenario.Campaign}
	state := NewState(testAssets(), []scenario.Scenario{selected})
	click(t, state, mainmenu.SinglePlayerID)

	var row screens.Text
	for _, text := range state.Texts(CanvasWidth, CanvasHeight) {
		if text.Value == selected.Name {
			row = text
			break
		}
	}
	if row.ID == 0 {
		t.Fatal("scenario row not found")
	}
	state.Update(CanvasWidth, CanvasHeight, Input{CursorX: row.X + 1, CursorY: row.Y + 1})
	if state.HoveredID() != row.ID {
		t.Fatalf("hovered ID at rendered row = %d, want %d", state.HoveredID(), row.ID)
	}
	state.Update(CanvasWidth, CanvasHeight, Input{CursorX: row.X + 1, CursorY: row.Y - 1})
	if state.HoveredID() != 0 {
		t.Fatalf("hovered ID above rendered row = %d, want 0", state.HoveredID())
	}
}

func TestScreenActionsFlowThroughState(t *testing.T) {
	state := NewState(testAssets(), nil)
	click(t, state, mainmenu.SinglePlayerID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single player", state.Screen())
	}
	command := click(t, state, singleplayer.ContinueID)
	openGame, ok := command.(singleplayer.OpenGame)
	if !ok || openGame.Path != "/game/SAVEGAME/lastgame.gam" {
		t.Fatalf("continue command = %#v", command)
	}
	click(t, state, singleplayer.MainMenuID)
	if state.Screen() != mainmenu.ID {
		t.Fatalf("screen = %v, want main", state.Screen())
	}
}

func TestNewGameOpensScenarioListAndSelectedDetails(t *testing.T) {
	selected := scenario.Scenario{
		Name: "Grunder", Path: "/game/SZENES/Grunder01.szs",
		Category: scenario.Campaign, Stars: 1, Description: "Mission text",
	}
	state := NewState(testAssets(), []scenario.Scenario{selected})
	click(t, state, mainmenu.SinglePlayerID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single-player scenario list", state.Screen())
	}
	click(t, state, singleplayer.NewGameID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single-player scenario list", state.Screen())
	}

	clickAt(state, 550, 440)
	if state.Screen() != scenariodetail.ID {
		t.Fatalf("screen = %v, want scenario detail", state.Screen())
	}
	command := click(t, state, scenariodetail.StartID)
	start, ok := command.(scenariodetail.StartScenario)
	if !ok || start.Path != selected.Path {
		t.Fatalf("start command = %#v", command)
	}
	click(t, state, scenariodetail.BackID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen after back = %v, want single player", state.Screen())
	}
}

func TestLoadGameUsesSinglePlayerTableForSavegames(t *testing.T) {
	state := NewState(testAssets(), nil)
	click(t, state, mainmenu.SinglePlayerID)
	click(t, state, singleplayer.LoadGameID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single player", state.Screen())
	}

	command := clickAt(state, 550, 440)
	openGame, ok := command.(singleplayer.OpenGame)
	if !ok || openGame.Path != "/game/SAVEGAME/game01.gam" {
		t.Fatalf("savegame command = %#v", command)
	}
}

func TestMouseWheelScrollsActiveListOnlyInsideTable(t *testing.T) {
	scenarioEntries := make([]scenario.Scenario, 12)
	assets := testAssets()
	assets.Savegames = make([]savegame.Savegame, 12)
	for index := range scenarioEntries {
		scenarioEntries[index].Name = string(rune('A' + index))
		assets.Savegames[index].Name = string(rune('A' + index))
	}
	state := NewState(assets, scenarioEntries)
	click(t, state, mainmenu.SinglePlayerID)
	table := elementByID(t, state.View(CanvasWidth, CanvasHeight), singleplayer.TableID)
	inside := Input{CursorX: table.Bounds.X + 1, CursorY: table.Bounds.Y + 1, WheelY: -1}

	state.Update(CanvasWidth, CanvasHeight, inside)
	if state.scenarioOffset != 1 {
		t.Fatalf("scenario offset after wheel down = %d, want 1", state.scenarioOffset)
	}
	inside.WheelY = 1
	state.Update(CanvasWidth, CanvasHeight, inside)
	if state.scenarioOffset != 0 {
		t.Fatalf("scenario offset after wheel up = %d, want 0", state.scenarioOffset)
	}
	state.Update(CanvasWidth, CanvasHeight, Input{
		CursorX: table.Bounds.X - 1, CursorY: table.Bounds.Y + 1, WheelY: -1,
	})
	if state.scenarioOffset != 0 {
		t.Fatalf("scenario offset outside table = %d, want 0", state.scenarioOffset)
	}

	click(t, state, singleplayer.LoadGameID)
	inside.WheelY = -1
	state.Update(CanvasWidth, CanvasHeight, inside)
	if state.savegameOffset != 1 {
		t.Fatalf("savegame offset after wheel down = %d, want 1", state.savegameOffset)
	}
}

func click(t *testing.T, state *State, id int) screens.Command {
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

func clickAt(state *State, x, y int) screens.Command {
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
		Savegames:    []savegame.Savegame{{Name: "game01", Path: "/game/SAVEGAME/game01.gam"}},
		Gadgets: map[int]Gadget{
			mainmenu.ShipID:           {ID: mainmenu.ShipID, GFX: 12, Position: Point{X: 500, Y: 359}, Width: 453, Height: 367},
			mainmenu.SinglePlayerID:   {ID: mainmenu.SinglePlayerID, GFX: 2, PressOff: 5, Position: Point{X: 113, Y: 382}, Width: 332, Height: 53},
			mainmenu.MultiplayerID:    {ID: mainmenu.MultiplayerID, GFX: 3, PressOff: 5, Position: Point{X: 113, Y: 434}, Width: 332, Height: 54},
			mainmenu.CreditsID:        {ID: mainmenu.CreditsID, GFX: 4, PressOff: 5, Position: Point{X: 113, Y: 488}, Width: 332, Height: 54},
			mainmenu.IntroID:          {ID: mainmenu.IntroID, GFX: 5, PressOff: 5, Position: Point{X: 113, Y: 540}, Width: 332, Height: 58},
			mainmenu.ExitID:           {ID: mainmenu.ExitID, GFX: 6, PressOff: 5, Position: Point{X: 113, Y: 597}, Width: 332, Height: 71},
			singleplayer.TableID:      {ID: singleplayer.TableID, GFX: 1, Position: Point{X: 500, Y: 359}, Width: 453, Height: 367},
			singleplayer.NewGameID:    {ID: singleplayer.NewGameID, GFX: 13, PressOff: 4, Position: Point{X: 120, Y: 370}, Width: 329, Height: 53},
			singleplayer.LoadGameID:   {ID: singleplayer.LoadGameID, GFX: 14, PressOff: 4, Position: Point{X: 120, Y: 422}, Width: 329, Height: 57},
			singleplayer.ContinueID:   {ID: singleplayer.ContinueID, GFX: 15, PressOff: 4, Position: Point{X: 120, Y: 478}, Width: 329, Height: 71},
			singleplayer.MainMenuID:   {ID: singleplayer.MainMenuID, GFX: 16, PressOff: 4, Position: Point{X: 120, Y: 565}, Width: 329, Height: 71},
			singleplayer.ScrollUpID:   {ID: singleplayer.ScrollUpID, GFX: 40, PressOff: 2, Position: Point{X: 956, Y: 600}, Width: 50, Height: 54},
			singleplayer.ScrollDownID: {ID: singleplayer.ScrollDownID, GFX: 41, PressOff: 2, Position: Point{X: 956, Y: 670}, Width: 50, Height: 54},
			scenariodetail.StartID:    {ID: scenariodetail.StartID, GFX: 30, PressOff: 2, Position: Point{X: 110, Y: 600}, Width: 324, Height: 53},
			scenariodetail.BackID:     {ID: scenariodetail.BackID, GFX: 31, PressOff: 2, Position: Point{X: 110, Y: 652}, Width: 324, Height: 69},
		},
	}
}
