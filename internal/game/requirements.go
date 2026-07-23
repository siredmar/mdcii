package game

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	annorequirements "github.com/siredmar/mdcii-engine/internal/game/building/requirements/anno1602"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

var _ requirements.Resolver = (*GameState)(nil)

// ConfigureDefaultBuildingRequirements compiles the Anno rules against the
// currently registered haeuser building definitions.
func (gs *GameState) ConfigureDefaultBuildingRequirements() error {
	catalog, err := annorequirements.Compile(core.BuildingDefs)
	if err != nil {
		return fmt.Errorf("compile building requirements: %w", err)
	}
	gs.ConfigureBuildingRequirements(catalog)
	return nil
}

func (gs *GameState) ConfigureBuildingRequirements(catalog requirements.Catalog) {
	gs.requirementCatalog = catalog
	gs.RebuildBuildingRequirements()
}

// RebuildBuildingRequirements recreates all derived provider registrations and
// service flags. It is used after bulk import/load; normal gameplay updates the
// same state through structural event hooks.
func (gs *GameState) RebuildBuildingRequirements() {
	gs.RebuildIslandOwnership()
	gs.requirementRegistrations = make(map[int]*requirements.RegistrationIndex)
	gs.rebuildRequirementRoadNetworks()

	for _, id := range ecs.Query1[RoadConnectionComp](gs.World) {
		gs.World.Remove(id, "game.RoadConnectionComp")
	}
	for _, id := range ecs.Query1[ServiceProviderComp](gs.World) {
		gs.World.Remove(id, "game.ServiceProviderComp")
	}
	for _, id := range ecs.Query1[BuildingRequirementsComp](gs.World) {
		gs.World.Remove(id, "game.BuildingRequirementsComp")
	}

	for _, islandID := range gs.islandScopeIDs() {
		scope := gs.IslandScope(islandID)
		buildingIDs := ecs.Query2In[PositionComp, BuildingComp](scope)
		for _, id := range buildingIDs {
			if gs.requirementTargetEntity(id) {
				gs.World.Set(id, BuildingRequirementsComp{Required: gs.requiredServices(id)})
			}
		}
		for _, id := range buildingIDs {
			if !gs.requirementTargetEntity(id) {
				continue
			}
			if provides := gs.providedServices(id); provides != 0 {
				gs.World.Set(id, ServiceProviderComp{Provides: provides})
			}
		}
		for _, providerID := range ecs.Query1In[ServiceProviderComp](scope) {
			gs.registerRequirementProvider(providerID)
		}
		for _, id := range buildingIDs {
			gs.refreshRequirementComponent(id)
		}
	}
}

func (gs *GameState) Evaluate(target ecs.EntityID, service requirements.Service) requirements.Result {
	index, ok := gs.requirementIndexForEntity(target, false)
	if !ok {
		return requirements.Result{}
	}
	counts := index.Counts(target, service)
	return requirements.Result{
		InRange:   counts.InRange > 0,
		Reachable: counts.Reachable > 0,
		Satisfied: counts.Satisfied > 0,
		Providers: index.Providers(target, service, true),
	}
}

// EvaluateBuildingService is the descriptive game-facing alias for Evaluate.
func (gs *GameState) EvaluateBuildingService(target ecs.EntityID, service requirements.Service) requirements.Result {
	return gs.Evaluate(target, service)
}

func (gs *GameState) ProviderCanServe(provider, target ecs.EntityID, service requirements.Service) bool {
	if !gs.entitiesShareIsland(provider, target) {
		return false
	}
	index, ok := gs.requirementIndexForEntity(target, false)
	return ok && index.ProviderCanServe(provider, target, service)
}

func (gs *GameState) BuildingHasService(target ecs.EntityID, service requirements.Service) bool {
	component, ok := ecs.GetComponent[BuildingRequirementsComp](gs.World, target)
	return ok && component.Has(service)
}

