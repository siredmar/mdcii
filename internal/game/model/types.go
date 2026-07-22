package model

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

	CODID          int
	Kind           string
	BuildSample    string
	ProductionKind string
	BuildingGroup  int
	RawMaterial    string
	Produces       string
	ProduceAmount  float64
	Inputs         map[string]float64
	Capacity       float64
	Interval       float64
	AnimationMode  int
	AnimationSteps int
	// AnimationTime is the raw haeuser.cod AnimTime value in milliseconds.
	AnimationTime int
	// GrowthDuration is the number of seconds between growth frames. It is
	// derived from HAUS_PRODTYP.Interval and AnimationSteps for forest fields.
	GrowthDuration  float64
	DepositResource string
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
// runtime, so the game model can be driven by the Anno COD adapter without
// importing format packages.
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
