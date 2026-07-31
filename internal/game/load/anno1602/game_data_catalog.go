package anno1602

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	haeusercache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/buildings"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	"github.com/siredmar/mdcii-engine/internal/game/model"
)

const gameDataCatalogGeneratorVersion = "anno1602-haeuser-v1"

// GameDataCatalogFromDecoded supports callers that already own a decoded COD
// catalog. Production imports should prefer LoadBuildingSource so the raw file
// hash is retained too.
func GameDataCatalogFromDecoded(catalog *buildingscod.Buildings) (*building.Catalog, error) {
	if catalog == nil {
		return nil, fmt.Errorf("decoded haeuser catalog is required")
	}
	data, err := json.Marshal(catalog.BuildingsVector)
	if err != nil {
		return nil, fmt.Errorf("fingerprint decoded haeuser catalog: %w", err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	return GameDataCatalog(haeusercache.Source{Catalog: catalog, SHA256: digest, ParsedSHA256: digest})
}

// GameDataCatalog translates decoded Anno 1602 source data into the neutral,
// immutable catalog consumed by the game. No COD types survive this boundary.
func GameDataCatalog(source haeusercache.Source) (*building.Catalog, error) {
	if source.Catalog == nil {
		return nil, fmt.Errorf("decoded haeuser catalog is required")
	}
	if source.SHA256 == "" || source.ParsedSHA256 == "" {
		return nil, fmt.Errorf("haeuser source fingerprints are required")
	}

	growthDurations := forestGrowthDurations(source.Catalog)
	definitions := make([]building.Definition, 0, len(source.Catalog.Buildings))
	seen := make(map[int]bool, len(source.Catalog.Buildings))
	add := func(entry *buildingscod.Building) {
		if entry == nil || entry.Id < 0 || seen[entry.Id] {
			return
		}
		seen[entry.Id] = true
		definitions = append(definitions, gameDataDefinition(entry, growthDurations[entry.Id]))
	}
	for _, entry := range source.Catalog.BuildingsVector {
		add(entry)
	}
	for _, entry := range source.Catalog.Buildings {
		add(entry)
	}

	return building.NewCatalog(gameDataCatalogGeneratorVersion, building.Source{
		Format:       "anno1602/haeuser.cod",
		SHA256:       source.SHA256,
		ParsedSHA256: source.ParsedSHA256,
	}, definitions)
}

func gameDataDefinition(entry *buildingscod.Building, growthDuration float64) building.Definition {
	production := entry.HouseProduction
	produceAmount := float64(production.Prodmenge)
	if produceAmount <= 0 {
		produceAmount = 1
	}
	capacity := float64(production.Maxlager)
	if capacity <= 0 {
		capacity = 1
	}

	inputs := make(map[model.Ware]float64)
	if raw := originalRawMaterialName(production.Rohstoff); raw != "" && originalRawMaterialRequiresStorage(production.Rohstoff, production.Ware) {
		inputs[raw] = positiveFloat(production.Rohmenge)
	}
	if material := originalMaterialName(production.Workstoff); material != "" {
		inputs[material] += positiveFloat(production.Workmenge)
	}

	return building.Definition{
		ID:           buildingID(entry.Id),
		Name:         gameDataName(entry),
		Archetype:    string(entry.BuildSample),
		Kind:         gameDataKind(entry.Kind),
		Width:        positiveOrDefault(entry.Size.W, 1),
		Height:       positiveOrDefault(entry.Size.H, 1),
		VisualID:     entry.Id,
		MaxCarts:     max(production.Figuranz, 0),
		RoadVariants: importedRoadVariants(entry),
		Construction: gameDataConstructionCost(entry.HouseBuildCosts),
		Production: building.Production{
			Kind:            gameDataProductionKind(production.Kind),
			Radius:          production.Radius,
			RawMaterial:     originalRawMaterialName(production.Rohstoff),
			Produces:        originalWareName(production.Ware),
			ProduceAmount:   produceAmount,
			Inputs:          inputs,
			Capacity:        capacity,
			Interval:        float64(production.Interval),
			DepositResource: originalOreDepositResource(production),
		},
		Animation: building.Animation{
			Mode:  gameDataAnimationMode(entry),
			Steps: entry.AnimationAmount,
			Time:  entry.AnimationTime,
		},
		GrowthDuration: growthDuration,
		ResidenceGroup: production.BGruppe,
	}
}

func gameDataAnimationMode(entry *buildingscod.Building) building.AnimationMode {
	switch originalAnimationMode(entry) {
	case game.AnimationDuringProduction:
		return building.AnimationDuringProduction
	case game.AnimationByResourceStock:
		return building.AnimationByResourceStock
	case game.AnimationAlways:
		return building.AnimationAlways
	default:
		return building.AnimationNone
	}
}

func gameDataName(entry *buildingscod.Building) string {
	if entry.BuildSample != "" {
		return string(entry.BuildSample)
	}
	return fmt.Sprintf("Building %d", entry.Id)
}

func gameDataKind(kind buildingscod.Kind) building.Kind {
	switch kind {
	case buildingscod.KindStreet:
		return building.KindRoad
	case buildingscod.KindBridge:
		return building.KindBridge
	case buildingscod.KindWall, buildingscod.KindWallBeach:
		return building.KindWall
	case buildingscod.KindForrest:
		return building.KindTree
	default:
		return building.KindBuilding
	}
}

func gameDataProductionKind(kind buildingscod.Prodtyp) building.ProductionKind {
	switch kind {
	case buildingscod.ProdtypRawMaterial:
		return building.ProductionRawSource
	case buildingscod.ProdtypPlantation:
		return building.ProductionPlantation
	case buildingscod.ProdtypResidence:
		return building.ProductionResidence
	case buildingscod.ProdtypMarket, buildingscod.ProdtypWarehouse:
		return building.ProductionMarket
	case buildingscod.ProdtypFishery:
		return building.ProductionFishery
	case buildingscod.ProdtypUnset, buildingscod.ProdtypUnused:
		return building.ProductionNone
	default:
		return building.ProductionProducer
	}
}

func gameDataConstructionCost(cost buildingscod.HouseBuildCosts) building.ConstructionCost {
	wares := make(map[model.Ware]int)
	addPositive := func(ware model.Ware, amount int) {
		if amount > 0 {
			wares[ware] = amount
		}
	}
	addPositive(model.WareTool, cost.Tools)
	addPositive(model.WareWood, cost.Wood)
	addPositive(model.WareStones, cost.Stone)
	addPositive(model.WareCannons, cost.Canons)
	return building.ConstructionCost{Money: max(cost.Money, 0), Wares: wares}
}

func positiveFloat(value int) float64 {
	if value > 0 {
		return float64(value)
	}
	return 1
}
