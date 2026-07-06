package core

// TileWidth and TileHeight are the isometric tile dimensions in pixels for the
// active tileset. They default to the large "gfx" tileset (64x32) and are
// switched at startup via SetTileset before any rendering happens. They are
// package variables (not constants) so the original game's three zoom-level
// tilesets can be selected at runtime.
var (
	TileWidth  = 64
	TileHeight = 32
)

// Tileset identifies one of the original game's three tilesets, which the
// original used as fixed zoom levels. Each has its own texture atlas and tile
// size: gfx is the large default, mgfx medium, sgfx small.
type Tileset string

const (
	TilesetGfx  Tileset = "gfx"
	TilesetMgfx Tileset = "mgfx"
	TilesetSgfx Tileset = "sgfx"
)

// tilesetDims maps each tileset to its isometric tile dimensions (pixels).
var tilesetDims = map[Tileset][2]int{
	TilesetGfx:  {64, 32},
	TilesetMgfx: {32, 16},
	TilesetSgfx: {16, 8},
}

// ParseTileset validates a tileset name and returns the corresponding Tileset.
// The second return is false for an unknown name.
func ParseTileset(name string) (Tileset, bool) {
	t := Tileset(name)
	if _, ok := tilesetDims[t]; ok {
		return t, true
	}
	return "", false
}

// AtlasName returns the bundled texture-atlas name/prefix for the tileset
// (e.g. "gfx-stadtfld").
func (t Tileset) AtlasName() string {
	return string(t) + "-stadtfld"
}

// SetTileset switches the active tile dimensions to those of the given tileset.
// It must be called once at startup, before any tile projection or rendering,
// since TileWidth/TileHeight are read throughout the render path. Unknown
// tilesets leave the current dimensions unchanged.
func SetTileset(t Tileset) {
	if dims, ok := tilesetDims[t]; ok {
		TileWidth = dims[0]
		TileHeight = dims[1]
	}
}

type WareType int

const (
	Tools WareType = iota
	Wood
	Food
	Stone
	Denim
	Cotton
)

var WareNames = map[WareType]string{
	Tools:  "Tools",
	Wood:   "Wood",
	Food:   "Food",
	Stone:  "Stone",
	Denim:  "Denim",
	Cotton: "Cotton",
}

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

type TileCoord struct {
	X, Y int
}

type WorldPos struct {
	X, Y float64
}

type BuildingType int

const (
	Harbor BuildingType = iota
	Marketplace
	House
	FisherHut
	Woodcutter
	Farm
	Road
	Tree
	Field
)

const codBuildingTypeOffset BuildingType = 100000

func BuildingTypeForCODID(codID int) BuildingType {
	return codBuildingTypeOffset + BuildingType(codID)
}

func CODIDForBuildingType(t BuildingType) (int, bool) {
	if t < codBuildingTypeOffset {
		return 0, false
	}
	return int(t - codBuildingTypeOffset), true
}

func IsCODBuildingType(t BuildingType) bool {
	_, ok := CODIDForBuildingType(t)
	return ok
}

// BuildingProduction holds gameplay values taken over from the original
// haeuser.cod HouseProductionType, adopted field-by-field as needed.
type BuildingProduction struct {
	Radius int // influence/build radius in tiles (cod HAUS_PRODTYP Radius)
}

type BuildingDef struct {
	Type       BuildingType
	Name       string
	Width      int
	Height     int
	Production BuildingProduction
	MaxCarts   int

	CODID                  int
	Kind                   string
	BuildSample            string
	ProductionKind         string
	RawMaterial            string
	Produces               string
	ProduceAmount          float64
	Inputs                 map[string]float64
	Capacity               float64
	Interval               float64
	AnimationMode          int
	AnimationSteps         int
	AnimationFrameDuration float64
	DepositResource        string
}

var BuildingDefs = map[BuildingType]BuildingDef{
	// Production.Radius holds the real coverage radius (Einzugsbereich) from the
	// original haeuser.cod: Kontor/Markt reach farthest, houses and producers
	// less. These are used directly for player-placed buildings and act as the
	// fallback when cod injection is skipped. ApplyBuildingRadii overrides them
	// from the live catalog when it supplies a non-zero value.
	Harbor:      {Type: Harbor, Name: "Harbor", Width: 2, Height: 3, Production: BuildingProduction{Radius: 16}, MaxCarts: 2},
	Marketplace: {Type: Marketplace, Name: "Marketplace", Width: 4, Height: 3, Production: BuildingProduction{Radius: 15}, MaxCarts: 1},
	House:       {Type: House, Name: "House", Width: 2, Height: 2, Production: BuildingProduction{Radius: 6}},
	FisherHut:   {Type: FisherHut, Name: "Fisher Hut", Width: 1, Height: 1, Production: BuildingProduction{Radius: 5}},
	Woodcutter:  {Type: Woodcutter, Name: "Woodcutter", Width: 2, Height: 2, Production: BuildingProduction{Radius: 3}},
	Farm:        {Type: Farm, Name: "Farm", Width: 3, Height: 2, Production: BuildingProduction{Radius: 4}},
	Road:        {Type: Road, Name: "Road", Width: 1, Height: 1},
	Tree:        {Type: Tree, Name: "Tree", Width: 1, Height: 1},
	Field:       {Type: Field, Name: "Field", Width: 1, Height: 1},
}

// SetBuildingRadius injects the influence/build radius for a building type at
// runtime, so core can be driven by the original cod catalog without importing
// pkg/cod.
func SetBuildingRadius(t BuildingType, radius int) {
	def := BuildingDefs[t]
	def.Production.Radius = radius
	BuildingDefs[t] = def
}

func RegisterBuildingDef(def BuildingDef) {
	BuildingDefs[def.Type] = def
}

type WareSlot struct {
	Type   WareType
	Amount float64
	Max    float64
}
