package game

import (
	"math"
	"sort"
	"strings"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	buildingradius "github.com/siredmar/mdcii-engine/internal/game/building/radius"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/movement"
	"github.com/siredmar/mdcii-engine/internal/game/storage/ledger"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// UpdateProduction updates all producer buildings, increasing stock over time.
func (gs *GameState) UpdateProduction(dt float64) {
	for _, id := range ecs.Query1Unsorted[ProducerComp](gs.World) {
		gs.UpdateLegacyProducer(id, dt)
	}
	gs.UpdateOriginalProduction(dt)
}

// UpdateLegacyProducer advances one legacy ProducerComp entity.
func (gs *GameState) UpdateLegacyProducer(id ecs.EntityID, dt float64) {
	producer, ok := ecs.GetComponent[ProducerComp](gs.World, id)
	if !ok {
		return
	}
	gs.setBuildingAnimationActive(id, producer.Stock < producer.MaxStock)
	producer.Stock += producer.Rate * dt
	if producer.Stock > producer.MaxStock {
		producer.Stock = producer.MaxStock
	}
	if producer.Stock >= producer.MaxStock {
		gs.setBuildingAnimationActive(id, false)
	}
	ecs.SetComponent(gs.World, id, *producer)
}

// UpdateOriginalProduction advances decoded haeuser.cod producers.
func (gs *GameState) UpdateOriginalProduction(dt float64) {
	for _, id := range ecs.Query2Unsorted[OriginalProductionComp, BuildingResourceComp](gs.World) {
		gs.UpdateOriginalProducer(id, dt)
	}
}

// UpdateOriginalProducer advances one decoded haeuser.cod producer entity.
func (gs *GameState) UpdateOriginalProducer(id ecs.EntityID, dt float64) {
	if gs.IsFieldBackedProducer(id) {
		return
	}
	production, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id)
	if !ok {
		return
	}
	resources, ok := ecs.GetComponent[BuildingResourceComp](gs.World, id)
	if !ok {
		return
	}
	islandResources, islandResourcesID, _ := gs.originalProductionIslandResources(id)

	// Inputs are delivered into resources.Inbox and output collected from
	// resources.Outbox by carts. Only in debug mode do we let island stock cover
	// inputs directly, so production never hard-stalls before transport is wired.
	fallback := gs.DebugInfiniteResources
	if fallback {
		debugReplenishOriginalProduction(production, resources, true)
	}

	canProduce := originalCanProduce(production, resources, islandResources, fallback)
	production.Active = canProduce
	gs.setOriginalProductionAnimation(id, production, canProduce)
	if !canProduce || production.Interval <= 0 {
		production.Elapsed = 0
		gs.syncOriginalProductionAnimationFrame(id, production, resources)
		ecs.SetComponent(gs.World, id, *production)
		ecs.SetComponent(gs.World, id, *resources)
		if islandResources != nil && islandResourcesID != 0 {
			ecs.SetComponent(gs.World, islandResourcesID, *islandResources)
		}
		return
	}

	production.Elapsed += dt
	for production.Elapsed >= production.Interval {
		if fallback {
			debugReplenishOriginalProduction(production, resources, true)
		}
		if !originalCanProduce(production, resources, islandResources, fallback) {
			break
		}
		production.Elapsed -= production.Interval
		consumeOriginalInputs(production, resources, islandResources, fallback)
		consumeOriginalDeposit(production)
		if resources.Outbox == nil {
			resources.Outbox = make(map[string]float64)
		}
		resources.Outbox[production.Produces] += production.ProduceAmount
		if resources.Capacity > 0 && resources.Outbox[production.Produces] > resources.Capacity {
			resources.Outbox[production.Produces] = resources.Capacity
		}
		if production.AnimationMode == AnimationByResourceStock {
			gs.syncOriginalProductionAnimationFrame(id, production, resources)
		}
	}
	if fallback {
		debugReplenishOriginalProduction(production, resources, false)
	}
	production.Active = originalCanProduce(production, resources, islandResources, fallback)
	if !production.Active {
		production.Elapsed = 0
	}
	gs.setOriginalProductionAnimation(id, production, production.Active)
	gs.syncOriginalProductionAnimationFrame(id, production, resources)
	ecs.SetComponent(gs.World, id, *production)
	ecs.SetComponent(gs.World, id, *resources)
	if islandResources != nil && islandResourcesID != 0 {
		ecs.SetComponent(gs.World, islandResourcesID, *islandResources)
	}
}

func (gs *GameState) IsFieldBackedProducer(id ecs.EntityID) bool {
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok {
		return isOriginalFarmProducer(orig)
	}
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		return bc.Type == core.Farm || bc.Type == core.Woodcutter
	}
	return false
}

func (gs *GameState) FieldBackedProducerName(id ecs.EntityID) string {
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		switch bc.Type {
		case core.Farm:
			return core.BuildingDefs[core.Farm].Name
		case core.Woodcutter:
			return core.BuildingDefs[core.Woodcutter].Name
		}
	}
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok {
		switch {
		case gs.producerTargetResource(id) == gs.FieldConfig.TreeResource:
			return core.BuildingDefs[core.Woodcutter].Name
		case isOriginalFarmProducer(orig):
			return core.BuildingDefs[core.Farm].Name
		}
	}
	return "producer"
}

func isOriginalFarmProducer(orig *OriginalBuildingComp) bool {
	return orig != nil && orig.ProductionKind == "Plantation" && orig.RawMaterial != ""
}

func (gs *GameState) IsGrowthTile(id ecs.EntityID) bool {
	if _, ok := ecs.GetComponent[FieldComp](gs.World, id); ok {
		return true
	}
	if gs.isTreeEntity(id) {
		return true
	}
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok && gs.isImportedRawMaterialFieldEntity(id, orig) {
		return true
	}
	return false
}

func (gs *GameState) originalProductionIslandResources(id ecs.EntityID) (*IslandResourceComp, ecs.EntityID, bool) {
	ic, ok := ecs.GetComponent[IslandComp](gs.World, id)
	if !ok {
		return nil, 0, false
	}
	return gs.IslandResources(ic.IslandID)
}

// debugReplenishOriginalProduction tops up a producer's delivered input stock
// and optionally drains its produced output so it can run continuously without
// a working resource-transport chain. Used only when DebugInfiniteResources is
// set.
func debugReplenishOriginalProduction(prod *OriginalProductionComp, res *BuildingResourceComp, clearOutbox bool) {
	if res.Inbox == nil {
		res.Inbox = make(map[string]float64)
	}
	if res.Outbox == nil {
		res.Outbox = make(map[string]float64)
	}
	for ware, amount := range prod.Inputs {
		if amount <= 0 {
			continue
		}
		if res.Inbox[ware] < amount {
			res.Inbox[ware] = amount
		}
	}
	// Keep space free for the next unit so local capacity never blocks output.
	// Resource-stock sprites must preserve their stored stock so the frame can
	// reflect the actual outbox level.
	if clearOutbox && prod.AnimationMode != AnimationByResourceStock && prod.Produces != "" {
		res.Outbox[prod.Produces] = 0
	}
	// Never let a depleted ore deposit stall the debug producer.
	if prod.DepositResource != "" && prod.DepositRemaining < prod.ProduceAmount {
		prod.DepositRemaining = prod.ProduceAmount
	}
}

