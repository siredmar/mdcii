# Repository Restructure Plan

## Recommendation

Restructure around stable domain contracts, with concrete technology or format implementations below their parent package:

- keep executable packages thin;
- keep contracts and backend-neutral data in the parent package;
- put concrete implementations in child packages;
- group Anno 1602 formats under one namespace;
- remove the generic `core`, `files`, and flat cache packages by moving their responsibilities to owners;
- split `internal/game` only after introducing boundaries that avoid Go import cycles.

This should be a sequence of behavior-preserving changes, not a single repository-wide move.

## Applied structure

Implemented on `refactor/repository-structure`:

- thin `cmd/mdcii` and new `cmd/mdcii-validate` entry points;
- concrete runtimes under `internal/app/{ebiten,raylib,headless}`;
- neutral render contracts plus `render/{build,plan,ebiten,raylib}` children;
- neutral UI primitives in `internal/ui` plus `ui/{game,imgui,ebiten,raylib}` children;
- `internal/world` ownership with `generate`, `mapfile/json`, `minimap`, and `rotation` children;
- injected `game.System` scheduling, with the shipping movement tick extracted and transitional boundaries for the remaining simulation behavior;
- external loader contract with `game/load/anno1602` implementation;
- original-game formats under `internal/anno1602`;
- assets under `internal/asset`, with Anno and Ebiten-specific children;
- explicit per-installation file resolvers instead of the `pkg/files` singleton;
- one `raylib` build tag across runtime, renderer, and UI;
- dead format/texture packages and the unused atlas packer removed;
- protobuf source moved to `proto/anno1602` and regenerated in its owning package.

Deliberate compatibility choices and remaining migrations:

- the Go module stays `github.com/siredmar/mdcii-engine`; changing public import paths is a separate migration;
- ECS component structs stay in `game` so reflected component names and saves remain compatible;
- tileset ownership moved to `asset`, and ECS position components now use coordinate layouts owned by `world`; stable building and ware identifiers remain in `game/model` during the save-schema migration;
- shipping commands/transfers plus production, animation, and logistics child packages currently rely on legacy `GameState` methods. Moving their implementation state out of `game` remains Phase 4 work and must be done subsystem-by-subsystem;
- the mutable building definition registry remains compatibility debt until a catalog can be injected through construction, import, and native save/load paths.
- active tile geometry remains process-global in `asset`; replacing it with immutable projection configuration passed to game and render consumers remains required before parallel tilesets are safe.

The branch therefore applies the behavior-preserving repository moves and establishes the composition boundaries, but it does not claim the risky subsystem/state migration is complete. The shipping tick is the proof extraction; the remaining Phase 4 items stay explicitly open.

## Pre-migration map

AREA: The repository loads or generates an Anno-style world, simulates it in an ECS-backed game state, and presents it through Ebiten or Raylib-oriented rendering and UI code.

ENTRY POINTS
- `cmd/mdcii/main.go:main` — interactive application for the default `!headless` build.
- `cmd/mdcii/headless.go:main` — headless save/atlas validator.
- `cmd/assets_generator/main.go:main` — asset generation CLI.
- `cmd/cod_cat/main.go:main` — COD inspection CLI.
- `cmd/cod_parser/main.go:main` — COD parsing CLI.
- `cmd/imgui-poc/main_ebiten.go:main` — Ebiten ImGui proof of concept.
- `cmd/imgui-poc/main_raylib.go:main` — Raylib ImGui proof of concept.
- `cmd/placement_debug/main.go:main` — building-placement diagnostic tool.

CORE MODULES
- `cmd/mdcii/main.go` — composition, Ebiten loop, input, UI state, debug tools, loading, simulation scheduling, and drawing; too much application code for an entry point.
- `internal/game` — game state, ECS components, placement, production, logistics, ships, and persistence.
- `internal/render` — backend-neutral scene data and scene construction, with concrete Ebiten and Raylib children.
- `internal/ui` — immediate UI primitives, game UI composition, ImGui shell, and concrete backend renderers.
- `pkg/cod`, `pkg/chunks`, `pkg/gam`, `pkg/bsh`, `pkg/texture` — original-game formats and asset decoding mixed with engine-owned asset types.

