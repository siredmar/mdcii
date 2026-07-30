package app

import (
	"errors"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/presentation/menu"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

func TestMenuSessionContinuesWithSelectedLastGame(t *testing.T) {
	wantGame := &App{}
	var got Options
	session := newMenuSession(Options{OriginalGameDir: "/game", Language: "de"}, &menu.Assets{}, nil, func(opts Options) (*App, error) {
		got = opts
		return wantGame, nil
	})

	exit, err := session.ApplyMenuCommand(singleplayer.OpenGame{Path: "/game/SAVEGAME/lastgame.gam"})
	if err != nil || exit {
		t.Fatalf("ApplyMenuCommand() = exit %v, err %v", exit, err)
	}
	if session.Mode() != SessionGame || session.Game() != wantGame {
		t.Fatalf("session did not enter game mode")
	}
	if got.OriginalSave != "/game/SAVEGAME/lastgame.gam" || got.OriginalGameDir != "/game" || got.Language != "de" {
		t.Fatalf("game options = %+v", got)
	}
}

func TestMenuSessionStartsSelectedScenario(t *testing.T) {
	wantGame := &App{}
	var got Options
	session := newMenuSession(Options{OriginalGameDir: "/game", Language: "de"}, &menu.Assets{}, nil, func(opts Options) (*App, error) {
		got = opts
		return wantGame, nil
	})

	exit, err := session.ApplyMenuCommand(scenariodetail.StartScenario{Path: "/game/SZENES/AlkoholM.cod"})
	if err != nil || exit {
		t.Fatalf("ApplyMenuCommand() = exit %v, err %v", exit, err)
	}
	if session.Mode() != SessionGame || session.Game() != wantGame {
		t.Fatal("scenario command did not start the game")
	}
	if got.OriginalSave != "/game/SZENES/AlkoholM.cod" {
		t.Fatalf("OriginalSave = %q", got.OriginalSave)
	}
}

func TestMenuSessionKeepsMenuWhenContinueFails(t *testing.T) {
	wantErr := errors.New("broken save")
	session := newMenuSession(Options{}, &menu.Assets{}, nil, func(Options) (*App, error) {
		return nil, wantErr
	})
	_, err := session.ApplyMenuCommand(singleplayer.OpenGame{Path: "lastgame.gam"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if session.Mode() != SessionMenu || session.Game() != nil {
		t.Fatal("failed load left menu mode")
	}
}

func TestMenuSessionQuitCommand(t *testing.T) {
	session := newMenuSession(Options{}, &menu.Assets{}, nil, func(Options) (*App, error) {
		t.Fatal("game factory called")
		return nil, nil
	})
	exit, err := session.ApplyMenuCommand(mainmenu.Quit{})
	if err != nil || !exit {
		t.Fatalf("ApplyMenuCommand() = exit %v, err %v", exit, err)
	}
}
