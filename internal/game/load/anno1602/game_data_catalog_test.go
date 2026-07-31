package anno1602

import (
	"testing"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	haeusercache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/buildings"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestGameDataCatalogTranslatesCompleteNeutralDefinition(t *testing.T) {
	entry := &buildingscod.Building{
		Id:              4242,
		BuildSample:     buildingscod.BuildSampleMill,
		Kind:            buildingscod.KindBuilding,
		Size:            buildingscod.BuildingSize{W: 2, H: 3},
		AnimationTime:   12,
		AnimationAmount: 4,
		HouseBuildCosts: buildingscod.HouseBuildCosts{Money: 100, Tools: 2, Wood: 3, Stone: 4, Canons: 5},
		HouseProduction: buildingscod.HouseProductionType{
			Kind:      buildingscod.ProdtypCraftsmanship,
			Radius:    7,
			Prodmenge: 2,
			Maxlager:  9,
			Interval:  15,
			Ware:      buildingscod.WareFood,
			Rohstoff:  buildingscod.RawMaterialGrain,
			Rohmenge:  3,
			Workmenge: 2,
			Figuranz:  6,
			BGruppe:   8,
		},
	}
	source := haeusercache.Source{
		Catalog: &buildingscod.Buildings{
			Buildings:       map[int]*buildingscod.Building{entry.Id: entry},
			BuildingsVector: []*buildingscod.Building{entry},
		},
		SHA256:       "raw-hash",
		ParsedSHA256: "parsed-hash",
	}

	catalog, err := GameDataCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	definition, ok := catalog.Definition(buildingID(entry.Id))
	if !ok {
		t.Fatalf("missing definition %q", buildingID(entry.Id))
	}
	if definition.Width != 2 || definition.Height != 3 || definition.VisualID != entry.Id {
		t.Fatalf("definition geometry/visual = %+v", definition)
	}
	if definition.Archetype != string(entry.BuildSample) {
		t.Fatalf("definition archetype = %q, want %q", definition.Archetype, entry.BuildSample)
	}
	if definition.Production.Kind != building.ProductionProducer || definition.Production.Radius != 7 {
		t.Fatalf("production = %+v", definition.Production)
	}
	if definition.Construction.Wares[model.WareTool] != 2 || definition.Construction.Wares[model.WareCannons] != 5 {
		t.Fatalf("construction = %+v", definition.Construction)
	}
	if catalog.Source.SHA256 != source.SHA256 || catalog.Source.ParsedSHA256 != source.ParsedSHA256 {
		t.Fatalf("source = %+v", catalog.Source)
	}
}

func TestGameDataCatalogIncludesMapOnlyEntriesOnce(t *testing.T) {
	entry := &buildingscod.Building{Id: 17, Size: buildingscod.BuildingSize{W: 1, H: 1}}
	catalog, err := GameDataCatalog(haeusercache.Source{
		Catalog:      &buildingscod.Buildings{Buildings: map[int]*buildingscod.Building{entry.Id: entry}},
		SHA256:       "raw",
		ParsedSHA256: "parsed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(catalog.All()); got != 1 {
		t.Fatalf("definition count = %d, want 1", got)
	}
}
