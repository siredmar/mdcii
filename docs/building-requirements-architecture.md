# Building Requirements Architecture

## Status

Implemented foundation replacing `RoadConnectionComp.Connected` with an
extensible building-requirement model.

The first implemented service is `GoodsTransport`: a producing building
can receive input goods and have output goods collected when at least one
marketplace or harbor is both in range and connected to it by road.

## Goals

- Configure requirements from stable facts decoded from `haeuser.cod`.
- Distinguish requirements that do not apply from requirements that apply but
  are currently unsatisfied.
- Reuse one model for goods transport, fire protection, worship, bathhouses,
  schools, doctors, and later services.
- Track provider coverage separately from route reachability. For example, a
  building may be inside a fire station's radius before a usable road exists.
- Allow future requirements to depend on residence tier, island population,
  total population, or other simulation state.
- Support provider rules that require range, a road path, both, or neither.
- Keep provider-specific routing authoritative. A flag saying that *some*
  market can serve a producer must not allow a different, disconnected market's
  cart to target it.
- Update registrations on placement, demolition, road, tier, and population
  events rather than reevaluating all requirements every simulation tick.
- Preserve the repository rule that contracts live in a parent package and
  concrete implementations live in child packages.

## Non-goals

This proposal does not implement residence advancement, population thresholds,
building unlocks, or the future service buildings. It establishes places for
those rules without inventing their gameplay values.

It also does not copy complete rule graphs into every ECS entity. Rules are
shared immutable configuration; components contain only entity-specific state.

## Recommended model

Use three layers with distinct ownership:

1. **Building facts** are immutable metadata compiled from `haeuser.cod`.
2. **Rule catalog** is developer-authored configuration matched against those
   facts and compiled once during startup.
3. **Runtime components** contain the required and currently satisfied services
   for one building entity.

```text
haeuser.cod
    |
    v
BuildingFacts ---- developer RuleSet
    |                    |
    +------ compile -----+
              |
              v
       BuildingPolicy per COD building type
              |
        placement/import
              |
              v
    BuildingRequirementsComp
      Required / InRange / Reachable / Satisfied
              ^
              |
       provider registration index
              |
      providers + range + road networks
```

### Services and sets

Use a typed set rather than named booleans or `map[string]bool`.

```go
type Service uint8

const (
	ServiceGoodsTransport Service = iota
	ServiceFireProtection
	ServiceWorship
	ServiceBathhouse
	ServiceSchool
	ServiceDoctor
)

type ServiceSet uint64

func (s ServiceSet) Has(service Service) bool
func (s *ServiceSet) Add(service Service)
func (s *ServiceSet) Remove(service Service)
```

The methods hide the bit representation. Service constants are append-only.
Sixty-four services are sufficient for the expected game systems; the type can
be changed behind these methods if that ever stops being true.

Do not expose numeric masks outside the requirements package.

### Parsed building facts

Rules should not depend directly on an ECS entity or on UI catalog IDs. Compile
the relevant `haeuser.cod` fields into a neutral value:

```go
type BuildingFacts struct {
	BuildingType   model.BuildingType
	CODID          int
	Kind           string
	BuildSample    string
	ProductionKind string
	BuildingGroup  int
	Produces       string
	HasInputs      bool
	Radius         int
}
```

The Anno adapter populates this from `buildings.Building`, including
`HouseProduction.Kind`, `HouseProduction.BGruppe`, and
`HouseProduction.Radius`. Exact COD IDs remain available for exceptions, but
rules should prefer semantic facts where possible.

The current build-menu `BuildingID` is intentionally absent. It identifies a UI
choice, while COD identity and semantic facts identify gameplay behavior.

### Selectors

A selector describes which decoded building definitions receive a rule:

```go
type Selector struct {
	CODIDs          []int
	Kinds           []string
	BuildSamples    []string
	ProductionKinds []string
	BuildingGroups  []int
	ProducesGoods   OptionalBool
}
```

Fields inside one selector are ANDed. A rule may contain `AnyOf []Selector` for
OR behavior. This stays declarative, validatable, and explainable in debug UI.
Avoid arbitrary matcher functions in the default catalog because they cannot be
inspected or validated.

### Requirement rules

```go
type RequirementRule struct {
	ID           RuleID
	AnyOf        []Selector
	Requirements []Requirement
}

type Requirement struct {
	Service Service
	When    Condition
}
```

`When` controls whether the requirement currently applies. The first rule uses
`Always`. Future conditions may use residence tier and population state.

```go
type Condition interface {
	Applies(Context) bool
	Dependencies() DependencySet
	Describe() string
}
```

