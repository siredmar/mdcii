package anno1602

import core "github.com/siredmar/mdcii-engine/internal/game/model"

const buildingIDNamespace = "anno1602"

func buildingID(codID int) core.BuildingID {
	return core.NewBuildingID(buildingIDNamespace, codID)
}