FLOW
`cmd/mdcii:main` -> `NewGame` -> `atlascache` / `originalsave` / `mapgen` -> `game.GameState` -> `render.SceneBuilder` -> concrete renderer -> window

CALLERS
- `cmd/mdcii/main.go` — directly composes `game`, `render`, `render/ebitenbackend`, `ui`, and data-loading packages.
- `internal/render/ebitenbackend` and `internal/render/raylibbackend` — consume the parent `render` scene contract.
- `internal/originalsave` — constructs and configures `game.GameState` from `pkg` format packages.
- `cmd/assets_generator`, `cmd/cod_parser`, and `cmd/cod_cat` — consume the format and asset packages independently of the game runtime.

HIDDEN COUPLING
- `cmd/mdcii/main.go` stores concrete Ebiten renderer, terrain, UI, ImGui, simulation, and debug state in one `Game` type.
- `render.Renderer` contains only `DrawScene`, while callers still require concrete methods for target selection, terrain, deep water, and overlays (`internal/render/scene.go`, `cmd/mdcii/main.go`).
- mutable registries and defaults live in `internal/core/types.go`, `internal/game/save.go`, `internal/game/building_visual.go`, and `pkg/cod/buildings/types.go`.
- `pkg/files` is a process-wide singleton used by parsers, caches, importers, tools, and tests.
- backend build tags use both `rgfw` and `raylib`, so one platform concern has two feature names (`internal/render/raylibbackend`, `internal/app/raylibapp`, `internal/ui/raylibui`, `cmd/imgui-poc`).

## Evidence and pressure points

The default package graph has 48 packages, 92 production Go files, 39 test files, and no import cycles. The absence of cycles is worth preserving.

Largest production packages:

| Package | Production size | Main concern |
|---|---:|---|
| `internal/game` | 4,470 lines | Multiple simulation subsystems share one state and method namespace. |
| `pkg/cod` | 2,398 lines | Generated protocol code, parser mechanics, and COD concepts share a broad public namespace. |
| `cmd/mdcii` | 2,071 lines | `main.go` alone is 1,973 lines and is the real application layer. |
| `pkg/cod/buildings` | 1,141 lines | Specific COD schema correctly sits below COD, but remains mixed into the public surface. |
| `internal/originalsave` | 799 lines | File-format adapter, catalog registration, game configuration, and menu derivation are combined. |
| `pkg/chunks` | 799 lines | Original-save chunk formats have no Anno namespace. |

Specific issues:

1. `cmd/mdcii` is not a composition root. It owns long-lived application state and nearly every runtime concern.
2. `internal/game/systems.go` is 1,727 lines. Merely moving its methods into child packages is impossible: Go forbids defining methods on `game.GameState` outside package `game`.
3. `internal/core/types.go` mixes tilesets, wares, coordinates, buildings, and mutable registries. The name hides ownership and attracts more unrelated types.
4. Rendering already approximates the desired shape, but `ebitenbackend` and `raylibbackend` expose operations missing from the parent interface. The abstraction does not yet let the application depend only on the parent.
5. UI has the right pieces but inconsistent levels: legacy widgets are in `internal/ui`, neutral immediate primitives are in `internal/ui/immediate`, and implementations repeat the `ui` suffix.
6. `pkg/` mixes potentially reusable Anno format libraries with application-only building, atlas, animation, and world geometry packages. `pkg/texture/png`, `pkg/texture/sprites`, and `pkg/cod/basegad` currently have no in-repository callers.
7. Data discovery and loading are spread across `runtimepaths`, `atlascache`, `haeusercache`, `originalsave`, and the `pkg/files` singleton.
8. `github.com/siredmar/mdcii-engine` in `go.mod` differs from the repository path/name `mdcii`. This may be intentional, but should be decided before mass import moves.

## Go rule that shapes the hierarchy

A child directory is a separate Go package, not an extension of its parent. If `game/building` imports `game`, then `game` cannot import `game/building`.

Use this pattern:

```text
app composition -> parent contract + child implementations
child implementation -> parent contract
parent contract -X-> child implementation
```

