# Building ECS Architecture

## Data Flow

Buildings are entities in `ecs.World`.

- `PositionComp`: top-left occupied map tile.
- `BuildingComp`: gameplay type, rotated footprint, build state, world rotation.
- `BuildingVisualComp`: texture-atlas building ID and base frame.
- Optional `BuildingAnimationComp`: global timer ID and start tick for a
  continuously animated visual.
- Optional gameplay components: `StorageComp`, `ProducerComp`, `BuildRangeComp`, `HarborComp`, `SettlementComp`.

`catalog.BuildingID` is the UI selection identity, while each catalog entry resolves to one or more placement variants pairing a `core.BuildingType` with a texture-atlas graphic. The typed catalog in `internal/game/building/catalog` is the source of truth for this mapping. Startup registers decoded `haeuser.cod` definitions, validates every footprint and atlas ID, and installs all catalog graphics in `GameState.BuildingVisuals`.

The tracked `assets/gfx-stadtfld.*` bundle is generated from `gfx-stadtfld.bsh` plus `haeuser.cod`. When `assets_generator` is run against the original game data, it also writes `haeuser.json`, a raw exported catalog of parsed `haeuser.cod` building records. That generated catalog is the source for expanding the build menu beyond the current curated gameplay roles.

Catalog graphic IDs are COD building IDs. Barracks variants are discovered from parsed `haeuser.cod` residence metadata (`HAUS_PRODTYP.Kind=WOHNUNG`, `BGruppe=1`) instead of a fixed COD ID list.

## Placement

`GameState.BuildRotation` is the selected building orientation. `CanPlaceBuilding` and `PlaceBuildingRotated` use the rotated footprint, so preview, collision, and occupied tiles match.

Build-mode `Q`/`E` rotates the selected building. Outside build mode, `Q`/`E` rotates the camera.

The build preview draws the same atlas-backed frame resolver as placed buildings, over a footprint overlay that still communicates placement validity.

## Animation

The decoded `haeuser.cod` animation flags select four behaviors. Buildings with
`LagAniFlg` derive their frame from stored output resources. Buildings with
`Anicontflg`, and animated buildings with `AnimTime=TIMENEVER`, run continuously.
The remaining animated buildings with a positive `AnimTime` run only while
production is active and show frame zero while idle. Buildings without animation
frames remain static.

Positive `AnimTime` values map building types to deduplicated global timer
buckets (currently 90, 130, 150, 180, and 220 ms). Always-running `TIMENEVER`
visuals normally share an 85 ms fallback bucket; marketplaces use a 45-second
ambient frame timer. Each time-driven building stores only its bucket and start
tick, so instances retain independent animation phases without per-entity
elapsed timers. Rendering computes frames only for visible buildings.
`AnimationByResourceStock` visuals store their current frame directly and do not
consume a timer.

Forest and farmland growth is separate from sprite animation clocks. For a
`Kind=Forrest` entry with a non-zero `HAUS_PRODTYP.Interval`, that interval is
the total time from the freshly cut/planted frame to the fully grown frame. The
per-stage duration is `Interval / (AnimationAmount - 1)`. Catalog loading rejects
such growth entries when `AnimationAmount` is not set.

## Rendering Order

Building draw depth is based on the maximum screen Y of all occupied footprint tiles. This makes larger rotated footprints sort by their closest tile instead of their origin.

## Fallbacks

Procedural sprites remain as fallback for entities without `BuildingVisualComp`, roads, and trees. New atlas-backed building work should prefer `BuildingVisualComp`.
