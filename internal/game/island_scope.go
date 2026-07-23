package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
)

const islandScopeKind = "island"

// IslandScopeID maps a gameplay island ID to its generic ECS partition.
func IslandScopeID(islandID int) ecs.ScopeID {
	return ecs.ScopeID{Kind: islandScopeKind, Value: islandID}
}

func islandECSScopes(islandID int) []ecs.ScopeID {
	if islandID <= 0 {
		return nil
	}
	return []ecs.ScopeID{IslandScopeID(islandID)}
}

// IslandScope returns the ECS partition containing entities owned by islandID.
func (gs *GameState) IslandScope(islandID int) ecs.Scope {
	return gs.World.Scope(IslandScopeID(islandID))
}

func (gs *GameState) islandScopeIDs() []int {
	scopeIDs := gs.World.ScopeIDs(islandScopeKind)
	islandIDs := make([]int, 0, len(scopeIDs))
	for _, scopeID := range scopeIDs {
		if scopeID.Value > 0 {
			islandIDs = append(islandIDs, scopeID.Value)
		}
	}
	return islandIDs
}

func (gs *GameState) entityIslandID(id ecs.EntityID) (int, bool) {
	island, ok := ecs.GetComponent[IslandComp](gs.World, id)
	if ok && island.IslandID > 0 {
		return island.IslandID, true
	}
	if settlement, ok := ecs.GetComponent[SettlementComp](gs.World, id); ok && settlement.IslandID > 0 {
		return settlement.IslandID, true
	}
	if resources, ok := ecs.GetComponent[IslandResourceComp](gs.World, id); ok && resources.IslandID > 0 {
		return resources.IslandID, true
	}
	return 0, false
}

func (gs *GameState) entityIslandScope(id ecs.EntityID) (ecs.Scope, bool) {
	islandID, ok := gs.entityIslandID(id)
	if !ok {
		position, positioned := ecs.GetComponent[PositionComp](gs.World, id)
		if positioned {
			islandID = gs.IslandIDAtTile(position.X, position.Y)
			if islandID > 0 {
				gs.World.Set(id, IslandComp{IslandID: islandID})
				ok = true
			}
		}
	}
	if !ok {
		if cart, cartOK := ecs.GetComponent[CartComp](gs.World, id); cartOK {
			if cart.OwnerID != id {
				ownerScope, ownerOK := gs.entityIslandScope(cart.OwnerID)
				if ownerOK {
					islandID = ownerScope.ID().Value
					gs.World.Set(id, IslandComp{IslandID: islandID})
					ok = true
				}
			}
		}
	}
	if !ok {
		if worker, workerOK := ecs.GetComponent[FieldWorkerComp](gs.World, id); workerOK {
			if worker.FarmID != id {
				farmScope, farmOK := gs.entityIslandScope(worker.FarmID)
				if farmOK {
					islandID = farmScope.ID().Value
					gs.World.Set(id, IslandComp{IslandID: islandID})
					ok = true
				}
			}
		}
	}
	if !ok {
		return ecs.Scope{}, false
	}
	return gs.IslandScope(islandID), true
}

func (gs *GameState) entitiesShareIsland(a, b ecs.EntityID) bool {
	scope, ok := gs.entityIslandScope(a)
	if !ok {
		return false
	}
	if _, otherOK := gs.entityIslandScope(b); !otherOK {
		return false
	}
	return scope.Contains(b)
}

// RebuildIslandOwnership assigns scopes to positioned entities created outside
// normal placement APIs, then migrates mobile entities from older saves.
func (gs *GameState) RebuildIslandOwnership() {
	for _, id := range ecs.Query1[PositionComp](gs.World) {
		if _, scoped := ecs.GetComponent[IslandComp](gs.World, id); scoped {
			continue
		}
		position, ok := ecs.GetComponent[PositionComp](gs.World, id)
		if !ok {
			continue
		}
		if islandID := gs.IslandIDAtTile(position.X, position.Y); islandID > 0 {
			gs.World.Set(id, IslandComp{IslandID: islandID})
		}
	}
	for _, cartID := range ecs.Query1[CartComp](gs.World) {
		cart, ok := ecs.GetComponent[CartComp](gs.World, cartID)
		if !ok {
			continue
		}
		islandID, ownerOK := gs.entityIslandID(cart.OwnerID)
		if ownerOK {
			gs.World.Set(cartID, IslandComp{IslandID: islandID})
		}
	}
	for _, workerID := range ecs.Query1[FieldWorkerComp](gs.World) {
		worker, ok := ecs.GetComponent[FieldWorkerComp](gs.World, workerID)
		if !ok {
			continue
		}
		islandID, farmOK := gs.entityIslandID(worker.FarmID)
		if farmOK {
			gs.World.Set(workerID, IslandComp{IslandID: islandID})
		}
	}
}