// originalCanProduce reports whether a producer can run one cycle. Inputs are
// drawn from res.Inbox; when fallback is true (debug mode), island stock may
// also cover an input shortfall.
func originalCanProduce(prod *OriginalProductionComp, res *BuildingResourceComp, islandRes *IslandResourceComp, fallback bool) bool {
	if prod.Produces == "" || prod.ProduceAmount <= 0 {
		return false
	}
	if res.Inbox == nil {
		res.Inbox = make(map[string]float64)
	}
	if res.Outbox == nil {
		res.Outbox = make(map[string]float64)
	}
	// Stop producing once the produced ware's outbox slot is full.
	if res.Capacity > 0 && res.Outbox[prod.Produces] >= res.Capacity {
		return false
	}
	if prod.DepositResource != "" && prod.DepositRemaining < prod.ProduceAmount {
		return false
	}
	// Start/continue as soon as at least one unit of every required input is
	// present (min 1 per good), rather than a full recipe's worth. Consumption
	// is clamped to what's available (see consumeOriginalInputs).
	for ware, amount := range prod.Inputs {
		if amount <= 0 {
			continue
		}
		available := res.Inbox[ware]
		if fallback && islandRes != nil {
			if islandRes.Wares == nil {
				islandRes.Wares = make(map[string]float64)
			}
			available += islandRes.Wares[ware]
		}
		if available < 1 {
			return false
		}
	}
	return true
}

// consumeOriginalInputs draws one cycle's inputs from res.Inbox; when fallback
// is true (debug mode), any shortfall is drawn from island stock.
func consumeOriginalInputs(prod *OriginalProductionComp, res *BuildingResourceComp, islandRes *IslandResourceComp, fallback bool) {
	if res.Inbox == nil {
		res.Inbox = make(map[string]float64)
	}
	if fallback && islandRes != nil && islandRes.Wares == nil {
		islandRes.Wares = make(map[string]float64)
	}
	for ware, amount := range prod.Inputs {
		if amount <= 0 {
			continue
		}
		fromLocal := math.Min(res.Inbox[ware], amount)
		res.Inbox[ware] -= fromLocal
		if res.Inbox[ware] < 0 {
			res.Inbox[ware] = 0
		}
		remaining := amount - fromLocal
		if fallback && islandRes != nil && remaining > 0 {
			islandRes.Wares[ware] -= remaining
			if islandRes.Wares[ware] < 0 {
				islandRes.Wares[ware] = 0
			}
		}
	}
}

func consumeOriginalDeposit(prod *OriginalProductionComp) {
	if prod.DepositResource == "" {
		return
	}
	prod.DepositRemaining -= prod.ProduceAmount
	if prod.DepositRemaining < 0 {
		prod.DepositRemaining = 0
	}
}

func (gs *GameState) setOriginalProductionAnimation(id ecs.EntityID, prod *OriginalProductionComp, active bool) {
	switch prod.AnimationMode {
	case AnimationByResourceStock, AnimationNone:
		gs.World.Remove(id, "game.BuildingAnimationComp")
		return
	case AnimationAlways:
		gs.setBuildingAnimationActive(id, true)
		return
	case AnimationDuringProduction:
		gs.setBuildingAnimationActive(id, active)
	}
}

func (gs *GameState) setBuildingAnimationActive(id ecs.EntityID, active bool) {
	animation, wasActive := ecs.GetComponent[BuildingAnimationComp](gs.World, id)
	if active {
		building, ok := ecs.GetComponent[BuildingComp](gs.World, id)
		if !ok {
			return
		}
		timerID, ok := gs.AnimationTimerForBuilding(building.Type)
		if !ok {
			return
		}
		if wasActive && animation.TimerID == timerID {
			return
		}
		startedTick, _ := gs.AnimationTimerTick(timerID)
		if visual, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok {
			visual.AnimationFrame = 0
			ecs.SetComponent(gs.World, id, *visual)
		}
		gs.World.Set(id, BuildingAnimationComp{TimerID: timerID, StartedTick: startedTick})
		return
	}
	if !wasActive {
		return
	}
	gs.World.Remove(id, "game.BuildingAnimationComp")
	if visual, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok {
		visual.AnimationFrame = 0
		ecs.SetComponent(gs.World, id, *visual)
	}
}

func (gs *GameState) syncOriginalProductionAnimationFrame(id ecs.EntityID, prod *OriginalProductionComp, res *BuildingResourceComp) {
	if prod == nil || res == nil || prod.AnimationMode != AnimationByResourceStock {
		return
	}
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		return
	}

	stock := res.Outbox[prod.Produces]
	if stock < 0 {
		stock = 0
	}
	maxStock := res.Capacity
	if maxStock <= 0 {
		maxStock = float64(prod.AnimationSteps)
	}
	if maxStock <= 0 {
		vis.AnimationFrame = int(math.Round(stock))
		ecs.SetComponent(gs.World, id, *vis)
		return
	}

	steps := prod.AnimationSteps
	if steps <= 0 {
		steps = int(math.Round(maxStock))
	}
	if steps <= 0 {
		vis.AnimationFrame = int(math.Round(stock))
		ecs.SetComponent(gs.World, id, *vis)
		return
	}

	frame := int(math.Round((stock / maxStock) * float64(steps)))
	if frame < 0 {
		frame = 0
	}
	if frame > steps {
		frame = steps
	}
	vis.AnimationFrame = frame
	ecs.SetComponent(gs.World, id, *vis)
}

func (gs *GameState) UpdateFields(dt float64) {
	gs.PrepareFields()
	gs.AdvanceFieldGrowth(dt)
	gs.DispatchFieldWorkers()
	gs.AdvanceFieldWorkers(dt)
}

// PrepareFields normalizes field-backed tiles and refreshes their target index.
func (gs *GameState) PrepareFields() {
	gs.EnsureFieldBackedTiles()
	gs.EnsureFieldTargetIndex()
}

func (gs *GameState) EnsureFieldBackedTiles() {
	if gs.fieldBackedTilesNormalized {
		return
	}
	gs.RebuildIslandOwnership()
	gs.ensureImportedFieldBackedTiles()
	gs.fieldBackedTilesNormalized = true
	gs.growingFieldsInitialized = false
	gs.InvalidateFieldTargets()
}

func (gs *GameState) InvalidateFieldTargets() {
	gs.fieldTargetIndexDirty = true
}

func (gs *GameState) removeFieldTarget(fieldID ecs.EntityID) {
	if gs.fieldTargetIndexDirty {
		return
	}
	scope, ok := gs.entityIslandScope(fieldID)
	if !ok {
		return
	}
	for _, producerID := range ecs.Query1In[FieldTargetComp](scope) {
		targets, ok := ecs.GetComponent[FieldTargetComp](gs.World, producerID)
		if !ok {
			continue
		}
		for i, targetID := range targets.FieldIDs {
			if targetID != fieldID {
				continue
			}
			targets.FieldIDs = append(targets.FieldIDs[:i], targets.FieldIDs[i+1:]...)
			ecs.SetComponent(gs.World, producerID, *targets)
			break
		}
	}
}

func (gs *GameState) EnsureFieldTargetIndex() {
	if !gs.fieldTargetIndexDirty {
		return
	}
	gs.RebuildFieldTargetIndex()
}

func (gs *GameState) RebuildFieldTargetIndex() {
	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		producers := ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](scope)
		fields := ecs.Query2In[FieldComp, PositionComp](scope)
		for _, producerID := range producers {
			if !gs.IsFieldBackedProducer(producerID) {
				continue
			}
			targets := FieldTargetComp{}
			for _, fieldID := range fields {
				if gs.CanProducerHarvestField(producerID, fieldID) {
					targets.FieldIDs = append(targets.FieldIDs, fieldID)
				}
			}
			gs.World.Set(producerID, targets)
		}
	}
	gs.fieldTargetIndexDirty = false
}

