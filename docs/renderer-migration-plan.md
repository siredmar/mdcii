# Renderer Migration Plan — donburi first, then renderers

> Superseded by `docs/repository-restructure-plan.md`. Paths and branch status below are retained as historical migration context.

Status: **Phases 1 + 3 implemented** — ebiten backend re-hosted behind the
neutral scene seam, and a raylib backend + entry point consuming the same
`Scene`. Core unchanged, no donburi. Branch: `renderer-migration`.

Implemented so far:
- `internal/render` — backend-neutral `Scene`/`DrawItem`/`Camera`/`Renderer` +
  `SceneBuilder` that adapts this repo's `internal/ecs` world into a scene (no
  ebiten import).
- `internal/render/ebitenbackend` — the ebiten `Backend` (resolves items to
  `*ebiten.Image` and draws them) plus a cached `TerrainRenderer` pass.
- `cmd/mdcii` now builds a `Scene` each frame and hands it to the backend; the
  old inline `drawTerrain`/`drawActors`/collect/index code (~430 lines) was
  removed. HUD/debug/helper overlays are described as backend-neutral
  `render.Overlay` primitives and drawn by the active backend.
- `internal/render/raylibbackend` (`//go:build raylib`, cgo) — draws the same
  `Scene` with raylib `DrawTexturePro`, resolving building sprites directly
  from the raw `atlas.TextureAtlas` (packed sheets + per-frame src-rect +
  pivot) with **no ebiten dependency**; terrain drawn as tile-type-colored flat
  isometric diamonds; non-atlas roads/trees drawn with simple fallback
  primitives; markers/ships as circles. A `!raylib` stub keeps the package
  buildable without the tag.
- `cmd/mdcii-raylib` (`//go:build raylib`) — a raylib window/main-loop entry
  that runs the identical core simulation tick and camera controls, then
  `backend.DrawTerrain` + `backend.DrawScene`.
- Phase 4 groundwork: `internal/render.Overlay` now describes small
  backend-neutral overlay primitives (tile diamonds, rects, text), and both the
  ebiten and raylib backends can draw them. The ebiten panel, infobar, minimap,
  debug-world field/selected tile highlights, build/road footprint validity
  highlights, radius coverage wash, FPS text, debug info panel, selected
  ship/building info panels, and island resources panel now go through this path;
  legacy Ebiten-only UI drawing helpers were removed. The raylib entry point uses it
  for a live status panel, click-selected tile highlight, and selected
  ship/building info panels backed by `GameState.SelectedShip` /
  `GameState.SelectedBuilding` (including non-road building coverage radius),
  and now projects with the current resized window dimensions instead of the
  startup size. Raylib HUD bounds are also used for input hit-testing so panel,
  minimap, debug, and selected-info clicks do not leak through to world
  selection/placement. Raylib also has a compact edit flow:
  number-key building/road selection including Harbor, Marketplace, Fisher Hut,
  House, Woodcutter, Farm, Field, Tree, and Road, Delete/Backspace delete mode,
  Q/E build rotation, Escape cancel, left-click placement/removal, and footprint/target
  validity preview through the same overlay tile diamonds. Valid atlas-backed
  building placements and fallback tree placements also append a temporary
  `DrawItem` to the raylib `Scene` so the same sprite/fallback resolver draws
  the actual building preview. Raylib also has
  a lightweight minimap overlay drawn from map tiles with viewport/selection
  markers, FPS text, an R-toggled island resources panel, an O-toggled
  farm/woodworker debug overlay with target-field highlights, plus a
  build/selection radius overlay and scene dimming using the same
  footprint-edge distance rule as the ebiten path.
- Verified: default `go build ./...` + `-tags headless`, `go vet` (both tags),
  render/game/iso tests green, including a deterministic golden `Scene`
  snapshot for the backend-neutral scene contract; the ebiten app renders the real `game00.gam`
  live; the raylib binary builds (cgo), opens a GL/X11 window, loads the
  savegame, and uploads all 8 atlas sheets as GPU textures without crashing.

Remaining (optional): broaden Phase 4 with richer raylib HUD parity if future
UI surfaces need more primitives; a genuine 3D backend (meshes) if ever desired.
The seam is in place for both.

This document analyzes two questions in the order the project asked for:

