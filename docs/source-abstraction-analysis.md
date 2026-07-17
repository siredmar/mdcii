# Source abstraction analysis

Date: 2026-07-17  
Branch inspected: `refactor/unify-app-core`

This analysis focuses on calculations and repeated policies that can become stable packages. It deliberately avoids extracting helpers merely to shorten files. A package is proposed only when it has a coherent vocabulary, more than one caller, and a boundary that can be tested without booting a renderer or a full game.

## Repository map

AREA: Loads or generates an Anno-style world, advances ECS-backed simulation systems, builds a backend-neutral frame, then renders it with Ebiten or Raylib.

ENTRY POINTS
- `cmd/mdcii/main.go:13`: `main` — default Ebiten executable.
- `cmd/mdcii/main_raylib.go:13`: `main` — Raylib executable selected by build tag.
- `cmd/mdcii-validate/main.go:11`: `main` — headless save validator.
- `internal/app/app.go:124`: `New` — asset, catalog, save, and simulation composition root.
- `internal/app/ebiten/app.go:305`: `Run` — Ebiten event-loop adapter.
- `internal/app/raylib/app.go:50`: `Run` — Raylib event-loop adapter.

CORE MODULES
- `internal/app` — renderer-neutral input, camera, UI state, frame construction, and system schedule composition.
- `internal/game` — ECS components, aggregate state, placement, production, logistics, resources, roads, and persistence.
- `internal/render` and `internal/render/build` — backend-neutral scene contracts and ECS-to-scene adaptation.
- `internal/game/load/anno1602` — original save import into `game.GameState`.
- `internal/asset/anno1602` and `internal/asset/atlas` — original asset decoding, catalog construction, atlas generation, and caching.

FLOW

```text
cmd/mdcii
  -> app.New
  -> game/load/anno1602.Loader or world/generate
  -> game.Schedule.Update
  -> app.BuildFrame
  -> render/build.SceneBuilder
  -> app/{ebiten,raylib}
  -> render/{ebiten,raylib} + ui/{ebiten,raylib}
```

CALLERS
- `cmd/mdcii` calls the graphical application adapters.
- `cmd/mdcii-validate` calls the same loading domain through a headless validator.
- `internal/app` injects concrete `game.System` implementations and consumes the `game/load.Loader` contract.
- `internal/app/{ebiten,raylib}` consume the parent `app` frame contract.

HIDDEN COUPLING
- Tile dimensions are mutable package globals in `internal/asset`; both simulation and render projection read them.
- `GameState` owns derived indexes and caches whose invalidation is spread across placement, road, field, and import paths.
- ECS queries use reflected component-name strings, so renames are not compiler checked.
- Build tags choose concrete graphical implementations; default, Raylib, and headless builds expose different files.

## Findings ranked

| Priority | Candidate | Evidence | Target package | Risk |
|---|---|---|---|---|
| P0 | Isometric projection | Same project, unproject, rotation, and negative-floor math exists in simulation and render | `internal/geometry/isometric` | Low |
| P0 | Point movement | Worker/cart and ship movement independently normalize a vector and clamp to the destination | `internal/game/movement` | Low |
| P1 | Road-grid traversal | Shortest-path and reachable-set code both implement cardinal BFS | `internal/game/road/path` | Medium |
| P1 | Screen planning | Ebiten and Raylib repeat camera projection, tile-diamond geometry, sprite bounds, and tint math | `internal/render/plan/screen` | Medium |
| P1 | Stock ledger | Island stock, ship storage, cart capacity, and transfer helpers repeat add/remove/space clamping | `internal/game/storage/ledger` | Medium |
| P1 | Typed ECS queries | 49 string queries and 179 component lookups; `systems.go` alone has 22 and 75 | `internal/ecs` | Medium |
| P2 | Binary decode cursor | Chunk readers mix three decoding styles and several unchecked slices/manual little-endian expressions | `internal/anno1602/decode` | Medium |
| P2 | Building footprint and occupancy | Rectangle containment and footprint tile loops are repeated across placement, deletion, lookup, render, and debug code | `internal/game/building/footprint`, then `internal/game/building/occupancy` | Medium-high |

## 1. Move isometric math out of render

### Evidence

