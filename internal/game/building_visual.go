package game

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/siredmar/mdcii-engine/internal/core"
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
}

func DefaultBuildingVisualCatalog() BuildingVisualCatalog {
	return BuildingVisualCatalog{
		core.Harbor:      {AtlasID: 315},
		core.Marketplace: {AtlasID: 501},
		core.House:       {AtlasID: 121},
		core.FisherHut:   {AtlasID: 513},
		core.Woodcutter:  {AtlasID: 521},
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
	return def.AtlasID, ok
}

func RotatedFootprint(width, height, rot int) (int, int) {
	if rot%2 != 0 {
		return height, width
	}
	return width, height
}
