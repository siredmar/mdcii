package shell

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/localization"
)

func TestModelStatusUsesExplicitText(t *testing.T) {
	model := Model{StatusText: "building road"}
	if got := model.Status(); got != "building road" {
		t.Fatalf("Status() = %q, want explicit status", got)
	}
}

func TestModelStatusFallsBackToLocalizedReadyText(t *testing.T) {
	texts, err := localization.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	model := Model{Texts: texts}
	if got, want := model.Status(), texts.Status.Ready.Text; got != want {
		t.Fatalf("Status() = %q, want %q", got, want)
	}
}