- `internal/game/projection.go:7`, `:21`, and `:38` define `projectTile`, `unprojectTile`, and `rotateTile`.
- `internal/render/plan/isometric/iso.go:12`, `:29`, and `:57` define the same operations as `TileToScreen`, `ScreenToTile`, and `RotateTile`.
- Both implementations use the same rotation switch, half-tile Y correction, `floor(value + 0.5)` behavior, and mutable `asset.TileWidth`/`asset.TileHeight` globals.

The current package location creates the duplication: simulation should not import a render-planning package, even though the calculation itself is not renderer-specific.

### Proposed boundary

```go
package isometric

type Projection struct {
    TileWidth  float64
    TileHeight float64
}

func (p Projection) Project(tileX, tileY, rotation int) (x, y float64)
func (p Projection) Unproject(x, y float64, rotation int) (tileX, tileY int)
func RotateTile(tileX, tileY, mapWidth, mapHeight, rotation int) (x, y int)
```

Use a value object rather than reading asset globals inside the package. Application composition can construct the active projection from the selected tileset. No interface is needed; this is deterministic math.

### Migration

1. Add table tests covering all rotations, negative coordinates, and both supported tile sizes.
2. Make `internal/game/projection.go` and `internal/render/plan/isometric` temporary adapters.
3. Migrate callers package by package.
4. Remove both adapters after the last import moves.

## 2. Extract destination-clamped movement

### Evidence

- `internal/game/systems.go:1100` implements `moveWorldPosToward`; workers call it at `:1000` and `:1030`, and carts use the same movement path later in the file.
- `internal/game/shipping/system.go:14` independently computes distance, normalizes the delta, clamps movement at the target, and marks arrival.

### Proposed boundary

```go
package movement

type Point struct { X, Y float64 }

func AdvanceToward(current, target Point, maxDistance float64) (next Point, arrived bool)
```

Keep component reads/writes in the concrete systems. The child package owns only movement policy. Tests should specify zero distance, zero/negative step, overshoot, exact arrival, and diagonal movement.

## 3. Extract cardinal road traversal

### Evidence

- `internal/game/road.go:67` implements shortest-path BFS and reconstructs the path at `:363`.
- `internal/game/road.go:301` performs building-to-building road-path adaptation.
- `internal/game/collector.go:133` implements another cardinal BFS to compute the road set reachable from a hub.
- Both algorithms own a queue, visited set, four cardinal offsets, bounds checks, and road-passability checks.

### Proposed boundary

```go
package path

type Passable func(world.TileCoord) bool

func Shortest(from, to world.TileCoord, passable Passable) []world.TileCoord
func Reachable(starts []world.TileCoord, passable Passable) map[world.TileCoord]struct{}
```

The `game` parent remains the adapter: it supplies closures over `Map.InBounds` and `HasRoad`, handles building footprints, and owns cache invalidation. A callback is sufficient; a graph interface would add ceremony without another implementation.

## 4. Share backend-neutral screen calculations

### Evidence

- `internal/render/ebiten/backend.go:61` and `internal/render/raylib/backend.go:90` repeat drawable collection and stable `(depth, layer)` sorting.
- Building visibility and anchoring are calculated in `internal/render/ebiten/backend.go:102` and again in `internal/render/raylib/backend.go:134`/`:173`.
- Raylib defines a private screen-rectangle test at `internal/render/raylib/backend.go:201` while `internal/render/plan/viewport.go` already owns related sprite-culling functions.
- `internal/render/ebiten/overlay.go:37` and `internal/render/raylib/overlay.go:37` repeat tile rotation, isometric projection, camera transform, and diamond half-width/half-height calculation.
- Tint and radius-shadow channel scaling are repeated with backend-specific color types.

### Proposed boundary

`internal/render/plan/screen` should return primitive numbers and backend-neutral RGBA values:

```go
func WorldToScreen(camera render.Camera, x, y float64) (screenX, screenY float64)
func RectVisible(x, y, width, height float64, screenWidth, screenHeight int) bool
func BuildingAnchor(item render.DrawItem, pivotX, pivotY float64, camera render.Camera) (x, y float64)
func TileDiamond(tileX, tileY, mapWidth, mapHeight int, camera render.Camera) [4]Point
func MultiplyRGBA(base, tint RGBA) RGBA
func ShadeRGBA(value RGBA, scale float64) RGBA
```

Keep texture lookup and draw calls concrete in `render/ebiten` and `render/raylib`; their fallback assets genuinely differ. Do not introduce a large backend interface below `app.Renderer`.