func (gs *GameState) requirementsBuildingPlaced(id ecs.EntityID) {
	_, indexed := gs.requirementIndexForEntity(id, true)
	if !indexed || !gs.requirementTargetEntity(id) {
		return
	}
	gs.World.Set(id, BuildingRequirementsComp{Required: gs.requiredServices(id)})
	provides := gs.providedServices(id)
	if provides != 0 {
		gs.World.Set(id, ServiceProviderComp{Provides: provides})
	}

	scope, _ := gs.entityIslandScope(id)
	for _, providerID := range ecs.Query1In[ServiceProviderComp](scope) {
		if providerID != id {
			gs.updateRequirementRegistration(providerID, id)
		}
	}
	if provides != 0 {
		gs.registerRequirementProvider(id)
	}
	gs.refreshRequirementComponent(id)
}

func (gs *GameState) requirementsBuildingDeleted(id ecs.EntityID) {
	index, ok := gs.requirementIndexForEntity(id, false)
	if !ok {
		return
	}
	affected := make(map[ecs.EntityID]struct{})
	for _, change := range index.RemoveProvider(id) {
		affected[change.Target] = struct{}{}
	}
	index.RemoveTarget(id)
	for target := range affected {
		gs.refreshRequirementComponent(target)
	}
}

func (gs *GameState) requirementsRoadChanged(islandID int) {
	if islandID <= 0 {
		gs.rebuildRequirementRoadNetworks()
		for _, scopedIslandID := range gs.islandScopeIDs() {
			gs.refreshRoadRequirementRegistrations(scopedIslandID)
		}
		return
	}
	gs.rebuildRequirementRoadNetwork(islandID)
	gs.refreshRoadRequirementRegistrations(islandID)
}

func (gs *GameState) refreshRoadRequirementRegistrations(islandID int) {
	index := gs.requirementRegistrations[islandID]
	if index == nil {
		return
	}
	affected := make(map[ecs.EntityID]struct{})
	for _, entry := range index.Entries() {
		registration, ok := gs.requirementRegistration(entry.Provider, entry.Target, entry.Service)
		if !ok {
			if index.Remove(entry.Provider, entry.Target, entry.Service) {
				affected[entry.Target] = struct{}{}
			}
			continue
		}
		if index.Set(entry.Provider, entry.Target, entry.Service, registration) {
			affected[entry.Target] = struct{}{}
		}
	}
	for target := range affected {
		gs.refreshRequirementComponent(target)
	}
}

func (gs *GameState) registerRequirementProvider(providerID ecs.EntityID) {
	scope, ok := gs.entityIslandScope(providerID)
	if !ok {
		return
	}
	for _, targetID := range ecs.Query1In[BuildingRequirementsComp](scope) {
		if targetID != providerID {
			gs.updateRequirementRegistration(providerID, targetID)
		}
	}
}

func (gs *GameState) updateRequirementRegistration(providerID, targetID ecs.EntityID) {
	index, indexed := gs.requirementIndexForEntity(targetID, true)
	if !indexed || !gs.entitiesShareIsland(providerID, targetID) {
		return
	}
	provider, ok := ecs.GetComponent[ServiceProviderComp](gs.World, providerID)
	if !ok {
		return
	}
	for _, service := range provider.Provides.Services() {
		registration, registered := gs.requirementRegistration(providerID, targetID, service)
		if !registered {
			index.Remove(providerID, targetID, service)
			continue
		}
		index.Set(providerID, targetID, service, registration)
	}
	gs.refreshRequirementComponent(targetID)
}

func (gs *GameState) requirementRegistration(providerID, targetID ecs.EntityID, service requirements.Service) (requirements.Registration, bool) {
	if !gs.entitiesShareIsland(providerID, targetID) {
		return requirements.Registration{}, false
	}
	providerFacts := gs.requirementFacts(providerID)
	targetFacts := gs.requirementFacts(targetID)
	registered := false
	var result requirements.Registration
	for _, rule := range gs.providerRules(providerID, providerFacts) {
		if !rule.Provides.Has(service) || !requirements.MatchesAny(rule.TargetAnyOf, targetFacts) {
			continue
		}
		inRange := false
		if rule.Reachability.RequiresRange() {
			inRange = gs.hubCoversBuilding(providerID, targetID)
			if !inRange {
				continue
			}
		}
		reachable := false
		if rule.Reachability.RequiresRoad() {
			reachable = gs.requirementBuildingsShareRoadNetwork(providerID, targetID)
		}
		registered = true
		result.InRange = result.InRange || inRange
		result.Reachable = result.Reachable || reachable
		result.Satisfied = result.Satisfied || rule.Satisfied(inRange, reachable)
	}
	return result, registered
}