func (gs *GameState) ensureImportedFieldBackedTiles() {
	for _, islandID := range gs.islandScopeIDs() {
		for _, id := range ecs.Query2In[PositionComp, BuildingComp](gs.IslandScope(islandID)) {
			if _, hasField := ecs.GetComponent[FieldComp](gs.World, id); hasField {
				continue
			}
			pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
			if !ok {
				continue
			}
			orig, hasOriginal := ecs.GetComponent[OriginalBuildingComp](gs.World, id)
			if hasOriginal && gs.isLegacyTreeEntity(id) {
				producerID := gs.nearestFieldBackedProducerForResource(gs.FieldConfig.TreeResource, pos.X, pos.Y)
				if producerID == 0 {
					continue
				}
				gs.attachReadyTreeField(id, producerID)
				continue
			}
			if hasOriginal && gs.isImportedRawMaterialFieldEntity(id, orig) {
				resource := originalBuildingResource(orig)
				if resource == "" {
					continue
				}
				maxStage := gs.importedFieldMaxStage(orig)
				stage := gs.importedFieldStage(id, maxStage)
				state := FieldInitial
				if stage > 0 {
					state = FieldGrowing
				}
				if stage >= maxStage || orig.ProductionKind == "RawMaterial" {
					stage = maxStage
					state = FieldReady
				}
				growthDuration := gs.importedFieldGrowthDuration(id)
				farmID := gs.nearestFieldBackedProducerForResource(resource, pos.X, pos.Y)
				gs.World.Set(id, FieldComp{
					FarmID:          farmID,
					Resource:        resource,
					State:           state,
					Stage:           stage,
					MaxStage:        maxStage,
					GrowthDuration:  growthDuration,
					HarvestDuration: gs.FieldConfig.HarvestDuration,
					SourceCODID:     orig.CODID,
				})
				if state == FieldReady {
					gs.enqueueReadyField(farmID, id)
				}
				continue
			}
			if gs.isTreeEntity(id) {
				producerID := gs.nearestFieldBackedProducerForResource(gs.FieldConfig.TreeResource, pos.X, pos.Y)
				if producerID == 0 {
					continue
				}
				gs.attachReadyTreeField(id, producerID)
				continue
			}
		}
	}
	gs.ensureForestTileTreeFields()
}

func (gs *GameState) ensureForestTileTreeFields() {
	if gs.Map == nil {
		return
	}
	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		for _, woodcutterID := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](scope) {
			if gs.FieldBackedProducerName(woodcutterID) != core.BuildingDefs[core.Woodcutter].Name {
				continue
			}
			br, ok := ecs.GetComponent[BuildRangeComp](gs.World, woodcutterID)
			if !ok || br.Range <= 0 {
				continue
			}
			circle, ok := buildRangeCircle(*br)
			if !ok {
				continue
			}
			bounds := circle.TileBounds()
			minX, maxX := bounds.MinX, bounds.MaxX
			minY, maxY := bounds.MinY, bounds.MaxY
			if minX < 0 {
				minX = 0
			}
			if minY < 0 {
				minY = 0
			}
			if maxX >= gs.Map.Width {
				maxX = gs.Map.Width - 1
			}
			if maxY >= gs.Map.Height {
				maxY = gs.Map.Height - 1
			}
			for y := minY; y <= maxY; y++ {
				for x := minX; x <= maxX; x++ {
					if gs.IslandIDAtTile(x, y) != islandID ||
						gs.Map.GetTile(x, y) != mapgen.TileForest ||
						!gs.tileWithinProducerRange(woodcutterID, x, y) {
						continue
					}
					if existingID := gs.fieldOrForestTileEntityAt(x, y); existingID != 0 {
						if _, hasField := ecs.GetComponent[FieldComp](gs.World, existingID); !hasField {
							gs.attachReadyTreeField(existingID, woodcutterID)
						}
						continue
					}
					if gs.buildingAt(x, y) != 0 {
						continue
					}
					treeID := gs.World.Spawn(
						PositionComp{X: x, Y: y},
						BuildingComp{Type: core.Tree, Width: 1, Height: 1, Built: true},
						BuildingVisualComp{AnimationFrame: 0},
						IslandComp{IslandID: islandID},
					)
					gs.indexBuildingOccupancy(treeID)
					gs.attachReadyTreeField(treeID, woodcutterID)
				}
			}
		}
	}
}

func (gs *GameState) fieldOrForestTileEntityAt(x, y int) ecs.EntityID {
	islandID := gs.IslandIDAtTile(x, y)
	if islandID <= 0 {
		return 0
	}
	for _, id := range ecs.Query2In[PositionComp, BuildingComp](gs.IslandScope(islandID)) {
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
		if !ok || !buildingFootprint(*pos, *bc).Contains(mapgen.TileCoord{X: x, Y: y}) {
			continue
		}
		if _, hasField := ecs.GetComponent[FieldComp](gs.World, id); hasField || gs.isTreeEntity(id) {
			return id
		}
		if _, hasOriginal := ecs.GetComponent[OriginalBuildingComp](gs.World, id); hasOriginal && !gs.IsFieldBackedProducer(id) && bc.Width == 1 && bc.Height == 1 {
			return id
		}
	}
	return 0
}

func (gs *GameState) importedFieldStage(id ecs.EntityID, maxStage int) int {
	stage := 0
	if vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok {
		stage = vis.AnimationFrame
	}
	if stage < 0 {
		return 0
	}
	if stage > maxStage {
		return maxStage
	}
	return stage
}

func (gs *GameState) importedFieldMaxStage(orig *OriginalBuildingComp) int {
	// AnimationSteps is the COD AnimationAmount, i.e. the number of growth
	// frames (e.g. 5 for a crop with frames 0..4). MaxStage is the last frame
	// index, so a ready field renders the final mature frame rather than
	// wrapping back to the bare initial frame (Stage % frameCount).
	if orig != nil && orig.AnimationSteps > 1 {
		return orig.AnimationSteps - 1
	}
	return gs.FieldConfig.MaxStage
}

func (gs *GameState) importedFieldGrowthDuration(id ecs.EntityID) float64 {
	if original, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok && original.GrowthDuration > 0 {
		return original.GrowthDuration
	}
	if building, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		if def, ok := core.BuildingDefs[building.Type]; ok && def.GrowthDuration > 0 {
			return def.GrowthDuration
		}
	}
	return gs.FieldConfig.GrowthDuration
}

func (gs *GameState) importedFieldResource(orig *OriginalBuildingComp) string {
	if orig != nil {
		if orig.RawMaterial != "" {
			return orig.RawMaterial
		}
		if orig.Produces != "" {
			return orig.Produces
		}
	}
	return gs.FieldConfig.Resource
}

func (gs *GameState) isImportedRawMaterialFieldEntity(id ecs.EntityID, orig *OriginalBuildingComp) bool {
	if orig == nil || gs.IsFieldBackedProducer(id) {
		return false
	}
	switch orig.ProductionKind {
	case "RawMaterial", "RawGrowth":
	default:
		return false
	}
	if orig.CODID == gs.FieldConfig.FieldCODID {
		return true
	}
	return originalBuildingResource(orig) != ""
}

