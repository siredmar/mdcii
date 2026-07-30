package model

import "strconv"

// BuildingID is an opaque domain identifier. Importers choose namespaced IDs;
// runtime systems compare and store them without interpreting their source.
type BuildingID string

// NewBuildingID creates a stable namespaced ID for a loader or catalog. Runtime
// systems treat the resulting value as opaque.
func NewBuildingID(namespace string, sourceID int) BuildingID {
	return BuildingID(namespace + ":" + strconv.Itoa(sourceID))
}

const (
	Harbor      BuildingID = "builtin:harbor"
	Marketplace BuildingID = "builtin:marketplace"
	House       BuildingID = "builtin:house"
	FisherHut   BuildingID = "builtin:fisher-hut"
	Woodcutter  BuildingID = "builtin:woodcutter"
	Farm        BuildingID = "builtin:farm"
	Road        BuildingID = "builtin:road"
	Tree        BuildingID = "builtin:tree"
	Field       BuildingID = "builtin:field"
)

// BuildingProduction contains the subset of decoded production data used by
// generic building systems.
type BuildingProduction struct {
	Radius int
}

// BuildingDef is the runtime definition of one building. Its identity is
// source-neutral; loaders may populate additional decoded gameplay metadata.
type BuildingDef struct {
	Type       BuildingID
	Name       string
	Width      int
	Height     int
	Production BuildingProduction
	MaxCarts   int
	AtlasID    int

	// RoadVariants contains straight, corner, T-junction, and crossing IDs.
	// Empty means the building has no data-driven road family.
	RoadVariants [4]BuildingID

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

// BuildingDefs is the active definition registry. Importers reset it to
// bootstrap definitions before adding decoded entries.
var BuildingDefs = newBootstrapBuildingDefs()

func ResetBuildingDefs() {
	BuildingDefs = newBootstrapBuildingDefs()
}

func RegisterBuildingDef(def BuildingDef) {
	BuildingDefs[def.Type] = def
}
