package app

import (
	"errors"
	"testing"

	gamecore "github.com/siredmar/mdcii-engine/internal/game"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

func TestRuntimeReportsExitDirective(t *testing.T) {
	runtime := runtimeForTest(func(Options) (*App, error) {
		t.Fatal("game factory called for quit")
		return nil, nil
	})

	directive, err := runtime.applyMenuCommand(mainmenu.Quit{})
	if err != nil {
		t.Fatal(err)
	}
	if !directive.Exit || directive.GameStarted {
		t.Fatalf("directive = %+v", directive)
	}
}

func TestRuntimeReportsSuccessfulGameTransition(t *testing.T) {
	game := &App{}
	runtime := runtimeForTest(func(opts Options) (*App, error) {
		if opts.OriginalSave != "game.gam" {
			t.Fatalf("OriginalSave = %q", opts.OriginalSave)
		}
		return game, nil
	})

	directive, err := runtime.applyMenuCommand(singleplayer.OpenGame{Path: "game.gam"})
	if err != nil {
		t.Fatal(err)
	}
	if directive.Exit || !directive.GameStarted {
		t.Fatalf("directive = %+v", directive)
	}
	if runtime.Mode() != SessionGame || runtime.Game() != game {
		t.Fatal("runtime did not retain the started game")
	}
}

func TestRuntimeKeepsMenuWhenGameLoadFails(t *testing.T) {
	wantErr := errors.New("load failed")
	runtime := runtimeForTest(func(Options) (*App, error) { return nil, wantErr })

	directive, err := runtime.applyMenuCommand(singleplayer.OpenGame{Path: "game.gam"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v", err)
	}
	if directive != (Directive{}) {
		t.Fatalf("directive = %+v", directive)
	}
	if runtime.Mode() != SessionMenu {
		t.Fatalf("mode = %v", runtime.Mode())
	}
}

func TestRuntimeIgnoresMenuUpdatesAfterGameStarts(t *testing.T) {
	runtime := &Runtime{session: &Session{mode: SessionGame, game: &App{}}}

	_, directive, err := runtime.UpdateMenu(core.InputFrame{})
	if err != nil {
		t.Fatal(err)
	}
	if directive != (Directive{}) {
		t.Fatalf("directive = %+v", directive)
	}
}

func TestRuntimeOwnsGamePointerAndDragPolicy(t *testing.T) {
	game := testApp(800, 600)
	game.deviceScale = 1
	runtime := &Runtime{session: &Session{mode: SessionGame, game: game}}
	frame := InputFrame{
		Host: HostInput{
			PointerX:      16,
			PointerY:      16,
			DragX:         5,
			DragY:         -3,
			SecondaryDrag: true,
		},
		Viewport: ViewportState{X: 100, Width: 800, Height: 600, ControlsHovered: true},
		Render:   RenderMetrics{Width: 800, Height: 600},
		Shell: ShellInput{
			ResetCamera:    true,
			MinimapClicked: true,
			MinimapX:       0.25,
			MinimapY:       0.75,
		},
	}

	input := runtime.gameInput(frame)
	if !input.CursorOnUI {
		t.Fatal("shell controls did not capture the pointer")
	}
	if input.DragX != 5 || input.DragY != -3 {
		t.Fatalf("right drag = (%v,%v)", input.DragX, input.DragY)
	}
	if !input.ResetCamera || !input.MinimapClicked || input.MinimapX != 0.25 || input.MinimapY != 0.75 {
		t.Fatalf("shell events = %+v", input)
	}

	runtime.Game().state.Mode = gamecore.ModeBuild
	input = runtime.gameInput(frame)
	if input.DragX != 0 || input.DragY != 0 {
		t.Fatalf("right drag while build menu active = (%v,%v)", input.DragX, input.DragY)
	}
}

func runtimeForTest(factory appFactory) *Runtime {
	return &Runtime{session: newMenuSession(Options{}, nil, nil, factory)}
}