func (gs *GameState) nearestFieldBackedProducerForResource(resource string, x, y int) ecs.EntityID {
	if resource == "" {
		return 0
	}
	islandID := gs.IslandIDAtTile(x, y)
	if islandID <= 0 {
		return 0
	}
	var best ecs.EntityID
	bestDist := math.MaxFloat64
	for _, id := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](gs.IslandScope(islandID)) {
		if !gs.IsFieldBackedProducer(id) || !gs.tileWithinProducerRange(id, x, y) || gs.producerTargetResource(id) != resource {
			continue
		}
		br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
		if !ok {
			continue
		}
		circle, ok := buildRangeCircle(*br)
		if !ok {
			continue
		}
		dist := circle.DistanceSquared(buildingradius.Point{X: float64(x), Y: float64(y)})
		if dist < bestDist {
			bestDist = dist
			best = id
		}
	}
	return best
}

func (gs *GameState) farmProducerMatchesResource(id ecs.EntityID, resource string) bool {
	return resource != "" && gs.producerTargetResource(id) == resource
}

func (gs *GameState) producerTargetResource(id ecs.EntityID) string {
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok && orig.RawMaterial != "" {
		return orig.RawMaterial
	}
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		switch bc.Type {
		case core.Farm:
			return gs.FieldConfig.Resource
		case core.Woodcutter:
			return gs.FieldConfig.TreeResource
		}
	}
	return ""
}

func (gs *GameState) producerOutputResource(id ecs.EntityID) string {
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok && orig.Produces != "" {
		return orig.Produces
	}
	if prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id); ok && prod.Produces != "" {
		return prod.Produces
	}
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		switch bc.Type {
		case core.Farm:
			if gs.FieldConfig.ResourceOutput != "" {
				return gs.FieldConfig.ResourceOutput
			}
			return gs.FieldConfig.Resource
		case core.Woodcutter:
			if gs.FieldConfig.TreeOutput != "" {
				return gs.FieldConfig.TreeOutput
			}
			return gs.FieldConfig.TreeResource
		}
	}
	return gs.producerTargetResource(id)
}

// AdvanceFieldGrowth advances the growth phase for active fields.
func (gs *GameState) AdvanceFieldGrowth(dt float64) {
	gs.ensureGrowingFieldIndex()
	active := gs.growingFields[:0]
	for _, id := range gs.growingFields {
		field, ok := ecs.GetComponent[FieldComp](gs.World, id)
		if !ok || field.Harvesting || field.Stage >= field.MaxStage {
			continue
		}
		if field.GrowthDuration <= 0 {
			field.GrowthDuration = 1
		}
		field.State = FieldGrowing
		field.GrowthElapsed += dt
		for field.GrowthElapsed >= field.GrowthDuration && field.Stage < field.MaxStage {
			field.GrowthElapsed -= field.GrowthDuration
			field.Stage++
		}
		if field.Stage >= field.MaxStage {
			field.Stage = field.MaxStage
			field.State = FieldReady
			field.GrowthElapsed = 0
			gs.enqueueReadyField(field.FarmID, id)
		} else {
			active = append(active, id)
		}
		gs.setFieldAnimationFrame(id, field.Stage)
		ecs.SetComponent(gs.World, id, *field)
	}
	gs.growingFields = active
}

func (gs *GameState) ensureGrowingFieldIndex() {
	if gs.growingFieldsInitialized {
		return
	}
	gs.growingFields = gs.growingFields[:0]
	for _, islandID := range gs.islandScopeIDs() {
		for _, id := range ecs.Query2UnsortedIn[FieldComp, BuildingVisualComp](gs.IslandScope(islandID)) {
			field, ok := ecs.GetComponent[FieldComp](gs.World, id)
			if ok && !field.Harvesting && field.Stage < field.MaxStage {
				gs.growingFields = append(gs.growingFields, id)
			}
		}
	}
	gs.growingFieldsInitialized = true
}

func (gs *GameState) trackGrowingField(id ecs.EntityID) {
	if gs.growingFieldsInitialized && id != 0 {
		gs.growingFields = append(gs.growingFields, id)
	}
}

// enqueueReadyField appends a freshly-ready field/forest tile to its producer's
// ready queue (if not already present). The worker dispatcher pops from the
// front, so tiles are serviced in the order they ripen and every ready tile
// gets a turn before any is revisited.
func (gs *GameState) enqueueReadyField(producerID, fieldID ecs.EntityID) {
	if producerID == 0 || fieldID == 0 || !gs.entitiesShareIsland(producerID, fieldID) {
		return
	}
	queue, ok := ecs.GetComponent[ProducerReadyQueueComp](gs.World, producerID)
	if !ok {
		queue = &ProducerReadyQueueComp{}
	}
	for _, existing := range queue.FieldIDs {
		if existing == fieldID {
			return
		}
	}
	queue.FieldIDs = append(queue.FieldIDs, fieldID)
	ecs.SetComponent(gs.World, producerID, *queue)
}

// DispatchFieldWorkers assigns idle field-backed producers their next ready tile.
func (gs *GameState) DispatchFieldWorkers() {
	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		busy := make(map[ecs.EntityID]bool)
		for _, wid := range ecs.Query1In[FieldWorkerComp](scope) {
			worker, ok := ecs.GetComponent[FieldWorkerComp](gs.World, wid)
			if ok && scope.Contains(worker.FarmID) {
				busy[worker.FarmID] = true
			}
		}
		for _, producerID := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](scope) {
			if busy[producerID] || !gs.IsFieldBackedProducer(producerID) {
				continue
			}
			fieldID := gs.readyFieldForProducer(producerID)
			if fieldID == 0 || !scope.Contains(fieldID) {
				continue
			}
			startX, startY, ok := gs.buildingCenterScreen(producerID)
			if !ok {
				continue
			}
			wid := gs.World.Spawn(
				WorldPosComp{X: startX, Y: startY},
				FieldWorkerComp{FarmID: producerID, FieldID: fieldID, State: FieldWorkerGoingToField, Speed: 48},
				IslandComp{IslandID: islandID},
			)
			field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
			if !ok {
				gs.World.Despawn(wid)
				continue
			}
			field.Harvesting = true
			field.WorkerID = wid
			ecs.SetComponent(gs.World, fieldID, *field)
			busy[producerID] = true
		}
	}
}

func (gs *GameState) readyFieldForProducer(producerID ecs.EntityID) ecs.EntityID {
	// Prefer the ready queue: it holds ripe tiles in the order they became
	// ready, so the worker rotates fairly across all of them instead of always
	// picking the lowest-sorted target. Pop stale/harvested entries as we go.
	if queue, ok := ecs.GetComponent[ProducerReadyQueueComp](gs.World, producerID); ok && len(queue.FieldIDs) > 0 {
		popped := 0
		var chosen ecs.EntityID
		for _, fieldID := range queue.FieldIDs {
			popped++
			field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
			if !ok || field.State != FieldReady || field.Harvesting || !gs.canProducerHarvestField(producerID, fieldID, field) {
				continue // drop: no longer a valid ready target
			}
			chosen = fieldID
			break
		}
		queue.FieldIDs = queue.FieldIDs[popped:]
		ecs.SetComponent(gs.World, producerID, *queue)
		if chosen != 0 {
			return chosen
		}
	}

	// Fallback scan for tiles that were ready before a queue existed (e.g. a
	// loaded savegame, or trees attached ready without going through growth).
	targets, ok := ecs.GetComponent[FieldTargetComp](gs.World, producerID)
	if !ok {
		return 0
	}
	for _, fieldID := range targets.FieldIDs {
		field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
		if !ok || field.State != FieldReady || field.Harvesting {
			continue
		}
		if !gs.canProducerHarvestField(producerID, fieldID, field) {
			continue
		}
		return fieldID
	}
	return 0
}