func (gs *GameState) refreshRequirementComponent(id ecs.EntityID) {
	if !gs.World.Alive(id) || !gs.requirementTargetEntity(id) {
		return
	}
	index, ok := gs.requirementIndexForEntity(id, false)
	if !ok {
		gs.World.Remove(id, "game.BuildingRequirementsComp")
		return
	}
	component := BuildingRequirementsComp{Required: gs.requiredServices(id)}
	for service := requirements.Service(0); service < 64; service++ {
		counts := index.Counts(id, service)
		if counts.InRange > 0 {
			component.InRange.Add(service)
		}
		if counts.Reachable > 0 {
			component.Reachable.Add(service)
		}
		if counts.Satisfied > 0 && component.Required.Has(service) {
			component.Satisfied.Add(service)
		}
	}
	gs.World.Set(id, component)
}

func (gs *GameState) requiredServices(id ecs.EntityID) requirements.ServiceSet {
	facts := gs.requirementFacts(id)
	policy := gs.requirementCatalog.PolicyForFacts(facts)
	context := gs.requirementContext(id)
	var required requirements.ServiceSet
	for _, requirement := range policy.Requirements {
		if requirement.Applies(context) {
			required.Add(requirement.Service)
		}
	}
	// Native saves and compatibility producers can exist without a compiled COD
	// policy. Preserve the current transport rule from their live components.
	if facts.ProducesGoods() {
		required.Add(requirements.ServiceGoodsTransport)
	}
	return required
}

func (gs *GameState) providedServices(id ecs.EntityID) requirements.ServiceSet {
	facts := gs.requirementFacts(id)
	policy := gs.requirementCatalog.PolicyForFacts(facts)
	var provides requirements.ServiceSet
	for _, rule := range policy.Providers {
		provides |= rule.Provides
	}
	if _, isHub := ecs.GetComponent[HarborComp](gs.World, id); isHub {
		provides.Add(requirements.ServiceGoodsTransport)
	}
	return provides
}

func (gs *GameState) providerRules(id ecs.EntityID, facts requirements.BuildingFacts) []requirements.ProviderRule {
	policy := gs.requirementCatalog.PolicyForFacts(facts)
	if len(policy.Providers) != 0 {
		return policy.Providers
	}
	if _, isHub := ecs.GetComponent[HarborComp](gs.World, id); !isHub {
		return nil
	}
	return []requirements.ProviderRule{{
		ID:            "compatibility-goods-transport",
		ProviderAnyOf: []requirements.Selector{{BuildingTypes: []core.BuildingType{facts.BuildingType}}},
		TargetAnyOf:   []requirements.Selector{{ProducesGoods: requirements.BoolTrue}},
		Provides:      requirements.SetOf(requirements.ServiceGoodsTransport),
		Reachability:  requirements.ReachabilityRangeAndRoad,
	}}
}

func (gs *GameState) requirementFacts(id ecs.EntityID) requirements.BuildingFacts {
	facts := requirements.BuildingFacts{}
	if building, ok := ecs.GetComponent[BuildingComp](gs.World, id); ok {
		facts.BuildingType = building.Type
		if def, exists := core.BuildingDefs[building.Type]; exists {
			facts = annorequirements.Facts(def)
		}
	}
	if original, ok := ecs.GetComponent[OriginalBuildingComp](gs.World, id); ok {
		facts.CODID = original.CODID
		facts.Kind = original.Kind
		facts.BuildSample = original.BuildSample
		facts.ProductionKind = original.ProductionKind
		facts.BuildingGroup = original.BuildingGroup
		facts.Produces = original.Produces
	}
	if production, ok := ecs.GetComponent[OriginalProductionComp](gs.World, id); ok {
		facts.Produces = production.Produces
		facts.HasInputs = len(production.Inputs) != 0
		if production.Radius > 0 {
			facts.Radius = int(production.Radius)
		}
	}
	if producer, ok := ecs.GetComponent[ProducerComp](gs.World, id); ok && facts.Produces == "" {
		facts.Produces = core.WareNames[producer.Produces]
	}
	if buildRange, ok := ecs.GetComponent[BuildRangeComp](gs.World, id); ok && buildRange.Range > 0 {
		facts.Radius = buildRange.Range
	}
	return facts
}

