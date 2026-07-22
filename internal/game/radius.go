package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// BuildArea is one marketplace or harbor range in which construction is
// allowed. IslandID keeps nearby islands from borrowing each other's range.
type BuildArea struct {
	IslandID int
	Coverage buildingradius.Coverage
}

func NewBuildRangeComp(radius, x, y, width, height int) BuildRangeComp {
	centerX, centerY := buildingradius.CenterTile(x, y, width, height)
	return BuildRangeComp{Range: radius, CenterX: centerX, CenterY: centerY}
}

func buildRangeCircle(buildRange BuildRangeComp) (buildingradius.Circle, bool) {
	return buildingradius.NewCircle(
		buildingradius.Point{X: float64(buildRange.CenterX), Y: float64(buildRange.CenterY)},
		float64(buildRange.Range),
	)
}

// BuildingCoverage resolves an entity's effective range and footprint. Imported
// radius-zero buildings deliberately do not inherit a type fallback.
func (gs *GameState) BuildingCoverage(id ecs.EntityID) (buildingradius.Coverage, bool) {
	return gs.buildingCoverage(id, false)
}

// BuildAreas returns the combined construction ranges projected by all
// marketplaces and harbors.
func (gs *GameState) BuildAreas() []BuildArea {
	ids := ecs.Query3Unsorted[BuildingComp, IslandComp, BuildRangeComp](gs.World)
	areas := make([]BuildArea, 0, len(ids))
	for _, id := range ids {
		building, buildingOK := ecs.GetComponent[BuildingComp](gs.World, id)
		island, islandOK := ecs.GetComponent[IslandComp](gs.World, id)
		if !buildingOK || !islandOK || !buildingProvidesIslandCapacity(building, id, gs.World) {
			continue
		}
		coverage, ok := gs.entityBuildRangeCoverage(id)
		if ok {
			areas = append(areas, BuildArea{IslandID: island.IslandID, Coverage: coverage})
		}
	}
	return areas
}

func (gs *GameState) BuildAreaContainsTile(x, y int) bool {
	if !gs.Map.InBounds(x, y) || !gs.Map.IsLand(x, y) {
		return false
	}
	return buildAreasContainTile(gs.BuildAreas(), gs.IslandIDAtTile(x, y), float64(x), float64(y))
}

func buildAreasContainTile(areas []BuildArea, islandID int, x, y float64) bool {
	if islandID == 0 {
		return false
	}
	for _, area := range areas {
		if area.IslandID == islandID && area.Coverage.ContainsTile(x, y) {
			return true
		}
	}
	return false
}

func (gs *GameState) footprintWithinBuildArea(x, y, width, height int) bool {
	areas := gs.BuildAreas()
	islandID := gs.IslandIDAtTile(x, y)
	within := islandID != 0
	footprint.Rect{X: x, Y: y, Width: width, Height: height}.Tiles(func(tile mapgen.TileCoord) bool {
		if gs.IslandIDAtTile(tile.X, tile.Y) != islandID || !buildAreasContainTile(areas, islandID, float64(tile.X), float64(tile.Y)) {
			within = false
			return false
		}
		return true
	})
	return within
}

// hubBuildingCoverage preserves the logistics fallback for legacy imported
// hubs that have a building type but no persisted BuildRangeComp.
func (gs *GameState) hubBuildingCoverage(id ecs.EntityID) (buildingradius.Coverage, bool) {
	return gs.buildingCoverage(id, true)
}

func (gs *GameState) buildingCoverage(id ecs.EntityID, allowImportedFallback bool) (buildingradius.Coverage, bool) {
	footprint, ok := gs.buildingRadiusFootprint(id)
	if !ok {
		return buildingradius.Coverage{}, false
	}

	if buildRange, ok := ecs.GetComponent[BuildRangeComp](gs.World, id); ok && buildRange.Range > 0 {
		return buildingradius.NewCoverage(footprint, float64(buildRange.Range))
	}
	if _, imported := ecs.GetComponent[OriginalBuildingComp](gs.World, id); imported && !allowImportedFallback {
		return buildingradius.Coverage{}, false
	}
	building, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		return buildingradius.Coverage{}, false
	}
	definition, ok := core.BuildingDefs[building.Type]
	if !ok || definition.Production.Radius <= 0 {
		return buildingradius.Coverage{}, false
	}
	return buildingradius.NewCoverage(footprint, float64(definition.Production.Radius))
}

func (gs *GameState) entityBuildRangeCoverage(id ecs.EntityID) (buildingradius.Coverage, bool) {
	buildRange, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
	if !ok || buildRange.Range <= 0 {
		return buildingradius.Coverage{}, false
	}
	if footprint, ok := gs.buildingComponentFootprint(id); ok {
		return buildingradius.NewCoverage(footprint, float64(buildRange.Range))
	}
	return buildingradius.NewCoverage(
		buildingradius.NewPointFootprint(float64(buildRange.CenterX), float64(buildRange.CenterY)),
		float64(buildRange.Range),
	)
}

func (gs *GameState) buildingRadiusFootprint(id ecs.EntityID) (buildingradius.Footprint, bool) {
	if footprint, ok := gs.buildingComponentFootprint(id); ok {
		return footprint, true
	}
	position, ok := ecs.GetComponent[PositionComp](gs.World, id)
	if !ok {
		return buildingradius.Footprint{}, false
	}
	return buildingradius.NewFootprint(position.X, position.Y, 1, 1), true
}

func (gs *GameState) buildingComponentFootprint(id ecs.EntityID) (buildingradius.Footprint, bool) {
	position, ok := ecs.GetComponent[PositionComp](gs.World, id)
	if !ok {
		return buildingradius.Footprint{}, false
	}
	building, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		return buildingradius.Footprint{}, false
	}
	return buildingradius.NewFootprint(position.X, position.Y, building.Width, building.Height), true
}
