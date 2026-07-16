package asset

// Tileset identifies one of the original game's fixed zoom-level asset sets.
type Tileset string

const (
	TilesetGfx  Tileset = "gfx"
	TilesetMgfx Tileset = "mgfx"
	TilesetSgfx Tileset = "sgfx"
)

var tilesetDimensions = map[Tileset][2]int{
	TilesetGfx:  {64, 32},
	TilesetMgfx: {32, 16},
	TilesetSgfx: {16, 8},
}

var (
	TileWidth  = 64
	TileHeight = 32
)

func ParseTileset(name string) (Tileset, bool) {
	tileset := Tileset(name)
	_, ok := tilesetDimensions[tileset]
	return tileset, ok
}

func (t Tileset) AtlasName() string {
	return string(t) + "-stadtfld"
}

func (t Tileset) Dimensions() (width, height int, ok bool) {
	dimensions, ok := tilesetDimensions[t]
	return dimensions[0], dimensions[1], ok
}

func SetTileset(tileset Tileset) {
	if width, height, ok := tileset.Dimensions(); ok {
		TileWidth = width
		TileHeight = height
	}
}