1. **What would it take to migrate this repo's core ECS to `donburi`** (the ECS
   the `mdcii-engine` renderers are built on)?
2. **Given that answer, how should we migrate the renderers** (the ebiten 2D
   backend and the raylib "3D" backend) into this repo?

The guiding constraint from the goal: *this is only about the renderers; core
game logic should stay the same. Adapt the renderers to this repo's core rather
than reshape the core to fit the renderers.* The donburi question is analyzed
because the engine renderers are written against donburi — but as shown below,
migrating the core to donburi **conflicts** with that constraint, so the
recommended path keeps this repo's ECS and adapts the renderers.

---

## 0. The two codebases at a glance

Both repos share the module path `github.com/siredmar/mdcii-engine` and common
lineage (identical `pkg/world/rotation`, same COD/atlas heritage), but they have
**diverged in their core data layer**:

| Aspect | this repo (`mdcii`) | engine (`mdcii-engine`) |
|---|---|---|
| ECS | hand-rolled `internal/ecs` (reflect-keyed maps) | `github.com/yohamta/donburi` (archetype storage) |
| Component access | **value copy** — `GetComponent[T]` returns `*T` copy; mutate then `SetComponent` writeback | **reference** — `ComponentType.Get(entry)` returns live `*T`; mutate in place |
| Components | 25 rich game-logic types (`FieldComp`, `OriginalProductionComp`, `IslandResourceComp`, `RoadComp`, …) | 8 render-oriented types (`animation`, `building`, `camera`, `control`, `island`, `position`, `tile`, `world`) |
| Renderer coupling | core is **ebiten-free**; renderer reads core one-way from `cmd/mdcii/main.go` | renderers query donburi world directly via `pkg/ecs/systems` |
| Save/load | reflection-driven JSON over a 25-entry `componentRegistry` | savegame → donburi world builder |
| Ebiten dep | only in `cmd/mdcii` (behind `//go:build !headless`) + texture packages | embedded in shared `components.Tile.Image`; even raylib imports ebiten |

Key correction to expectations: **neither engine renderer is true 3D.** The
raylib backend is a 2D billboard renderer — `rl.DrawTexturePro` of atlas
sub-rects, same atlas the ebiten path uses. "3D migration" means porting the
raylib sprite backend, not meshes/heightmaps.

---

## 1. Analysis: migrating this repo's core to donburi

### 1.1 What donburi would change

donburi's model is fundamentally different from `internal/ecs`:

- **Reference semantics.** `pos := components.PositionType.Get(entry); pos.X = 5`
  mutates storage directly. This repo's code is written around **value copies**:
  it reads with `ecs.GetComponent[T]`, mutates the local copy, then calls
  `ecs.SetComponent`/`World.Set` to write back. Every one of the ~50
  `SetComponent` + 27 `World.Set` write-back sites would change meaning, and any
  place that *relies* on the copy being detached (read without writeback,
  snapshotting) becomes a subtle aliasing bug.
- **Entities are `*donburi.Entry`, not `uint64` IDs.** This repo threads
  `ecs.EntityID` everywhere: struct fields (`FarmID`, `WorkerID`, `FieldID`,
  `SelectedBuilding`, `roadIndex map[TileCoord]ecs.EntityID`, `hubReach`),
  save-file IDs, and cross-entity references. donburi has `donburi.Entity` (an
  id) plus `*donburi.Entry` (a handle); mapping this repo's persistent
  `EntityID` references onto donburi's model is invasive.
- **Queries are typed filters**, e.g.
  `query.NewQuery(filter.Contains(PositionType, BuildingType))`, versus this
  repo's string-name `World.Query("game.PositionComp", …)`. All 53 query sites
  change form.
- **Component registration** is `donburi.NewComponentType[T]()` globals, versus
  reflect-keyed-by-name. The 25 components each need a `ComponentType` var.

### 1.2 Scale of the change

- **~330 call sites** across 11 files (all in `internal/game` + `cmd/mdcii`):
  182 `GetComponent`, 50 `SetComponent`, 27 `World.Set`, 53 `Query`, 14
  `Spawn`/`SpawnWith`.
- **25 component types** to redefine as donburi component types.
- **Save/load rewrite** (`internal/game/save.go`): the reflection JSON scheme is
  bound to `internal/ecs`'s type-keyed storage and the `uint64` IDs. donburi
  entries would need a new (de)serializer, and the stable-ID contract that
  savegames depend on must be preserved.
