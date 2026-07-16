package world

type TileCoord struct {
	X, Y int
}

type WorldPos struct {
	X, Y float64
}

type TileType int

const (
	TileWater TileType = iota
	TileGrass
	TileSand
	TileForest
)

type Map struct {
	Width  int          `json:"width"`
	Height int          `json:"height"`
	Tiles  [][]TileType `json:"-"`
	Seed   int64        `json:"seed"`
}

// GameMap is retained as a compatibility name while callers migrate to Map.
type GameMap = Map

func (m *Map) InBounds(x, y int) bool {
	return x >= 0 && x < m.Width && y >= 0 && y < m.Height
}

func (m *Map) GetTile(x, y int) TileType {
	if !m.InBounds(x, y) {
		return TileWater
	}
	return m.Tiles[y][x]
}

func (m *Map) SetTile(x, y int, tile TileType) {
	if m.InBounds(x, y) {
		m.Tiles[y][x] = tile
	}
}

func (m *Map) IsLand(x, y int) bool {
	tile := m.GetTile(x, y)
	return tile == TileGrass || tile == TileForest || tile == TileSand
}

func (m *Map) IsWater(x, y int) bool {
	return m.GetTile(x, y) == TileWater
}