func (gs *GameState) CanProducerHarvestField(producerID, fieldID ecs.EntityID) bool {
	field, ok := ecs.GetComponent[FieldComp](gs.World, fieldID)
	if !ok {
		return false
	}
	return gs.canProducerHarvestField(producerID, fieldID, field)
}

func (gs *GameState) FieldTargetsForProducer(producerID ecs.EntityID) []ecs.EntityID {
	gs.EnsureFieldBackedTiles()
	gs.EnsureFieldTargetIndex()
	targets, ok := ecs.GetComponent[FieldTargetComp](gs.World, producerID)
	if !ok || len(targets.FieldIDs) == 0 {
		return nil
	}
	out := make([]ecs.EntityID, len(targets.FieldIDs))
	copy(out, targets.FieldIDs)
	return out
}

func (gs *GameState) canProducerHarvestField(producerID, fieldID ecs.EntityID, field *FieldComp) bool {
	if field == nil ||
		!gs.entitiesShareIsland(producerID, fieldID) ||
		!gs.IsFieldBackedProducer(producerID) ||
		!gs.fieldWithinFarmRange(producerID, fieldID) {
		return false
	}
	return gs.farmProducerMatchesResource(producerID, field.Resource)
}

func (gs *GameState) ensureReadyTreesForIdleWoodcutters(scope ecs.Scope, busy map[ecs.EntityID]bool) {
	for _, woodcutterID := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](scope) {
		if busy[woodcutterID] || gs.FieldBackedProducerName(woodcutterID) != core.BuildingDefs[core.Woodcutter].Name {
			continue
		}
		treeID := gs.readyTreeInProducerRange(woodcutterID)
		if treeID == 0 {
			continue
		}
		if _, ok := ecs.GetComponent[FieldComp](gs.World, treeID); ok {
			continue
		}
		gs.attachReadyTreeField(treeID, woodcutterID)
	}
}

func (gs *GameState) readyTreeInProducerRange(producerID ecs.EntityID) ecs.EntityID {
	scope, ok := gs.entityIslandScope(producerID)
	if !ok {
		return 0
	}
	for _, id := range ecs.Query2In[PositionComp, BuildingComp](scope) {
		if _, hasField := ecs.GetComponent[FieldComp](gs.World, id); hasField {
			continue
		}
		pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok || !gs.isTreeEntity(id) || !gs.tileWithinProducerRange(producerID, pos.X, pos.Y) {
			continue
		}
		return id
	}
	return 0
}

func (gs *GameState) attachReadyTreeField(treeID, woodcutterID ecs.EntityID) {
	if _, ok := ecs.GetComponent[BuildingVisualComp](gs.World, treeID); !ok {
		gs.World.Set(treeID, BuildingVisualComp{AnimationFrame: 0})
	}
	maxStage := gs.FieldConfig.TreeMaxStage
	growthDuration := gs.FieldConfig.TreeGrowthDuration
	if original, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, treeID); ok {
		if original.AnimationSteps > 1 {
			maxStage = original.AnimationSteps - 1
		}
		if original.GrowthDuration > 0 {
			growthDuration = original.GrowthDuration
		}
	}
	gs.World.Set(treeID, FieldComp{
		FarmID:          woodcutterID,
		Resource:        gs.producerTargetResource(woodcutterID),
		State:           FieldReady,
		Stage:           maxStage,
		MaxStage:        maxStage,
		GrowthDuration:  growthDuration,
		HarvestDuration: gs.FieldConfig.HarvestDuration,
	})
	gs.enqueueReadyField(woodcutterID, treeID)
}

func (gs *GameState) isTreeEntity(id ecs.EntityID) bool {
	if bc, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok && bc.Type == core.Tree {
		return true
	}
	return gs.isLegacyTreeEntity(id)
}

func (gs *GameState) isLegacyTreeEntity(id ecs.EntityID) bool {
	if orig, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok {
		switch strings.ToLower(orig.Kind) {
		case "forrest", "forest", "wald":
			resource := originalBuildingResource(orig)
			if resource == "" {
				return true
			}
			// A stamped crop resource (Grain, Cotton, …) is farmland, not wood.
			return resource == gs.FieldConfig.TreeResource || resource == "Tree" || resource == "Wood"
		}
	}
	return false
}

func originalBuildingResource(orig *OriginalBuildingComp) string {
	if orig == nil {
		return ""
	}
	if orig.RawMaterial != "" {
		return orig.RawMaterial
	}
	return orig.Produces
}

func (gs *GameState) nearestFieldBackedProducerForTile(name string, x, y int) ecs.EntityID {
	islandID := gs.IslandIDAtTile(x, y)
	if islandID <= 0 {
		return 0
	}
	var best ecs.EntityID
	bestDist := math.MaxFloat64
	for _, id := range ecs.Query3In[PositionComp, BuildingComp, BuildRangeComp](gs.IslandScope(islandID)) {
		if !gs.IsFieldBackedProducer(id) || gs.FieldBackedProducerName(id) != name || !gs.tileWithinProducerRange(id, x, y) {
			continue
		}
		br, ok := ecs.GetComponent[BuildRangeComp](gs.World, id)
		if !ok {
			continue
		}
		circle, ok := buildRangeCircle(*br)
		if !ok {
			continue
		}
		dist := circle.DistanceSquared(buildingradius.Point{X: float64(x), Y: float64(y)})
		if dist < bestDist {
			bestDist = dist
			best = id
		}
	}
	return best
}

// AdvanceFieldWorkers advances worker travel, harvesting, and return phases.
func (gs *GameState) AdvanceFieldWorkers(dt float64) {
	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		for _, wid := range ecs.Query2In[FieldWorkerComp, WorldPosComp](scope) {
			worker, ok := ecs.GetComponent[FieldWorkerComp](gs.World, wid)
			if !ok || !scope.Contains(worker.FarmID) || !scope.Contains(worker.FieldID) {
				gs.World.Despawn(wid)
				continue
			}
			wp, ok := ecs.GetComponent[WorldPosComp](gs.World, wid)
			if !ok {
				continue
			}
			switch worker.State {
			case FieldWorkerGoingToField:
				tx, ty, ok := gs.buildingCenterScreen(worker.FieldID)
				if !ok {
					gs.World.Despawn(wid)
					continue
				}
				if moveWorldPosToward(wp, tx, ty, worker.Speed*dt) {
					worker.State = FieldWorkerHarvesting
				}
			case FieldWorkerHarvesting:
				field, ok := ecs.GetComponent[FieldComp](gs.World, worker.FieldID)
				if !ok {
					worker.State = FieldWorkerReturning
					break
				}
				field.State = FieldHarvesting
				field.HarvestElapsed += dt
				if field.HarvestDuration <= 0 {
					field.HarvestDuration = 1
				}
				if field.HarvestElapsed >= field.HarvestDuration {
					worker.CarryingResource = gs.producerOutputResource(worker.FarmID)
					worker.Amount = 1
					field.State = FieldInitial
					field.Stage = 0
					field.GrowthElapsed = 0
					field.HarvestElapsed = 0
					field.Harvesting = false
					field.WorkerID = 0
					gs.trackGrowingField(worker.FieldID)
					gs.setFieldAnimationFrame(worker.FieldID, 0)
					worker.State = FieldWorkerReturning
				}
				ecs.SetComponent(gs.World, worker.FieldID, *field)
			case FieldWorkerReturning:
				tx, ty, ok := gs.buildingCenterScreen(worker.FarmID)
				if !ok || moveWorldPosToward(wp, tx, ty, worker.Speed*dt) {
					gs.depositFieldWorkerResource(worker)
					gs.World.Despawn(wid)
					continue
				}
			}
			ecs.SetComponent(gs.World, wid, *wp)
			ecs.SetComponent(gs.World, wid, *worker)
		}
	}
}

