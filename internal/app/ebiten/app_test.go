//go:build !raylib && !headless

package ebiten

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestDebugOverlayFindsImportedFarmAndFieldByFootprint(t *testing.T) {
	gs := game.NewGameState(testMap(12, 12, mapgen.TileGrass))
	gs.SetFieldConfig(game.FieldConfig{FarmType: core.Farm, FarmCODID: 3000, FieldCODID: 3100, Resource: "TobaccoPlant", MaxStage: 5, GrowthDuration: 2, HarvestDuration: 1})
	farmID := gs.World.Spawn(
		game.PositionComp{X: 4, Y: 4},
		game.BuildingComp{Type: core.House, Width: 2, Height: 2, Built: true},
		game.BuildRangeComp{Range: 4, CenterX: 5, CenterY: 5},
		game.OriginalBuildingComp{CODID: 3000, Kind: "Building", ProductionKind: "Plantation", RawMaterial: "TobaccoPlant"},
		game.BuildingResourceComp{Outbox: map[string]float64{}, Capacity: 4},
	)
	fieldID := gs.World.Spawn(
		game.PositionComp{X: 7, Y: 5},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.BuildingVisualComp{AtlasID: 4100, AnimationFrame: 3},
		game.OriginalBuildingComp{CODID: 4100, Kind: "Building", ProductionKind: "RawGrowth", RawMaterial: "SugarCane", AnimationSteps: 4},
	)
	g := &Game{state: gs}

	gs.EnsureFieldBackedTiles()

	gotFarm, ok := g.debugProducerAtTile(5, 5)
	if !ok || gotFarm != farmID {
		t.Fatalf("debug farm at footprint = %d ok=%v, want %d", gotFarm, ok, farmID)
	}
	gotField, ok := g.debugFieldAtTile(7, 5)
	if !ok || gotField != fieldID {
		t.Fatalf("debug field at tile = %d ok=%v, want %d", gotField, ok, fieldID)
	}
	field, _ := ecs.GetComponent[game.FieldComp](gs.World, gotField)
	if field.Resource != "SugarCane" || field.Stage != 3 {
		t.Fatalf("debug field state = %+v, want SugarCane stage 3", *field)
	}
}

func TestDebugOverlayFindsRawGrowthVisualWithoutProducer(t *testing.T) {
	gs := game.NewGameState(testMap(8, 8, mapgen.TileGrass))
	treeID := gs.World.Spawn(
		game.PositionComp{X: 3, Y: 3},
		game.BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		game.BuildingVisualComp{AtlasID: 700, AnimationFrame: 2},
		game.OriginalBuildingComp{CODID: 700, Kind: "Forrest"},
	)
	g := &Game{state: gs}

	got, ok := g.debugGrowthAtTile(3, 3)
	if !ok || got != treeID {
		t.Fatalf("debug raw growth at tile = %d ok=%v, want %d", got, ok, treeID)
	}
	lines := g.debugFieldLines(got)
	if len(lines) < 2 || lines[1] != "kind=Forrest visual-only frame=2" {
		t.Fatalf("debug raw growth lines = %#v, want visual frame line", lines)
	}
}

func testMap(w, h int, tile mapgen.TileType) *mapgen.GameMap {
	m := &mapgen.GameMap{
		Width:  w,
		Height: h,
		Tiles:  make([][]mapgen.TileType, h),
	}
	for y := 0; y < h; y++ {
		m.Tiles[y] = make([]mapgen.TileType, w)
		for x := 0; x < w; x++ {
			m.SetTile(x, y, tile)
		}
	}
	return m
}
