package game

import (
	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/ecs"
)

// PositionComp marks an entity's position on the tile map.
type PositionComp struct {
	X, Y int
}

// WorldPosComp holds a smooth world-space position for rendering.
type WorldPosComp struct {
	X, Y float64
}

// BuildingComp describes a placed building.
type BuildingComp struct {
	Type     core.BuildingType
	Width    int
	Height   int
	Rotation int
	Built    bool
}

// BuildingVisualComp links a building entity to a texture-atlas building.
type BuildingVisualComp struct {
	AtlasID                int
	AnimationFrame         int
	AnimationElapsed       float64
	AnimationFrameDuration float64
	AnchorOffsetX          int
	AnchorOffsetY          int
	DrawOffsetY            int
	HasAnchorOffset        bool
}

// NonBlockingComp marks visual entities that should not reserve map tiles.
type NonBlockingComp struct{}

// BuildingAnimationComp marks a visual that should advance animation frames.
type BuildingAnimationComp struct{}

// ProducerComp marks a building that produces a ware over time.
type ProducerComp struct {
	Produces core.WareType
	Rate     float64
	Stock    float64
	MaxStock float64
}

// OriginalBuildingComp keeps decoded haeuser.cod identity for imported buildings.
type OriginalBuildingComp struct {
	CODID       int
	Kind        string
	BuildSample string
}

// IslandResourceComp stores resources and shared capacity for one island.
type IslandResourceComp struct {
	IslandID  int
	Wares     map[string]float64
	Capacity  float64
	Providers int
}

// BuildingResourceComp stores per-building local production stock.
type BuildingResourceComp struct {
	Wares    map[string]float64
	Capacity float64
}

// AnimationMode selects how a producer's sprite advances its frames.
type AnimationMode int

const (
	// AnimationContinuous advances frames over time while the building is
	// producing (mills, windmills — sails spin while working).
	AnimationContinuous AnimationMode = iota
	// AnimationOnProduce advances one frame per unit actually produced
	// (smelter, foundry, toolmaker — sprite ticks with each output unit).
	AnimationOnProduce
)

// OriginalProductionComp models decoded haeuser.cod production timing and inputs.
type OriginalProductionComp struct {
	Produces         string
	ProduceAmount    float64
	Inputs           map[string]float64
	DepositResource  string
	DepositRemaining float64
	Interval         float64
	Elapsed          float64
	Active           bool
	AnimationMode    AnimationMode
}

// StorageComp holds ware storage (used by harbors, marketplaces, ships).
type StorageComp struct {
	Wares    map[core.WareType]float64
	Capacity float64
}

// CartState represents the cart's current activity.
type CartState int

const (
	CartIdle CartState = iota
	CartGoingToProducer
	CartReturning
)

// CartComp describes a cart that transports goods.
type CartComp struct {
	State        CartState
	OwnerID      ecs.EntityID
	TargetID     ecs.EntityID
	Path         []core.TileCoord
	PathIdx      int
	Progress     float64
	Speed        float64
	Carrying     core.WareType
	CarryingWare string
	Amount       float64
}

// ShipComp describes a ship entity.
type ShipComp struct {
	Slots            [4]core.WareSlot
	TargetX, TargetY float64
	Speed            float64
	Moving           bool
	Selected         bool
}

// SelectableComp marks an entity as selectable by the player.
type SelectableComp struct {
	Selected bool
}

// IslandComp associates an entity with an island.
type IslandComp struct {
	IslandID int
}

// BuildRangeComp marks the build range of a building.
type BuildRangeComp struct {
	Range            int
	CenterX, CenterY int
}

// RoadComp marks a tile as a road.
type RoadComp struct {
	Connections uint8 // bit flags: 1=N, 2=E, 4=S, 8=W
}

// SettlementComp tracks population on an island.
type SettlementComp struct {
	IslandID   int
	Population int
}

// HarborComp holds harbor-specific data.
type HarborComp struct {
	MaxCarts int
	CartIDs  []ecs.EntityID
}
