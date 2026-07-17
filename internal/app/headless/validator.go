package headless

import (
	"fmt"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	atlascache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	gameload "github.com/siredmar/mdcii-engine/internal/game/load"
	originalsave "github.com/siredmar/mdcii-engine/internal/game/load/anno1602"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

type ValidateOptions struct {
	GameDir  string
	SavePath string
	Tileset  assetmodel.Tileset
}

func Validate(opts ValidateOptions) error {
	if opts.SavePath == "" {
		return fmt.Errorf("-gam is required")
	}
	if opts.Tileset == "" {
		opts.Tileset = assetmodel.TilesetGfx
	}
	assetmodel.SetTileset(opts.Tileset)

	atlasObj, err := atlascache.LoadTextureAtlas(opts.Tileset, opts.GameDir)
	if err != nil {
		return fmt.Errorf("load atlas cache: %w", err)
	}
	var loader gameload.Loader = originalsave.NewLoader(opts.GameDir, nil)
	state, err := loader.Load(opts.SavePath)
	if err != nil {
		return fmt.Errorf("load original savegame: %w", err)
	}

	ids := ecs.Query2[game.PositionComp, game.BuildingVisualComp](state.World)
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

	fmt.Printf("Validated original savegame: %s\n", opts.SavePath)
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
