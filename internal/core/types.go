package core

const (
	TileWidth  = 64
	TileHeight = 32
)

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
	Road
	Tree
)

type BuildingDef struct {
	Type       BuildingType
	Name       string
	Width      int
	Height     int
	BuildRange int
	MaxCarts   int
}

var BuildingDefs = map[BuildingType]BuildingDef{
	Harbor:      {Type: Harbor, Name: "Harbor", Width: 2, Height: 3, BuildRange: 10, MaxCarts: 2},
	Marketplace: {Type: Marketplace, Name: "Marketplace", Width: 4, Height: 3, BuildRange: 8, MaxCarts: 2},
	House:       {Type: House, Name: "House", Width: 2, Height: 2},
	FisherHut:   {Type: FisherHut, Name: "Fisher Hut", Width: 1, Height: 1},
	Woodcutter:  {Type: Woodcutter, Name: "Woodcutter", Width: 2, Height: 2},
	Road:        {Type: Road, Name: "Road", Width: 1, Height: 1},
	Tree:        {Type: Tree, Name: "Tree", Width: 1, Height: 1},
}

type WareSlot struct {
	Type   WareType
	Amount float64
	Max    float64
}
