package app

import (
	"github.com/siredmar/mdcii-engine/internal/menu"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/game/shell"
)

// Directive describes a lifecycle action that the native host must perform.
type Directive struct {
	Exit        bool
	GameStarted bool
}

// Runtime owns renderer-independent menu and game orchestration. Native hosts
// retain their event loops, input polling, rendering resources, and cleanup.
type Runtime struct {
	session *Session
}

func NewRuntime(opts Options) (*Runtime, error) {
	session, err := NewSession(opts)
	if err != nil {
		return nil, err
	}
	return &Runtime{session: session}, nil
}

func (r *Runtime) Mode() SessionMode {
	return r.session.Mode()
}

func (r *Runtime) MenuAssets() *menu.Assets {
	return r.session.MenuAssets()
}

func (r *Runtime) MenuState() *menu.State {
	return r.session.MenuState()
}

func (r *Runtime) Game() *App {
	return r.session.Game()
}

func (r *Runtime) ShellModel(scale float32, hasMinimap bool) shell.Model {
	game := r.session.Game()
	if game == nil {
		return shell.Model{}
	}
	return shell.Model{
		Enabled:         true,
		Scale:           scale,
		StatusText:      game.StatusText(),
		Texts:           game.Texts(),
		BuildMenuActive: game.BuildMenuActive(),
		BuildMenu:       game.BuildMenuView(),
		HasMinimap:      hasMinimap,
	}
}

func (r *Runtime) UpdateMenu(width, height int, input menu.Input) (Directive, error) {
	if r.session.Mode() != SessionMenu {
		return Directive{}, nil
	}
	return r.applyMenuCommand(r.session.MenuState().Update(width, height, input))
}

func (r *Runtime) applyMenuCommand(command screens.Command) (Directive, error) {
	wasMenu := r.session.Mode() == SessionMenu
	exit, err := r.session.ApplyMenuCommand(command)
	return Directive{
		Exit:        exit,
		GameStarted: err == nil && wasMenu && r.session.Mode() == SessionGame,
	}, err
}

func (r *Runtime) UpdateGame(dt float64, frame InputFrame) Input {
	game := r.session.Game()
	if game == nil {
		return Input{}
	}
	input := r.gameInput(frame)
	game.Update(dt, input)
	return input
}

func (r *Runtime) gameInput(frame InputFrame) Input {
	game := r.session.Game()
	if game == nil {
		return Input{}
	}
	frame.CanRightDrag = game.CanRightDragCamera()
	input := TranslateInput(frame)
	input.CursorOnUI = input.CursorOnUI || game.PointerCaptured(input.CursorX, input.CursorY)
	return input
}

func (r *Runtime) Resize(width, height int, deviceScale float64) {
	if game := r.session.Game(); game != nil {
		game.Resize(width, height, deviceScale)
	}
}

func (r *Runtime) BuildFrame() Frame {
	if game := r.session.Game(); game != nil {
		return game.BuildFrame()
	}
	return Frame{}
}

func (r *Runtime) Render(renderer Renderer) error {
	if game := r.session.Game(); game != nil {
		return game.Render(renderer)
	}
	return nil
}
