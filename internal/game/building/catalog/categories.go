package catalog

type Public struct {
	Category
	Residence, Marketplace, Chapel, Tavern, School, FireStation, Doctor Building
	Church, Bathhouse, University, Theater, Palace, Cathedral           Building
	TriumphalArch, Monument                                             Building
}

type Agriculture struct {
	Category
	Forester, HuntingLodge, SheepFarm, CattleFarm, GrainFarm               Building
	TobaccoFarm, SugarcaneFarm, SpiceFarm, Vineyard, CottonFarm, CocoaFarm Building
	TreeField, PastureField, GrainField, TobaccoField, SugarcaneField      Building
	SpiceField, GrapeField, CottonField, CocoaField                        Building
}

type Production struct {
	Category
	WeavingHut, Butcher, Stonemason, Mill, Bakery, RumDistillery Building
	TobaccoWorks, OreSmelter, ToolSmith, SwordSmith, WeavingMill Building
	Tailor, CannonFoundry, Goldsmith, MusketMaker                Building
}

type Mining struct {
	Category
	Quarry, OreMine, DeepOreMine, GoldMine Building
}

type Harbor struct {
	Category
	Warehouse, FisherHut, Pier, SmallShipyard, LargeShipyard Building
}

type Streets struct {
	Category
	DirtRoad, PavedRoad, WoodenBridge, StoneBridge Building
	PlazaI, PlazaII, PlazaIII                      Building
}

type Military struct {
	Category
	Palisade, WoodenGate, WoodenWatchtower, StoneWall, Gate Building
	Watchtower, Castle, LargeCastle, Fortress               Building
}

type Categories struct {
	Public      Public
	Agriculture Agriculture
	Production  Production
	Mining      Mining
	Harbor      Harbor
	Streets     Streets
	Military    Military
}
