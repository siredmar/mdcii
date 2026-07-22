package app

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

func (a *App) handleInput(dt float64, input Input) {
	if input.ResetCamera {
		a.ResetCamera()
	}
	if input.MinimapClicked {
		a.WarpToMinimap(input.MinimapX, input.MinimapY)
	}
	if input.WheelY != 0 && !input.CursorOnUI {
		camera := a.Camera()
		worldX := camera.X + input.CursorX/camera.Zoom
		worldY := camera.Y + input.CursorY/camera.Zoom
		if input.WheelY > 0 {
			a.zoom *= 1.1
		} else {
			a.zoom /= 1.1
		}
		a.zoom = clamp(a.zoom, 0.25, 4)
		zoom := a.Camera().Zoom
		a.camX = worldX - input.CursorX/zoom
		a.camY = worldY - input.CursorY/zoom
	}

	speed := 300 / a.zoom * dt
	a.camX += input.PanX * speed
	a.camY += input.PanY * speed
	zoom := a.Camera().Zoom
	a.camX -= input.DragX / zoom
	a.camY -= input.DragY / zoom

	if input.RotateRight {
		if a.state.Mode == game.ModeBuild {
			a.state.BuildRotation = (a.state.BuildRotation + 1) % 4
		} else {
			a.state.Rotation = (a.state.Rotation + 1) % 4
			a.builder.Invalidate()
		}
	}
	if input.RotateLeft {
		if a.state.Mode == game.ModeBuild {
			a.state.BuildRotation = (a.state.BuildRotation + 3) % 4
		} else {
			a.state.Rotation = (a.state.Rotation + 3) % 4
			a.builder.Invalidate()
		}
	}
	a.handleMenuInput(input)

	if input.PrimaryPressed && !input.CursorOnUI {
		if a.debugOverlay {
			a.handleDebugOverlayWorldClick()
		} else {
			a.handleWorldClick()
		}
	}
	if input.ToggleResources {
		a.showResources = !a.showResources
	}
	if input.ToggleDebug {
		a.debugOverlay = !a.debugOverlay
	}
}

func (a *App) handleMenuInput(input Input) {
	if input.ToggleBuildMenu {
		if a.buildMenu.Active {
			a.buildMenu.Close()
		} else {
			a.buildMenu.Enter()
		}
		a.state.Mode = game.ModeNormal
	}
	if input.Cancel {
		if a.buildMenu.Active {
			a.buildMenu.Escape()
		}
		a.state.Mode = game.ModeNormal
		return
	}
	if input.SecondaryPressed {
		selectionCleared := a.buildMenu.RightClick()
		if selectionCleared || !a.CanRightDragCamera() {
			a.state.Mode = game.ModeNormal
		}
	}
	if input.SelectCategory {
		if a.buildMenu.SelectCategory(a.buildingCatalog, input.CategoryID) {
			a.state.Mode = game.ModeNormal
		}
	}
	if input.SelectBuilding {
		if a.buildMenu.SelectBuilding(a.buildingCatalog, a.buildingAccess, input.BuildingID) {
			building, _ := a.buildingCatalog.Building(input.BuildingID)
			buildingType := a.randomPlacementType(building)
			if building.Placement.Kind == buildingcatalog.PlacementRoad {
				a.enterRoadMode(buildingType)
			} else {
				a.enterBuildMode(buildingType)
			}
		}
	}
	if input.SelectDemolition {
		a.buildMenu.Enter()
		a.buildMenu.SelectDemolition()
		a.state.Mode = game.ModeDelete
		a.clearEntitySelection()
	}
	if input.SelectBuild {
		a.enterBuildMode(input.BuildType)
	}
	if input.SelectRoad {
		a.enterRoadMode(core.Road)
	}
	if input.SelectDelete {
		a.buildMenu.Enter()
		a.buildMenu.SelectDemolition()
		a.state.Mode = game.ModeDelete
		a.clearEntitySelection()
	}
}

func (a *App) enterBuildMode(buildingType core.BuildingType) {
	a.state.Mode = game.ModeBuild
	a.state.SelectedBuildingType = buildingType
	a.clearEntitySelection()
}

func (a *App) enterRoadMode(buildingType core.BuildingType) {
	a.state.Mode = game.ModeRoad
	a.state.SelectedBuildingType = buildingType
	a.clearEntitySelection()
}

func (a *App) randomPlacementType(building buildingcatalog.Building) core.BuildingType {
	variants := building.PlacementVariants()
	if len(variants) == 1 || a.placementRNG == nil {
		return variants[0].Placement.BuildingType
	}
	return variants[a.placementRNG.Intn(len(variants))].Placement.BuildingType
}

func (a *App) selectNextPlacementVariant() {
	building, ok := a.buildingCatalog.Building(a.buildMenu.SelectedBuilding)
	if !ok {
		return
	}
	a.state.SelectedBuildingType = a.randomPlacementType(building)
}

func (a *App) clearEntitySelection() {
	a.state.SelectedBuilding = 0
	a.state.SelectedShip = 0
}

