package game

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/siredmar/mdcii-engine/internal/core"
	buildingmodel "github.com/siredmar/mdcii-engine/pkg/building"
)

type BuildingVisualDef struct {
	AtlasID int `json:"atlas_id"`
}

type BuildingVisualCatalog map[core.BuildingType]BuildingVisualDef

var buildingTypeKeys = map[string]core.BuildingType{
	"harbor":      core.Harbor,
	"marketplace": core.Marketplace,
	"house":       core.House,
	"fisher_hut":  core.FisherHut,
	"woodcutter":  core.Woodcutter,
	"farm":        core.Farm,
	"field":       core.Field,
}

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

func LoadBuildingVisualCatalog(path string) (BuildingVisualCatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	raw := map[string]BuildingVisualDef{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	catalog := BuildingVisualCatalog{}
	for key, def := range raw {
		btype, ok := buildingTypeKeys[key]
		if !ok {
			return nil, fmt.Errorf("unknown building visual key %q", key)
		}
		if def.AtlasID == 0 {
			return nil, fmt.Errorf("missing atlas_id for %q", key)
		}
		catalog[btype] = def
	}
	return catalog, nil
}

func (catalog BuildingVisualCatalog) ValidateAtlasIDs(hasAtlasID func(int) bool) error {
	if hasAtlasID == nil {
		return nil
	}
	for btype, def := range catalog {
		if hasAtlasID(def.AtlasID) {
			continue
		}
		name := fmt.Sprintf("building type %d", btype)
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

func (gs *GameState) AtlasBuildingIDForType(btype core.BuildingType) (int, bool) {
	catalog := gs.BuildingVisuals
	if catalog == nil {
		catalog = DefaultBuildingVisualCatalog()
	}
	def, ok := catalog[btype]
	if ok {
		return def.AtlasID, true
	}
	if codID, ok := core.CODIDForBuildingType(btype); ok {
		return codID, true
	}
	return 0, false
}

func DefaultFieldConfig() FieldConfig {
	return FieldConfig{
		FarmType:        core.Farm,
		FarmCODID:       2001,
		WoodcutterCODID: 2001,
		FieldCODID:      2001,
		Resource:        "Grain",
		ResourceOutput:  "Grain",
		TreeResource:    "Tree",
		TreeOutput:      "Wood",
		MaxStage:        4,
		GrowthDuration:  8,
		HarvestDuration: 2,
	}
}

func (gs *GameState) SetFieldConfig(config FieldConfig) {
	base := gs.FieldConfig
	if base.FarmType == 0 {
		base = DefaultFieldConfig()
	}
	if config.FarmType == 0 {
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

func AtlasBuildingAnchorTileOffset(btype core.BuildingType, buildingRotation int) (int, int) {
	def, ok := core.BuildingDefs[btype]
	if !ok {
		return 0, 0
	}
	return AtlasBuildingAnchorTileOffsetForFootprint(def.Width, def.Height, buildingRotation)
}

func AtlasBuildingAnchorTileOffsetForFootprint(width, height, buildingRotation int) (int, int) {
	size := buildingmodel.BuildingSize(width, height)
	rotations, ok := buildingmodel.RotationOffsets[size]
	if !ok || len(rotations) == 0 {
		return 0, 0
	}
	offsets := rotations[buildingRotation%len(rotations)]
	if len(offsets) == 0 {
		return 0, 0
	}
	return offsets[0][0], offsets[0][1]
}
