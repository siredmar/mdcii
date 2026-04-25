package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
)

func testMap(w, h int, fill mapgen.TileType) *mapgen.GameMap {
	m := &mapgen.GameMap{Width: w, Height: h, Seed: 1}
	m.Tiles = make([][]mapgen.TileType, h)
	for y := range m.Tiles {
		m.Tiles[y] = make([]mapgen.TileType, w)
		for x := range m.Tiles[y] {
			m.Tiles[y][x] = fill
		}
	}
	return m
}

func TestPlaceBuildingRotatedStoresFootprintAndVisual(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	id := gs.PlaceBuildingRotated(core.Harbor, 2, 2, 1)

	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildingComp")
	}
	if bc.Width != 3 || bc.Height != 2 || bc.Rotation != 1 {
		t.Fatalf("building footprint = %dx%d rot %d, want 3x2 rot 1", bc.Width, bc.Height, bc.Rotation)
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildingVisualComp")
	}
	if vis.AtlasID != 2101 {
		t.Fatalf("atlas id = %d, want 2101", vis.AtlasID)
	}
	br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
	if !ok {
		t.Fatal("missing BuildRangeComp")
	}
	if br.CenterX != 3 || br.CenterY != 3 {
		t.Fatalf("build range center = %d,%d, want 3,3", br.CenterX, br.CenterY)
	}
}

func TestLoadBuildingVisualCatalogOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "building-visuals.json")
	if err := os.WriteFile(path, []byte(`{"woodcutter":{"atlas_id":529}}`), 0644); err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadBuildingVisualCatalog(path)
	if err != nil {
		t.Fatal(err)
	}

	gs := NewGameState(testMap(6, 6, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 10, CenterX: 2, CenterY: 2})
	gs.SetBuildingVisualCatalog(catalog)
	id := gs.PlaceBuilding(core.Woodcutter, 2, 2)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AtlasID != 529 {
		t.Fatalf("atlas id = %d, want 529", vis.AtlasID)
	}
}

func TestBuildingVisualCatalogValidatesAtlasIDs(t *testing.T) {
	catalog := BuildingVisualCatalog{
		core.House: {AtlasID: 606},
	}

	if err := catalog.ValidateAtlasIDs(func(id int) bool { return id == 606 }); err != nil {
		t.Fatalf("valid catalog failed: %v", err)
	}
	if err := catalog.ValidateAtlasIDs(func(id int) bool { return false }); err == nil {
		t.Fatal("missing atlas id was accepted")
	}
}

func TestCuratedBuildingFootprintsMatchCODVisuals(t *testing.T) {
	tests := []struct {
		btype core.BuildingType
		w     int
		h     int
	}{
		{btype: core.Harbor, w: 2, h: 3},
		{btype: core.Marketplace, w: 4, h: 3},
		{btype: core.House, w: 2, h: 2},
		{btype: core.FisherHut, w: 1, h: 1},
		{btype: core.Woodcutter, w: 2, h: 2},
	}
	for _, tt := range tests {
		def := core.BuildingDefs[tt.btype]
		if def.Width != tt.w || def.Height != tt.h {
			t.Fatalf("%s footprint = %dx%d, want %dx%d", def.Name, def.Width, def.Height, tt.w, tt.h)
		}
	}
}

func TestAtlasBuildingAnchorOffsetsStayInsideRotatedFootprints(t *testing.T) {
	for _, btype := range []core.BuildingType{core.Harbor, core.Marketplace, core.House, core.FisherHut, core.Woodcutter} {
		def := core.BuildingDefs[btype]
		for rot := 0; rot < 4; rot++ {
			w, h := RotatedFootprint(def.Width, def.Height, rot)
			offX, offY := AtlasBuildingAnchorTileOffset(btype, rot)
			if offX < 0 || offX >= w || offY < 0 || offY >= h {
				t.Fatalf("%s rot %d anchor offset = %d,%d outside footprint %dx%d", def.Name, rot, offX, offY, w, h)
			}
		}
	}
}

func TestCanPlaceBuildingAllowsReplacingTreesOnly(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	gs.World.Spawn(BuildRangeComp{Range: 10, CenterX: 4, CenterY: 4})
	treeID := gs.World.Spawn(
		PositionComp{X: 4, Y: 4},
		BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
	)
	if !gs.CanPlaceBuilding(core.Woodcutter, 4, 4) {
		t.Fatal("woodcutter should be placeable over a tree")
	}

	id := gs.PlaceBuilding(core.Woodcutter, 4, 4)
	if gs.World.Alive(treeID) {
		t.Fatal("tree was not removed")
	}
	if gs.Map.GetTile(4, 4) != mapgen.TileGrass {
		t.Fatal("tree tile was not restored to grass")
	}
	if _, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); !ok {
		t.Fatal("woodcutter missing atlas visual")
	}

	if gs.CanPlaceBuilding(core.House, 4, 4) {
		t.Fatal("house should not be placeable over an existing building")
	}
}

func TestUpdateBuildingAnimationsAdvancesFrame(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501}, BuildingAnimationComp{})

	gs.UpdateBuildingAnimations(0.18)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 2 {
		t.Fatalf("animation frame = %d, want 2", vis.AnimationFrame)
	}
}

func TestUpdateBuildingAnimationsSkipsUnmarkedVisuals(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501})

	gs.UpdateBuildingAnimations(0.18)

	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("animation frame = %d, want 0", vis.AnimationFrame)
	}
}

func TestUpdateBuildingAnimationsUsesPerVisualFrameDuration(t *testing.T) {
	gs := NewGameState(testMap(4, 4, mapgen.TileGrass))
	id := gs.World.Spawn(BuildingVisualComp{AtlasID: 501, AnimationFrameDuration: 0.13}, BuildingAnimationComp{})

	gs.UpdateBuildingAnimations(0.12)
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 0 {
		t.Fatalf("animation frame after 120ms = %d, want 0", vis.AnimationFrame)
	}

	gs.UpdateBuildingAnimations(0.01)
	vis, ok = ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		t.Fatal("missing visual comp")
	}
	if vis.AnimationFrame != 1 {
		t.Fatalf("animation frame after 130ms = %d, want 1", vis.AnimationFrame)
	}
}

func TestBuildingDrawDepthUsesFullFootprint(t *testing.T) {
	pos := PositionComp{X: 4, Y: 4}

	originDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.House,
		Width:  1,
		Height: 1,
	}, 20, 20, 0)
	footprintDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.Marketplace,
		Width:  4,
		Height: 5,
	}, 20, 20, 0)

	if footprintDepth <= originDepth {
		t.Fatalf("footprint depth = %v, want greater than origin depth %v", footprintDepth, originDepth)
	}
}

func TestBuildingDrawDepthUsesRotatedViewFootprint(t *testing.T) {
	pos := PositionComp{X: 4, Y: 4}

	originDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.House,
		Width:  1,
		Height: 1,
	}, 20, 20, 1)
	footprintDepth := BuildingDrawDepth(pos, BuildingComp{
		Type:   core.Harbor,
		Width:  3,
		Height: 2,
	}, 20, 20, 1)

	if footprintDepth <= originDepth {
		t.Fatalf("rotated footprint depth = %v, want greater than origin depth %v", footprintDepth, originDepth)
	}
}