## 5. Extract a generic stock ledger

### Evidence

- `internal/game/resources.go:103` and `:130` clamp island-stock additions/removals against capacity and availability.
- `internal/game/ship.go:193` computes per-ware space; `:225` repeats availability, space, add, and remove logic for ship-to-storage transfers.
- `internal/game/systems.go:1612` computes the same capacity-minus-current rule for cart deposits.
- Mirror helpers in `internal/game/ship.go` repeat saturating add/subtract behavior.

### Proposed boundary

```go
package ledger

func Space[K comparable](items map[K]float64, capacity float64, key K) float64
func Add[K comparable](items map[K]float64, capacity float64, key K, requested float64) float64
func Remove[K comparable](items map[K]float64, key K, requested float64) float64
func Transfer[K comparable](source, target map[K]float64, targetCapacity float64, key K, requested float64) float64
```

Keep `StorageComp` and `IslandResourceComp` in `game`; they are persistence/domain schemas. The ledger package owns numeric policy only. Parent adapters remain responsible for ECS writes and the special island/harbor mirror contract.

Before migration, explicitly lock down the current meaning of `capacity <= 0`: ship storage treats it as unlimited, while island resources require a real capacity. That difference belongs in adapters or named policy options, not an implicit branch in generic code.

## 6. Add type-safe ECS query helpers

### Evidence

Production code currently contains 49 reflected string queries and 179 `ecs.GetComponent` calls. Hotspots:

- `internal/game/systems.go`: 22 queries, 75 component reads.
- `internal/app/overlays.go`: 1 query, 24 component reads.
- `internal/game/building.go`: 3 queries, 18 component reads.
- `internal/game/collector.go`: 4 queries, 14 component reads.
- `internal/render/build/build.go`: 4 queries, 11 component reads.

`internal/ecs/ecs.go:128` and `:136` accept reflected type-name strings, so a package or type rename compiles but can silently return no entities.

### Proposed boundary

Add compiler-checked query functions in `internal/ecs/typed_query.go`, in the existing package:

```go
func Query1[A any](world *World) []EntityID
func Query2[A, B any](world *World) []EntityID
func Query3[A, B, C any](world *World) []EntityID
```

Start with typed IDs; retain explicit `GetComponent` and `SetComponent` at mutation sites. Only add iterator/view APIs after usage shows a safe lock and mutation contract.

This is an intentional exception to the subdirectory preference. Querying is core ECS behavior. A child `ecs/query` package would force reflection internals into the public API or wrap the unsafe string API without removing the problem.

## 7. Standardize bounded binary decoding

### Evidence

- `internal/anno1602/chunks/chunk.go:78` uses `binstruct` and manually copies a declared chunk range.
- `internal/anno1602/chunks/island3.go:21`, `island4.go:41`, `island5.go:57`, and `deer.go:21` repeat `structex.Size`, unchecked slicing, and `structex.Decode`.
- `internal/anno1602/chunks/kontor2.go` uses `binary.LittleEndian` directly.
- `internal/anno1602/chunks/islandhouse.go` reconstructs little-endian values with shifts.
- `internal/anno1602/graphics/bsh/reader.go` uses another mix of `structex`, slicing, and manual shifts.

### Proposed boundary

```go
package decode

type Cursor struct { /* data and offset */ }

func New(data []byte) *Cursor
func (c *Cursor) Remaining() int
func (c *Cursor) Bytes(length int) ([]byte, error)
func (c *Cursor) U16() (uint16, error)
func (c *Cursor) U32() (uint32, error)
func StructLE[T any](c *Cursor) (T, error)
```

Every operation must bounds-check and include offset/context in errors. Migrate one file format per commit; do not rewrite all decoders at once. This package may eventually remove `structex` and `binstruct`, but dependency deletion is an outcome, not the initial goal.

## 8. Separate building footprints from occupancy lookup

### Evidence

- `internal/game/building.go:13` checks every tile in a rotated footprint.
- `internal/game/building.go:49` loops the same footprint to remove replaceable trees.
- `internal/game/building.go:434` restores tiles during deletion.
- `internal/game/building.go:545` performs rectangle containment while scanning every building.
- `internal/app/interactions.go` repeats rectangle containment for debug hit testing.
- `internal/game/building/radius` already owns continuous footprint-distance semantics, but it is not an integer occupancy model.

### Proposed boundary

First add `internal/game/building/footprint`:

