package app

import (
	"fmt"
	"sort"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
)

const (
	islandResourcesX     = 20.0
	islandResourcesY     = 86.0
	islandResourcesW     = 320.0
	islandResourceLineH  = 14.0
	debugOverlayX        = 20.0
	debugOverlayY        = 250.0
	debugOverlayW        = 360.0
	debugOverlayH        = 220.0
	selectedShipW        = 165.0
	selectedShipH        = 110.0
	selectedBuildingW    = 255.0
	selectedBuildingH    = 220.0
	selectedOverlayY     = 190.0
	selectedOverlayInset = 5.0
)

type screenBounds struct{ x, y, width, height float64 }

func (a *App) appendDebugWorldOverlay(overlay *render.Overlay) {
	if !a.debugOverlay {
		return
	}
	a.appendTargetableFieldHighlights(overlay)
	if a.debugSelectedTile {
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
			TileX: a.debugSelectedTileX, TileY: a.debugSelectedTileY,
			R: 0x40, G: 0xA0, B: 0xFF, A: 0x70,
		})
	}
}

func (a *App) appendTargetableFieldHighlights(overlay *render.Overlay) {
	if a.debugSelectedProd == 0 {
		return
	}
	for _, id := range a.state.FieldTargetsForProducer(a.debugSelectedProd) {
		field, ok := ecs.GetComponent[game.FieldComp](a.state.World, id)
		if !ok {
			continue
		}
		position, ok := ecs.GetComponent[game.PositionComp](a.state.World, id)
		if !ok || !a.state.ProducerTileInRange(a.debugSelectedProd, position.X, position.Y) {
			continue
		}
		r, g, b, alpha := uint8(0xD8), uint8(0x24), uint8(0x18), uint8(0x85)
		switch {
		case field.State == game.FieldReady && !field.Harvesting:
			r, g, b, alpha = 0x28, 0xC8, 0x40, 0x95
		case field.State == game.FieldInitial || field.State == game.FieldGrowing:
			r, g, b, alpha = 0xFF, 0xD0, 0x20, 0x95
		}
		overlay.TileDiamonds = append(overlay.TileDiamonds, render.TileDiamond{
			TileX: position.X, TileY: position.Y, R: r, G: g, B: b, A: alpha,
		})
	}
}

func (a *App) viewportCenterTile(camera render.Camera) (int, int) {
	worldX := camera.X + float64(camera.ScreenW)/2/camera.Zoom
	worldY := camera.Y + float64(camera.ScreenH)/2/camera.Zoom
	viewX, viewY := a.projection.Unproject(worldX, worldY, 0)
	return isometric.RotateTile(viewX, viewY, a.state.Map.Width, a.state.Map.Height, a.state.Rotation)
}

func (a *App) currentIslandID(camera render.Camera) int {
	if a.state.SelectedBuilding != 0 {
		if island, ok := ecs.GetComponent[game.IslandComp](a.state.World, a.state.SelectedBuilding); ok && island.IslandID != 0 {
			return island.IslandID
		}
	}
	tileX, tileY := a.viewportCenterTile(camera)
	return a.state.IslandIDAtTile(tileX, tileY)
}

func (a *App) islandResourcesBounds(wareCount int) screenBounds {
	lines := 3
	if wareCount == 0 {
		lines++
	} else {
		lines += wareCount
	}
	return screenBounds{
		x: islandResourcesX - 8, y: islandResourcesY - 8,
		width: islandResourcesW, height: float64(lines)*islandResourceLineH + 16,
	}
}