func (gs *GameState) depositFieldWorkerResource(worker *FieldWorkerComp) {
	if worker == nil || worker.CarryingResource == "" || worker.Amount <= 0 {
		return
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, worker.FarmID)
	if !ok {
		return
	}
	if res.Outbox == nil {
		res.Outbox = make(map[string]float64)
	}
	res.Outbox[worker.CarryingResource] += worker.Amount
	if res.Capacity > 0 && res.Outbox[worker.CarryingResource] > res.Capacity {
		res.Outbox[worker.CarryingResource] = res.Capacity
	}
	ecs.SetComponent(gs.World, worker.FarmID, *res)
	if production, ok := ecs.GetComponent[OriginalProductionComp](gs.World, worker.FarmID); ok {
		gs.syncOriginalProductionAnimationFrame(worker.FarmID, production, res)
	}
}

func (gs *GameState) setFieldAnimationFrame(id ecs.EntityID, frame int) {
	vis, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id)
	if !ok {
		return
	}
	vis.AnimationFrame = frame
	ecs.SetComponent(gs.World, id, *vis)
}

func (gs *GameState) fieldWithinFarmRange(farmID, fieldID ecs.EntityID) bool {
	pos, ok := ecs.GetComponent[PositionComp](gs.World, fieldID)
	if !ok {
		return false
	}
	return gs.tileWithinProducerRange(farmID, pos.X, pos.Y)
}

func (gs *GameState) ProducerTileInRange(producerID ecs.EntityID, x, y int) bool {
	return gs.tileWithinProducerRange(producerID, x, y)
}

func (gs *GameState) tileWithinProducerRange(producerID ecs.EntityID, x, y int) bool {
	coverage, ok := gs.entityBuildRangeCoverage(producerID)
	return ok && coverage.ContainsTile(float64(x), float64(y))
}

func (gs *GameState) buildingCenterScreen(id ecs.EntityID) (float64, float64, bool) {
	pos, ok := ecs.GetComponent[PositionComp](gs.World, id)
	if !ok {
		return 0, 0, false
	}
	bc, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok {
		return 0, 0, false
	}
	center := footprint.Rect{X: pos.X, Y: pos.Y, Width: bc.Width, Height: bc.Height}.Center()
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	x, y := projection.Project(center.X, center.Y, gs.Rotation)
	return x, y, true
}

func moveWorldPosToward(pos *WorldPosComp, tx, ty, step float64) bool {
	next, arrived := movement.AdvanceToward(
		movement.Point{X: pos.X, Y: pos.Y},
		movement.Point{X: tx, Y: ty},
		step,
	)
	pos.X, pos.Y = next.X, next.Y
	return arrived
}

// cartMaxLoad is the maximum tonnage a single cart carries in one run. Each
// cart hauls one ware type (tracked via Carrying/CarryingWare) up to this cap.
const cartMaxLoad = 10.0

// PrepareCartUpdates creates or removes producer-owned collectors before cart
// iteration. Call it before querying CartComp entities for an update tick.
func (gs *GameState) PrepareCartUpdates() {
	if gs.producerCollectorsDirty {
		gs.ensureProducerCollectors()
	}
}

// UpdateCart advances one cart and reports its active target, when any. The
// caller owns query ordering and adds reported targets to claimedTargets before
// advancing the next cart.
func (gs *GameState) UpdateCart(id ecs.EntityID, dt float64, claimedTargets map[ecs.EntityID]bool) (ecs.EntityID, bool) {
	cart, ok := ecs.GetComponent[CartComp](gs.World, id)
	if !ok {
		return 0, false
	}

	if cart.Kind == CartProducerCollector {
		gs.updateProducerCollectorWithClaims(id, cart, dt, claimedTargets)
	} else {
		switch cart.State {
		case CartIdle:
			// Prefer delivering a needed input to a starved, road-connected
			// producer; otherwise collect finished goods.
			if !gs.cartFindDeliveryWithClaims(cart, claimedTargets) {
				gs.cartFindProducerWithClaims(cart, claimedTargets)
			}
		case CartGoingToProducer:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				gs.cartPickupGoods(cart)
			}
		case CartReturning:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				gs.cartDepositGoods(cart)
			}
		case CartDeliveringToProducer:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				gs.cartDeliverToProducer(cart)
			}
		case CartReturningEmpty:
			gs.cartMoveAlongPath(id, cart, dt)
			if cart.PathIdx >= len(cart.Path) {
				cart.Path = nil
				cart.PathIdx = 0
				cart.Progress = 0
				cart.State = CartIdle
			}
		}
	}

	ecs.SetComponent(gs.World, id, *cart)
	if cart.State != CartIdle && cart.TargetID != 0 {
		return cart.TargetID, true
	}
	return 0, false
}

// UpdateCarts moves carts along roads between producers and their home buildings.
// It remains as a compatibility entry point; logistics.System owns this
// orchestration in the application update pipeline.
func (gs *GameState) UpdateCarts(dt float64) {
	gs.PrepareCartUpdates()

	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		ids := ecs.Query1In[CartComp](scope)
		if len(ids) == 0 {
			delete(gs.cartDispatchCursor, islandID)
			continue
		}
		start := gs.cartDispatchCursor[islandID] % len(ids)
		claimed := gs.claimedCartTargetsInScope(scope, 0)
		nextCursor := start
		assigned := false
		for offset := range ids {
			index := (start + offset) % len(ids)
			id := ids[index]
			before, _ := ecs.GetComponent[CartComp](gs.World, id)
			wasIdle := before != nil && before.State == CartIdle
			if targetID, active := gs.UpdateCart(id, dt, claimed); active {
				claimed[targetID] = true
				if wasIdle {
					assigned = true
					nextCursor = (index + 1) % len(ids)
				}
			}
		}
		if assigned {
			gs.cartDispatchCursor[islandID] = nextCursor
		}
	}
}

// claimedCartTargets returns the set of building entities already targeted by a
// non-idle cart other than excludeID. Used so two carts never head to the same
// building for the same job.
func (gs *GameState) claimedCartTargets(excludeID ecs.EntityID) map[ecs.EntityID]bool {
	scope, ok := gs.entityIslandScope(excludeID)
	if !ok {
		return make(map[ecs.EntityID]bool)
	}
	return gs.claimedCartTargetsInScope(scope, excludeID)
}

func (gs *GameState) claimedCartTargetsInScope(scope ecs.Scope, excludeID ecs.EntityID) map[ecs.EntityID]bool {
	claimed := make(map[ecs.EntityID]bool)
	for _, id := range ecs.Query1In[CartComp](scope) {
		if id == excludeID {
			continue
		}
		other, ok := ecs.GetComponent[CartComp](gs.World, id)
		if !ok || other.State == CartIdle || other.TargetID == 0 {
			continue
		}
		claimed[other.TargetID] = true
	}
	return claimed
}

// cartFindProducer searches for a road-connected producer with collectable
// output and routes the cart to it via the shortest road path between the two
// buildings' footprints.
func (gs *GameState) cartFindProducer(cartID ecs.EntityID, cart *CartComp) {
	gs.cartFindProducerWithClaims(cart, gs.claimedCartTargets(cartID))
}

