package catalog

import (
	"fmt"

	model "github.com/siredmar/mdcii-engine/internal/game/model"
)

func Default() Catalog {
	return defaultCatalog(nil, nil)
}

type PlacementResolver func(BuildingID, int) model.BuildingID

func DefaultWithSource(resolve PlacementResolver, residenceAtlasIDs []int) (Catalog, error) {
	if resolve == nil {
		return Catalog{}, fmt.Errorf("building placement resolver is required")
	}
	if len(residenceAtlasIDs) == 0 {
		return Catalog{}, fmt.Errorf("residence atlas IDs are required")
	}
	return defaultCatalog(resolve, residenceAtlasIDs), nil
}

func defaultCatalog(resolve PlacementResolver, residenceAtlasIDs []int) Catalog {
	original := func(id BuildingID, atlasID int, kind PlacementKind) Building {
		placementID := model.BuildingID("catalog:" + string(id))
		if resolve != nil {
			placementID = resolve(id, atlasID)
		}
		return Building{
			ID:        id,
			Placement: PlacementRef{BuildingID: placementID, Kind: kind},
			Graphic:   GraphicRef{AtlasID: atlasID},
		}
	}

	residenceBuilding := fallbackResidence(BuildingResidence)
	if len(residenceAtlasIDs) != 0 {
		residenceBuilding = original(BuildingResidence, residenceAtlasIDs[0], PlacementBuilding)
		for _, atlasID := range residenceAtlasIDs[1:] {
			variant := original(BuildingResidence, atlasID, PlacementBuilding)
			residenceBuilding.Variants = append(residenceBuilding.Variants, BuildingVariant{
				Placement: variant.Placement,
				Graphic:   variant.Graphic,
			})
		}
	}
	residenceBuilding.Progression = &ProgressionRef{Family: "residence", InitialTier: "barracks"}

	public := Public{
		Residence:     residenceBuilding,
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
	public.Category = category(CategoryPublic, 4, 4,
		slot(0, 0, &public.Residence), slot(1, 0, &public.Marketplace), slot(2, 0, &public.Chapel), slot(3, 0, &public.Tavern),
		slot(0, 1, &public.School), slot(1, 1, &public.FireStation), slot(2, 1, &public.Doctor), slot(3, 1, &public.Church),
		slot(0, 2, &public.Bathhouse), slot(1, 2, &public.University), slot(2, 2, &public.Theater), slot(3, 2, &public.Palace),
		slot(0, 3, &public.Cathedral), slot(1, 3, &public.TriumphalArch), slot(2, 3, &public.Monument))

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
	agriculture.Category = category(CategoryAgriculture, 4, 5,
		slot(0, 0, &agriculture.Forester), slot(1, 0, &agriculture.HuntingLodge), slot(2, 0, &agriculture.SheepFarm), slot(3, 0, &agriculture.CattleFarm),
		slot(0, 1, &agriculture.GrainFarm), slot(1, 1, &agriculture.TobaccoFarm), slot(2, 1, &agriculture.SugarcaneFarm), slot(3, 1, &agriculture.SpiceFarm),
		slot(0, 2, &agriculture.Vineyard), slot(1, 2, &agriculture.CottonFarm), slot(2, 2, &agriculture.CocoaFarm), slot(3, 2, &agriculture.TreeField),
		slot(0, 3, &agriculture.PastureField), slot(1, 3, &agriculture.GrainField), slot(2, 3, &agriculture.TobaccoField), slot(3, 3, &agriculture.SugarcaneField),
		slot(0, 4, &agriculture.SpiceField), slot(1, 4, &agriculture.GrapeField), slot(2, 4, &agriculture.CottonField), slot(3, 4, &agriculture.CocoaField))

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
	production.Category = category(CategoryProduction, 4, 4,
		slot(0, 0, &production.WeavingHut), slot(1, 0, &production.Butcher), slot(2, 0, &production.Stonemason), slot(3, 0, &production.Mill),
		slot(0, 1, &production.Bakery), slot(1, 1, &production.RumDistillery), slot(2, 1, &production.TobaccoWorks), slot(3, 1, &production.OreSmelter),
		slot(0, 2, &production.ToolSmith), slot(1, 2, &production.SwordSmith), slot(2, 2, &production.WeavingMill), slot(3, 2, &production.Tailor),
		slot(0, 3, &production.CannonFoundry), slot(1, 3, &production.Goldsmith), slot(2, 3, &production.MusketMaker))

	mining := Mining{
		Quarry:      original(BuildingQuarry, 2407, PlacementBuilding),
		OreMine:     original(BuildingOreMine, 2401, PlacementBuilding),
		DeepOreMine: original(BuildingDeepOreMine, 2403, PlacementBuilding),
		GoldMine:    original(BuildingGoldMine, 2405, PlacementBuilding),
	}
	mining.Category = category(CategoryMining, 4, 1,
		slot(0, 0, &mining.Quarry), slot(1, 0, &mining.OreMine), slot(2, 0, &mining.DeepOreMine), slot(3, 0, &mining.GoldMine))

	harbor := Harbor{
		Warehouse:     original(BuildingWarehouse, 2101, PlacementBuilding),
		FisherHut:     original(BuildingFisherHut, 1075, PlacementBuilding),
		Pier:          original(BuildingPier, 1073, PlacementBuilding),
		SmallShipyard: original(BuildingSmallShipyard, 2115, PlacementBuilding),
		LargeShipyard: original(BuildingLargeShipyard, 2111, PlacementBuilding),
	}
	harbor.Category = category(CategoryHarbor, 4, 2,
		slot(0, 0, &harbor.Warehouse), slot(1, 0, &harbor.FisherHut), slot(2, 0, &harbor.Pier), slot(3, 0, &harbor.SmallShipyard),
		slot(0, 1, &harbor.LargeShipyard))

	streets := Streets{
		DirtRoad:     original(BuildingDirtRoad, 411, PlacementRoad),
		PavedRoad:    original(BuildingPavedRoad, 401, PlacementRoad),
		WoodenBridge: original(BuildingWoodenBridge, 1601, PlacementBridge),
		StoneBridge:  original(BuildingStoneBridge, 1603, PlacementBridge),
		PlazaI:       original(BuildingPlazaI, 421, PlacementRoad),
		PlazaII:      original(BuildingPlazaII, 422, PlacementRoad),
		PlazaIII:     original(BuildingPlazaIII, 423, PlacementRoad),
	}
	streets.Category = category(CategoryStreets, 4, 2,
		slot(0, 0, &streets.DirtRoad), slot(1, 0, &streets.PavedRoad), slot(2, 0, &streets.WoodenBridge), slot(3, 0, &streets.StoneBridge),
		slot(0, 1, &streets.PlazaI), slot(1, 1, &streets.PlazaII), slot(2, 1, &streets.PlazaIII))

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
	military.Category = category(CategoryMilitary, 4, 3,
		slot(0, 0, &military.Palisade), slot(1, 0, &military.WoodenGate), slot(2, 0, &military.WoodenWatchtower), slot(3, 0, &military.StoneWall),
		slot(0, 1, &military.Gate), slot(1, 1, &military.Watchtower), slot(2, 1, &military.Castle), slot(3, 1, &military.LargeCastle),
		slot(0, 2, &military.Fortress))

	categories := Categories{
		Public: public, Agriculture: agriculture, Production: production,
		Mining: mining, Harbor: harbor, Streets: streets, Military: military,
	}
	return newCatalog(categories, []Category{
		military.Category, streets.Category, mining.Category,
		production.Category, agriculture.Category, harbor.Category, public.Category,
	})
}

func fallbackResidence(id BuildingID) Building {
	building := Building{
		ID:        id,
		Placement: PlacementRef{BuildingID: model.House, Kind: PlacementBuilding},
		Graphic:   GraphicRef{AtlasID: 606},
	}
	building.Progression = &ProgressionRef{Family: "residence", InitialTier: "barracks"}
	return building
}

type buildingSlot struct {
	x        int
	y        int
	building *Building
}

func slot(x, y int, building *Building) buildingSlot {
	return buildingSlot{x: x, y: y, building: building}
}

func category(id CategoryID, width, height int, slots ...buildingSlot) Category {
	buildings := make([]Building, 0, len(slots))
	for _, slot := range slots {
		slot.building.MenuPosition = MenuPosition{X: slot.x, Y: slot.y}
		buildings = append(buildings, *slot.building)
	}
	return Category{ID: id, Width: width, Height: height, Buildings: buildings}
}
