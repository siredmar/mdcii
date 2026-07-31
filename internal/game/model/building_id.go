package model

import "strconv"

// BuildingID is an opaque domain identifier. Importers choose namespaced IDs;
// runtime systems compare and store them without interpreting their source.
type BuildingID string

// NewBuildingID creates a stable namespaced ID for a loader or catalog.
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
