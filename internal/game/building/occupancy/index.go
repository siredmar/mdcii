package occupancy

import (
	"sort"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/footprint"
	"github.com/siredmar/mdcii-engine/internal/world"
)

// Index maps occupied tiles to building entities. When imported entities
// overlap, At returns the lowest entity ID, matching stable ECS query order.
type Index struct {
	byTile   map[world.TileCoord][]ecs.EntityID
	byEntity map[ecs.EntityID][]world.TileCoord
}

func New() *Index {
	return &Index{
		byTile:   make(map[world.TileCoord][]ecs.EntityID),
		byEntity: make(map[ecs.EntityID][]world.TileCoord),
	}
}

// Add indexes every tile in rect for id, replacing any previous footprint for id.
func (i *Index) Add(id ecs.EntityID, rect footprint.Rect) {
	i.Remove(id)
	rect.Tiles(func(tile world.TileCoord) bool {
		occupants := append(i.byTile[tile], id)
		sort.Slice(occupants, func(left, right int) bool { return occupants[left] < occupants[right] })
		i.byTile[tile] = occupants
		i.byEntity[id] = append(i.byEntity[id], tile)
		return true
	})
}

// Remove deletes id from every tile in its indexed footprint.
func (i *Index) Remove(id ecs.EntityID) {
	for _, tile := range i.byEntity[id] {
		occupants := i.byTile[tile]
		for index, occupant := range occupants {
			if occupant != id {
				continue
			}
			occupants = append(occupants[:index], occupants[index+1:]...)
			break
		}
		if len(occupants) == 0 {
			delete(i.byTile, tile)
		} else {
			i.byTile[tile] = occupants
		}
	}
	delete(i.byEntity, id)
}

// At returns the first building occupying tile, or zero when it is vacant.
func (i *Index) At(tile world.TileCoord) ecs.EntityID {
	occupants := i.byTile[tile]
	if len(occupants) == 0 {
		return 0
	}
	return occupants[0]
}

// Reset clears every indexed footprint.
func (i *Index) Reset() {
	clear(i.byTile)
	clear(i.byEntity)
}