func (gs *GameState) cartFindProducerWithClaims(cart *CartComp, claimed map[ecs.EntityID]bool) {
	if !gs.IsBuildingRoadConnected(cart.OwnerID) {
		return
	}
	scope, ok := gs.entityIslandScope(cart.OwnerID)
	if !ok {
		return
	}

	gs.assignNextCartServiceTarget(scope, gs.cartCollectionTargets(scope), func(pid ecs.EntityID) bool {
		if claimed[pid] || !gs.hubReaches(cart.OwnerID, pid) {
			return false
		}

		ware := ""
		if prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, pid); ok {
			if res, exists := ecs.GetComponent[BuildingResourceComp](gs.World, pid); exists && res.Outbox[prod.Produces] >= 1.0 {
				ware = prod.Produces
			}
		}
		if ware == "" && gs.IsFieldBackedProducer(pid) {
			if res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, pid); ok {
				fieldWare, amount := fieldBackedOutboxWare(res)
				if amount >= 1.0 {
					ware = fieldWare
				}
			}
		}
		if ware == "" {
			if producer, ok := ecs.GetComponent[ProducerComp](gs.World, pid); ok && producer.Stock >= 1.0 {
				ware = core.WareNames[producer.Produces]
			}
		}
		if ware == "" || gs.cartDepositSpace(cart.OwnerID, ware) < 1.0 {
			return false
		}

		path := gs.FindRoadPathBetweenBuildings(cart.OwnerID, pid)
		if path == nil {
			return false
		}
		cart.State = CartGoingToProducer
		cart.TargetID = pid
		cart.Path = path
		cart.PathIdx = 0
		cart.Progress = 0
		return true
	})
}

// cartCollectionTargets returns every kind of producer a hub cart can collect
// from as one sorted, de-duplicated queue. Keeping the representations in one
// queue prevents original, field-backed, or legacy producers from starving the
// other kinds merely because their component query ran first.
func (gs *GameState) cartCollectionTargets(scope ecs.Scope) []ecs.EntityID {
	targets := make(map[ecs.EntityID]struct{})
	for _, id := range ecs.Query3UnsortedIn[OriginalProductionComp, BuildingResourceComp, PositionComp](scope) {
		targets[id] = struct{}{}
	}
	for _, id := range ecs.Query2UnsortedIn[BuildingResourceComp, PositionComp](scope) {
		if gs.IsFieldBackedProducer(id) {
			targets[id] = struct{}{}
		}
	}
	for _, id := range ecs.Query2UnsortedIn[ProducerComp, PositionComp](scope) {
		targets[id] = struct{}{}
	}

	ids := make([]ecs.EntityID, 0, len(targets))
	for id := range targets {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// assignNextCartServiceTarget walks a sorted target list starting immediately
// after the building chosen by the previous dispatch. The cursor is shared by
// all hub carts, while claimed targets remain excluded by the assignment
// callback, so a busy building cannot monopolize successive trips.
func (gs *GameState) assignNextCartServiceTarget(scope ecs.Scope, ids []ecs.EntityID, assign func(ecs.EntityID) bool) bool {
	if len(ids) == 0 {
		return false
	}
	islandID := scope.ID().Value
	lastTarget := gs.lastCartServiceTarget[islandID]
	start := sort.Search(len(ids), func(i int) bool {
		return ids[i] > lastTarget
	})
	if start == len(ids) {
		start = 0
	}
	for offset := range ids {
		id := ids[(start+offset)%len(ids)]
		if assign(id) {
			gs.lastCartServiceTarget[islandID] = id
			return true
		}
	}
	return false
}

// cartFindDelivery looks for a road-connected producer whose Inbox is short of
// a required input the island can supply, loads up to cartMaxLoad of one ware
// from island stock, and dispatches the cart to deliver it. Returns true when
// a delivery job was assigned.
func (gs *GameState) cartFindDelivery(cartID ecs.EntityID, cart *CartComp) bool {
	return gs.cartFindDeliveryWithClaims(cart, gs.claimedCartTargets(cartID))
}

func (gs *GameState) cartFindDeliveryWithClaims(cart *CartComp, claimed map[ecs.EntityID]bool) bool {
	if !gs.IsBuildingRoadConnected(cart.OwnerID) {
		return false
	}
	ownerIsland, ok := ecs.GetComponent[IslandComp](gs.World, cart.OwnerID)
	if !ok {
		return false
	}
	scope := gs.IslandScope(ownerIsland.IslandID)
	islandRes, _, ok := gs.IslandResources(ownerIsland.IslandID)
	if !ok {
		return false
	}

	prodIDs := ecs.Query3In[OriginalProductionComp, BuildingResourceComp, PositionComp](scope)
	return gs.assignNextCartServiceTarget(scope, prodIDs, func(pid ecs.EntityID) bool {
		if claimed[pid] || !gs.hubReaches(cart.OwnerID, pid) {
			return false
		}
		prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, pid)
		if !ok || len(prod.Inputs) == 0 {
			return false
		}
		res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, pid)
		if !ok {
			return false
		}
		ware, amount := gs.cartDeliveryNeed(prod, res, islandRes)
		if ware == "" || amount <= 0 {
			return false
		}
		path := gs.FindRoadPathBetweenBuildings(cart.OwnerID, pid)
		if path == nil {
			return false
		}
		// Reserve the load from island stock now so a second cart can't claim
		// the same units before it's deposited.
		loaded := gs.RemoveIslandWareName(ownerIsland.IslandID, ware, amount)
		if loaded <= 0 {
			return false
		}
		cart.State = CartDeliveringToProducer
		cart.TargetID = pid
		cart.DeliverWare = ware
		cart.DeliverAmount = loaded
		cart.Path = path
		cart.PathIdx = 0
		cart.Progress = 0
		return true
	})
}

// cartDeliveryNeed returns one input ware the producer is short of (Inbox below
// one production cycle's requirement) that island stock can supply, plus the
// amount to deliver (capped at cartMaxLoad and available island stock).
func (gs *GameState) cartDeliveryNeed(prod *OriginalProductionComp, res *BuildingResourceComp, islandRes *IslandResourceComp) (string, float64) {
	if res.Inbox == nil {
		res.Inbox = make(map[string]float64)
	}
	if islandRes.Wares == nil {
		islandRes.Wares = make(map[string]float64)
	}
	for ware, need := range prod.Inputs {
		if need <= 0 {
			continue
		}
		// Target a small buffer (one cycle) in the Inbox; deliver only when it
		// has dropped below that and the producer has room to accept more.
		have := res.Inbox[ware]
		if have >= need {
			continue
		}
		available := islandRes.Wares[ware]
		if available <= 0 {
			continue
		}
		// Cap the delivery so the Inbox never exceeds the building capacity.
		want := cartMaxLoad
		if res.Capacity > 0 {
			room := res.Capacity - have
			if room < want {
				want = room
			}
		}
		if want > available {
			want = available
		}
		if want <= 0 {
			continue
		}
		return ware, want
	}
	return "", 0
}

// cartDeliverToProducer deposits the carried input into the target producer's
// Inbox on arrival, then sends the cart home empty.
func (gs *GameState) cartDeliverToProducer(cart *CartComp) {
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.TargetID)
	if ok && cart.DeliverWare != "" && cart.DeliverAmount > 0 {
		if res.Inbox == nil {
			res.Inbox = make(map[string]float64)
		}
		res.Inbox[cart.DeliverWare] += cart.DeliverAmount
		ecs.SetComponent(gs.World, cart.TargetID, *res)
	} else if cart.DeliverWare != "" && cart.DeliverAmount > 0 {
		// Target vanished mid-trip; return the reserved load to island stock.
		if ic, ok := ecs.GetComponent[IslandComp](gs.World, cart.OwnerID); ok {
			gs.AddIslandWareName(ic.IslandID, cart.DeliverWare, cart.DeliverAmount)
		}
	}

	cart.DeliverWare = ""
	cart.DeliverAmount = 0

	reversed := make([]mapgen.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturningEmpty
}

