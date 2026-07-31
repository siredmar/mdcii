package testsupport

import (
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/model"
)

// GameDataCatalog returns the small neutral catalog used by isolated game
// tests. Production code always imports a complete catalog from game data.
func GameDataCatalog(extra ...building.Definition) *building.Catalog {
	definitions := []building.Definition{
		{ID: model.Harbor, Name: "Harbor", Kind: building.KindBuilding, Width: 2, Height: 3, MaxCarts: 2, VisualID: 2101, Production: building.Production{Kind: building.ProductionMarket, Radius: 16, Capacity: 50}},
		{ID: model.Marketplace, Name: "Marketplace", Kind: building.KindBuilding, Width: 4, Height: 3, MaxCarts: 1, VisualID: 809, Production: building.Production{Kind: building.ProductionMarket, Radius: 15, Capacity: 50}},
		{ID: model.House, Name: "House", Kind: building.KindBuilding, Width: 2, Height: 2, VisualID: 606, Production: building.Production{Kind: building.ProductionResidence, Radius: 6}},
		{ID: model.FisherHut, Name: "Fisher Hut", Kind: building.KindBuilding, Width: 1, Height: 1, VisualID: 1075, Production: building.Production{Kind: building.ProductionFishery, Radius: 5, Produces: model.WareFood, ProduceAmount: 1, Capacity: 4, Interval: 28}},
		{ID: model.Woodcutter, Name: "Woodcutter", Kind: building.KindBuilding, Width: 2, Height: 2, VisualID: 2001, Production: building.Production{Kind: building.ProductionPlantation, Radius: 3, RawMaterial: "Tree", Produces: model.WareWood, Capacity: 4}},
		{ID: model.Farm, Name: "Farm", Kind: building.KindBuilding, Width: 3, Height: 2, VisualID: 2001, Production: building.Production{Kind: building.ProductionPlantation, Radius: 4, RawMaterial: model.WareGrain, Produces: model.WareGrain, Capacity: 4}},
		{ID: model.Road, Name: "Road", Kind: building.KindRoad, Width: 1, Height: 1},
		{ID: model.Tree, Name: "Tree", Kind: building.KindTree, Width: 1, Height: 1, VisualID: 2001},
		{ID: model.Field, Name: "Field", Kind: building.KindField, Width: 1, Height: 1, VisualID: 2001},
	}
	byID := make(map[model.BuildingID]int, len(definitions)+len(extra))
	for index, definition := range definitions {
		byID[definition.ID] = index
	}
	for _, definition := range extra {
		if _, exists := byID[definition.ID]; exists {
			continue
		}
		byID[definition.ID] = len(definitions)
		definitions = append(definitions, definition)
	}
	catalog, err := building.NewCatalog("test-v1", building.Source{Format: "test", SHA256: "test", ParsedSHA256: "test"}, definitions)
	if err != nil {
		panic(err)
	}
	return catalog
}
