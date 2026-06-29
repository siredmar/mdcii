package game

import "github.com/siredmar/mdcii-engine/internal/core"

var defaultAtlasBuildingIDs = map[core.BuildingType]int{
	core.Harbor:      315,
	core.Marketplace: 501,
	core.House:       121,
	core.FisherHut:   513,
	core.Woodcutter:  521,
}

func AtlasBuildingIDForType(btype core.BuildingType) (int, bool) {
	id, ok := defaultAtlasBuildingIDs[btype]
	return id, ok
}

func RotatedFootprint(width, height, rot int) (int, int) {
	if rot%2 != 0 {
		return height, width
	}
	return width, height
}