func (a *App) appendIslandResourcesOverlay(overlay *render.Overlay, camera render.Camera) {
	if !a.showResources {
		return
	}
	currentID := a.currentIslandID(camera)

	var resources *game.IslandResourceComp
	var wares []core.Ware
	if currentID != 0 {
		if value, _, ok := a.state.IslandResources(currentID); ok {
			resources = value
			wares = a.state.IslandWares(currentID)
		}
	}

	x, y := islandResourcesX, islandResourcesY
	bounds := a.islandResourcesBounds(len(wares))
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: bounds.x, Y: bounds.y, W: bounds.width, H: bounds.height,
		R: 0x11, G: 0x11, B: 0x11, A: 0xE0,
	})
	a.appendOverlayText(overlay, "Island Resources", x, y)
	y += islandResourceLineH
	a.appendOverlayText(overlay, "R hides", x, y)
	y += islandResourceLineH
	if currentID == 0 || resources == nil {
		a.appendOverlayText(overlay, "no island in view", x, y)
		return
	}
	a.appendOverlayText(overlay, fmt.Sprintf(
		"Island %d %s  cap %.0f  providers %d",
		resources.IslandID, a.state.IslandName(resources.IslandID), resources.Capacity, resources.Providers,
	), x, y)
	y += islandResourceLineH
	if len(wares) == 0 {
		a.appendOverlayText(overlay, "  (no ware slots)", x, y)
		return
	}
	for _, ware := range wares {
		a.appendOverlayText(overlay, fmt.Sprintf("  %s: %.0f", ware, resources.Wares[ware]), x, y)
		y += islandResourceLineH
	}
}

func (a *App) appendDebugOverlay(overlay *render.Overlay) {
	if !a.debugOverlay {
		return
	}
	x, y := debugOverlayX, debugOverlayY
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: debugOverlayX - 8, Y: debugOverlayY - 8, W: debugOverlayW, H: debugOverlayH,
		R: 0x08, G: 0x14, B: 0x18, A: 0xDD,
	})
	a.appendOverlayText(overlay, "Debug Overlay (O)", x, y)
	y += 18
	a.appendOverlayText(overlay, "[x] farms/woodworkers", x, y)
	y += 22

	if a.debugSelectedTile {
		a.appendOverlayText(overlay, fmt.Sprintf("selected tile: %d,%d", a.debugSelectedTileX, a.debugSelectedTileY), x, y)
		y += 14
		if id, ok := a.state.GetBuildingAtTile(a.debugSelectedTileX, a.debugSelectedTileY); ok {
			a.appendOverlayText(overlay, a.debugCODLine(id), x, y)
			y += 14
		}
	}
	if a.debugSelectedField != 0 {
		for _, line := range a.debugFieldLines(a.debugSelectedField) {
			a.appendOverlayText(overlay, line, x, y)
			y += 14
		}
	}
	if a.debugSelectedProd == 0 {
		if a.debugSelectedTile {
			a.appendOverlayText(overlay, "no farm/woodworker data at tile", x, y)
		} else {
			a.appendOverlayText(overlay, "click a farm, woodcutter, field, or tree", x, y)
		}
		return
	}
	a.appendOverlayText(overlay, a.debugProducerLine(a.debugSelectedProd), x, y)
	y += 16
	for _, line := range a.debugWorkerLines(a.debugSelectedProd) {
		a.appendOverlayText(overlay, line, x, y)
		y += 14
	}
}

func (a *App) appendSelectedShipOverlay(overlay *render.Overlay, camera render.Camera) {
	if a.state.SelectedShip == 0 {
		return
	}
	storage, ok := ecs.GetComponent[game.StorageComp](a.state.World, a.state.SelectedShip)
	if !ok {
		return
	}
	x, y := float64(camera.ScreenW-170), selectedOverlayY
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: x - selectedOverlayInset, Y: y - selectedOverlayInset,
		W: selectedShipW, H: selectedShipH, R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	a.appendOverlayText(overlay, "Ship Cargo:", x, y)
	y += 16
	wares := make([]core.Ware, 0, len(storage.Wares))
	for ware := range storage.Wares {
		wares = append(wares, ware)
	}
	sort.Strings(wares)
	for _, ware := range wares {
		a.appendOverlayText(overlay, fmt.Sprintf("%s: %.0f/50", ware, storage.Wares[ware]), x, y)
		y += 14
	}
}

