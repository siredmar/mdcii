package model

// newBootstrapBuildingDefs returns the minimal definitions needed when no Anno
// installation is loaded. These are fallbacks, not the original-game catalog.
func newBootstrapBuildingDefs() map[BuildingType]BuildingDef {
	return map[BuildingType]BuildingDef{
		Harbor:      {Type: Harbor, Name: "Harbor", Width: 2, Height: 3, Production: BuildingProduction{Radius: 16}, MaxCarts: 2},
		Marketplace: {Type: Marketplace, Name: "Marketplace", Width: 4, Height: 3, Production: BuildingProduction{Radius: 15}, MaxCarts: 1},
		House:       {Type: House, Name: "House", Width: 2, Height: 2, Production: BuildingProduction{Radius: 6}},
		FisherHut:   {Type: FisherHut, Name: "Fisher Hut", Width: 1, Height: 1, Production: BuildingProduction{Radius: 5}},
		Woodcutter:  {Type: Woodcutter, Name: "Woodcutter", Width: 2, Height: 2, Production: BuildingProduction{Radius: 3}},
		Farm:        {Type: Farm, Name: "Farm", Width: 3, Height: 2, Production: BuildingProduction{Radius: 4}},
		Road:        {Type: Road, Name: "Road", Width: 1, Height: 1},
		Tree:        {Type: Tree, Name: "Tree", Width: 1, Height: 1},
		Field:       {Type: Field, Name: "Field", Width: 1, Height: 1},
	}
}
