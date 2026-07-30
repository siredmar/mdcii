package model

type BuildingType int

// Bootstrap building types support generated maps and tests without original
// game data. Loaded Anno buildings use their COD-derived type instead.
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
