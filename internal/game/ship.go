package game

import (
	"math"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/storage/ledger"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// EnsureStartingShip creates one starter ship if the state has none.
func (gs *GameState) EnsureStartingShip() ecs.EntityID {
	ids := gs.World.Query("game.ShipComp", "game.WorldPosComp")
	if len(ids) > 0 {
		return ids[0]
	}
	shipX, shipY := FindStartingWater(gs.Map)
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	sx, sy := projection.Project(shipX, shipY, 0)
	return gs.CreateShip(sx, sy)
}

// CreateShip spawns a ship entity at the given world position with starting wares.
func (gs *GameState) CreateShip(worldX, worldY float64) ecs.EntityID {
	id := gs.World.Spawn(
		WorldPosComp{X: worldX, Y: worldY},
		ShipComp{Speed: 50.0},
		StorageComp{
			Wares: map[core.WareType]float64{
				core.Tools: 30,
				core.Wood:  20,
				core.Food:  40,
			},
			Capacity: 50,
		},
		SelectableComp{},
	)
	return id
}

// MoveShip sets a ship's target position and begins movement.
// The target must be a water tile.
func (gs *GameState) MoveShip(id ecs.EntityID, targetX, targetY float64) {
	ship, ok := ecs.GetComponent[ShipComp](gs.World, id)
	if !ok {
		return
	}

	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	tx, ty := projection.Unproject(targetX, targetY, gs.Rotation)
	if gs.Map.InBounds(tx, ty) && !gs.Map.IsWater(tx, ty) {
		return
	}

	ship.TargetX = targetX
	ship.TargetY = targetY
	ship.Moving = true
	ecs.SetComponent(gs.World, id, *ship)
}

// GetShipAtTile returns the entity ID of a ship near the given tile, if any.
func (gs *GameState) GetShipAtTile(tx, ty int) (ecs.EntityID, bool) {
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	sx, sy := projection.Project(tx, ty, gs.Rotation)

	shipIDs := gs.World.Query("game.ShipComp", "game.WorldPosComp")
	for _, id := range shipIDs {
		wp, ok := ecs.GetComponent[WorldPosComp](gs.World, id)
		if !ok {
			continue
		}
		dx := wp.X - sx
		dy := wp.Y - sy
		if math.Abs(dx) < float64(assetmodel.TileWidth) && math.Abs(dy) < float64(assetmodel.TileHeight) {
			return id, true
		}
	}
	return 0, false
}

func FindStartingWater(m *mapgen.GameMap) (int, int) {
	cx, cy := m.Width/2, m.Height/2
	for r := 1; r < m.Width/2; r++ {
		for dx := -r; dx <= r; dx++ {
			for dy := -r; dy <= r; dy++ {
				x, y := cx+dx, cy+dy
				if m.InBounds(x, y) && m.IsWater(x, y) {
					for _, d := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
						nx, ny := x+d[0]*3, y+d[1]*3
						if m.InBounds(nx, ny) && m.IsLand(nx, ny) {
							return x, y
						}
					}
				}
			}
		}
	}
	return cx, cy
}

// CanBuildHarbor checks if a ship can build a harbor at the given tile.
// The ship must be adjacent to the tile, and the tile must be coastal land.
func (gs *GameState) CanBuildHarbor(shipID ecs.EntityID, tx, ty int) bool {
	if !gs.Map.InBounds(tx, ty) || !gs.Map.IsLand(tx, ty) {
		return false
	}

	// The tile must be coastal (adjacent to water).
	coastal := false
	dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for _, d := range dirs {
		nx, ny := tx+d[0], ty+d[1]
		if !gs.Map.InBounds(nx, ny) || gs.Map.IsWater(nx, ny) {
			coastal = true
			break
		}
	}
	if !coastal {
		return false
	}

	wp, ok := ecs.GetComponent[WorldPosComp](gs.World, shipID)
	if !ok {
		return false
	}
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	shipTX, shipTY := projection.Unproject(wp.X, wp.Y, gs.Rotation)

	dx := shipTX - tx
	dy := shipTY - ty
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx <= 2 && dy <= 2
}

// TransferWaresToHarbor moves wares from a ship to a harbor's storage.
func (gs *GameState) TransferWaresToHarbor(shipID, harborID ecs.EntityID, wareType core.WareType, amount float64) {
	ss, sok := ecs.GetComponent[StorageComp](gs.World, shipID)
	hs, hok := ecs.GetComponent[StorageComp](gs.World, harborID)
	if !sok || !hok {
		return
	}
	if ic, ok := ecs.GetComponent[IslandComp](gs.World, harborID); ok {
		available := ss.Wares[wareType]
		if amount > available {
			amount = available
		}
		moved := gs.AddIslandWare(ic.IslandID, wareType, amount)
		if moved <= 0 {
			return
		}
		ss.Wares[wareType] -= moved
		mirrorStorageWare(hs, wareType, moved)
		ecs.SetComponent(gs.World, shipID, *ss)
		ecs.SetComponent(gs.World, harborID, *hs)
		return
	}
	transferWares(ss, hs, wareType, amount)
	ecs.SetComponent(gs.World, shipID, *ss)
	ecs.SetComponent(gs.World, harborID, *hs)
}

// TransferWaresFromHarbor moves wares from a harbor's storage to a ship.
func (gs *GameState) TransferWaresFromHarbor(shipID, harborID ecs.EntityID, wareType core.WareType, amount float64) {
	ss, sok := ecs.GetComponent[StorageComp](gs.World, shipID)
	hs, hok := ecs.GetComponent[StorageComp](gs.World, harborID)
	if !sok || !hok {
		return
	}
	if ic, ok := ecs.GetComponent[IslandComp](gs.World, harborID); ok {
		if amount > storageSpace(ss, wareType) {
			amount = storageSpace(ss, wareType)
		}
		moved := gs.RemoveIslandWare(ic.IslandID, wareType, amount)
		if moved <= 0 {
			return
		}
		if ss.Wares == nil {
			ss.Wares = make(map[core.WareType]float64)
		}
		ss.Wares[wareType] += moved
		consumeStorageMirror(hs, wareType, moved)
		ecs.SetComponent(gs.World, shipID, *ss)
		ecs.SetComponent(gs.World, harborID, *hs)
		return
	}
	transferWares(hs, ss, wareType, amount)
	ecs.SetComponent(gs.World, shipID, *ss)
	ecs.SetComponent(gs.World, harborID, *hs)
}

func storageSpace(st *StorageComp, wareType core.WareType) float64 {
	return ledger.Space(st.Wares, storageCapacity(st), wareType)
}

func storageCapacity(st *StorageComp) float64 {
	if st.Capacity > 0 {
		return st.Capacity
	}
	return math.Inf(1)
}

func mirrorStorageWare(st *StorageComp, wareType core.WareType, amount float64) {
	if st.Wares == nil {
		st.Wares = make(map[core.WareType]float64)
	}
	ledger.Add(st.Wares, storageCapacity(st), wareType, amount)
}

func consumeStorageMirror(st *StorageComp, wareType core.WareType, amount float64) {
	if st.Wares == nil {
		return
	}
	ledger.Remove(st.Wares, wareType, amount)
}

// transferWares moves wares between two storage components.
func transferWares(src, dst *StorageComp, wareType core.WareType, amount float64) float64 {
	if dst.Wares == nil {
		dst.Wares = make(map[core.WareType]float64)
	}
	return ledger.Transfer(src.Wares, dst.Wares, storageCapacity(dst), wareType, amount)
}
