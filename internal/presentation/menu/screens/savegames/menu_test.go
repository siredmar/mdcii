package savegames

import (
	"fmt"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/savegame"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

func TestSavegameRowOpensGame(t *testing.T) {
	selected := savegame.Savegame{Name: "game01", Path: "/game/SAVEGAME/game01.gam"}
	definition := Populate(screens.Definition{ID: singleplayer.ID}, []savegame.Savegame{selected}, 0)

	if definition.ID != singleplayer.ID || len(definition.Regions) != 1 {
		t.Fatalf("definition = %+v", definition)
	}
	command, ok := definition.Regions[0].OnClick().(singleplayer.OpenGame)
	if !ok || command.Path != selected.Path {
		t.Fatalf("row command = %#v", command)
	}
	if definition.Regions[0].Y != definition.Texts[0].Y {
		t.Fatalf("row hitbox Y = %d, text Y = %d", definition.Regions[0].Y, definition.Texts[0].Y)
	}
}

func TestSavegameListScrollsAndClamps(t *testing.T) {
	entries := make([]savegame.Savegame, 12)
	for index := range entries {
		entries[index].Name = fmt.Sprintf("game%02d", index)
	}

	if got := MoveOffset(entries, 0, -1); got != 0 {
		t.Fatalf("offset above start = %d", got)
	}
	if got := MoveOffset(entries, 0, 100); got != 2 {
		t.Fatalf("offset after end = %d, want 2", got)
	}
	definition := Populate(screens.Definition{ID: singleplayer.ID}, entries, 2)
	if len(definition.Regions) != 10 {
		t.Fatalf("visible savegame rows = %d, want 10", len(definition.Regions))
	}
}

func TestEmptySavegameListExplainsWhyItIsEmpty(t *testing.T) {
	definition := Populate(screens.Definition{ID: singleplayer.ID}, nil, 0)
	if len(definition.Texts) != 1 || definition.Texts[0].Value != "Keine Spielstände gefunden" {
		t.Fatalf("texts = %+v", definition.Texts)
	}
}
