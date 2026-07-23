package game

import (
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building/requirements"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// PositionComp marks an entity's position on the tile map.
type PositionComp mapgen.TileCoord

// WorldPosComp holds a smooth world-space position for rendering.
type WorldPosComp mapgen.WorldPos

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
	AtlasID         int
	AnimationFrame  int
	AnchorOffsetX   int
	AnchorOffsetY   int
	DrawOffsetY     int
	HasAnchorOffset bool
}

type FieldState int

const (
	FieldInitial FieldState = iota
	FieldGrowing
	FieldReady
	FieldHarvesting
)

// FieldComp tracks one farmed tile. Growth stage and visual frame are kept in
// lockstep: Stage == BuildingVisualComp.AnimationFrame.
type FieldComp struct {
	FarmID           ecs.EntityID
	Resource         string
	State            FieldState
	Stage            int
	MaxStage         int
	GrowthElapsed    float64
	GrowthDuration   float64
	HarvestElapsed   float64
	HarvestDuration  float64
	Harvesting       bool
	WorkerID         ecs.EntityID
	SourceCODID      int
	FarmCODID        int
	AnimationFrameID int
}

type FieldWorkerState int

const (
	FieldWorkerGoingToField FieldWorkerState = iota
	FieldWorkerHarvesting
	FieldWorkerReturning
)

// FieldWorkerComp renders and drives the blue farm worker dot.
type FieldWorkerComp struct {
	FarmID           ecs.EntityID
	FieldID          ecs.EntityID
	State            FieldWorkerState
	Speed            float64
	CarryingResource string
	Amount           float64
}

// FieldTargetComp caches the fields/trees a farm or woodcutter may consider.
// It is rebuilt when producers or growth tiles are added/removed.
type FieldTargetComp struct {
	FieldIDs []ecs.EntityID
}

// ProducerReadyQueueComp is a per-producer FIFO of field/forest tiles that have
// become ready to harvest. A tile is appended the moment it ripens and popped
// when a worker is dispatched, so the worker rotates fairly through every ready
// tile instead of repeatedly harvesting the few that happen to sort first in
// FieldTargetComp. Applies equally to farms/farmland and woodcutters/forest.
type ProducerReadyQueueComp struct {
	FieldIDs []ecs.EntityID
}

// NonBlockingComp marks visual entities that should not reserve map tiles.
type NonBlockingComp struct{}

// BuildingAnimationComp keeps an individual phase on a shared global timer.
type BuildingAnimationComp struct {
	TimerID     AnimationTimerID
	StartedTick uint64
}

// ProducerComp marks a building that produces a ware over time.
type ProducerComp struct {
	Produces core.WareType
	Rate     float64
	Stock    float64
	MaxStock float64
}

// OriginalBuildingComp keeps decoded haeuser.cod identity for imported buildings.
type OriginalBuildingComp struct {
	CODID          int
	Kind           string
	BuildSample    string
	ProductionKind string
	BuildingGroup  int
	Produces       string
	RawMaterial    string
	AnimationSteps int
	GrowthDuration float64
}

// IslandResourceComp stores resources and shared capacity for one island.
type IslandResourceComp struct {
	IslandID  int
	Wares     map[string]float64
	Capacity  float64
	Providers int
}

func (c IslandResourceComp) ECSScopes() []ecs.ScopeID {
	return islandECSScopes(c.IslandID)
}

// BuildingResourceComp stores per-building local production stock.
//
// Inbox holds delivered inputs the building consumes; Outbox holds finished
// goods awaiting collection. Both are string-keyed to match the original
// production model's arbitrary ware names (IronOre, Grain…). The legacy Wares
// map is retained for save-compatibility; readers must nil-guard every map,
// as old saves unmarshal them to nil.
type BuildingResourceComp struct {
	Wares    map[string]float64
	Inbox    map[string]float64
	Outbox   map[string]float64
	Capacity float64
}

// AnimationMode selects how a building's sprite advances its frames.
type AnimationMode int