func (a *App) cursorMapTile() (tx, ty int, worldX, worldY float64) {
	cam := a.Camera()
	worldX = a.input.CursorX/cam.Zoom + cam.X
	worldY = a.input.CursorY/cam.Zoom + cam.Y
	vx, vy := a.projection.Unproject(worldX, worldY, 0)
	tx, ty = isometric.RotateTile(vx, vy, a.state.Map.Width, a.state.Map.Height, a.state.Rotation)
	return tx, ty, worldX, worldY
}

func (a *App) handleWorldClick() {
	tx, ty, worldX, worldY := a.cursorMapTile()
	if tx < 0 || ty < 0 || tx >= a.state.Map.Width || ty >= a.state.Map.Height {
		a.clearEntitySelection()
		return
	}

	switch a.state.Mode {
	case game.ModeBuild:
		if a.state.CanPlaceBuilding(a.state.SelectedBuildingType, tx, ty) {
			a.state.PlaceBuilding(a.state.SelectedBuildingType, tx, ty)
			a.invalidateWorld()
			a.selectNextPlacementVariant()
		}
	case game.ModeRoad:
		if a.state.CanPlaceRoadType(a.state.SelectedBuildingType, tx, ty) &&
			a.state.PlaceRoadType(a.state.SelectedBuildingType, tx, ty) != 0 {
			a.invalidateWorld()
		}
	case game.ModeDelete:
		a.deleteAtTile(tx, ty)
	default:
		if shipID, found := a.state.GetShipAtTile(tx, ty); found {
			a.state.SelectedShip = shipID
			a.state.SelectedBuilding = 0
			return
		}
		if buildingID, found := a.state.GetBuildingAtTile(tx, ty); found {
			a.state.SelectedBuilding = buildingID
			a.state.SelectedShip = 0
			return
		}
		if a.state.SelectedShip != 0 {
			a.state.MoveShip(a.state.SelectedShip, worldX, worldY)
			return
		}
		a.clearEntitySelection()
	}
}

func (a *App) deleteAtTile(tx, ty int) {
	id, found := a.state.GetBuildingAtTile(tx, ty)
	if !found {
		return
	}
	building, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id)
	if !ok {
		return
	}
	if isRoadEntity(a.state.World, id, building) {
		if position, ok := ecs.GetComponent[game.PositionComp](a.state.World, id); ok {
			a.state.DeleteRoad(position.X, position.Y)
		}
	} else {
		a.state.DeleteBuilding(id)
	}
	a.clearEntitySelection()
	a.invalidateWorld()
}

func (a *App) handleDebugOverlayWorldClick() {
	a.state.EnsureFieldBackedTiles()
	tx, ty, _, _ := a.cursorMapTile()
	a.debugSelectedTileX, a.debugSelectedTileY = tx, ty
	a.debugSelectedTile = true
	a.debugSelectedField = 0

	if fieldID, ok := a.debugFieldAtTile(tx, ty); ok {
		field, _ := ecs.GetComponent[game.FieldComp](a.state.World, fieldID)
		a.debugSelectedField = fieldID
		a.debugSelectedProd = field.FarmID
		if a.debugSelectedProd == 0 {
			if producerID, ok := a.debugProducerForField(fieldID); ok {
				a.debugSelectedProd = producerID
			}
		}
		return
	}
	if growthID, ok := a.debugGrowthAtTile(tx, ty); ok {
		a.debugSelectedField = growthID
		a.debugSelectedProd = 0
		return
	}
	if id, ok := a.debugProducerAtTile(tx, ty); ok {
		a.debugSelectedProd = id
		return
	}
	a.debugSelectedProd = 0
}

func (a *App) debugFieldAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range ecs.Query2[game.FieldComp, game.PositionComp](a.state.World) {
		if a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *App) debugGrowthAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range ecs.Query2[game.PositionComp, game.BuildingComp](a.state.World) {
		if a.state.IsGrowthTile(id) && a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *App) debugProducerForField(fieldID ecs.EntityID) (ecs.EntityID, bool) {
	for _, id := range ecs.Query3[game.PositionComp, game.BuildingComp, game.BuildRangeComp](a.state.World) {
		for _, targetID := range a.state.FieldTargetsForProducer(id) {
			if targetID == fieldID {
				return id, true
			}
		}
	}
	return 0, false
}

func (a *App) debugProducerAtTile(tx, ty int) (ecs.EntityID, bool) {
	for _, id := range ecs.Query2[game.PositionComp, game.BuildingComp](a.state.World) {
		if a.state.IsFieldBackedProducer(id) && a.debugEntityCoversTile(id, tx, ty) {
			return id, true
		}
	}
	return 0, false
}

func (a *App) debugEntityCoversTile(id ecs.EntityID, tx, ty int) bool {
	position, ok := ecs.GetComponent[game.PositionComp](a.state.World, id)
	if !ok {
		return false
	}
	width, height := 1, 1
	if building, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id); ok {
		width, height = building.Width, building.Height
	}
	return footprint.Rect{X: position.X, Y: position.Y, Width: width, Height: height}.Contains(mapgen.TileCoord{X: tx, Y: ty})
}

func clamp(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}