Conditions compose with `All`, `Any`, and `Not`. Concrete conditions remain
typed Go values, for example:

```go
Always{}
ResidenceTierAtLeast{Tier: 1}
IslandPopulationAtLeast{Count: 500}
GlobalPopulationAtLeast{Count: 2_000}
```

The dependency declaration lets the runtime invalidate only rules affected by
a road change, provider change, population change, or residence advancement.

### Provider rules

Requirements describe what a target needs. Provider rules independently
describe which buildings supply a service and how the service reaches targets.

```go
type ProviderRule struct {
	ID            RuleID
	ProviderAnyOf []Selector
	TargetAnyOf   []Selector
	Provides      ServiceSet
	Reachability  Reachability
}

type Reachability uint8

const (
	ReachabilityGlobal Reachability = iota
	ReachabilityRange
	ReachabilityRoad
	ReachabilityRangeAndRoad
)
```

All spatial services implicitly require provider and target to be on the same
island unless a future rule explicitly says otherwise. Range comes from the
provider's decoded `HAUS_PRODTYP.Radius`, represented at runtime by
`BuildRangeComp`.

`TargetAnyOf` controls which buildings receive registrations. A fire station
may target every fire-vulnerable building, while a chapel targets residences.
This is independent from whether the target currently *requires* that service;
for example, coverage can already be registered before a residence advances to
a tier where worship is required.

For `ReachabilityRangeAndRoad`, range constrains only the provider-target pair:
the target must be inside the provider's coverage. The connecting road itself
may leave the radius and later re-enter it. Reachability means that a road tile
adjacent to the provider and one adjacent to the target belong to the same road
network.

Initial and future examples:

| Service | Targets | Providers | Reachability |
|---|---|---|---|
| Goods transport | Buildings producing a ware | Marketplace, harbor | Range and road |
| Fire protection | Fire-vulnerable buildings | Fire station | Range and road |
| Worship | Residences at configured tiers | Chapel, church | Range |
| Bathhouse | Residences at configured tiers | Bathhouse | Configured later |
| Doctor | Residences at configured tiers | Doctor | Configured later |

The table is configuration, not branching embedded in simulation systems.

### Compiled policies

At startup, compile the `RuleSet` against every parsed building definition:

```go
type BuildingPolicy struct {
	BuildingType model.BuildingType
	Requirements []Requirement
	Provides     []Provision
}

type Catalog interface {
	Policy(model.BuildingType) (BuildingPolicy, bool)
}
```

Compilation must validate:

- every rule has a stable unique ID;
- every selector matches at least one decoded definition;
- every referenced service is registered;
- no exact building receives duplicate conflicting provider definitions;
- every range-based provider has a usable decoded or explicit fallback range;
- the initial goods-transport rule includes all collectable producer shapes,
  including field-backed and compatibility producers.

Report matched COD IDs in validation errors so incorrect selectors are easy to
repair after examining `haeuser.json`.

## Runtime ECS components

### Island ownership and query scopes

Island ownership is an ECS scope rather than a game-system-specific filter.
`ecs.ScopeID` identifies a scope by kind and value; `IslandComp` exposes
`ScopeID{Kind: "island", Value: IslandID}` through the generic
`ecs.ScopeProvider` contract. The world maintains forward and reverse scope
indexes when components are spawned, replaced, removed, or despawned.

Systems use typed scoped queries such as `Query2In` and `Query3In` whenever an
entity discovers or relates to another island-owned entity. This applies to
building requirements, roads and pathfinding, marketplace logistics, field
workers, cultivation targets, and building occupancy. Independent iteration,
such as advancing animation or production state on every matching entity, may
remain world-wide.

Derived indexes are partitioned by island:

- provider registrations;
- road entities and connected road components;
- building footprint occupancy;
- cart dispatch fairness state.

Placed entities receive `IslandComp` immediately. Bulk load and original-game
import call `RebuildIslandOwnership` before rebuilding derived indexes. That
migration assigns positioned entities from their map tile, carts from their
owning hub, and field workers from their farm. This keeps old native saves
compatible without allowing an unowned entity to leak into normal scoped
queries.

### Target state

```go
type BuildingRequirementsComp struct {
	Required  requirements.ServiceSet
	InRange   requirements.ServiceSet
	Reachable requirements.ServiceSet
	Satisfied requirements.ServiceSet
}

func (c BuildingRequirementsComp) Applies(service requirements.Service) bool
func (c BuildingRequirementsComp) Has(service requirements.Service) bool
func (c BuildingRequirementsComp) Missing(service requirements.Service) bool
```

The sets have distinct meanings:

- `Required`: current policy says the building needs the service.
- `InRange`: at least one compatible provider covers the building.
- `Reachable`: at least one compatible provider has the required route to the
  building. For range-and-road services, that same provider must also cover the
  building.
- `Satisfied`: the provider rule's complete condition is true. A range-only
  service derives this from `InRange`; a range-and-road service derives it from
  `Reachable`.

This directly represents mechanics such as:

```go
requirements.InRange.Has(ServiceFireProtection)   // in fire-station radius
requirements.Reachable.Has(ServiceFireProtection) // firefighter can get there
requirements.InRange.Has(ServiceWorship)          // in chapel/church radius
```

Applicability remains unambiguous:

| Required | Satisfied | Meaning |
|---|---|---|
| no | no | Not applicable |
| yes | no | Required but unavailable |
| yes | yes | Required and available |

`Satisfied` must never contain a bit absent from `Required`.

`InRange` and `Reachable` may contain a bit absent from `Required`. Coverage is
a world fact registered by providers; requirements can become active later due
to residence tier or population without rediscovering the spatial relationship.

### Provider marker

```go
type ServiceProviderComp struct {
	Provides requirements.ServiceSet
}
```

This replaces hard-coded checks such as "marketplace or harbor" in generic
requirement evaluation. Existing provider-specific data such as `HarborComp`,
cart IDs, storage, and `BuildRangeComp` remains separate.

### Provider results

Do not store provider entity IDs in the component. Keep them in a derived
registration index and expose provider-aware queries from the resolver:

```go
type Resolver interface {
	Evaluate(target ecs.EntityID, service Service) Result
	ProviderCanServe(provider, target ecs.EntityID, service Service) bool
}

type Result struct {
	InRange   bool
	Reachable bool
	Satisfied bool
	Providers []ecs.EntityID
}
```

This is important for carts and later firefighters. A target may have
`ServiceGoodsTransport` satisfied by market A, while market B must still be
prevented from dispatching a cart when B has no route to that target.

Provider lists are required from the start for correct event-driven updates and
dispatch. They are runtime index data, not save data.

Every satisfied marketplace or harbor remains registered for the producer.
Cart dispatch adds a separate, shared in-flight claim per target so only one
cart can reserve a producer at a time. Eligible carts are considered from a
rotating start position after each assignment; the provider with the lowest
entity ID therefore cannot reclaim the same producer forever. Producer targets
also form one round-robin queue across original, field-backed, and legacy
production representations. Input deliveries and output collections share the
last-serviced target cursor, so a continuously eligible low-ID building cannot
receive repeated trips while another eligible building waits.

### Provider registration index

One boolean is insufficient when two providers cover the same target: deleting
one provider must not clear a condition still supplied by the other. Keep
bidirectional registrations plus per-target counts:

```go
type RegistrationIndex struct {
	ByProvider map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration
	ByTarget   map[ecs.EntityID]map[Service]map[ecs.EntityID]Registration
	Counts     map[ecs.EntityID]map[Service]ProviderCounts
}

type Registration struct {
	InRange   bool
	Reachable bool
	Satisfied bool
}

type ProviderCounts struct {
	InRange   int
	Reachable int
	Satisfied int
}
```

The component fact bits mirror whether the corresponding count is greater than
zero. `Satisfied` is counted per provider so a range-only provider and a
range-and-road provider can share the same service without losing their own
reachability semantics. Provider removal uses `ByProvider` to visit only its
registered targets and decrement counts safely. Target removal uses `ByTarget`
to find providers and remove the reverse registrations.

## Initial Anno rule configuration

The default rules should be ordinary typed Go configuration under the Anno
adapter. This gives compile-time names and validation without designing an
external rules language prematurely.

Conceptually:

```go
RuleSet{
	Requirements: []RequirementRule{
		{
			ID:    "producer-goods-transport",
			AnyOf: producerSelectors(),
			Requirements: []Requirement{
				{Service: ServiceGoodsTransport, When: Always{}},
			},
		},
	},
	Providers: []ProviderRule{
		{
			ID:            "market-and-harbor-goods-transport",
			ProviderAnyOf: marketAndHarborSelectors(),
			TargetAnyOf:   producerSelectors(),
			Provides:      SetOf(ServiceGoodsTransport),
			Reachability:  ReachabilityRangeAndRoad,
		},
	},
}
```

Use the parsed Anno constants for production kinds and build samples inside the
Anno package. Do not duplicate their string values throughout the game.

## Population, tiers, and unlocks

Population and residence tier are future rule inputs, not services.

- `SettlementComp.Population` already owns island population.
- Overall population should be derived by summing settlements, or cached by a
  dedicated population subsystem.
