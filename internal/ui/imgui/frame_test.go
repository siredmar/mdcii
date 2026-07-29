package imgui

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/shell"
)

func TestStateCarriesNeutralShellEvents(t *testing.T) {
	events := shell.Events{
		ResetCamera:    true,
		MinimapClicked: true,
		MinimapX:       0.25,
		MinimapY:       0.75,
	}
	state := State{Events: events}

	if state.Events != events {
		t.Fatalf("State.Events = %+v, want %+v", state.Events, events)
	}
	if !state.ResetCamera || !state.MinimapClicked {
		t.Fatal("embedded shell events are not exposed to compatibility callers")
	}
}
