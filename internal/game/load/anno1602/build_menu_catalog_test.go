package anno1602

import (
	"reflect"
	"testing"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestBuildMenuCatalogUsesOnlyBGruppeOneResidences(t *testing.T) {
	duplicate := residenceFixture(7302, residenceBuildingGroup)
	codCatalog := &buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{
			residenceFixture(7302, residenceBuildingGroup),
			residenceFixture(7301, residenceBuildingGroup),
			residenceFixture(7400, residenceBuildingGroup-1),
			residenceFixture(7401, residenceBuildingGroup+1),
			{Id: 7501, HouseProduction: buildingscod.HouseProductionType{Kind: buildingscod.ProdtypMarket, BGruppe: residenceBuildingGroup}},
			nil,
		},
		Buildings: map[int]*buildingscod.Building{
			duplicate.Id: duplicate,
			7303:         residenceFixture(7303, residenceBuildingGroup),
			7402:         residenceFixture(7402, residenceBuildingGroup+1),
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
		t.Fatalf("BGruppe 1 residence COD IDs = %v, want %v", got, want)
	}
}

func TestBuildMenuCatalogRejectsMissingBGruppeOneResidence(t *testing.T) {
	_, err := BuildMenuCatalog(&buildingscod.Buildings{
		BuildingsVector: []*buildingscod.Building{
			residenceFixture(7400, residenceBuildingGroup-1),
			residenceFixture(7401, residenceBuildingGroup+1),
		},
	})
	if err == nil {
		t.Fatal("catalog without a BGruppe 1 residence was accepted")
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
