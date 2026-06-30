package originalsave

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/pkg/chunks"
	buildingscod "github.com/siredmar/mdcii-engine/pkg/cod/buildings"
	"github.com/siredmar/mdcii-engine/pkg/gam"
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
