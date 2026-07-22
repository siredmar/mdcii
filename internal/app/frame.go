package app

import (
	"fmt"
	"math"

	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	gameui "github.com/siredmar/mdcii-engine/internal/ui/game"
	world "github.com/siredmar/mdcii-engine/internal/world"
)

func (a *App) Status() gameui.StatusPanel {
	tx, ty, _, _ := a.cursorMapTile()
	population := 0
	for _, id := range ecs.Query1[game.SettlementComp](a.state.World) {
		if settlement, ok := ecs.GetComponent[game.SettlementComp](a.state.World, id); ok {
			population += settlement.Population
		}
	}
	return gameui.StatusPanel{
		Rect:          gameui.StatusPanelRect(),
		Title:         "mdcii",
		Mode:          a.modeLabel(),
		Population:    population,
		TileX:         tx,
		TileY:         ty,
		Zoom:          a.zoom,
		ViewRotation:  a.state.Rotation,
		BuildRotation: a.state.BuildRotation,
	}
}

func (a *App) StatusText() string {
	status := a.Status()
	return fmt.Sprintf("%s  |  %s: 18,500  |  %s: %d  |  %s: %.2fx",
		a.texts.Status.Ready.Text,
		a.texts.Status.Treasury.Text,
		a.texts.Status.Population.Text,
		status.Population,
		a.texts.Status.Zoom.Text,
		a.zoom,
	)
}

func (a *App) modeLabel() string {
	switch a.state.Mode {
	case game.ModeBuild:
		if definition, ok := core.BuildingDefs[a.state.SelectedBuildingType]; ok {
			return "build " + definition.Name
		}
		return "build"
	case game.ModeRoad:
		if definition, ok := core.BuildingDefs[a.state.SelectedBuildingType]; ok {
			return "road " + definition.Name
		}
		return "road"
	case game.ModeDelete:
		return "delete"
	default:
		return "select"
	}
}

func (a *App) overlay(camera render.Camera) *render.Overlay {
	scale := a.deviceScale
	if scale <= 0 {
		scale = 1
	}
	layoutCamera := camera
	layoutCamera.ScreenW = int(float64(camera.ScreenW) / scale)
	layoutCamera.ScreenH = int(float64(camera.ScreenH) / scale)
	overlay := &render.Overlay{
		Camera: camera, MapWidth: a.state.Map.Width, MapHeight: a.state.Map.Height,
		Text: []render.ScreenText{{
			X: float64(layoutCamera.ScreenW - 72), Y: float64(layoutCamera.ScreenH - 22),
			Text: fmt.Sprintf("FPS %d", a.input.FPS), Size: 12,
			R: 0, G: 0xE0, B: 0, A: 0xFF,
		}},
	}
	a.appendRadiusOverlay(overlay, camera)
	a.appendEditPreview(overlay)
	a.appendDebugWorldOverlay(overlay)
	a.appendIslandResourcesOverlay(overlay, camera)
	a.appendDebugOverlay(overlay)
	a.appendSelectedShipOverlay(overlay, layoutCamera)
	a.appendSelectedBuildingOverlay(overlay, layoutCamera)
	scaleOverlayScreenSpace(overlay, scale)
	return overlay
}

func scaleOverlayScreenSpace(overlay *render.Overlay, scale float64) {
	if overlay == nil || scale <= 0 || scale == 1 {
		return
	}
	for index := range overlay.Rects {
		r := &overlay.Rects[index]
		r.X, r.Y, r.W, r.H = r.X*scale, r.Y*scale, r.W*scale, r.H*scale
	}
	for index := range overlay.Text {
		text := &overlay.Text[index]
		text.X, text.Y = text.X*scale, text.Y*scale
		if text.Size > 0 {
			text.Size = int32(float64(text.Size) * scale)
		}
	}
}

func (a *App) appendEditPreview(overlay *render.Overlay) {
	if a.state.Mode != game.ModeBuild && a.state.Mode != game.ModeRoad && a.state.Mode != game.ModeDelete {
		return
	}
	if a.input.CursorOnUI {
		return
	}
	tx, ty, _, _ := a.cursorMapTile()
	if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
		return
	}
	if a.state.Mode == game.ModeRoad {
		canPlace := a.state.CanPlaceRoadType(a.state.SelectedBuildingType, tx, ty)
		r, g, b := previewColor(canPlace)
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{TileX: tx, TileY: ty, R: r, G: g, B: b, A: 0x80})
		a.appendOverlayText(overlay, "road: left-click place  Esc cancel", 16, 54)
		return
	}
	if a.state.Mode == game.ModeDelete {
		_, canDelete := a.state.GetBuildingAtTile(tx, ty)
		r, g, b := previewColor(canDelete)
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{TileX: tx, TileY: ty, R: r, G: g, B: b, A: 0x80})
		a.appendOverlayText(overlay, "delete: left-click remove  Esc cancel", 16, 54)
		return
	}

	canPlace := a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty)
	definition := core.BuildingDefs[a.state.SelectedBuildingType]
	if !canPlace {
		r, g, b := previewColor(false)
		width, height := game.RotatedFootprint(definition.Width, definition.Height, a.state.BuildRotation)
		footprint.Rect{X: tx, Y: ty, Width: width, Height: height}.Tiles(func(tile world.TileCoord) bool {
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: tile.X, TileY: tile.Y, R: r, G: g, B: b, A: 0x80,
			})
			return true
		})
	}
	a.appendOverlayText(overlay, fmt.Sprintf("build: %s  Q/E rotate  Esc cancel", definition.Name), 16, 54)
}

