# Building ECS Architecture

## Data Flow

Buildings are entities in `ecs.World`.

- `PositionComp`: top-left occupied map tile.
- `BuildingComp`: gameplay type, rotated footprint, build state, world rotation.
- `BuildingVisualComp`: texture-atlas building ID and animation clock.
- Optional gameplay components: `StorageComp`, `ProducerComp`, `BuildRangeComp`, `HarborComp`, `SettlementComp`.

`core.BuildingType` remains the UI/gameplay selection layer. `assets/building-visuals.json` maps those gameplay types to texture-atlas IDs generated from `haeuser.cod` and packed in `assets/gfx-stadtfld.*`. `internal/game/building_visual.go` loads that manifest into `GameState.BuildingVisuals`, with compiled defaults only as fallback. Startup and save-load reconfiguration validate manifest IDs against the loaded atlas animations before applying them.

The tracked `assets/gfx-stadtfld.*` bundle is generated from `gfx-stadtfld.bsh` plus `haeuser.cod`. When `assets_generator` is run against the original game data, it also writes `gfx-stadtfld-buildings.json`, a raw exported catalog of parsed `haeuser.cod` building records. That generated catalog is the source for expanding the build menu beyond the current curated gameplay roles.

The current curated IDs are COD building IDs: harbor/warehouse `2101`, marketplace `809`, house `606`, fisher hut `1075`, and woodcutter `2001`.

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
