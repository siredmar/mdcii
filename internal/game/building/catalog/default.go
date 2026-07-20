package catalog

import model "github.com/siredmar/mdcii-engine/internal/game/model"

func Default() Catalog {
	public := Public{
		Residence:     residence(BuildingResidence, 606),
		Marketplace:   original(BuildingMarketplace, 809, PlacementBuilding),
		Chapel:        original(BuildingChapel, 803, PlacementBuilding),
		Tavern:        original(BuildingTavern, 807, PlacementBuilding),
		School:        original(BuildingSchool, 821, PlacementBuilding),
		FireStation:   original(BuildingFireStation, 811, PlacementBuilding),
		Doctor:        original(BuildingDoctor, 817, PlacementBuilding),
		Church:        original(BuildingChurch, 805, PlacementBuilding),
		Bathhouse:     original(BuildingBathhouse, 813, PlacementBuilding),
		University:    original(BuildingUniversity, 819, PlacementBuilding),
		Theater:       original(BuildingTheater, 815, PlacementBuilding),
		Palace:        original(BuildingPalace, 831, PlacementBuilding),
		Cathedral:     original(BuildingCathedral, 801, PlacementBuilding),
		TriumphalArch: original(BuildingTriumphalArch, 853, PlacementBuilding),
		Monument:      original(BuildingMonument, 851, PlacementBuilding),
	}
	public.Category = category(CategoryPublic,
		public.Residence, public.Marketplace, public.Chapel, public.Tavern,
		public.School, public.FireStation, public.Doctor, public.Church,
		public.Bathhouse, public.University, public.Theater, public.Palace,
		public.Cathedral, public.TriumphalArch, public.Monument)

	agriculture := Agriculture{
		Forester:       original(BuildingForester, 2001, PlacementBuilding),
		HuntingLodge:   original(BuildingHuntingLodge, 2003, PlacementBuilding),
		SheepFarm:      original(BuildingSheepFarm, 1515, PlacementBuilding),
		CattleFarm:     original(BuildingCattleFarm, 1513, PlacementBuilding),
		GrainFarm:      original(BuildingGrainFarm, 1503, PlacementBuilding),
		TobaccoFarm:    original(BuildingTobaccoFarm, 1507, PlacementBuilding),
		SugarcaneFarm:  original(BuildingSugarcaneFarm, 1511, PlacementBuilding),
		SpiceFarm:      original(BuildingSpiceFarm, 1501, PlacementBuilding),
		Vineyard:       original(BuildingVineyard, 1517, PlacementBuilding),
		CottonFarm:     original(BuildingCottonFarm, 1505, PlacementBuilding),
		CocoaFarm:      original(BuildingCocoaFarm, 1509, PlacementBuilding),
		TreeField:      original(BuildingTreeField, 1303, PlacementField),
		PastureField:   original(BuildingPastureField, 1801, PlacementField),
		GrainField:     original(BuildingGrainField, 1301, PlacementField),
		TobaccoField:   original(BuildingTobaccoField, 1335, PlacementField),
		SugarcaneField: original(BuildingSugarcaneField, 1339, PlacementField),
		SpiceField:     original(BuildingSpiceField, 1341, PlacementField),
		GrapeField:     original(BuildingGrapeField, 1343, PlacementField),
		CottonField:    original(BuildingCottonField, 1331, PlacementField),
		CocoaField:     original(BuildingCocoaField, 1337, PlacementField),
	}
	agriculture.Category = category(CategoryAgriculture,
		agriculture.Forester, agriculture.HuntingLodge, agriculture.SheepFarm,
		agriculture.CattleFarm, agriculture.GrainFarm, agriculture.TobaccoFarm,
		agriculture.SugarcaneFarm, agriculture.SpiceFarm, agriculture.Vineyard,
		agriculture.CottonFarm, agriculture.CocoaFarm, agriculture.TreeField,
		agriculture.PastureField, agriculture.GrainField, agriculture.TobaccoField,
		agriculture.SugarcaneField, agriculture.SpiceField, agriculture.GrapeField,
		agriculture.CottonField, agriculture.CocoaField)

	production := Production{
		WeavingHut:    original(BuildingWeavingHut, 507, PlacementBuilding),
		Butcher:       original(BuildingButcher, 511, PlacementBuilding),
		Stonemason:    original(BuildingStonemason, 513, PlacementBuilding),
		Mill:          original(BuildingMill, 501, PlacementBuilding),
		Bakery:        original(BuildingBakery, 503, PlacementBuilding),
		RumDistillery: original(BuildingRumDistillery, 519, PlacementBuilding),
		TobaccoWorks:  original(BuildingTobaccoWorks, 525, PlacementBuilding),
		OreSmelter:    original(BuildingOreSmelter, 521, PlacementBuilding),
		ToolSmith:     original(BuildingToolSmith, 515, PlacementBuilding),
		SwordSmith:    original(BuildingSwordSmith, 517, PlacementBuilding),
		WeavingMill:   original(BuildingWeavingMill, 531, PlacementBuilding),
		Tailor:        original(BuildingTailor, 505, PlacementBuilding),
		CannonFoundry: original(BuildingCannonFoundry, 527, PlacementBuilding),
		Goldsmith:     original(BuildingGoldsmith, 533, PlacementBuilding),
		MusketMaker:   original(BuildingMusketMaker, 529, PlacementBuilding),
	}
	production.Category = category(CategoryProduction,
		production.WeavingHut, production.Butcher, production.Stonemason,
		production.Mill, production.Bakery, production.RumDistillery,
		production.TobaccoWorks, production.OreSmelter, production.ToolSmith,
		production.SwordSmith, production.WeavingMill, production.Tailor,
		production.CannonFoundry, production.Goldsmith, production.MusketMaker)

	mining := Mining{
		Quarry:      original(BuildingQuarry, 2407, PlacementBuilding),
		OreMine:     original(BuildingOreMine, 2401, PlacementBuilding),
		DeepOreMine: original(BuildingDeepOreMine, 2403, PlacementBuilding),
		GoldMine:    original(BuildingGoldMine, 2405, PlacementBuilding),
	}
	mining.Category = category(CategoryMining, mining.Quarry, mining.OreMine, mining.DeepOreMine, mining.GoldMine)

	harbor := Harbor{
		Warehouse:     original(BuildingWarehouse, 2101, PlacementBuilding),
		FisherHut:     original(BuildingFisherHut, 1075, PlacementBuilding),
		Pier:          original(BuildingPier, 1073, PlacementBuilding),
		SmallShipyard: original(BuildingSmallShipyard, 2115, PlacementBuilding),
		LargeShipyard: original(BuildingLargeShipyard, 2111, PlacementBuilding),
	}
	harbor.Category = category(CategoryHarbor, harbor.Warehouse, harbor.FisherHut, harbor.Pier, harbor.SmallShipyard, harbor.LargeShipyard)

	streets := Streets{
		DirtRoad:     original(BuildingDirtRoad, 411, PlacementRoad),
		PavedRoad:    original(BuildingPavedRoad, 401, PlacementRoad),
		WoodenBridge: original(BuildingWoodenBridge, 1601, PlacementBridge),
		StoneBridge:  original(BuildingStoneBridge, 1603, PlacementBridge),
		PlazaI:       original(BuildingPlazaI, 421, PlacementRoad),
		PlazaII:      original(BuildingPlazaII, 422, PlacementRoad),
		PlazaIII:     original(BuildingPlazaIII, 423, PlacementRoad),
	}
	streets.Category = category(CategoryStreets, streets.DirtRoad, streets.PavedRoad, streets.WoodenBridge, streets.StoneBridge, streets.PlazaI, streets.PlazaII, streets.PlazaIII)

	military := Military{
		Palisade:         original(BuildingPalisade, 2521, PlacementWall),
		WoodenGate:       original(BuildingWoodenGate, 1404, PlacementWall),
		WoodenWatchtower: original(BuildingWoodWatchtower, 1405, PlacementBuilding),
		StoneWall:        original(BuildingStoneWall, 2501, PlacementWall),
		Gate:             original(BuildingGate, 304, PlacementWall),
		Watchtower:       original(BuildingWatchtower, 305, PlacementBuilding),
		Castle:           original(BuildingCastle, 311, PlacementBuilding),
		LargeCastle:      original(BuildingLargeCastle, 313, PlacementBuilding),
		Fortress:         original(BuildingFortress, 315, PlacementBuilding),
	}
	military.Category = category(CategoryMilitary,
		military.Palisade, military.WoodenGate, military.WoodenWatchtower,
		military.StoneWall, military.Gate, military.Watchtower, military.Castle,
		military.LargeCastle, military.Fortress)

	categories := Categories{
		Public: public, Agriculture: agriculture, Production: production,
		Mining: mining, Harbor: harbor, Streets: streets, Military: military,
	}
	return newCatalog(categories, []Category{
		public.Category, agriculture.Category, production.Category, mining.Category,
		harbor.Category, streets.Category, military.Category,
	})
}

func original(id BuildingID, codID int, kind PlacementKind) Building {
	return Building{
		ID: id,
		Placement: PlacementRef{
			BuildingType: model.BuildingTypeForCODID(codID),
			Kind:         kind,
		},
		Graphic: GraphicRef{AtlasID: codID},
	}
}

func residence(id BuildingID, codID int) Building {
	building := original(id, codID, PlacementBuilding)
	building.Progression = &ProgressionRef{Family: "residence", InitialTier: "barracks"}
	return building
}

func category(id CategoryID, buildings ...Building) Category {
	return Category{ID: id, Buildings: buildings}
}
