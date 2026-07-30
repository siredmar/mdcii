package menu

import (
	"image/color"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/savegame"
	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/gadget"
)

func TestStateRoutesNavigationAndExternalCommands(t *testing.T) {
	state := NewState(testAssets(), nil)
	applyElement(t, state, mainmenu.SinglePlayerID)
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single player", state.Screen())
	}

	command := applyElement(t, state, singleplayer.ContinueID)
	openGame, ok := command.(singleplayer.OpenGame)
	if !ok || openGame.Path != "/game/SAVEGAME/lastgame.gam" {
		t.Fatalf("continue command = %#v", command)
	}

	applyElement(t, state, singleplayer.MainMenuID)
	if state.Screen() != mainmenu.ID {
		t.Fatalf("screen = %v, want main", state.Screen())
	}
}

func TestStateOpensScenarioDetailsAndStartsScenario(t *testing.T) {
	selected := scenario.Scenario{
		Name: "Grunder", Path: "/game/SZENES/Grunder01.szs",
		Category: scenario.Campaign, Stars: 1, Description: "Mission text",
	}
	state := NewState(testAssets(), []scenario.Scenario{selected})
	applyElement(t, state, mainmenu.SinglePlayerID)
	applyElement(t, state, singleplayer.NewGameID)
	region := state.Definition().Regions[0]
	state.Apply(region.OnClick())
	if state.Screen() != scenariodetail.ID {
		t.Fatalf("screen = %v, want scenario detail", state.Screen())
	}
	command := applyElement(t, state, scenariodetail.StartID)
	start, ok := command.(scenariodetail.StartScenario)
	if !ok || start.Path != selected.Path {
		t.Fatalf("start command = %#v", command)
	}
}

func TestPresenterCentersCanvasAndUsesHoverFrame(t *testing.T) {
	state := NewState(testAssets(), nil)
	presenter := &Presenter{}
	viewport := core.Size{W: 1280, H: 960}
	point := core.Point{X: 128 + 114, Y: 96 + 383}
	frame, err := presenter.Frame(state, core.InputFrame{Viewport: viewport, Pointer: point})
	if err != nil {
		t.Fatal(err)
	}
	background := imageCommand(t, frame.Draw, 0)
	if background.Rect != (core.Rect{X: 128, Y: 96, W: CanvasWidth, H: CanvasHeight}) {
		t.Fatalf("background = %+v", background.Rect)
	}
	button := imageCommand(t, frame.Draw, 7)
	if button.Rect.X != 128+113 || button.Rect.Y != 96+382 {
		t.Fatalf("hovered button bounds = %+v", button.Rect)
	}
}

func TestPresenterReleaseOutsideDoesNotActivate(t *testing.T) {
	state := NewState(testAssets(), nil)
	presenter := &Presenter{}
	viewport := core.Size{W: CanvasWidth, H: CanvasHeight}
	point := core.Point{X: 114, Y: 383}
	pressed := core.InputFrame{Viewport: viewport, Pointer: point}
	pressed.PointerDown[core.PointerPrimary] = true
	pressed.PointerPressed[core.PointerPrimary] = true
	if _, err := presenter.Frame(state, pressed); err != nil {
		t.Fatal(err)
	}
	released := core.InputFrame{Viewport: viewport, Pointer: core.Point{}}
	released.PointerReleased[core.PointerPrimary] = true
	if _, err := presenter.Frame(state, released); err != nil {
		t.Fatal(err)
	}
	if state.Screen() != mainmenu.ID {
		t.Fatalf("screen = %v, want main", state.Screen())
	}
}

func TestPresenterReturnsNavigatedScreenInActivationFrame(t *testing.T) {
	state := NewState(testAssets(), nil)
	presenter := &Presenter{}
	result := click(t, presenter, state, core.Point{X: 114, Y: 383})
	if state.Screen() != singleplayer.ID {
		t.Fatalf("screen = %v, want single player", state.Screen())
	}
	table := imageCommand(t, result.Draw, 1)
	if table.Ref != (draw.ImageRef{Collection: imageCollection, Frame: 1}) {
		t.Fatalf("table image = %+v", table)
	}
}