func (a *App) appendSelectedBuildingOverlay(overlay *render.Overlay, camera render.Camera) {
	if a.state.SelectedBuilding == 0 {
		return
	}
	x, y := float64(camera.ScreenW-260), selectedOverlayY
	overlay.Rects = append(overlay.Rects, render.ScreenRect{
		X: x - selectedOverlayInset, Y: y - selectedOverlayInset,
		W: selectedBuildingW, H: selectedBuildingH, R: 0x22, G: 0x22, B: 0x22, A: 0xCC,
	})
	a.appendOverlayText(overlay, "Building:", x, y)
	y += 16
	if original, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, a.state.SelectedBuilding); ok {
		a.appendOverlayText(overlay, fmt.Sprintf("COD %d %s", original.CODID, original.BuildSample), x, y)
		y += 14
	}
	if state, ok := ecs.GetComponent[game.BuildingRequirementsComp](a.state.World, a.state.SelectedBuilding); ok {
		services := state.Required | state.InRange | state.Reachable | state.Satisfied
		for _, service := range services.Services() {
			status := fmt.Sprintf("%s req=%t range=%t road=%t ok=%t",
				service, state.Required.Has(service), state.InRange.Has(service),
				state.Reachable.Has(service), state.Satisfied.Has(service))
			a.appendOverlayText(overlay, status, x, y)
			y += 14
		}
	}
	if building, ok := ecs.GetComponent[game.BuildingComp](a.state.World, a.state.SelectedBuilding); ok && !isRoadEntity(a.state.World, a.state.SelectedBuilding, building) {
		radius := 0.0
		if coverage, ok := a.state.BuildingCoverage(a.state.SelectedBuilding); ok {
			radius = coverage.Radius
		}
		a.appendOverlayText(overlay, fmt.Sprintf("Coverage radius: %.0f", radius), x, y)
		y += 14
	}
	if production, ok := ecs.GetComponent[game.OriginalProductionComp](a.state.World, a.state.SelectedBuilding); ok {
		status := "idle"
		if production.Active {
			status = "producing"
		}
		mode := "cont"
		if production.AnimationMode == game.AnimationByResourceStock {
			mode = "step"
		}
		a.appendOverlayText(overlay, fmt.Sprintf("%s %s %.0f%% [%s]", status, production.Produces, productionProgressPercent(production), mode), x, y)
		y += 14
	}
	if resources, ok := ecs.GetComponent[game.BuildingResourceComp](a.state.World, a.state.SelectedBuilding); ok {
		y = a.appendBuildingWareSection(overlay, "Inbox:", resources.Inbox, resources.Capacity, x, y)
		y = a.appendBuildingWareSection(overlay, "Outbox:", resources.Outbox, resources.Capacity, x, y)
		y = a.appendBuildingWareSection(overlay, "Stock:", resources.Wares, resources.Capacity, x, y)
	}
	if island, ok := ecs.GetComponent[game.IslandComp](a.state.World, a.state.SelectedBuilding); ok {
		a.appendOverlayText(overlay, fmt.Sprintf("Island %d", island.IslandID), x, y)
	}
}

func isRoadEntity(world *ecs.World, id ecs.EntityID, building *game.BuildingComp) bool {
	if building != nil && building.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[game.RoadComp](world, id)
	return ok
}

func (a *App) appendBuildingWareSection(overlay *render.Overlay, header string, wares map[string]float64, capacity, x, y float64) float64 {
	if len(wares) == 0 {
		return y
	}
	keys := make([]string, 0, len(wares))
	for ware := range wares {
		keys = append(keys, ware)
	}
	sort.Strings(keys)
	a.appendOverlayText(overlay, header, x, y)
	y += 14
	for _, ware := range keys {
		a.appendOverlayText(overlay, fmt.Sprintf("  %s: %.0f/%.0f", ware, wares[ware], capacity), x, y)
		y += 14
		if y > 380 {
			break
		}
	}
	return y
}

func (a *App) debugCODLine(id ecs.EntityID) string {
	codID, ok := -1, false
	if building, hasBuilding := ecs.GetComponent[game.BuildingComp](a.state.World, id); hasBuilding {
		if value, hasCOD := core.CODIDForBuildingType(building.Type); hasCOD {
			codID, ok = value, true
		}
	}
	if !ok {
		if original, hasOriginal := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); hasOriginal {
			codID, ok = original.CODID, true
		}
	}
	if ok {
		return fmt.Sprintf("COD-ID: %d", codID)
	}
	return "COD-ID: -"
}

func (a *App) debugProducerLine(id ecs.EntityID) string {
	name := a.state.FieldBackedProducerName(id)
	ready, total := 0, 0
	for _, fieldID := range a.state.FieldTargetsForProducer(id) {
		field, ok := ecs.GetComponent[game.FieldComp](a.state.World, fieldID)
		if !ok {
			continue
		}
		position, ok := ecs.GetComponent[game.PositionComp](a.state.World, fieldID)
		if !ok || !a.state.ProducerTileInRange(id, position.X, position.Y) {
			continue
		}
		total++
		if field.State == game.FieldReady && !field.Harvesting {
			ready++
		}
	}
	return fmt.Sprintf("%s #%d ready %d/%d", name, id, ready, total)
}