- **Systems rewrite**: `internal/game/systems.go` (growth, workers, production,
  animation) is the densest user of value-copy semantics and would need careful
  per-loop conversion to in-place mutation.

### 1.3 Why this conflicts with the goal

Migrating to donburi is a **core rewrite**, not a renderer change. It touches
game logic in every system, the save format, and the entity-reference model —
exactly the "core game logic" the goal says to keep stable. It also risks a
class of aliasing/write-back regressions that are hard to test for. The only
thing it *buys* us is that the engine's renderers could read a donburi world
more directly — but that benefit is achievable far more cheaply with an adapter
(Section 2) that does not touch core.

**Conclusion:** do **not** migrate the core to donburi. Treat donburi as an
implementation detail of the *foreign renderers* and bridge to it (if needed) at
the renderer boundary only. This keeps the core untouched and satisfies the
"adapt the renderers to the core" constraint.

(If donburi adoption is ever desired for its own sake, it should be a separate,
independently-justified initiative with its own plan — not a prerequisite for
renderers.)

---

## 2. Rethought renderer migration (core stays on `internal/ecs`)

### 2.1 The seam that already exists

This repo is already well-positioned:

- **Core is ebiten-free.** `internal/game`, `internal/ecs`, `internal/core`,
  `internal/mapgen` do not import ebiten. Ebiten only lives in `cmd/mdcii`
  (behind `//go:build !headless`) and the texture packages
  (`pkg/texture/{animations,sprites}`). A `//go:build headless` binary already
  runs the core without a renderer.
- **The draw path already builds a scene list.** `drawActors` in
  `cmd/mdcii/main.go:908` collects `[]actorDraw{depth, layer, draw func(*ebiten.Image)}`
  from `collectBuildingDraws / collectShipDraws / collectFieldWorkerDraws /
  collectCartDraws`, sorts by `renderplan.DrawBefore`, then blits. The only
  ebiten-specific part is that `draw` is a closure over `*ebiten.Image`.
- **`renderplan` is pure math** (culling, draw order, projection helpers) — no
  ebiten. Fully reusable.
- **The atlas layer is backend-neutral.** `pkg/texture/atlas` holds sprites as
  `image.Image` with `Metadata{PNGIndex, X, Y, Width, Height, PivotX, PivotY,
  Rotation, AnimationIndex}`. Only `pkg/texture/animations` converts those to
  `*ebiten.Image`. A raylib backend can consume the atlas metadata + raw sheets
  and upload its own GPU textures (exactly as the engine's raylib path does,
  keying on `PNGIndex` + src-rect).
- **Both repos' `TileToScreen` are the same isometric projection** and both use
  the shared `pkg/world/rotation`. The engine folds discrete tile size via a
  `zoom` package `{64,32,16}`; this repo folds it via `core.SetTileset`
  (`TileWidth/Height`) + a continuous `zoom float64`. They reconcile directly.

The former dormant `internal/engine.Renderer` interface was deleted. It was
dead code (nobody imported it) and lived at the wrong altitude (`DrawSprite`,
`DrawRect`, `DrawText` primitives coupled to `*ebiten.Image`). The active
abstraction is `internal/render.Renderer`, which consumes the world `Scene`.

### 2.2 The right abstraction: a neutral RenderList + a Renderer interface

Introduce a backend-neutral **scene description** produced from this repo's ECS,
and a `Renderer` interface that consumes it. This is the single seam that lets
both the ebiten and the raylib backend attach without touching core.

