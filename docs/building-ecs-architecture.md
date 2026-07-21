# Building ECS Architecture

## Data Flow

Buildings are entities in `ecs.World`.

- `PositionComp`: top-left occupied map tile.
- `BuildingComp`: gameplay type, rotated footprint, build state, world rotation.
- `BuildingVisualComp`: texture-atlas building ID and animation clock.
- Optional gameplay components: `StorageComp`, `ProducerComp`, `BuildRangeComp`, `HarborComp`, `SettlementComp`.

`catalog.BuildingID` is the UI selection identity, while each catalog entry resolves to one or more placement variants pairing a `core.BuildingType` with a texture-atlas graphic. The typed catalog in `internal/game/building/catalog` is the source of truth for this mapping. Startup registers decoded `haeuser.cod` definitions, validates every footprint and atlas ID, and installs all catalog graphics in `GameState.BuildingVisuals`.

The tracked `assets/gfx-stadtfld.*` bundle is generated from `gfx-stadtfld.bsh` plus `haeuser.cod`. When `assets_generator` is run against the original game data, it also writes `haeuser.json`, a raw exported catalog of parsed `haeuser.cod` building records. That generated catalog is the source for expanding the build menu beyond the current curated gameplay roles.

Catalog graphic IDs are COD building IDs. Barracks variants are discovered from parsed `haeuser.cod` residence metadata (`HAUS_PRODTYP.Kind=WOHNUNG`, `BGruppe=1`) instead of a fixed COD ID list.

## Placement

`GameState.BuildRotation` is the selected building orientation. `CanPlaceBuilding` and `PlaceBuildingRotated` use the rotated footprint, so preview, collision, and occupied tiles match.

Build-mode `Q`/`E` rotates the selected building. Outside build mode, `Q`/`E` rotates the camera.

The build preview draws the same atlas-backed frame resolver as placed buildings, over a footprint overlay that still communicates placement validity.

## Animation

`UpdateBuildingAnimations` advances `BuildingVisualComp.AnimationFrame`. Rendering resolves the actual frame from `SpriteAtlas.Animations` by atlas ID and view-relative rotation.

## Rendering Order

Building draw depth is based on the maximum screen Y of all occupied footprint tiles. This makes larger rotated footprints sort by their closest tile instead of their origin.

## Fallbacks

Procedural sprites remain as fallback for entities without `BuildingVisualComp`, roads, and trees. New atlas-backed building work should prefer `BuildingVisualComp`.