- A future residence progression component owns the current residence family
  and tier.
- Conditions read those values through `Condition.Context`.

Building availability is a different output from building service state. Use a
separate policy with the same condition vocabulary:

```go
type UnlockRule struct {
	Building catalog.BuildingID
	When     Condition
}
```

For example, `GlobalPopulationAtLeast{Count: 2_000}` may unlock a school, while
`ResidenceTierAtLeast{Tier: 2}` may add `ServiceSchool` to a residence's
`Required` set. Sharing conditions is useful; sharing the result component is
not.

This separation prevents build-menu visibility, residence advancement, and
service reachability from becoming one large state machine.

## Event-driven registration

There is no per-frame requirements scan. Structural events update the
registration index and then mirror changed counts into target components.

### Provider placement

1. Compile or look up the provider's `ProviderRule` entries.
2. Find matching targets with `TargetAnyOf`. Range-based rules enumerate
   buildings intersecting provider coverage through the building occupancy
   index. Road-only and global rules use the island target index instead.
3. Add a provider-target registration and set its in-range state when coverage
   is part of the rule.
4. For route-based services, compare road networks adjacent to provider and
   target and set the registration's reachable state.
5. Increment target counts and refresh only targets whose zero/non-zero state
   changed.

A newly built fire station therefore immediately sets `InRange` for every
eligible building in its radius, even when no road exists yet. A chapel does the
same for residences selected by its target rule.

### Provider demolition

Use `RegistrationIndex.ByProvider` to remove that provider's registrations and
decrement each target's counts. Clear a component bit only when its count
reaches zero. This preserves coverage supplied by overlapping providers.

### Target placement and demolition

On target placement, query nearby compatible providers and create the same
registrations from the opposite direction. On demolition, remove its reverse
registrations through `ByTarget`.

### Road placement and demolition

Maintain a derived connected-component ID for each road tile, scoped by island.
A provider and target are road-reachable when their sets of adjacent road
component IDs intersect.

After any road mutation on an island:

1. Rebuild that island's road-component index. This handles both network joins
   and splits; deletion is deliberately not modeled with union-only logic.
2. Recheck route state for the island's existing registrations that require a
   road. A range-and-road registration remains eligible only while in range.
3. Increment or decrement only changed reachable counts.
4. Refresh only target components whose reachable or satisfied bits changed.

This is event-driven even though one road event may legitimately affect many
registrations. Finishing a road may make every in-range target reachable;
deleting one road may split a network and unset every affected route.

The road search is not clipped to provider coverage. A valid path may leave the
fire station's radius and re-enter it before reaching a target that is itself in
range.

The first implementation may rebuild road components for the changed island on
every mutation. Placement can later use incremental component merging, and
mutations can be batched per update, without changing requirement semantics.

### Policy-input events

Residence advancement and population threshold crossings update `Required`
bits only for policies declaring those dependencies. Existing provider
registrations remain available, so a newly activated requirement can derive its
`Satisfied` bit immediately without a spatial scan.

Import and native load are bulk structural events. Rebuild road components,
provider registrations, and requirement components once after all entities are
present.

## Logistics integration

`GoodsTransport` covers both outbound collection and inbound delivery.

Logistics should use the new model in two stages:

1. Skip targets for which `BuildingRequirementsComp` reports missing
   `ServiceGoodsTransport`.
2. Before assigning a particular cart, call
   `ProviderCanServe(cart.OwnerID, targetID, ServiceGoodsTransport)`.

The second check replaces direct calls to `hubReaches` once the resolver is
authoritative. Until then, `hubReaches` can back the goods-transport evaluator.

Producer-owned collectors that fetch inputs directly from another producer are
a separate transport relationship. They should not accidentally become valid
merely because a marketplace can reach both buildings; model that as another
service or route rule when its desired gameplay is finalized.

## Save compatibility

Keep ECS component structs in package `game`, matching the repository's current
save-compatibility decision.

Recommended migration:

1. Register `BuildingRequirementsComp` and `ServiceProviderComp` in the native
   save component registry.
2. Do not serialize the registration and road-component indexes. Always rebuild
   them after native load and original-game import.
3. Rebuild component values from rules and registrations after load; do not
   trust saved `InRange`, `Reachable`, or `Satisfied` bits.
4. Keep the legacy `RoadConnectionComp` type registered while old saves may
   contain it.
5. Stop attaching and reading `RoadConnectionComp` in gameplay code.
6. Remove legacy instances after load, then delete the registered legacy type
   only in an explicit save-schema migration.

## Package structure