```go
type Rect struct { X, Y, Width, Height int }

func (r Rect) Contains(tile world.TileCoord) bool
func (r Rect) Tiles(yield func(world.TileCoord) bool)
func (r Rect) Center() world.TileCoord
```

Then, only after callers use the same rectangle semantics, add `internal/game/building/occupancy` as a concrete tile-to-entity index. `GameState` should own the index and invalidate/update it on placement, deletion, load, and import. Do not hide ECS or `GameState` behind an occupancy interface unless a second consumer needs substitution.

The existing continuous `building/radius.Footprint` can accept conversions from the integer rectangle; avoid merging integer occupancy and radius tolerance into one ambiguous type.

## System package direction

The interface/concrete layout is already sound:

- `app.Renderer` lives in the consuming parent; implementations live in `app/ebiten` and `app/raylib`.
- `game.System` and `game.Initializer` live in the parent; implementations live below `game` and are injected by `app`.
- `game/load.Loader` lives in the consuming parent; the Anno implementation lives in `game/load/anno1602`.
- `render/build.Shadower` lives next to its consumer; `app` supplies the implementation.

Keep this direction. However, `game/production`, `game/logistics`, and `game/building/animation` are currently mostly thin wrappers that call large `GameState` methods still defined in the parent. After extracting the pure packages above, move orchestration into those concrete child system packages. Do not solve this by defining a giant `GameState` interface; export only the narrow operations each concrete system actually needs.

## Proposed package tree

```text
internal/
  geometry/
    isometric/             # pure tile/world projection
  game/
    building/
      animation/           # concrete game.System
      footprint/           # integer footprint semantics
      occupancy/           # concrete spatial index, later
      radius/              # continuous range semantics, existing
    logistics/             # concrete game.System
    movement/              # pure destination-clamped movement
    production/            # concrete game.System
    road/
      path/                # pure cardinal BFS
    shipping/              # concrete game.System
    storage/
      ledger/              # pure stock/capacity arithmetic
  render/
    plan/
      screen/              # backend-neutral screen calculations
  anno1602/
    decode/                # bounded little-endian cursor
```

## What not to abstract yet

- Do not add interfaces for projection, movement, pathfinding callbacks, ledger arithmetic, or decode cursors. They are deterministic utilities with no alternate runtime implementation.
- Do not unify Ebiten and Raylib texture/draw APIs. Share the plan and numbers; keep GPU objects and draw calls concrete.
- Do not create a generic `utils`, `common`, or `helpers` package. Each extraction above has domain vocabulary and an owning parent.
- Do not move persisted ECS component structs out of `game` merely to satisfy directory symmetry. Their package identity is part of save/query compatibility.
- Do not extract the debug overlay line-by-line layout yet. Repetition exists, but it is presentation-specific, low risk, and not shared outside `app`.
- Do not combine all `systems.go` logic into one new child package. Extract one coherent policy and one concrete system at a time.

## Recommended implementation order

Each item should be at least two reviewable commits when callers are numerous: package plus tests, then caller migration and dead-code removal.

1. `geometry/isometric` — exact duplicate, broad dependency improvement, easy equivalence tests.
2. `game/movement` — small pure calculation used by multiple systems.
3. `game/road/path` — consolidate BFS while behavior is well covered.
4. `render/plan/screen` — migrate overlay projection first, then building/marker culling and color math.
5. `game/storage/ledger` — lock down capacity semantics before migrating transfers.
6. Typed ECS queries — mechanical migration by package; no behavior change.
7. `anno1602/decode` — migrate one chunk type per commit with malformed-input tests.
8. Building footprint, then occupancy index — semantic consolidation before performance structure.
9. Finish moving production/logistics/animation orchestration into their concrete child packages.

## Verification gates

For every extraction:

- Add direct unit tests for the new pure package before migrating callers.
- Preserve old/new equivalence tables during migration, especially rotations, negative coordinates, movement arrival thresholds, BFS path order, capacity boundaries, and truncated binary input.
- Run `go test -tags headless ./...`.
- Run `go test -tags raylib ./...`.
- Build default and Raylib `cmd/mdcii` variants.
- Run `go vet` on changed packages.
- For decoder and loader changes, validate at least one real `.gam` save through `cmd/mdcii-validate`.
- For render-plan changes, compare both backends against the same scene fixtures; backend-specific smoke tests remain separate.