For example, `game` may define `System`, `State`, and scheduling contracts. `game/production` may implement `game.System`. The application composition layer injects that implementation into `game`; `game` never imports `game/production`.

## Proposed target tree

Names are conceptual. Exact file moves should be done one phase at a time.

```text
cmd/
  mdcii/                       flags, backend selection, exit handling only
  mdcii-validate/              explicit headless validator executable
  assets-generator/            thin tool entry point
  cod-cat/                     thin tool entry point
  cod-parser/                  thin tool entry point
  placement-debug/             thin diagnostic entry point

internal/
  app/
    app.go                     backend-neutral application/use-case state
    runtime.go                 Runtime contract
    ebiten/                    Ebiten loop, input bridge, composition
    raylib/                    Raylib loop, input bridge, composition
    headless/                  validation runtime/use cases

  game/
    state.go                   State and stable domain-facing API
    components.go              shared ECS component data
    system.go                  System contract and injected schedule
    building/                  placement and building lifecycle system
    production/                production, fields, and resource flows
    logistics/                 roads, carts, coverage, and collectors
    shipping/                  ship behavior
    save/
      save.go                  save/load contracts
      native/                  native serializer implementation
    load/
      load.go                  external-game loader contract
      anno1602/                Anno 1602 -> game adapter

  world/
    map.go                     GameMap, TileType, TileCoord, WorldPos
    rotation.go                logical map rotation
    generate/                  procedural generation implementation
    minimap/                   map-derived minimap model/image

  render/
    scene.go                   Scene, DrawItem, Camera
    frame.go                   complete backend-neutral frame description
    renderer.go                renderer contract, if a complete common one exists
    build/                     game/ECS -> render frame adapter
    plan/                      projection, ordering, and shared render calculations
    ebiten/                    complete Ebiten renderer
    raylib/                    complete Raylib renderer

  ui/
    input.go                   backend-neutral input frame
    draw.go                    backend-neutral UI draw data
    context.go                 immediate UI context
    game/                      game-specific panels and status composition
    imgui/                     ImGui shell/view implementation
    ebiten/                    Ebiten UI renderer and input adapter
    raylib/                    Raylib UI renderer and input adapter

  asset/
    atlas.go                   backend-neutral atlas metadata/model
    animation/                 animation lookup and frame selection
    source.go                  asset source contract
    anno1602/                  original-game asset source implementation
    ebiten/                    Ebiten-only generated/fallback sprites

  anno1602/
    fs/                        case-insensitive game-file resolver; explicit instance
    cod/
      buildings/              building COD schema
      basegad/                 base gadget schema, if retained
    gam/                       GAM format parser
    chunks/                    save chunk structures
    graphics/
      bsh/                     BSH decoder
      palette/                 palette decoder

  ecs/                         generic ECS remains low-level
  testsupport/                 shared test builders/fixtures

proto/
  anno1602/
    cod.proto
```

Keep each executable directly under `cmd`; that convention is clearer than nesting tools under another `cmd/tools` level. Specificity should primarily organize library packages and implementations.

## Package placement decisions

### `pkg` versus `internal`

Default recommendation: move current `pkg` packages under `internal` because the repository does not currently define or document a supported external Go API. Commands in this module can still import `internal` packages.

If the Anno format parsers are intentionally a public library, retain only this public surface:

```text
pkg/anno1602/cod
pkg/anno1602/cod/buildings
pkg/anno1602/gam
pkg/anno1602/chunks
pkg/anno1602/graphics/bsh
pkg/anno1602/graphics/palette
```

Engine-owned packages such as the atlas, animation selection, building simulation types, and world rotation should still move to `internal`.

### `core`

Delete `internal/core` after moving each concept to its owner:

| Current concept | Proposed owner |
|---|---|
| `Tileset`, atlas dimensions | `internal/asset` |
| `WareType`, `WareSlot`, ware names | `internal/game/production` or shared `internal/game` data |
| `BuildingType`, `BuildingDef`, building registry | `internal/game/building` or shared `internal/game` data |
| `TileCoord`, `WorldPos`, `Direction` | `internal/world` |

Avoid replacing `core` with `common`, `shared`, or `util`.

### Projection and rotation