```text
internal/ecs/
  scope.go                              generic scope IDs and query views
  typed_query.go                        typed world and scoped query helpers
internal/game/
  components.go                         ECS component data stays save-compatible
  island_scope.go                       island scope IDs and ownership migration
  requirements.go                       GameState lifecycle and road integration
  building/
    requirements/                       contracts and neutral rule model
      service.go                        Service, ServiceSet
      facts.go                          BuildingFacts, Selector
      rules.go                          RuleSet, RequirementRule, ProviderRule
      condition.go                      Condition contract and dependencies
      catalog.go                        compiled BuildingPolicy contract
      resolver.go                       Resolver contract and Result
      registration.go                   registration/index contracts
      condition/                        concrete reusable conditions
        condition.go                    Always, All, Any, Not, population, tier
      anno1602/                          Anno-specific facts and default rules
        facts.go
        rules.go
```

Import direction:

```text
app composition
  -> game
  -> requirements parent contracts
  -> requirements/anno1602

requirements children -> requirements parent
requirements parent -X-> requirements children
```

The parent package must not import `game`; otherwise `game/components.go` could
not use `requirements.ServiceSet`. The concrete ECS integration lives beside
`GameState`, because placement, demolition, occupancy, road topology, and native
save rebuilding are package-owned invariants rather than a replaceable adapter.
Anno classification and reusable condition implementations remain more
specific child packages below the neutral contracts.

## Implementation sequence

1. Add neutral service, selector, rule, catalog, and resolver contracts.
2. Compile Anno building facts and validate the initial producer/provider rules.
3. Add `BuildingRequirementsComp`, `ServiceProviderComp`, and the bidirectional
   registration index.
4. Add the island-scoped road-component index and update it on road placement
   and demolition.
5. Implement provider/target placement and demolition events plus range-and-road
   registration updates.
6. Rebuild derived indexes once after import and native load; perform no
   per-frame requirements scan.
7. Change logistics and debug UI from `RoadConnectionComp` to
   `ServiceGoodsTransport` plus provider-specific resolver checks.
8. Retain legacy save decoding, then stop attaching `RoadConnectionComp`.
9. Add tests for applicability, range without road, road without range, a path
   that leaves and re-enters the radius, either provider type, road/provider
   removal, overlapping providers and reference counts, imported COD selectors,
   and save/load index rebuild.

## Rejected alternatives

### More named booleans in one component

```go
type BuildingStatusComp struct {
	GoodsCollectable bool
	FireProtected    bool
	ChurchNearby     bool
}
```

This requires editing the component and every consumer for each service, cannot
represent not-applicable separately, and encourages unrelated calculation logic
to accumulate in one system.

### `map[string]bool`

This removes compile-time checking, makes typos into gameplay bugs, and gives no
stable place for service metadata or validation.

### Rules copied into ECS components

Rules are identical for every entity of one decoded building type. Copying
selectors and condition trees into entities wastes memory, complicates saves,
and makes live rule changes inconsistent. Entities should store only compiled
results.

### One universal rule output

Service satisfaction, build-menu unlocks, residence advancement, and production
activation have different consumers and lifecycles. They may share selectors
and conditions, but should use separate policies and result components.

## Decision ledger

- Service applicability states — Separate `Required` and `Satisfied` sets — user
- Initial service meaning — `GoodsTransport` covers output collection and input delivery — user
- Provider facts — Track `InRange` and `Reachable` independently per service — user
- Route boundary — Target must be in provider range; the road path may leave and re-enter that range — user
- Update model — Provider, target, road, tier, and population events update registrations; no per-frame scan — user
- Overlapping providers — Bidirectional registrations and reference counts prevent premature flag clearing — inferred: required for correct event-driven removal
- Road mutations — Rebuild affected island road components, then refresh route registrations — inferred: deletion may split a graph
- Static versus runtime ownership — Shared immutable rule catalog; ECS components store derived state — inferred: current ECS/save architecture
- Building identity — Compile rules from COD identity and semantic `haeuser` facts, not UI IDs — inferred: `internal/anno1602/cod/buildings` and `internal/game/building/catalog`
- Provider selection — Provider rules are separate from target requirement rules — inferred: current market/harbor cart ownership
- Provider routing — Keep provider-specific eligibility even when a target has a satisfied service bit — inferred: current cart routing behavior
- Future thresholds — Population and residence tier are condition inputs, not services — user
- Building unlocks — Separate unlock policy sharing the condition vocabulary — inferred: different consumers and lifecycle
- Package direction — Parent contracts with Anno, evaluator, and system implementations in child packages — user repository preference and `docs/repository-restructure-plan.md`