```go
// internal/render (new package; imports only core/game/ecs/iso/renderplan/atlas — NO ebiten)

// SpriteRef identifies an atlas sprite independently of any GPU/image type.
type SpriteRef struct {
    AtlasID   int // == BuildingVisualComp.AtlasID
    Rotation  int // (buildingRotation - viewRotation + 4) % 4
    Frame     int // AnimationFrame (live-read each frame)
}

// DrawItem is one renderable, in WORLD/TILE space (not pre-projected to screen),
// so a 3D/alternate-projection backend can reproject. Screen-space is derived by
// the backend via the shared iso projection + camera.
type DrawItem struct {
    Kind        ItemKind // Terrain | Building | Tree | Ship | Worker | Cart | Overlay
    TileX,TileY int
    WorldX,WorldY float64  // for sub-tile actors (ships/workers/carts)
    Depth       float64    // renderplan depth
    Layer       int        // renderplan layer
    Sprite      SpriteRef
    PivotX,PivotY float64   // anchor (atlas Metadata pivot or programmatic footprint)
    DrawOffsetY float64
    ColorScale  [4]float64  // tint/shadow (radius overlay, selection)
}

type Scene struct {
    Items    []DrawItem   // already cull-filtered; backend sorts or trusts order
    Camera   Camera       // camX, camY, zoom, rotation, tile size
    // Overlays kept separate (screen-space HUD) — see 2.5
}

type Renderer interface {
    Init(cfg Config) error
    BeginFrame()
    DrawScene(scene *Scene)
    EndFrame()
    ScreenSize() (int, int)
    Shutdown() error
}
```

Notes that make this fit both backends:

- **World/tile coords, not screen coords, are first-class.** The ebiten backend
  reprojects with `iso.TileToScreen` + camera exactly as today; a raylib backend
  can do the same (it currently duplicates the identical formula). Keeping items
  unprojected is what leaves the door open to a genuinely different projection
  later.
- **`SpriteRef` (AtlasID/Rotation/Frame), not an image handle.** This is the
  crucial decoupling. The ebiten backend resolves it to `*ebiten.Image` via
  `pkg/texture/animations`; the raylib backend resolves it to a page texture +
  src-rect via atlas metadata. Core/scene never mention ebiten.
- **Live animation frames.** Building frames are advanced by core systems each
  tick and read live from `BuildingVisualComp.AnimationFrame`; the scene is
  rebuilt every frame (no cross-frame caching), matching current behavior.

### 2.3 Scene builder (the adapter from this repo's ECS)

Move the *data-collection* half of the current draw code into the new package,
depending only on core:

- Port `collectBuildingDraws / collectShipDraws / collectFieldWorkerDraws /
  collectCartDraws` and the `drawTerrain` tile enumeration into a
  `BuildScene(gs *game.GameState, cam Camera) *Scene`.
- Reuse `renderplan` for culling and `DrawBefore` ordering unchanged.
- Emit `DrawItem`s instead of `actorDraw{draw: closure}`. The pivot/footprint
  anchoring conventions (atlas `Metadata.PivotX/Y`, `gfx.FootprintY`/`TreeFootY`,
  the `+TileWidth/2` terrain translate) are resolved into `DrawItem.PivotX/Y` so
  no backend re-derives them.

This half has **no ebiten dependency** and is pure translation of existing code
— low risk, high test value (it can be unit-tested by asserting scene contents
for a known world).

### 2.4 Backends

- **Ebiten backend** (`internal/render/ebiten`): consumes `Scene`, resolves
  `SpriteRef` → `*ebiten.Image` via the existing `pkg/texture/animations`
  lookup (`Animations[AtlasID][rot].Frames[frame]` + `FrameMeta` pivots), and
  blits with the current `GeoM` translate/scale/colorscale math lifted from
  `actorDraw.draw` and `drawTerrain`. This is a faithful re-hosting of today's
  renderer behind the interface — the reference implementation and regression
  baseline.
- **Raylib backend** (`internal/render/raylib`, `//go:build raylib`, cgo):
  ported from the engine's `pkg/renderer/raylib`. Reused as-is: the
  `DrawTexturePro` per-tile draw, the atlas-page-texture upload
  (`ensureAtlasTextures*`), the src-rect inset, camera/zoom screen mapping.
  Rewritten to (a) consume this repo's `Scene` instead of a donburi world, and
  (b) resolve `SpriteRef` via this repo's `pkg/texture/atlas` metadata (AtlasID
  → `ImagesMeta` → `Metadata.PNGIndex` + src-rect). The engine's raylib code
  keys on exactly these fields already, so the port is mechanical.
  - Note the engine's raylib entry (`runRaylibLoop`) is missing at HEAD; the
    main loop must be authored here anyway, which we do around the `Renderer`
    interface (`Init/BeginFrame/DrawScene/EndFrame`).

### 2.5 HUD / overlays