`internal/iso` and the isometric functions in `pkg/world/rotation` overlap conceptually. Keep logical world rotation in `internal/world`; move Cartesian/isometric projection and draw ordering to `internal/render/plan`.

### Format loading and caches

- Replace `pkg/files.Instance()` with an explicit `anno1602/fs.Resolver` passed to parsers and loaders.
- Put Anno-specific atlas/catalog loading behind `asset.Source` and `game/load.Loader` contracts.
- Keep caches as decorators or owned fields of concrete sources, not process-wide package maps.
- Move `internal/originalsave` to `internal/game/load/anno1602`; it is an adapter into the game model, not a peer of the game domain.

## Interface and implementation rules

1. Define an interface at the package that consumes it, not automatically beside every concrete type.
2. Use a parent contract only for a real boundary: multiple backends, external formats, test substitution, or lifecycle isolation.
3. Put concrete implementations below that contract: `render/ebiten`, `render/raylib`, `game/load/anno1602`.
4. Parent packages must not import their concrete children.
5. Add compile-time conformance checks in child packages:

   ```go
   var _ render.Renderer = (*Renderer)(nil)
   ```

6. Constructors live with implementations: `ebiten.New(...)`, `raylib.New(...)`, `anno1602.NewLoader(...)`.
7. Do not use registries or `init` functions to choose an implementation. Select and inject it in the composition layer.
8. Keep interfaces narrow but complete. The current one-method `render.Renderer` is too narrow because the caller still reaches into the concrete backend for the rest of a frame.
9. If Ebiten and Raylib cannot share a truthful render lifecycle, remove the decorative renderer interface. Let both concrete runtimes consume the same `render.Frame` contract instead.

## Desired dependency direction

```text
cmd/*
  -> app/{ebiten,raylib,headless}
      -> app + game + render/build + ui/game
      -> render/{ebiten,raylib} + ui/{ebiten,raylib}

game/{building,production,logistics,shipping}
  -> game -> world + ecs

render/build
  -> render + game

render/{ebiten,raylib}
  -> render + render/plan + asset

ui/{ebiten,raylib,imgui,game}
  -> ui

game/load/anno1602
  -> game/load + game + anno1602/*

anno1602/*
  -> format siblings only
  -X-> game, render, ui, app
```

## Migration plan

### Phase 0 — decisions and guardrails

1. Decide whether Anno format parsers are a supported public API. Default to `internal/anno1602`.
2. Decide the canonical module name: `mdcii` or `mdcii-engine`.
3. Choose one backend build tag, likely `raylib`, and document it.
4. Record current validation commands and ensure backend-specific tests carry matching build tags.
5. Add a root README with the package policy and supported commands.

Exit condition: naming and public API decisions are documented; default and backend-tag package graphs build before moves begin.

### Phase 1 — thin executable packages

1. Move `Game`, `GameOptions`, and the Ebiten loop from `cmd/mdcii/main.go` into `internal/app/ebiten` without changing behavior.
2. Move headless validation from the build-tag-alternate `cmd/mdcii/headless.go` into `internal/app/headless` and expose it through `cmd/mdcii-validate`.
3. Leave command packages with argument parsing, implementation selection, `Run`, and exit-code handling only.
4. Move reusable Cobra command logic from `cmd/<tool>/cmd` to `internal/tool/<tool>` only where it benefits tests or reuse; otherwise collapse it into the command package.

Exit condition: every `cmd/*` package is small and contains no simulation, rendering, format parsing, or asset logic.

### Phase 2 — make render and UI hierarchies consistent

1. Move `internal/render/build.go` to `internal/render/build` so the game/ECS adapter is below the neutral render model.
2. Move `internal/renderplan` to `internal/render/plan`.
3. Rename `internal/render/ebitenbackend` to `internal/render/ebiten` and `raylibbackend` to `render/raylib`.
4. Replace separate terrain/deep-water/scene/overlay calls with a complete `render.Frame` input handled inside each concrete renderer.
5. Either expand `render.Renderer` to cover the real common lifecycle or delete it and make `render.Frame` the stable seam.
6. Promote neutral `ui/immediate` types to `ui`, then rename `gameui`, `imguiview`, `ebitenui`, and `raylibui` to `ui/game`, `ui/imgui`, `ui/ebiten`, and `ui/raylib`.
7. Remove or isolate the legacy `Button`, `Panel`, and `Minimap` types in `internal/ui/ui.go` after callers use the neutral UI model.

