package menu

import (
	"os"
	"testing"
)

func TestLoadInstalledMenuAssets(t *testing.T) {
	const gameDir = "/home/armin/games/anno1602"
	if _, err := os.Stat(gameDir); err != nil {
		t.Skipf("original Anno installation unavailable: %v", err)
	}
	assets, err := LoadAssets(gameDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := assets.Images[0].Bounds().Size(); got.X != CanvasWidth || got.Y != CanvasHeight {
		t.Fatalf("background size = %v, want %dx%d", got, CanvasWidth, CanvasHeight)
	}
	expected := map[int]struct {
		gfx, pressOff int
		x, y          int
	}{
		MainShipID:         {gfx: 12, x: 500, y: 359},
		MainSinglePlayerID: {gfx: 2, pressOff: 5, x: 113, y: 382},
		MainMultiplayerID:  {gfx: 3, pressOff: 5, x: 113, y: 434},
		MainCreditsID:      {gfx: 4, pressOff: 5, x: 113, y: 488},
		MainIntroID:        {gfx: 5, pressOff: 5, x: 113, y: 540},
		MainExitID:         {gfx: 6, pressOff: 5, x: 113, y: 597},
		SingleTableID:      {gfx: 1, x: 500, y: 359},
		SingleNewGameID:    {gfx: 13, pressOff: 4, x: 120, y: 370},
		SingleLoadGameID:   {gfx: 14, pressOff: 4, x: 120, y: 422},
		SingleContinueID:   {gfx: 15, pressOff: 4, x: 120, y: 478},
		SingleMainMenuID:   {gfx: 16, pressOff: 4, x: 120, y: 565},
		SingleScrollUpID:   {gfx: 40, pressOff: 2, x: 956, y: 600},
		SingleScrollDownID: {gfx: 41, pressOff: 2, x: 956, y: 670},
	}
	for id, want := range expected {
		gadget, ok := assets.Gadgets[id]
		if !ok {
			t.Fatalf("gadget %d missing", id)
		}
		if gadget.GFX != want.gfx || gadget.PressOff != want.pressOff || gadget.Position != (Point{X: want.x, Y: want.y}) {
			t.Fatalf("gadget %d = %+v, want gfx=%d pressOff=%d pos=(%d,%d)", id, gadget, want.gfx, want.pressOff, want.x, want.y)
		}
	}
	if assets.LastGamePath == "" {
		t.Fatal("lastgame.gam was not resolved")
	}
}
