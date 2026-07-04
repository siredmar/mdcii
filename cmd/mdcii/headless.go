//go:build headless

package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/siredmar/mdcii-engine/internal/atlascache"
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/originalsave"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"
)

func validateOriginalSavegame(gameDir, savePath string) error {
	if savePath == "" {
		return fmt.Errorf("savegame path is required")
	}

	atlasObj, err := atlascache.LoadTextureAtlas(core.TilesetGfx, gameDir)
	if err != nil {
		return fmt.Errorf("load atlas cache: %w", err)
	}
	state, err := originalsave.LoadGameState(originalsave.Options{
		GameDir: gameDir,
		GamPath: savePath,
	})
	if err != nil {
		return fmt.Errorf("load original savegame: %w", err)
	}

	ids := state.World.Query("game.PositionComp", "game.BuildingVisualComp")
	uniqueAtlasIDs := make(map[int]struct{})
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			return fmt.Errorf("entity %d missing position", id)
		}
		if !state.Map.InBounds(pos.X, pos.Y) {
			return fmt.Errorf("entity %d position (%d,%d) outside imported map %dx%d", id, pos.X, pos.Y, state.Map.Width, state.Map.Height)
		}
		vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
		if !ok {
			return fmt.Errorf("entity %d missing visual", id)
		}
		if err := validateAtlasVisual(id, vis, atlasObj); err != nil {
			return err
		}
		uniqueAtlasIDs[vis.AtlasID] = struct{}{}
	}

	fmt.Printf("Validated original savegame: %s\n", savePath)
	fmt.Printf("Map: %dx%d, visuals: %d, atlas IDs: %d\n", state.Map.Width, state.Map.Height, len(ids), len(uniqueAtlasIDs))
	return nil
}

func validateAtlasVisual(id ecs.EntityID, vis *game.BuildingVisualComp, atlasObj *atlas.TextureAtlas) error {
	if vis.AtlasID <= 0 {
		return fmt.Errorf("entity %d has invalid atlas id %d", id, vis.AtlasID)
	}
	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		return fmt.Errorf("entity %d atlas id %d missing from texture atlas", id, vis.AtlasID)
	}
	for rot := 0; rot < 4; rot++ {
		anim := atlasImage.Animations[rotation.Rotation(rot)]
		if anim == nil || len(anim.Images) == 0 {
			return fmt.Errorf("entity %d atlas id %d rotation %d has no frames", id, vis.AtlasID, rot)
		}
		frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
		if frame.Sprite == nil {
			return fmt.Errorf("entity %d atlas id %d rotation %d frame has no sprite", id, vis.AtlasID, rot)
		}
		if frame.Sprite.Bounds().Empty() {
			return fmt.Errorf("entity %d atlas id %d rotation %d frame has empty bounds", id, vis.AtlasID, rot)
		}
	}
	return nil
}

func main() {
	originalGameDir := flag.String("anno-dir", "/home/armin/games/anno1602", "original Anno 1602 installation directory")
	originalSave := flag.String("gam", "", "original Anno 1602 .gam/.szs savegame or scenario path to load")
	validateGam := flag.Bool("validate-gam", false, "validate original savegame import and atlas frames without opening a window")
	flag.Parse()

	if !*validateGam {
		log.Fatal("headless build only supports -validate-gam")
	}
	if err := validateOriginalSavegame(*originalGameDir, *originalSave); err != nil {
		log.Fatal(err)
	}
}
