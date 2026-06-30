package originalsave

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/pkg/chunks"
	buildingscod "github.com/siredmar/mdcii-engine/pkg/cod/buildings"
	"github.com/siredmar/mdcii-engine/pkg/gam"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"
)

func TestGameStateFromParserImportsIslandTilesAndAtlasVisuals(t *testing.T) {
	island := &chunks.Island5{}
	island.Width = 2
	island.Height = 1
	island.Posx = 3
	island.Posy = 4
	island.Layers.Top = &chunks.IslandHouse{
		Size: chunks.IslandDimensions{Width: 2, Height: 1},
		Fields: []chunks.Field{
			{Id: 166, Posx: 0, Posy: 0},
			{Id: 606, Posx: 1, Posy: 0, Orientation: 1, AnimationCount: 2},
		},
	}

	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			166: {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			606: {Id: 606, Kind: buildingscod.KindBuilding, Size: buildingscod.BuildingSize{W: 2, H: 2}},
		},
	}
	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	if state.Map.Width != 5 || state.Map.Height != 5 {
		t.Fatalf("map size = %dx%d, want 5x5", state.Map.Width, state.Map.Height)
	}
	if got := state.Map.GetTile(3, 4); got != mapgen.TileGrass {
		t.Fatalf("ground tile = %v, want grass", got)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) != 2 {
		t.Fatalf("visual entity count = %d, want 2", len(ids))
	}
	vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, ids[1])
	if !ok {
		t.Fatal("missing visual component")
	}
	if vis.AtlasID != 606 || vis.AnimationFrame != 2 || !vis.HasAnchorOffset {
		t.Fatalf("visual = %+v, want atlas 606 frame 2 with explicit anchor", *vis)
	}
}

func TestLoadGameStateFromInstalledAnnoSavegame(t *testing.T) {
	gameDir := "/home/armin/games/anno1602"
	if _, err := os.Stat(filepath.Join(gameDir, "HAEUSER.COD")); err != nil {
		t.Skipf("original Anno install not available: %v", err)
	}
	savePaths, err := filepath.Glob(filepath.Join(gameDir, "SAVEGAME", "*.gam"))
	if err != nil {
		t.Fatalf("find original savegames: %v", err)
	}
	if len(savePaths) == 0 {
		t.Skip("original savegames not available")
	}
	atlasObj := loadBundledAtlas(t)

	for _, savePath := range savePaths {
		t.Run(filepath.Base(savePath), func(t *testing.T) {
			state, err := LoadGameState(Options{GameDir: gameDir, GamPath: savePath})
			if err != nil {
				t.Fatalf("load original savegame: %v", err)
			}
			assertImportedSavegameState(t, state, atlasObj)
		})
	}
}

func assertImportedSavegameState(t *testing.T, state *game.GameState, atlasObj *atlas.TextureAtlas) {
	t.Helper()

	if state.Map.Width <= 1 || state.Map.Height <= 1 {
		t.Fatalf("map size = %dx%d, want imported island extents", state.Map.Width, state.Map.Height)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) == 0 {
		t.Fatal("no imported atlas visuals")
	}
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			t.Fatalf("entity %d missing position", id)
		}
		if !state.Map.InBounds(pos.X, pos.Y) {
			t.Fatalf("entity %d position = (%d,%d), outside %dx%d map", id, pos.X, pos.Y, state.Map.Width, state.Map.Height)
		}
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			t.Fatalf("entity %d missing visual", id)
		}
		assertVisualHasAtlasFrames(t, id, vis, atlasObj)
	}
}

func assertVisualHasAtlasFrames(t *testing.T, id ecs.EntityID, vis *game.BuildingVisualComp, atlasObj *atlas.TextureAtlas) {
	t.Helper()

	if vis.AtlasID <= 0 {
		t.Fatalf("entity %d atlas id = %d, want original haeuser.cod tile id", id, vis.AtlasID)
	}
	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		t.Fatalf("entity %d atlas id = %d, missing from bundled texture atlas", id, vis.AtlasID)
	}
	for rot := 0; rot < 4; rot++ {
		anim := atlasImage.Animations[rotation.Rotation(rot)]
		if anim == nil || len(anim.Images) == 0 {
			t.Fatalf("entity %d atlas id = %d rotation %d has no texture frames", id, vis.AtlasID, rot)
		}
		frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
		if frame.Sprite == nil {
			t.Fatalf("entity %d atlas id = %d rotation %d frame has no sprite", id, vis.AtlasID, rot)
		}
		if frame.Sprite.Bounds().Empty() {
			t.Fatalf("entity %d atlas id = %d rotation %d frame has empty sprite bounds", id, vis.AtlasID, rot)
		}
	}
}

func loadBundledAtlas(t *testing.T) *atlas.TextureAtlas {
	t.Helper()

	atlasObj, err := atlas.LoadAtlasFromJSON(filepath.Join("..", "..", "assets", "gfx-stadtfld.json"))
	if err != nil {
		t.Fatalf("load bundled atlas: %v", err)
	}
	if len(atlasObj.ImagesMeta) == 0 {
		t.Fatal("bundled atlas metadata has no image entries")
	}
	return atlasObj
}