// cartMoveAlongPath advances a cart along its path by dt seconds.
func (gs *GameState) cartMoveAlongPath(cartID ecs.EntityID, cart *CartComp, dt float64) {
	if len(cart.Path) == 0 || cart.PathIdx >= len(cart.Path) {
		return
	}
	if cart.PathIdx < len(cart.Path)-1 && !gs.roadTilesConnected(cart.Path[cart.PathIdx], cart.Path[cart.PathIdx+1]) {
		cart.Progress = 0
		return
	}

	cart.Progress += cart.Speed * dt
	for cart.Progress >= 1.0 && cart.PathIdx < len(cart.Path)-1 {
		if !gs.roadTilesConnected(cart.Path[cart.PathIdx], cart.Path[cart.PathIdx+1]) {
			cart.Progress = 0
			return
		}
		cart.Progress -= 1.0
		cart.PathIdx++
	}

	if cart.PathIdx >= len(cart.Path)-1 {
		cart.PathIdx = len(cart.Path) - 1
		cart.Progress = 0
	}

	cur := cart.Path[cart.PathIdx]
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	sx, sy := projection.Project(cur.X, cur.Y, gs.Rotation)

	if cart.PathIdx < len(cart.Path)-1 {
		next := cart.Path[cart.PathIdx+1]
		nx, ny := projection.Project(next.X, next.Y, gs.Rotation)
		segmentDistance := math.Hypot(nx-sx, ny-sy)
		position, _ := movement.AdvanceToward(
			movement.Point{X: sx, Y: sy},
			movement.Point{X: nx, Y: ny},
			segmentDistance*cart.Progress,
		)
		sx, sy = position.X, position.Y
	}

	wp, ok := ecs.GetComponent[WorldPosComp](gs.World, cartID)
	if ok {
		wp.X = sx
		wp.Y = sy
		ecs.SetComponent(gs.World, cartID, *wp)
	}

	if cart.PathIdx >= len(cart.Path)-1 {
		cart.PathIdx = len(cart.Path)
	}
}

// cartPickupGoods picks up goods from the target producer.
func (gs *GameState) cartPickupGoods(cart *CartComp) {
	p, ok := ecs.GetComponent[ProducerComp](gs.World, cart.TargetID)
	if !ok {
		gs.cartPickupOriginalGoods(cart)
		return
	}

	amount := p.Stock
	if amount > cartMaxLoad {
		amount = cartMaxLoad
	}
	if space := gs.cartDepositSpace(cart.OwnerID, core.WareNames[p.Produces]); amount > space {
		amount = space
	}
	if amount <= 0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	p.Stock -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *p)

	cart.Carrying = p.Produces
	cart.CarryingWare = core.WareNames[p.Produces]
	cart.Amount = amount

	reversed := make([]mapgen.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturning
}

func (gs *GameState) cartPickupOriginalGoods(cart *CartComp) {
	prod, ok := ecs.GetComponent[OriginalProductionComp](gs.World, cart.TargetID)
	if !ok {
		gs.cartPickupFieldBackedGoods(cart)
		return
	}
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.TargetID)
	if !ok || res.Outbox[prod.Produces] < 1.0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}

	amount := res.Outbox[prod.Produces]
	if amount > cartMaxLoad {
		amount = cartMaxLoad
	}
	if space := gs.cartDepositSpace(cart.OwnerID, prod.Produces); amount > space {
		amount = space
	}
	if amount <= 0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	res.Outbox[prod.Produces] -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *res)
	gs.syncOriginalProductionAnimationFrame(cart.TargetID, prod, res)

	cart.Carrying = 0
	if wareType, ok := originalCartWareType(prod.Produces); ok {
		cart.Carrying = wareType
	}
	cart.CarryingWare = prod.Produces
	cart.Amount = amount
	reversed := make([]mapgen.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturning
}

func (gs *GameState) cartPickupFieldBackedGoods(cart *CartComp) {
	res, ok := ecs.GetComponent[BuildingResourceComp](gs.World, cart.TargetID)
	if !ok {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	ware, amount := fieldBackedOutboxWare(res)
	if ware == "" || amount < 1.0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	if amount > cartMaxLoad {
		amount = cartMaxLoad
	}
	if space := gs.cartDepositSpace(cart.OwnerID, ware); amount > space {
		amount = space
	}
	if amount <= 0 {
		cart.State = CartIdle
		cart.Path = nil
		return
	}
	res.Outbox[ware] -= amount
	ecs.SetComponent(gs.World, cart.TargetID, *res)

	cart.Carrying = 0
	if wareType, ok := originalCartWareType(ware); ok {
		cart.Carrying = wareType
	}
	cart.CarryingWare = ware
	cart.Amount = amount
	reversed := make([]mapgen.TileCoord, len(cart.Path))
	for i, tc := range cart.Path {
		reversed[len(cart.Path)-1-i] = tc
	}
	cart.Path = reversed
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartReturning
}

func fieldBackedOutboxWare(res *BuildingResourceComp) (string, float64) {
	for ware, amount := range res.Outbox {
		if amount >= 1.0 {
			return ware, amount
		}
	}
	return "", 0
}

func originalCartWareType(ware string) (core.WareType, bool) {
	switch ware {
	case "Tool", "Tools":
		return core.Tools, true
	case "Wood":
		return core.Wood, true
	case "Food":
		return core.Food, true
	case "Stones", "Stone":
		return core.Stone, true
	default:
		return 0, false
	}
}

func cartWareName(cart *CartComp) string {
	if cart.CarryingWare != "" {
		return cart.CarryingWare
	}
	return core.WareNames[cart.Carrying]
}

func (gs *GameState) cartDepositSpace(ownerID ecs.EntityID, ware string) float64 {
	if ware == "" {
		return 0
	}
	ic, ok := ecs.GetComponent[IslandComp](gs.World, ownerID)
	if !ok {
		// Legacy owners without island storage remain unlimited.
		return math.Inf(1)
	}
	res, _, ok := gs.IslandResources(ic.IslandID)
	if !ok {
		return 0
	}
	// Island capacity must be provisioned; zero capacity means no space.
	return ledger.Space(res.Wares, res.Capacity, ware)
}

// cartDepositGoods deposits carried goods into the home building's storage.
func (gs *GameState) cartDepositGoods(cart *CartComp) {
	wareName := cartWareName(cart)
	storageWare, canStoreLegacy := originalCartWareType(wareName)
	if wareName == core.WareNames[cart.Carrying] && wareName != "" {
		storageWare = cart.Carrying
		canStoreLegacy = true
	}
	deposited := cart.Amount
	if ic, ok := ecs.GetComponent[IslandComp](gs.World, cart.OwnerID); ok {
		deposited = gs.AddIslandWareName(ic.IslandID, wareName, cart.Amount)
	}

	st, ok := ecs.GetComponent[StorageComp](gs.World, cart.OwnerID)
	if ok && canStoreLegacy {
		if st.Wares == nil {
			st.Wares = make(map[core.WareType]float64)
		}
		ledger.Add(st.Wares, storageCapacity(st), storageWare, deposited)
		ecs.SetComponent(gs.World, cart.OwnerID, *st)
	}

	cart.Carrying = 0
	cart.CarryingWare = ""
	cart.Amount = 0
	cart.Path = nil
	cart.PathIdx = 0
	cart.Progress = 0
	cart.State = CartIdle
}
