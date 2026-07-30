package game

import (
	"fmt"

	core "github.com/siredmar/mdcii-engine/internal/game/model"
)

type BuildingVisualDef struct {
	AtlasID int `json:"atlas_id"`
}

type BuildingVisualCatalog map[core.BuildingID]BuildingVisualDef

func DefaultBuildingVisualCatalog() BuildingVisualCatalog {
	return BuildingVisualCatalog{
		core.Harbor:      {AtlasID: 2101},
		core.Marketplace: {AtlasID: 809},
		core.House:       {AtlasID: 606},
		core.FisherHut:   {AtlasID: 1075},
		core.Woodcutter:  {AtlasID: 2001},
		core.Farm:        {AtlasID: 2001},
		core.Field:       {AtlasID: 2001},
	}
}

func (catalog BuildingVisualCatalog) ValidateAtlasIDs(hasAtlasID func(int) bool) error {
	if hasAtlasID == nil {
		return nil
	}
	for btype, def := range catalog {
		if hasAtlasID(def.AtlasID) {
			continue
		}
		name := fmt.Sprintf("building %q", btype)
		if buildDef, ok := core.BuildingDefs[btype]; ok {
			name = buildDef.Name
		}
		return fmt.Errorf("%s atlas_id %d not found in texture atlas", name, def.AtlasID)
	}
	return nil
}

func (gs *GameState) SetBuildingVisualCatalog(catalog BuildingVisualCatalog) {
	if catalog == nil {
		gs.BuildingVisuals = DefaultBuildingVisualCatalog()
		return
	}
	gs.BuildingVisuals = catalog
}

func (gs *GameState) AtlasBuildingIDForType(btype core.BuildingID) (int, bool) {
	catalog := gs.BuildingVisuals
	if catalog == nil {
		catalog = DefaultBuildingVisualCatalog()
	}
	def, ok := catalog[btype]
	if ok {
		return def.AtlasID, true
	}
	if buildDef, ok := core.BuildingDefs[btype]; ok && buildDef.AtlasID > 0 {
		return buildDef.AtlasID, true
	}
	return 0, false
}

func DefaultFieldConfig() FieldConfig {
	return FieldConfig{
		FarmType:           core.Farm,
		FarmCODID:          2001,
		WoodcutterCODID:    2001,
		FieldCODID:         2001,
		Resource:           "Grain",
		ResourceOutput:     "Grain",
		TreeResource:       "Tree",
		TreeOutput:         "Wood",
		MaxStage:           4,
		GrowthDuration:     8,
		TreeMaxStage:       4,
		TreeGrowthDuration: 8,
		HarvestDuration:    2,
	}
}

func (gs *GameState) SetFieldConfig(config FieldConfig) {
	base := gs.FieldConfig
	if base.FarmType == "" {
		base = DefaultFieldConfig()
	}
	if config.FarmType == "" {
		config.FarmType = base.FarmType
	}
	if config.FarmCODID <= 0 {
		config.FarmCODID = base.FarmCODID
	}
	if config.WoodcutterCODID <= 0 {
		config.WoodcutterCODID = base.WoodcutterCODID
	}
	if config.Resource == "" {
		config.Resource = base.Resource
	}
	if config.ResourceOutput == "" {
		if base.ResourceOutput != "" {
			config.ResourceOutput = base.ResourceOutput
		} else {
			config.ResourceOutput = config.Resource
		}
	}
	if config.TreeResource == "" {
		config.TreeResource = base.TreeResource
	}
	if config.TreeOutput == "" {
		if base.TreeOutput != "" {
			config.TreeOutput = base.TreeOutput
		} else {
			config.TreeOutput = config.TreeResource
		}
	}
	if config.MaxStage <= 0 {
		config.MaxStage = base.MaxStage
		if config.MaxStage <= 0 {
			config.MaxStage = 1
		}
	}
	if config.GrowthDuration <= 0 {
		config.GrowthDuration = base.GrowthDuration
		if config.GrowthDuration <= 0 {
			config.GrowthDuration = 1
		}
	}
	if config.TreeMaxStage <= 0 {
		config.TreeMaxStage = config.MaxStage
		if config.TreeMaxStage <= 0 {
			config.TreeMaxStage = base.TreeMaxStage
		}
	}
	if config.TreeGrowthDuration <= 0 {
		config.TreeGrowthDuration = config.GrowthDuration
		if config.TreeGrowthDuration <= 0 {
			config.TreeGrowthDuration = base.TreeGrowthDuration
		}
	}
	if config.HarvestDuration <= 0 {
		config.HarvestDuration = base.HarvestDuration
		if config.HarvestDuration <= 0 {
			config.HarvestDuration = 1
		}
	}
	if config.FieldCODID <= 0 {
		if atlasID, ok := gs.AtlasBuildingIDForType(core.Field); ok {
			config.FieldCODID = atlasID
		}
	}
	gs.FieldConfig = config
	gs.fieldBackedTilesNormalized = false
	gs.InvalidateFieldTargets()
}

func RotatedFootprint(width, height, rot int) (int, int) {
	if rot%2 != 0 {
		return height, width
	}
	return width, height
}