Exit condition: application code does not import concrete renderer internals beyond selecting a runtime; backend packages depend inward on parent contracts.

### Phase 3 — establish domain ownership

1. Create `internal/world` and move the map data model out of `mapgen`; keep generation in `world/generate`.
2. Move minimap derivation to `world/minimap`.
3. Split world rotation from isometric render projection.
4. Move each `internal/core` concept to its owner and update one concept family per commit.
5. Replace mutable exported maps with immutable lookup functions or state/catalog objects passed explicitly.

Exit condition: `internal/core` is empty and removed; low-level packages have clear owners and no dependency on app, UI, or concrete rendering.

### Phase 4 — split game systems safely

1. Introduce `game.System` and an explicit ordered scheduler injected by the application.
2. Keep `game.State` and shared ECS component data in the parent package initially.
3. Extract one system at a time, starting with the least coupled candidate:
   - shipping;
   - building placement/lifecycle;
   - production and fields;
   - logistics, roads, and collectors.
4. Convert `GameState` methods being moved into methods on concrete system types or functions accepting `*game.State`.
5. Move each subsystem's tests with it and add contract tests at the parent boundary.
6. Move native serialization under `game/save/native` after the state boundary settles.

Exit condition: `internal/game` parent contains contracts and shared state, while behavior-specific packages import the parent and are composed externally. No parent/child import cycle exists.

### Phase 5 — consolidate Anno formats and asset sources

1. Move format packages into the chosen `internal/anno1602` or `pkg/anno1602` hierarchy.
2. Move `proto/cod.proto` under `proto/anno1602` and regenerate code into the COD package; do not hand-edit generated files.
3. Introduce an explicit file resolver and remove `pkg/files` global state.
4. Implement `game/load/anno1602` from the current `originalsave` code.
5. Implement `asset/anno1602` from the current atlas/HAEUSER loading and caches.
6. Move Ebiten-specific sprite generation from `internal/gfx` below `asset/ebiten` or `render/ebiten`.

Exit condition: original-game formats know nothing about the engine; adapters are the only packages that translate formats into game or asset models.

### Phase 6 — cleanup and enforcement

1. Verify whether `pkg/texture/png`, `pkg/texture/sprites`, and `pkg/cod/basegad` are intentionally retained; remove or document packages with no callers.
2. Delete compatibility aliases after downstream imports are migrated.
3. Update architecture documents to the final paths and remove superseded migration plans.
4. Add an import-boundary test or dependency rule that rejects imports from neutral parents into concrete children.
5. Run formatting, tests, tagged builds, and static analysis after every move.

Exit condition: no generic catch-all packages, no unexplained public packages, no import cycles, and no executable containing domain logic.

## Validation matrix

Run after each phase, with tag-specific tests fixed to match production files:

```sh
go test ./...
go test -tags raylib ./...
go test -tags headless ./...
go vet ./...
git diff --check
```

Also verify these architectural invariants:

- `go list` reports no import cycles.
- parent contract packages do not import concrete children;
- `cmd/*` imports application runtimes, not game internals or format parsers;
- format packages do not import `game`, `render`, `ui`, or `app`;
- only concrete backend packages import Ebiten, Raylib, or their UI bindings;
- package-level mutable state is absent except immutable generated tables.

## Suggested PR sequence

1. Document package policy, module-name decision, and build-tag decision.
2. Extract the Ebiten and headless application runtimes from `cmd/mdcii`.
3. Normalize `render` and `ui` child packages.
4. Introduce `world`; remove `core` concept by concept.
5. Introduce the game system contract; extract shipping as the proof case.
6. Extract remaining game systems one at a time.
7. Consolidate Anno format packages and replace the file singleton.
8. Consolidate asset loading and caches.
9. Remove dead packages and enforce dependency rules.

The first implementation PR should be Phase 1 only. It gives the largest structural improvement with the least domain risk and creates the composition boundary needed for every later phase.
