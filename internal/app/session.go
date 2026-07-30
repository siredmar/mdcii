package app

import (
	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

type SessionMode uint8

const (
	SessionMenu SessionMode = iota
	SessionGame
)

type appFactory func(Options) (*App, error)

// Session owns the transition from the original fixed-size menus into a game.
// An explicit OriginalSave bypasses the menus to preserve command-line use.
type Session struct {
	opts       Options
	mode       SessionMode
	menuAssets *menu.Assets
	menuState  *menu.State
	game       *App
	newApp     appFactory
}

func NewSession(opts Options) (*Session, error) {
	if opts.OriginalSave != "" {
		game, err := New(opts)
		if err != nil {
			return nil, err
		}
		return &Session{opts: opts, mode: SessionGame, game: game, newApp: New}, nil
	}
	assets, err := menu.LoadAssets(opts.OriginalGameDir)
	if err != nil {
		return nil, err
	}
	catalogue, err := scenario.Load(opts.OriginalGameDir)
	if err != nil {
		return nil, err
	}
	return newMenuSession(opts, assets, catalogue, New), nil
}

func newMenuSession(opts Options, assets *menu.Assets, catalogue []scenario.Scenario, factory appFactory) *Session {
	return &Session{
		opts:       opts,
		mode:       SessionMenu,
		menuAssets: assets,
		menuState:  menu.NewState(assets, catalogue),
		newApp:     factory,
	}
}

func (s *Session) Mode() SessionMode {
	return s.mode
}

func (s *Session) MenuAssets() *menu.Assets {
	return s.menuAssets
}

func (s *Session) MenuState() *menu.State {
	return s.menuState
}

func (s *Session) Game() *App {
	return s.game
}

func (s *Session) ApplyMenuCommand(command screens.Command) (exit bool, err error) {
	if s == nil || s.mode != SessionMenu {
		return false, nil
	}
	switch command := command.(type) {
	case mainmenu.Quit:
		return true, nil
	case singleplayer.OpenGame:
		opts := s.opts
		opts.OriginalSave = command.Path
		game, loadErr := s.newApp(opts)
		if loadErr != nil {
			return false, loadErr
		}
		s.game = game
		s.mode = SessionGame
	case scenariodetail.StartScenario:
		opts := s.opts
		opts.OriginalSave = command.Path
		game, loadErr := s.newApp(opts)
		if loadErr != nil {
			return false, loadErr
		}
		s.game = game
		s.mode = SessionGame
	}
	return false, nil
}
