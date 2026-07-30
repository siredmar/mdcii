package model

// BuildingProduction contains the subset of decoded production data used by
// generic building systems.
type BuildingProduction struct {
	Radius int
}

// BuildingDef is the runtime definition of one building. COD-backed entries
// are registered by the Anno loader; bootstrap entries live separately in
// building_fallbacks.go.
type BuildingDef struct {
	Type       BuildingType
	Name       string
	Width      int
	Height     int
	Production BuildingProduction
	MaxCarts   int

	CODID           int
	Kind            string
	BuildSample     string
	ProductionKind  string
	BuildingGroup   int
	RawMaterial     Ware
	Produces        Ware
	ProduceAmount   float64
	Inputs          map[Ware]float64
	Capacity        float64
	Interval        float64
	AnimationMode   int
	AnimationSteps  int
	AnimationTime   int
	GrowthDuration  float64
	DepositResource Ware
}

// BuildingDefs is the active definition registry. An Anno catalog load resets
// it to bootstrap definitions before adding every decoded COD entry.
var BuildingDefs = newBootstrapBuildingDefs()

func ResetBuildingDefs() {
	BuildingDefs = newBootstrapBuildingDefs()
}

func RegisterBuildingDef(def BuildingDef) {
	BuildingDefs[def.Type] = def
}