func TestPresenterRoutesScenarioRowsAndHoverText(t *testing.T) {
	selected := scenario.Scenario{
		Name: "Grunder", Path: "/game/SZENES/Grunder01.szs",
		Category: scenario.Campaign, Stars: 1, Description: "Mission text",
	}
	state := NewState(testAssets(), []scenario.Scenario{selected})
	presenter := &Presenter{}
	click(t, presenter, state, core.Point{X: 114, Y: 383})
	click(t, presenter, state, core.Point{X: 121, Y: 371})

	hovered, err := presenter.Frame(state, core.InputFrame{
		Viewport: core.Size{W: CanvasWidth, H: CanvasHeight},
		Pointer:  core.Point{X: 550, Y: 440},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := textCommand(t, hovered.Draw, selected.Name)
	want := color.RGBA{R: 255, G: 236, B: 150, A: 255}
	if text.Color != (draw.Color{R: want.R, G: want.G, B: want.B, A: want.A}) {
		t.Fatalf("hover color = %+v", text.Color)
	}

	click(t, presenter, state, core.Point{X: 550, Y: 440})
	if state.Screen() != scenariodetail.ID {
		t.Fatalf("screen = %v, want scenario detail", state.Screen())
	}
}

func TestPresenterWheelScrollsOnlyInsideTable(t *testing.T) {
	entries := make([]scenario.Scenario, 12)
	for index := range entries {
		entries[index].Name = string(rune('A' + index))
	}
	state := NewState(testAssets(), entries)
	presenter := &Presenter{}
	click(t, presenter, state, core.Point{X: 114, Y: 383})

	inside := core.InputFrame{
		Viewport: core.Size{W: CanvasWidth, H: CanvasHeight},
		Pointer:  core.Point{X: 550, Y: 440},
		WheelY:   -1,
	}
	if _, err := presenter.Frame(state, inside); err != nil {
		t.Fatal(err)
	}
	if state.scenarioOffset != 1 {
		t.Fatalf("scenario offset = %d, want 1", state.scenarioOffset)
	}
	outside := inside
	outside.Pointer = core.Point{X: 100, Y: 440}
	if _, err := presenter.Frame(state, outside); err != nil {
		t.Fatal(err)
	}
	if state.scenarioOffset != 1 {
		t.Fatalf("outside wheel changed offset to %d", state.scenarioOffset)
	}
}

func applyElement(t *testing.T, state *State, id int) screens.Command {
	t.Helper()
	element, ok := state.Definition().FindElement(id)
	if !ok || element.OnClick == nil {
		t.Fatalf("action element %d not found", id)
	}
	return state.Apply(element.OnClick())
}

func click(t *testing.T, presenter *Presenter, state *State, point core.Point) UIState {
	t.Helper()
	pressed := core.InputFrame{Viewport: core.Size{W: CanvasWidth, H: CanvasHeight}, Pointer: point}
	pressed.PointerDown[core.PointerPrimary] = true
	pressed.PointerPressed[core.PointerPrimary] = true
	if _, err := presenter.Frame(state, pressed); err != nil {
		t.Fatal(err)
	}
	released := core.InputFrame{Viewport: pressed.Viewport, Pointer: point}
	released.PointerReleased[core.PointerPrimary] = true
	result, err := presenter.Frame(state, released)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func imageCommand(t *testing.T, list draw.List, frame int) draw.Image {
	t.Helper()
	for _, command := range list.Commands {
		if imageCommand, ok := command.(draw.Image); ok && imageCommand.Ref.Frame == frame {
			return imageCommand
		}
	}
	t.Fatalf("image frame %d not found", frame)
	return draw.Image{}
}

func textCommand(t *testing.T, list draw.List, value string) draw.Text {
	t.Helper()
	for _, command := range list.Commands {
		if textCommand, ok := command.(draw.Text); ok && textCommand.Value == value {
			return textCommand
		}
	}
	t.Fatalf("text %q not found", value)
	return draw.Text{}
}

func testAssets() *Assets {
	blueprints := []gadget.Blueprint{
		blueprint(mainmenu.ShipID, 12, 500, 359, 453, 367, 0),
		blueprint(mainmenu.SinglePlayerID, 2, 113, 382, 332, 53, 5),
		blueprint(mainmenu.MultiplayerID, 3, 113, 434, 332, 54, 5),
		blueprint(mainmenu.CreditsID, 4, 113, 488, 332, 54, 5),
		blueprint(mainmenu.IntroID, 5, 113, 540, 332, 58, 5),
		blueprint(mainmenu.ExitID, 6, 113, 597, 332, 71, 5),
		blueprint(singleplayer.TableID, 1, 500, 359, 453, 367, 0),
		blueprint(singleplayer.NewGameID, 13, 120, 370, 329, 53, 4),
		blueprint(singleplayer.LoadGameID, 14, 120, 422, 329, 57, 4),
		blueprint(singleplayer.ContinueID, 15, 120, 478, 329, 71, 4),
		blueprint(singleplayer.MainMenuID, 16, 120, 565, 329, 71, 4),
		blueprint(singleplayer.ScrollUpID, 40, 956, 600, 50, 54, 2),
		blueprint(singleplayer.ScrollDownID, 41, 956, 670, 50, 54, 2),
		blueprint(scenariodetail.StartID, 30, 110, 600, 324, 53, 2),
		blueprint(scenariodetail.BackID, 31, 110, 652, 324, 69, 2),
		blueprint(scenariodetail.MissionID, 32, 440, 350, 500, 250, 0),
		blueprint(scenariodetail.HighscoreID, 33, 440, 600, 500, 30, 0),
		blueprint(scenariodetail.HighscoreTableID, 34, 440, 630, 500, 90, 0),
		blueprint(scenariodetail.ScrollUpID, 35, 950, 600, 30, 30, 0),
		blueprint(scenariodetail.ScrollDownID, 36, 950, 650, 30, 30, 0),
		blueprint(scenariodetail.EasyID, 50, 160, 410, 20, 20, 0),
		blueprint(scenariodetail.AverageID, 52, 160, 442, 20, 20, 0),
		blueprint(scenariodetail.DemandingID, 54, 160, 474, 20, 20, 0),
		blueprint(scenariodetail.HardID, 56, 160, 506, 20, 20, 0),
	}
	return &Assets{
		Catalog:      gadget.NewCatalogFromBlueprints(blueprints...),
		Resources:    gadget.NewResources(),
		LastGamePath: "/game/SAVEGAME/lastgame.gam",
		Savegames:    []savegame.Savegame{{Name: "game01", Path: "/game/SAVEGAME/game01.gam"}},
	}
}

func blueprint(id, frame int, x, y, width, height float64, pressOff int) gadget.Blueprint {
	return gadget.Blueprint{
		GadgetID: id,
		Bounds:   core.Rect{X: x, Y: y, W: width, H: height},
		Base:     draw.ImageRef{Collection: imageCollection, Frame: frame},
		PressOff: pressOff,
	}
}