HUD/debug/helper surfaces are screen-space and stay separate from the world
`Scene`. They are represented by a small backend-neutral `render.Overlay` set
(tile diamonds, rects, text) consumed by both ebiten and raylib backends. They
are **not** part of the world-render seam and shouldn't block it.

### 2.6 Selecting a backend

`cmd/mdcii` chooses a `Renderer` impl at startup (build tag `raylib` selects
raylib; default is ebiten). The ebiten `Game` shrinks to: run core `Update`,
`BuildScene`, hand the scene to the active `Renderer`, draw overlays. `Layout`
and input stay in the ebiten host (raylib has its own window/input, authored in
its backend).

---

## 3. Phased execution

**Phase 0 — Baseline & guardrails**
- Done: kept the existing headless validator and added a deterministic golden
  scene test harness (`internal/render/testdata/golden_scene.json`) so the
  backend-neutral scene contract is verifiable without pixels.
- No behavior change.

**Phase 1 — Extract the scene contract (no backend swap yet)**
- Add `internal/render` with `SpriteRef`, `DrawItem`, `Scene`, `Camera`,
  `Renderer`.
- Implement `BuildScene` by moving `collect*Draws` + terrain enumeration out of
  `cmd/mdcii/main.go`. Core untouched.
- Implement the **ebiten backend** consuming `Scene`; rewire `Game.Draw` to
  `BuildScene` → `ebitenBackend.DrawScene`. Overlays stay as-is.
- Success = pixel-identical to today (visual diff + golden scene tests +
  existing tests green).

**Phase 2 — Retire dead abstraction**
- Done: deleted the dormant `internal/engine` package. It was superseded by
  `internal/render.Renderer`.

**Phase 3 — Raylib backend**
- Vendor raylib-go; add `internal/render/raylib` behind `//go:build raylib`.
- Port the engine's `DrawTexturePro` path + atlas-page texture upload, adapted
  to this repo's `Scene` and `pkg/texture/atlas`.
- Author the raylib window/main-loop (missing in the engine) around the
  `Renderer` interface.
- Add a `raylib`-tagged `cmd/mdcii` entry (or a `-renderer` flag gated by build
  tag) that selects the raylib backend.
- Success = raylib renders the same world (terrain + buildings + actors) from
  the same `Scene`; ebiten remains default and unchanged.

**Phase 4 — Overlays for raylib (optional)**
- Implemented baseline: `render.Overlay` for HUD/debug/helper rects, text, and
  tile diamonds in both ebiten and raylib.
- Optional follow-up: richer raylib HUD parity if future UI surfaces need more
  primitives than the current immediate-mode overlay set.

Each phase is independently shippable; the core `internal/game`/`internal/ecs`
is not modified in any of them.

---

## 4. Risks & mitigations

- **Anchor/pivot drift** between backends → resolve all anchoring into
  `DrawItem` in the scene builder; unit-test pivots against known atlas entries.
- **Rotation/zoom reconciliation** (engine discrete `zoom` pkg vs this repo's
  tileset + continuous zoom) → the `Camera` struct carries tile size + zoom
  explicitly; both backends read it, neither reads globals.
- **Raylib cgo/build friction** → keep it behind `//go:build raylib` so default
  builds and CI stay pure-Go; ebiten remains the default.
- **`iso` global tile size** (`core.TileWidth/Height`) is gfx-specific → treat
  as the ebiten/gfx projection input; the `Camera` carries the authoritative
  value into backends so a second projection can't fight the global.
- **Scope creep into donburi** → explicitly out of scope (Section 1); the
  renderers are adapted to `internal/ecs` via the scene, not the reverse.

---

## 5. Summary

- **donburi migration: rejected as a prerequisite.** It is a core rewrite
  (~330 call sites, 25 components, save format, value-vs-reference semantics)
  that contradicts the "keep core logic stable" constraint and buys nothing an
  adapter can't.
- **Renderer migration: via a neutral `Scene`/`Renderer` seam.** The core is
  already ebiten-free and the draw path already collects a scene list; formalize
  that into `internal/render` with `SpriteRef`-based draw items. Re-host today's
  ebiten renderer behind it (regression baseline), then port the engine's raylib
  billboard backend to consume the same scene. Neither renderer requires donburi;
  both are adapted to this repo's `internal/ecs` core.
