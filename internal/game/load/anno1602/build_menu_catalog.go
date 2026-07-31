package anno1602

import (
	"fmt"
	"sort"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

const residenceBuildingGroup = 1

func BuildMenuCatalog(codCatalog *buildingscod.Buildings) (buildingcatalog.Catalog, error) {
	codIDs := residenceVisualIDs(codCatalog)
	if len(codIDs) == 0 {
		return buildingcatalog.Catalog{}, fmt.Errorf("haeuser.cod contains no residence with BGruppe %d", residenceBuildingGroup)
	}
	return buildingcatalog.DefaultWithSource(func(_ buildingcatalog.BuildingID, atlasID int) model.BuildingID {
		return buildingID(atlasID)
	}, codIDs)
}

func residenceVisualIDs(codCatalog *buildingscod.Buildings) []int {
	if codCatalog == nil {
		return nil
	}

	seen := make(map[int]struct{})
	add := func(building *buildingscod.Building) {
		if building == nil || building.Id <= 0 ||
			building.HouseProduction.Kind != buildingscod.ProdtypResidence ||
			building.HouseProduction.BGruppe != residenceBuildingGroup {
			return
		}
		seen[building.Id] = struct{}{}
	}
	for _, building := range codCatalog.BuildingsVector {
		add(building)
	}
	for _, building := range codCatalog.Buildings {
		add(building)
	}

	codIDs := make([]int, 0, len(seen))
	for codID := range seen {
		codIDs = append(codIDs, codID)
	}
	sort.Ints(codIDs)
	return codIDs
}
