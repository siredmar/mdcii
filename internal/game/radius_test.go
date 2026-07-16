package game

import (
	"testing"

	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func TestNewBuildRangeCompUsesFootprintCenterConvention(t *testing.T) {
	got := NewBuildRangeComp(7, 3, 4, 2, 3)
	want := BuildRangeComp{Range: 7, CenterX: 4, CenterY: 5}
	if got != want {
		t.Fatalf("build range = %+v, want %+v", got, want)
	}
}

func TestBuildingCoverageUsesEntityRangeAndFootprint(t *testing.T) {
	gs := NewGameState(testMap(12, 12, mapgen.TileGrass))
	id := gs.World.Spawn(
		PositionComp{X: 3, Y: 4},
		BuildingComp{Type: core.House, Width: 2, Height: 3, Built: true},
		NewBuildRangeComp(7, 3, 4, 2, 3),
	)

	coverage, ok := gs.BuildingCoverage(id)
	if !ok {
		t.Fatal("missing building coverage")
	}
	if coverage.Radius != 7 {
		t.Fatalf("radius = %v, want 7", coverage.Radius)
	}
	want := buildingradius.NewFootprint(3, 4, 2, 3)
	if coverage.Source != want {
		t.Fatalf("footprint = %+v, want %+v", coverage.Source, want)
	}
}

func TestBuildingCoverageSupportsLegacyPointRangeEntity(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	id := gs.World.Spawn(
		PositionComp{X: 2, Y: 3},
		BuildRangeComp{Range: 5, CenterX: 2, CenterY: 3},
	)

	coverage, ok := gs.BuildingCoverage(id)
	if !ok || coverage.Source != buildingradius.NewFootprint(2, 3, 1, 1) || coverage.Radius != 5 {
		t.Fatalf("legacy coverage = %+v ok=%v", coverage, ok)
	}
}

func TestProducerTileInRangeUsesPersistedCenterWithoutBuilding(t *testing.T) {
	gs := NewGameState(testMap(10, 10, mapgen.TileGrass))
	id := gs.World.Spawn(
		PositionComp{X: 2, Y: 3},
		BuildRangeComp{Range: 1, CenterX: 5, CenterY: 6},
	)

	if !gs.ProducerTileInRange(id, 5, 6) {
		t.Fatal("persisted range center should remain covered")
	}
	if gs.ProducerTileInRange(id, 2, 3) {
		t.Fatal("position must not replace the persisted center without a building footprint")
	}
}

func TestImportedRadiusZeroBuildingDoesNotUseTypeFallback(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	id := gs.World.Spawn(
		PositionComp{X: 2, Y: 3},
		BuildingComp{Type: core.Marketplace, Width: 2, Height: 2, Built: true},
		OriginalBuildingComp{},
	)

	if coverage, ok := gs.BuildingCoverage(id); ok {
		t.Fatalf("unexpected imported radius-zero coverage: %+v", coverage)
	}
	coverage, ok := gs.hubBuildingCoverage(id)
	if !ok {
		t.Fatal("legacy hub coverage should retain its type fallback")
	}
	if want := float64(core.BuildingDefs[core.Marketplace].Production.Radius); coverage.Radius != want {
		t.Fatalf("hub radius = %v, want %v", coverage.Radius, want)
	}
}

func TestBuildingCoverageFallsBackToDefinitionForPlacedBuilding(t *testing.T) {
	gs := NewGameState(testMap(8, 8, mapgen.TileGrass))
	id := gs.World.Spawn(
		PositionComp{X: 2, Y: 3},
		BuildingComp{Type: core.Marketplace, Width: 2, Height: 2, Built: true},
	)

	coverage, ok := gs.BuildingCoverage(id)
	if !ok {
		t.Fatal("missing type fallback coverage")
	}
	if want := float64(core.BuildingDefs[core.Marketplace].Production.Radius); coverage.Radius != want {
		t.Fatalf("radius = %v, want %v", coverage.Radius, want)
	}
}