func (gs *GameState) requirementContext(id ecs.EntityID) requirements.Context {
	islandID := 0
	if island, ok := ecs.GetComponent[IslandComp](gs.World, id); ok {
		islandID = island.IslandID
	}
	context := requirements.Context{}
	for _, settlementID := range ecs.Query1[SettlementComp](gs.World) {
		settlement, ok := ecs.GetComponent[SettlementComp](gs.World, settlementID)
		if !ok {
			continue
		}
		context.GlobalPopulation += settlement.Population
		if settlement.IslandID == islandID {
			context.IslandPopulation += settlement.Population
		}
	}
	return context
}

func (gs *GameState) requirementTargetEntity(id ecs.EntityID) bool {
	building, ok := ecs.GetComponent[BuildingComp](gs.World, id)
	if !ok || gs.isRoadEntity(id) {
		return false
	}
	return building.Type != core.Tree && building.Type != core.Field
}

func (gs *GameState) requirementIndexForEntity(id ecs.EntityID, create bool) (*requirements.RegistrationIndex, bool) {
	islandID, ok := gs.entityIslandID(id)
	if !ok {
		return nil, false
	}
	if gs.requirementRegistrations == nil && create {
		gs.requirementRegistrations = make(map[int]*requirements.RegistrationIndex)
	}
	index := gs.requirementRegistrations[islandID]
	if index == nil && create {
		index = requirements.NewRegistrationIndex()
		gs.requirementRegistrations[islandID] = index
	}
	return index, index != nil
}

func (gs *GameState) rebuildRequirementRoadNetworks() {
	gs.roadNetworks = make(map[int]map[mapgen.TileCoord]uint32)
	for _, islandID := range gs.islandScopeIDs() {
		gs.rebuildRequirementRoadNetwork(islandID)
	}
}

func (gs *GameState) rebuildRequirementRoadNetwork(islandID int) {
	scope := gs.IslandScope(islandID)
	networks := make(map[mapgen.TileCoord]uint32)
	gs.roadNetworks[islandID] = networks
	var networkID uint32
	for start, roadID := range gs.roadIndex[islandID] {
		if !scope.Contains(roadID) || networks[start] != 0 {
			continue
		}
		networkID++
		networks[start] = networkID
		queue := []mapgen.TileCoord{start}
		for len(queue) != 0 {
			current := queue[0]
			queue = queue[1:]
			for _, neighbor := range roadNeighbors {
				next := mapgen.TileCoord{X: current.X + neighbor.dx, Y: current.Y + neighbor.dy}
				if networks[next] != 0 || !gs.roadTilesConnected(current, next) {
					continue
				}
				nextRoadID := gs.roadIndex[islandID][next]
				if !scope.Contains(nextRoadID) {
					continue
				}
				networks[next] = networkID
				queue = append(queue, next)
			}
		}
	}
}

func (gs *GameState) requirementBuildingsShareRoadNetwork(aID, bID ecs.EntityID) bool {
	if !gs.entitiesShareIsland(aID, bID) {
		return false
	}
	islandID, ok := gs.entityIslandID(aID)
	if !ok {
		return false
	}
	networks := gs.roadNetworks[islandID]
	if len(networks) == 0 {
		return false
	}
	connectedNetworks := make(map[uint32]struct{})
	for _, tile := range gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(aID)) {
		if network := networks[tile]; network != 0 {
			connectedNetworks[network] = struct{}{}
		}
	}
	for _, tile := range gs.roadTilesAdjacentToFootprint(gs.buildingFootprint(bID)) {
		if _, connected := connectedNetworks[networks[tile]]; connected && networks[tile] != 0 {
			return true
		}
	}
	return false
}
