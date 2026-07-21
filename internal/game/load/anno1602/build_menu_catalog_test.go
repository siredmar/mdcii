package anno1602

import (
	"reflect"
	"testing"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestBuildMenuCatalogDerivesBarracksFromHouseProduction(t *testing.T) {
	duplicate := residenceFixture(7302, barracksBuildingGroup)
	codCatalog := &buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{
			residenceFixture(7302, barracksBuildingGroup),
			residenceFixture(7301, barracksBuildingGroup),
			residenceFixture(7401, barracksBuildingGroup+1),
			{Id: 7501, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypMarket, BGruppe: barracksBuildingGroup}},
			nil,
		},
		Buildings: map[int]*buildingscod.Building{
			duplicate.Id: duplicate,
			7303:         residenceFixture(7303, barracksBuildingGroup),
		},
	}

	catalog, err := BuildMenuCatalog(codCatalog)
	if err != nil {
		t.Fatal(err)
	}
	residence, ok := catalog.Building(buildingcatalog.BuildingResidence)
	if !ok {
		t.Fatal("residence is missing")
	}
	var got []int
	for _, variant := range residence.PlacementVariants() {
		codID, ok := core.CODIDForBuildingType(variant.Placement.BuildingType)
		if !ok || variant.Graphic.AtlasID != codID {
			t.Fatalf("invalid derived variant: %+v", variant)
		}
		got = append(got, codID)
	}
	if want := []int{7301, 7302, 7303}; !reflect.DeepEqual(got, want) {
		t.Fatalf("derived barracks COD IDs = %v, want %v", got, want)
	}
}

func TestBuildMenuCatalogRejectsMissingBarracks(t *testing.T) {
	_, err := BuildMenuCatalog(&buildingscod.Buildings{})
	if err == nil {
		t.Fatal("missing barracks metadata was accepted")
	}
}

func residenceFixture(codID, buildingGroup int) *buildingscod.Building {
	return &buildingscod.Building{
		Id: codID,
		HouseProduction: buildingscod.HouseProductionType{
			Kind:    buildingscod.ProdtypResidence,
			BGruppe: buildingGroup,
		},
	}
}
