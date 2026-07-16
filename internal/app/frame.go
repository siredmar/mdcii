package app

import (
	"fmt"
	"time"

	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
	gameui "github.com/siredmar/mdcii-engine/internal/ui/game"
)

func (a *App) Status() gameui.StatusPanel {
	tx, ty, _, _ := a.cursorMapTile()
	population := 0
	for _, id := range a.state.World.Query("game.SettlementComp") {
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
	return fmt.Sprintf("Ready  |  Treasury: 18,500  |  Population: %d  |  Zoom: %.2fx", status.Population, a.zoom)
}

func (a *App) modeLabel() string {
	switch a.state.Mode {
	case game.ModeBuild:
		if definition, ok := core.BuildingDefs[a.state.SelectedBuildingType]; ok {
			return "build " + definition.Name
		}
		return "build"
	case game.ModeRoad:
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
	if a.selectedTileActive {
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
			TileX: a.selectedTileX, TileY: a.selectedTileY,
			R: 0x40, G: 0xA0, B: 0xFF, A: 0x70,
		})
		statusBounds := gameui.StatusPanelRect()
		overlay.Text = append(overlay.Text, render.ScreenText{
			X: 16, Y: statusBounds.Y + statusBounds.H + 4,
			Text: fmt.Sprintf("selected tile %d,%d", a.selectedTileX, a.selectedTileY),
			Size: 12, R: 0xD0, G: 0xD0, B: 0xD0, A: 0xFF,
		})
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
		canPlace := a.state.Map.InBounds(tx, ty) && a.state.Map.IsLand(tx, ty) && !a.state.HasRoad(tx, ty)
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
	r, g, b := previewColor(canPlace)
	definition := core.BuildingDefs[a.state.SelectedBuildingType]
	width, height := game.RotatedFootprint(definition.Width, definition.Height, a.state.BuildRotation)
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: tx + dx, TileY: ty + dy, R: r, G: g, B: b, A: 0x80,
			})
		}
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
	viewX, viewY := iso.RotateTile(tx+offsetX, ty+offsetY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	tintR, tintG, tintB := uint8(0xFF), uint8(0xFF), uint8(0xFF)
	if !canPlace {
		tintG, tintB = 0x60, 0x60
	}
	return render.DrawItem{
		Kind:  render.ItemBuilding,
		Depth: game.BuildingDrawDepth(position, building, a.state.Map.Width, a.state.Map.Height, camera.Rotation) + 0.01,
		Layer: 2, TileVX: viewX, TileVY: viewY, AtlasID: atlasID,
		Frame: int(time.Now().UnixMilli() / 120), HasVisual: hasVisual,
		BuildingRot: a.state.BuildRotation, ViewRotation: camera.Rotation,
		BuildingType: int(a.state.SelectedBuildingType), IsTree: a.state.SelectedBuildingType == core.Tree,
		TintR: tintR, TintG: tintG, TintB: tintB, TintA: 0xB3,
	}, true
}

func (a *App) appendRadiusOverlay(overlay *render.Overlay, camera render.Camera) {
	minX, minY, maxX, maxY, radiusSquared, ok := a.radiusContext()
	if !ok {
		return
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
			if pointInFootprintRadius(float64(mapX), float64(mapY), minX, minY, maxX, maxY, radiusSquared) {
				continue
			}
			overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
				TileX: mapX, TileY: mapY, R: 0, G: 0, B: 0, A: 0x35,
			})
		}
	}
}

func (a *App) radiusContext() (minX, minY, maxX, maxY, radiusSquared float64, ok bool) {
	var radius float64
	switch {
	case a.state.Mode == game.ModeBuild:
		if a.input.CursorOnUI {
			return 0, 0, 0, 0, 0, false
		}
		tx, ty, _, _ := a.cursorMapTile()
		if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
			return 0, 0, 0, 0, 0, false
		}
		definition, exists := core.BuildingDefs[a.state.SelectedBuildingType]
		if !exists || definition.Production.Radius <= 0 {
			return 0, 0, 0, 0, 0, false
		}
		width, height := game.RotatedFootprint(definition.Width, definition.Height, a.state.BuildRotation)
		minX, minY = float64(tx), float64(ty)
		maxX, maxY = float64(tx+width-1), float64(ty+height-1)
		radius = float64(definition.Production.Radius)
	case a.state.SelectedBuilding != 0:
		position, positionOK := ecs.GetComponent[game.PositionComp](a.state.World, a.state.SelectedBuilding)
		building, buildingOK := ecs.GetComponent[game.BuildingComp](a.state.World, a.state.SelectedBuilding)
		if !positionOK || !buildingOK || building.Type == core.Road {
			return 0, 0, 0, 0, 0, false
		}
		radius = a.buildingCoverageRadius(a.state.SelectedBuilding, building.Type)
		if radius <= 0 {
			return 0, 0, 0, 0, 0, false
		}
		minX, minY = float64(position.X), float64(position.Y)
		maxX, maxY = float64(position.X+building.Width-1), float64(position.Y+building.Height-1)
	default:
		return 0, 0, 0, 0, 0, false
	}
	effective := radius + 0.5
	return minX, minY, maxX, maxY, effective * effective, true
}

func (a *App) buildingCoverageRadius(id ecs.EntityID, buildingType core.BuildingType) float64 {
	if buildRange, ok := ecs.GetComponent[game.BuildRangeComp](a.state.World, id); ok && buildRange.Range > 0 {
		return float64(buildRange.Range)
	}
	if _, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); ok {
		return 0
	}
	if definition, ok := core.BuildingDefs[buildingType]; ok && definition.Production.Radius > 0 {
		return float64(definition.Production.Radius)
	}
	return 0
}

func (a *App) BuildingShadowed(centerX, centerY float64) bool {
	minX, minY, maxX, maxY, radiusSquared, ok := a.radiusContext()
	return ok && !pointInFootprintRadius(centerX, centerY, minX, minY, maxX, maxY, radiusSquared)
}

func (a *App) WorldPointShadowed(worldX, worldY float64) bool {
	minX, minY, maxX, maxY, radiusSquared, ok := a.radiusContext()
	if !ok {
		return false
	}
	viewX, viewY := iso.ScreenToTile(worldX, worldY, 0)
	mapX, mapY := renderplan.ViewTileToMapTile(viewX, viewY, a.state.Map.Width, a.state.Map.Height, (4-a.state.Rotation)%4)
	return !pointInFootprintRadius(float64(mapX), float64(mapY), minX, minY, maxX, maxY, radiusSquared)
}

func pointInFootprintRadius(x, y, minX, minY, maxX, maxY, radiusSquared float64) bool {
	deltaX, deltaY := 0.0, 0.0
	if x < minX {
		deltaX = minX - x
	} else if x > maxX {
		deltaX = x - maxX
	}
	if y < minY {
		deltaY = minY - y
	} else if y > maxY {
		deltaY = y - maxY
	}
	return deltaX*deltaX+deltaY*deltaY <= radiusSquared
}

func previewColor(ok bool) (uint8, uint8, uint8) {
	if ok {
		return 0x20, 0xD8, 0x40
	}
	return 0xFF, 0x20, 0x20
}
