package app

import (
	"errors"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/menu"
)

func TestMenuSessionContinuesWithSelectedLastGame(t *testing.T) {
	wantGame := &App{}
	var got Options
	session := newMenuSession(Options{OriginalGameDir: "/game", Language: "de"}, &menu.Assets{}, func(opts Options) (*App, error) {
		got = opts
		return wantGame, nil
	})

	exit, err := session.ApplyMenuAction(menu.Action{Kind: menu.ActionContinueLastGame, Path: "/game/SAVEGAME/lastgame.gam"})
	if err != nil || exit {
		t.Fatalf("ApplyMenuAction() = exit %v, err %v", exit, err)
	}
	if session.Mode() != SessionGame || session.Game() != wantGame {
		t.Fatalf("session did not enter game mode")
	}
	if got.OriginalSave != "/game/SAVEGAME/lastgame.gam" || got.OriginalGameDir != "/game" || got.Language != "de" {
		t.Fatalf("game options = %+v", got)
	}
}

func TestMenuSessionKeepsMenuWhenContinueFails(t *testing.T) {
	wantErr := errors.New("broken save")
	session := newMenuSession(Options{}, &menu.Assets{}, func(Options) (*App, error) {
		return nil, wantErr
	})
	_, err := session.ApplyMenuAction(menu.Action{Kind: menu.ActionContinueLastGame, Path: "lastgame.gam"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if session.Mode() != SessionMenu || session.Game() != nil {
		t.Fatal("failed load left menu mode")
	}
}

func TestMenuSessionExitAction(t *testing.T) {
	session := newMenuSession(Options{}, &menu.Assets{}, func(Options) (*App, error) {
		t.Fatal("game factory called")
		return nil, nil
	})
	exit, err := session.ApplyMenuAction(menu.Action{Kind: menu.ActionExit})
	if err != nil || !exit {
		t.Fatalf("ApplyMenuAction() = exit %v, err %v", exit, err)
	}
}
