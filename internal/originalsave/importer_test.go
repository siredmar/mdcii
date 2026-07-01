package originalsave

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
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
	island.Width = 3
	island.Height = 3
	island.Posx = 3
	island.Posy = 4
	fields := make([]chunks.Field, island.Width*island.Height)
	for i := range fields {
		fields[i] = chunks.Field{Id: 0xFFFF}
	}
	fields[0] = chunks.Field{Id: 166, Posx: 0, Posy: 0}
	fields[1] = chunks.Field{Id: 606, Posx: 1, Posy: 0, Orientation: 1, AnimationCount: 2}
	fields[2] = chunks.Field{Id: 700, Posx: 2, Posy: 0}
	fields[3] = chunks.Field{Id: 166, Posx: 0, Posy: 1}
	fields[4] = chunks.Field{Id: 166, Posx: 1, Posy: 1}
	fields[6] = chunks.Field{Id: 166, Posx: 0, Posy: 2}
	fields[7] = chunks.Field{Id: 166, Posx: 1, Posy: 2}
	island.Layers.Top = &chunks.IslandHouse{
		Size:   chunks.IslandDimensions{Width: 3, Height: 3},
		Fields: fields,
	}

	catalog := &buildingscod.Buildings{
		Buildings: map[int]*buildingscod.Building{
			166: {Id: 166, Kind: buildingscod.KindGround, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			606: {Id: 606, Kind: buildingscod.KindBuilding, PositionOffset: 20, AnimationTime: 130, AnimationAmount: 3, Size: buildingscod.BuildingSize{W: 1, H: 1}},
			700: {Id: 700, Kind: buildingscod.KindForrest, PositionOffset: 20, Size: buildingscod.BuildingSize{W: 1, H: 1}},
		},
	}
	state := GameStateFromParser(&gam.GamParser{Islands5: []*chunks.Island5{island}}, catalog)

	if state.Map.Width != 6 || state.Map.Height != 7 {
		t.Fatalf("map size = %dx%d, want 6x7", state.Map.Width, state.Map.Height)
	}
	if got := state.Map.GetTile(3, 4); got != mapgen.TileGrass {
		t.Fatalf("ground tile = %v, want grass", got)
	}
	if got := state.Map.GetTile(5, 4); got != mapgen.TileForest {
		t.Fatalf("building tile = %v, want forest", got)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	if len(ids) != 7 {
		t.Fatalf("visual entity count = %d, want 7", len(ids))
	}
	vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, ids[1])
	if !ok {
		t.Fatal("missing visual component")
	}
	if vis.AtlasID != 606 || vis.AnimationFrame != 2 || vis.AnimationFrameDuration != 0.13 || vis.DrawOffsetY != 0 || !vis.HasAnchorOffset {
		t.Fatalf("visual = %+v, want atlas 606 frame 2, 130ms frame duration, explicit anchor, and no draw offset", *vis)
	}
	groundVis := visualForAtlasID(t, state, 166)
	if groundVis.DrawOffsetY != 20 {
		t.Fatalf("ground draw offset = %d, want 20", groundVis.DrawOffsetY)
	}
	if animated := state.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp"); len(animated) != 1 {
		t.Fatalf("animated imported visual count = %d, want 1", len(animated))
	}
	state.UpdateBuildingAnimations(0.12)
	vis, ok = ecs.GetComponent[game.BuildingVisualComp](state.World, ids[1])
	if !ok {
		t.Fatal("missing visual component after animation update")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("imported animation frame after 120ms = %d, want 2", vis.AnimationFrame)
	}
	state.UpdateBuildingAnimations(0.01)
	vis, ok = ecs.GetComponent[game.BuildingVisualComp](state.World, ids[1])
	if !ok {
		t.Fatal("missing visual component after second animation update")
	}
	if vis.AnimationFrame != 3 {
		t.Fatalf("imported animation frame after 130ms = %d, want 3", vis.AnimationFrame)
	}

	if generatedTrees := countBuildingType(state, core.Tree); generatedTrees != 0 {
		t.Fatalf("generated tree entities = %d, want 0", generatedTrees)
	}
	if !state.IsInBuildRange(3, 4) {
		t.Fatal("imported island tile is outside build range")
	}
	if !state.CanPlaceBuilding(core.Woodcutter, 3, 5) {
		t.Fatal("woodcutter should be placeable over non-blocking imported ground visuals")
	}
	if state.CanPlaceBuilding(core.Woodcutter, 4, 4) {
		t.Fatal("woodcutter should not be placeable over imported building visuals")
	}
}

func countBuildingType(state *game.GameState, btype core.BuildingType) int {
	count := 0
	for _, id := range state.World.Query("game.BuildingComp") {
		bc, ok := ecs.GetComponent[game.BuildingComp](state.World, id)
		if ok && bc.Type == btype {
			count++
		}
	}
	return count
}

func visualForAtlasID(t *testing.T, state *game.GameState, atlasID int) *game.BuildingVisualComp {
	t.Helper()
	for _, id := range state.World.Query("game.BuildingVisualComp") {
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if ok && vis.AtlasID == atlasID {
			return vis
		}
	}
	t.Fatalf("missing visual for atlas id %d", atlasID)
	return nil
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
	animatedIDs := state.World.Query("game.BuildingVisualComp", "game.BuildingAnimationComp")
	if len(animatedIDs) == 0 {
		t.Fatal("no animated imported atlas visuals")
	}
	if len(animatedIDs) >= len(ids) {
		t.Fatalf("animated imported visual count = %d, want fewer than all %d visuals", len(animatedIDs), len(ids))
	}
	for _, id := range animatedIDs {
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			t.Fatalf("animated entity %d missing visual", id)
		}
		if vis.AnimationFrameDuration <= 0 {
			t.Fatalf("animated entity %d frame duration = %v, want decoded positive duration", id, vis.AnimationFrameDuration)
		}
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