const (
	// AnimationDuringProduction advances frames over time only while production
	// is active. The idle building displays its initial frame.
	AnimationDuringProduction AnimationMode = iota
	// AnimationByResourceStock selects a frame from the building's current
	// output stock. Laganiflg buildings use this for asynchronous deliveries.
	AnimationByResourceStock
	// AnimationAlways advances over time regardless of production state.
	AnimationAlways
	// AnimationNone keeps the initial frame.
	AnimationNone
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
	AnimationSteps   int
	// Radius is the decoded haeuser.cod reach radius: the tile distance within
	// which this building can reach others. A producing factory uses it to find
	// source buildings it can collect inputs from; a marketplace/harbor uses it
	// to bound which buildings its carts service. Zero means "no radius set".
	Radius float64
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
	// CartDeliveringToProducer carries an input ware from the hub to a
	// road-connected producer whose Inbox is short.
	CartDeliveringToProducer
	// CartReturningEmpty returns to the hub after depositing a delivery.
	CartReturningEmpty
	// CartFetchingInput is a producer-owned collector heading to an in-radius
	// source building to pick up a needed input ware.
	CartFetchingInput
	// CartReturningWithInput carries the fetched input back to the owning
	// producer's own inbox.
	CartReturningWithInput
)

// CartKind distinguishes a hub cart (marketplace/harbor, moving goods to/from
// island storage) from a producer's own collector cart (fetching inputs from
// in-radius source buildings straight into its inbox).
type CartKind int

const (
	CartHub CartKind = iota
	CartProducerCollector
)

// CartComp describes a cart that transports goods.
//
// Carrying/CarryingWare/Amount hold collected output on a return trip;
// DeliverWare/DeliverAmount hold the input-delivery job intent on the outbound
// trip. A cart carries a single ware type per run.
type CartComp struct {
	State         CartState
	OwnerID       ecs.EntityID
	TargetID      ecs.EntityID
	Path          []mapgen.TileCoord
	PathIdx       int
	Progress      float64
	Speed         float64
	Carrying      core.WareType
	CarryingWare  string
	Amount        float64
	DeliverWare   string
	DeliverAmount float64
	// Kind selects the cart's behavior: CartHub (default) or
	// CartProducerCollector. Appended for JSON forward-compatibility.
	Kind CartKind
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

func (c IslandComp) ECSScopes() []ecs.ScopeID {
	return islandECSScopes(c.IslandID)
}

// BuildRangeComp marks the build range of a building.
type BuildRangeComp struct {
	Range            int
	CenterX, CenterY int
}

// RoadComp marks a tile as a road.
type RoadComp struct {
	Connections uint8 // bit flags: 1=N, 2=E, 4=S, 8=W
	// BaseType preserves the selected road material while BuildingComp.Type is
	// promoted between the straight, corner, T, and crossing COD variants.
	BaseType core.BuildingType
}

// RoadConnectionComp remains registered only to decode legacy native saves.
// New gameplay code uses BuildingRequirementsComp.
type RoadConnectionComp struct {
	Connected bool
}

// BuildingRequirementsComp stores event-driven service facts for one building.
// Required is policy state; the remaining sets are derived from live provider
// registrations and road networks.
type BuildingRequirementsComp struct {
	Required  requirements.ServiceSet
	InRange   requirements.ServiceSet
	Reachable requirements.ServiceSet
	Satisfied requirements.ServiceSet
}

func (c BuildingRequirementsComp) Applies(service requirements.Service) bool {
	return c.Required.Has(service)
}

func (c BuildingRequirementsComp) Has(service requirements.Service) bool {
	return c.Required.Has(service) && c.Satisfied.Has(service)
}

func (c BuildingRequirementsComp) Missing(service requirements.Service) bool {
	return c.Required.Has(service) && !c.Satisfied.Has(service)
}

// ServiceProviderComp marks the services supplied by this building. Provider
// range and transport data remain in their existing components.
type ServiceProviderComp struct {
	Provides requirements.ServiceSet
}

// SettlementComp tracks population on an island.
type SettlementComp struct {
	IslandID   int
	Population int
}

func (c SettlementComp) ECSScopes() []ecs.ScopeID {
	return islandECSScopes(c.IslandID)
}

// HarborComp holds harbor-specific data.
type HarborComp struct {
	MaxCarts int
	CartIDs  []ecs.EntityID
}