func (a *App) debugFieldLines(id ecs.EntityID) []string {
	field, ok := ecs.GetComponent[game.FieldComp](a.state.World, id)
	if !ok {
		return a.debugRawGrowthLines(id)
	}
	position, _ := ecs.GetComponent[game.PositionComp](a.state.World, id)
	visual, _ := ecs.GetComponent[game.BuildingVisualComp](a.state.World, id)
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", position.X, position.Y, field.Resource),
		fmt.Sprintf("state=%s stage=%d/%d frame=%d", debugFieldStateName(field.State), field.Stage, field.MaxStage, visual.AnimationFrame),
		fmt.Sprintf("growth %.1f/%.1fs harvest %.1f/%.1fs", field.GrowthElapsed, field.GrowthDuration, field.HarvestElapsed, field.HarvestDuration),
	}
}

func (a *App) debugRawGrowthLines(id ecs.EntityID) []string {
	position, _ := ecs.GetComponent[game.PositionComp](a.state.World, id)
	visual, _ := ecs.GetComponent[game.BuildingVisualComp](a.state.World, id)
	kind, resource := "growth", "unknown"
	if original, ok := ecs.GetComponent[game.OriginalBuildingComp](a.state.World, id); ok {
		if original.Kind != "" {
			kind = original.Kind
		}
		if original.RawMaterial != "" {
			resource = original.RawMaterial
		} else if original.Produces != "" {
			resource = original.Produces
		}
	} else if building, ok := ecs.GetComponent[game.BuildingComp](a.state.World, id); ok && building.Type == core.Tree {
		kind, resource = "Forrest", "Wood"
	}
	return []string{
		fmt.Sprintf("tile: %d,%d resource=%s", position.X, position.Y, resource),
		fmt.Sprintf("kind=%s visual-only frame=%d", kind, visual.AnimationFrame),
		"worker: no farm/woodcutter in range",
	}
}

func (a *App) debugWorkerLines(producer ecs.EntityID) []string {
	for _, id := range ecs.Query1[game.FieldWorkerComp](a.state.World) {
		worker, ok := ecs.GetComponent[game.FieldWorkerComp](a.state.World, id)
		if !ok || worker.FarmID != producer {
			continue
		}
		target := "none"
		if position, ok := ecs.GetComponent[game.PositionComp](a.state.World, worker.FieldID); ok {
			target = fmt.Sprintf("%d,%d", position.X, position.Y)
		}
		carry := "empty"
		if worker.CarryingResource != "" {
			carry = fmt.Sprintf("%.0f %s", worker.Amount, worker.CarryingResource)
		}
		return []string{
			fmt.Sprintf("worker: %s -> %s", debugWorkerStateName(worker.State), target),
			fmt.Sprintf("carrying: %s", carry),
		}
	}
	return []string{"worker: idle"}
}

func debugFieldStateName(state game.FieldState) string {
	switch state {
	case game.FieldInitial:
		return "initial"
	case game.FieldGrowing:
		return "growing"
	case game.FieldReady:
		return "ready"
	case game.FieldHarvesting:
		return "harvesting"
	default:
		return fmt.Sprintf("state(%d)", state)
	}
}

func debugWorkerStateName(state game.FieldWorkerState) string {
	switch state {
	case game.FieldWorkerGoingToField:
		return "going"
	case game.FieldWorkerHarvesting:
		return "harvesting"
	case game.FieldWorkerReturning:
		return "returning"
	default:
		return fmt.Sprintf("state(%d)", state)
	}
}

func (a *App) appendOverlayText(overlay *render.Overlay, text string, x, y float64) {
	overlay.Text = append(overlay.Text, render.ScreenText{
		X: x, Y: y, Text: text, Size: 12,
		R: 0xF0, G: 0xF0, B: 0xF0, A: 0xFF,
	})
}

func productionProgressPercent(production *game.OriginalProductionComp) float64 {
	if production.Interval <= 0 {
		return 0
	}
	return clamp(production.Elapsed/production.Interval*100, 0, 100)
}