func (a *App) buildPreviewItem(camera render.Camera) (render.DrawItem, bool) {
	if a.state.Mode != game.ModeBuild || a.input.CursorOnUI {
		return render.DrawItem{}, false
	}
	tx, ty, _, _ := a.cursorMapTile()
	if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
		return render.DrawItem{}, false
	}
	canPlace := a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty)
	atlasID, hasVisual := a.state.AtlasBuildingIDForType(a.state.SelectedBuildingType)
	if !hasVisual && a.state.SelectedBuildingType != core.Tree {
		return render.DrawItem{}, false
	}
	definition := core.BuildingDefs[a.state.SelectedBuildingType]
	width, height := game.RotatedFootprint(definition.Width, definition.Height, a.state.BuildRotation)
	position := game.PositionComp{X: tx, Y: ty}
	building := game.BuildingComp{
		Type: a.state.SelectedBuildingType, Width: width, Height: height,
		Rotation: a.state.BuildRotation, Built: true,
	}
	offsetX, offsetY := 0, 0
	if hasVisual {
		offsetX, offsetY = layout.AnchorTileOffset(definition.Width, definition.Height, a.state.BuildRotation)
	}
	viewX, viewY := isometric.RotateTile(tx+offsetX, ty+offsetY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	tintR, tintG, tintB := uint8(0xFF), uint8(0xFF), uint8(0xFF)
	if !canPlace {
		tintG, tintB = 0x60, 0x60
	}
	return render.DrawItem{
		Kind:  render.ItemBuilding,
		Depth: game.BuildingDrawDepth(position, building, a.state.Map.Width, a.state.Map.Height, camera.Rotation) + 0.01,
		Layer: 2, TileVX: viewX, TileVY: viewY, AtlasID: atlasID,
		Frame: 0, HasVisual: hasVisual,
		BuildingRot: a.state.BuildRotation, ViewRotation: camera.Rotation,
		BuildingType: int(a.state.SelectedBuildingType), IsTree: a.state.SelectedBuildingType == core.Tree,
		TintR: tintR, TintG: tintG, TintB: tintB, TintA: 0xFF,
	}, true
}

func (a *App) appendRadiusOverlay(overlay *render.Overlay, camera render.Camera) {
	buildAreaActive := a.state.Mode == game.ModeBuild || a.state.Mode == game.ModeRoad
	if !buildAreaActive && !a.hasSelectedRadius {
		return
	}
	if a.buildAreas == nil {
		a.buildAreas = a.state.BuildAreas()
	}
	rotation := a.state.Rotation
	mapWidth, mapHeight := a.state.Map.Width, a.state.Map.Height
	viewWidth, viewHeight := renderplan.RotatedMapSize(mapWidth, mapHeight, (4-rotation)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		camera.X, camera.Y, camera.Zoom, viewWidth, viewHeight,
		camera.ScreenW, camera.ScreenH, renderplan.TerrainCullMargin,
	)
	for viewY := minVY; viewY <= maxVY; viewY++ {
		for viewX := minVX; viewX <= maxVX; viewX++ {
			mapX, mapY := renderplan.ViewTileToMapTile(viewX, viewY, mapWidth, mapHeight, (4-rotation)%4)
			covered := a.hasSelectedRadius && a.selectedRadius.ContainsTile(float64(mapX), float64(mapY))
			if buildAreaActive {
				covered = a.buildAreaContains(float64(mapX), float64(mapY))
			}
			if covered {
				continue
			}
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: mapX, TileY: mapY, R: 0, G: 0, B: 0, A: 0x35,
			})
		}
	}

	if a.state.Mode != game.ModeBuild {
		return
	}
	coverage, ok := a.radiusContext()
	if !ok {
		return
	}
	a.appendCoverageOutline(overlay, coverage)
}

func (a *App) appendCoverageOutline(overlay *render.Overlay, coverage buildingradius.Coverage) {
	bounds := coverage.TileBounds()
	directions := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for y := bounds.MinY; y <= bounds.MaxY; y++ {
		for x := bounds.MinX; x <= bounds.MaxX; x++ {
			if !a.state.Map.InBounds(x, y) || !coverage.ContainsTile(float64(x), float64(y)) {
				continue
			}
			for _, direction := range directions {
				nx, ny := x+direction[0], y+direction[1]
				if a.state.Map.InBounds(nx, ny) && coverage.ContainsTile(float64(nx), float64(ny)) {
					continue
				}
				overlay.TileEdges = append(overlay.TileEdges, render.TileEdge{
					TileX: x, TileY: y,
					Edge:      a.tileEdgeFacing(x, y, nx, ny),
					Thickness: 2 * a.deviceScale,
					R:         0xFF, G: 0xD0, B: 0x20, A: 0xFF,
				})
			}
		}
	}
}

func (a *App) tileEdgeFacing(tileX, tileY, neighborX, neighborY int) uint8 {
	rotation := (4 - a.state.Rotation) % 4
	viewX, viewY := isometric.RotateTile(tileX, tileY, a.state.Map.Width, a.state.Map.Height, rotation)
	neighborViewX, neighborViewY := isometric.RotateTile(neighborX, neighborY, a.state.Map.Width, a.state.Map.Height, rotation)
	switch {
	case neighborViewX == viewX && neighborViewY == viewY-1:
		return 0
	case neighborViewX == viewX+1 && neighborViewY == viewY:
		return 1
	case neighborViewX == viewX && neighborViewY == viewY+1:
		return 2
	default:
		return 3
	}
}

func (a *App) radiusContext() (buildingradius.Coverage, bool) {
	switch {
	case a.state.Mode == game.ModeBuild:
		if a.input.CursorOnUI {
			return buildingradius.Coverage{}, false
		}
		tx, ty, _, _ := a.cursorMapTile()
		if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
			return buildingradius.Coverage{}, false
		}
		definition, exists := core.BuildingDefs[a.state.SelectedBuildingType]
		if !exists || definition.Production.Radius <= 0 {
			return buildingradius.Coverage{}, false
		}
		width, height := game.RotatedFootprint(definition.Width, definition.Height, a.state.BuildRotation)
		return buildingradius.NewCoverage(
			buildingradius.NewFootprint(tx, ty, width, height),
			float64(definition.Production.Radius),
		)
	case a.hasSelectedRadius:
		return a.selectedRadius, true
	default:
		return buildingradius.Coverage{}, false
	}
}

func (a *App) selectedBuildingRadius() (buildingradius.Coverage, bool) {
	if a.state.SelectedBuilding == 0 {
		return buildingradius.Coverage{}, false
	}
	building, ok := ecs.GetComponent[game.BuildingComp](a.state.World, a.state.SelectedBuilding)
	if !ok || building.Type == core.Road {
		return buildingradius.Coverage{}, false
	}
	return a.state.BuildingCoverage(a.state.SelectedBuilding)
}

func (a *App) BuildingShadowed(centerX, centerY float64) bool {
	if a.state.Mode == game.ModeBuild || a.state.Mode == game.ModeRoad {
		return !a.buildAreaContains(centerX, centerY)
	}
	return a.hasSelectedRadius && !a.selectedRadius.ContainsTile(centerX, centerY)
}

func (a *App) WorldPointShadowed(worldX, worldY float64) bool {
	buildAreaActive := a.state.Mode == game.ModeBuild || a.state.Mode == game.ModeRoad
	if !buildAreaActive && !a.hasSelectedRadius {
		return false
	}
	viewX, viewY := a.projection.Unproject(worldX, worldY, 0)
	mapX, mapY := renderplan.ViewTileToMapTile(viewX, viewY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	if buildAreaActive {
		return !a.buildAreaContains(float64(mapX), float64(mapY))
	}
	return !a.selectedRadius.ContainsTile(float64(mapX), float64(mapY))
}

func (a *App) buildAreaContains(mapX, mapY float64) bool {
	if a.buildAreas == nil {
		a.buildAreas = a.state.BuildAreas()
	}
	tileX, tileY := int(math.Round(mapX)), int(math.Round(mapY))
	if !a.state.Map.InBounds(tileX, tileY) || !a.state.Map.IsLand(tileX, tileY) {
		return false
	}
	islandID := a.state.IslandIDAtTile(tileX, tileY)
	for _, area := range a.buildAreas {
		if area.IslandID == islandID && area.Coverage.ContainsTile(mapX, mapY) {
			return true
		}
	}
	return false
}

func previewColor(ok bool) (uint8, uint8, uint8) {
	if ok {
		return 0x20, 0xD8, 0x40
	}
	return 0xFF, 0x20, 0x20
}
