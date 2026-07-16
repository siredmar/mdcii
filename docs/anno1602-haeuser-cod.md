# Anno 1602 `HAEUSER.COD` Analysis

Source analyzed: `/home/armin/games/anno1602/HAEUSER.COD`

Parser used: `internal/anno1602/cod/buildings`, loaded through the same COD parser used by the savegame importer.

## Core Model

Every buildable or placeable thing in Anno 1602 is represented as a `HAUS` entry in `HAEUSER.COD`. This includes large buildings, 1x1 production source tiles, forest/tree tiles, farmland plants, fish tiles, roads, terrain, ruins, walls, and decorative landscape tiles.

Important top-level variables:

| COD variable | Parser field | Meaning for engine use |
| --- | --- | --- |
| `Id` | `Building.Id` | Stable catalog/tile id. Most reliable identity key. |
| `Gfx` | `Building.Gfx` | Graphics group/source id. |
| `Blocknr` | `Building.Block` | Blocking/footprint behavior candidate. |
| `Kind` | `Building.Kind` | Broad tile/building category: `Building`, `Forrest`, `Ground`, `Sea`, `Headquarters`, etc. |
| `Size` | `Building.Size` | Footprint. Fields, trees, fish, terrain are usually `1x1`; producer buildings usually larger. |
| `Bausample` | `Building.BuildSample` | Build sound/sample id only. Do not use for gameplay classification. |
| `AnimTime`, `AnimAnz`, `AnimFrame`, `AnimAdd` | animation fields | Visual animation timing/frame count. Growth source pairs use this for visible stages. |
| `Randwachs` / `RandAdd` | random fields | Randomized growth/visual variation candidate. |
| `HAUS_PRODTYP` | `Building.HouseProduction` | Production metadata. This is the key for farm/field/resource relations. |

Important `HAUS_PRODTYP` fields:

| COD variable | Parser field | Meaning |
| --- | --- | --- |
| `Prodtyp` | `HouseProduction.Kind` | Production category: `Plantation`, `RawMaterial`, `RawGrowth`, `Fishery`, `Pasture`, `Craftsmanship`, etc. |
| `Ware` | `HouseProduction.Ware` | Produced/contained ware on source tiles; output ware on producers. |
| `Rohstoff` | `HouseProduction.Rohstoff` | Required raw resource on producers. Often `NoWare` on raw source tiles. |
| `Radius` | `HouseProduction.Radius` | Work/target radius for producer buildings. |
| `Interval` | `HouseProduction.Interval` | Production or growth interval. |
| `Rohmenge` | `HouseProduction.Rohmenge` | Raw amount required per production cycle. |
| `Prodmenge` | `HouseProduction.Prodmenge` | Output amount per production cycle. |
| `Arbeiter`, `Figuranz` | worker fields | Original worker/figure counts. Useful for future visual worker behavior. |

## Category Counts

Top-level `Kind` counts:

| Kind | Count |
| --- | ---: |
| `Ground` | 135 |
| `Building` | 88 |
| `Forrest` | 76 |
| `Headquarters` | 13 |
| `Sea` | 10 |
| `Rock` | 9 |
| `Street` | 8 |
| `BeachCornerI` | 18 |
| `BeachCornerII` | 18 |
| `SlopeCorner` | 20 |
| Other terrain/ruin/wall categories | remaining entries |

`Prodtyp` counts:

| Prodtyp | Count |
| --- | ---: |
| `Unused` | 191 |
| `RawMaterial` | 87 |
| `RawGrowth` | 83 |
| `Residence` | 28 |
| `Craftsmanship` | 14 |
| `Plantation` | 13 |
| `Warehouse` | 13 |
| Other production/service types | remaining entries |

Important combined categories:

| Kind + Prodtyp | Count | Meaning |
| --- | ---: | --- |
| `Building + Plantation` | 13 | Plantation-style producer buildings, including farms and woodcutter. |
| `Forrest + RawMaterial` | 40 | Harvestable 1x1 forest/plant source tiles. Includes trees and farm plants. |
| `Forrest + RawGrowth` | 36 | Growing visual/state partner tiles for forest/plant resources. |
| `Ground + RawMaterial` | 44 | Harvestable 1x1 ground source tiles, mainly grass/pasture sources. |
| `Ground + RawGrowth` | 44 | Growing visual/state partner tiles for ground resources. |
| `Sea + RawMaterial` | 3 | Fish source tiles. |
| `Sea + RawGrowth` | 3 | Fish growth/visual partner tiles. |
| `Building + Residence` | 28 | Residential buildings. |
| `Headquarters + Warehouse` | 13 | Kontor/warehouse-family buildings. |

## Landscape vs Building

`Kind` is the broadest discriminator:

| Classification | COD evidence |
| --- | --- |
| Real buildings | Usually `Kind=Building`, `Headquarters`, `Harbor`, `Tower`, `TowerBeach`, `Mine`, `Gate`, with non-raw `Prodtyp` such as `Plantation`, `Craftsmanship`, `Residence`, `Warehouse`, `Market`, etc. |
| Landscape/terrain | `Kind=Ground`, `Sea`, `Beach*`, `River*`, `Slope*`, `Rock`, `Ruin`, `Street`, `Wall*`, usually `Prodtyp=Unused` or empty. |
| Resource source tiles | Usually `Size=1x1` and `Prodtyp=RawMaterial` or `RawGrowth`. These can have `Kind=Forrest`, `Ground`, or `Sea`. |
| Farm/forest visual tiles | `Kind=Forrest` is overloaded. It means visual/tree-like tile, not strictly wood forest. It includes trees, grain, cotton, tobacco, cocoa, sugar cane, spice plants, grapes. |

Therefore `Kind=Forrest` must not automatically mean woodcutter tree. The resource is encoded in `HAUS_PRODTYP.Ware`.

## Raw Source Pattern

Harvestable source tiles are generally:

```text
Size = 1x1
Prodtyp = RawMaterial
Ware = resource harvested from this tile
Rohstoff = NoWare
```

Growth/visual partner tiles are generally:

```text
Size = 1x1
Prodtyp = RawGrowth
Ware = NoWare
Interval = growth duration
AnimAnz = visible growth frame count
```

For farm plants and trees, `RawGrowth` and `RawMaterial` entries often appear as adjacent/sibling COD ids:

| Resource | RawGrowth ids | RawMaterial ids |
| --- | --- | --- |
| Grain | likely paired around `1301` | `1302` |
| Tree | many odd/even pairs, e.g. `1303`/`1304`, `1305`/`1306`, ..., `2821`/`2822` |
| Cotton | `1331` | `1332` |
| TobaccoPlant | `1335` | `1336` |
| CocoaPlant | `1337` | `1338` |
| SugarCane | `1339` | `1340` |
| SpicePlant | `1341` | `1342` |
| Grapes | `1343` | `1344` |
| Grass | many `Ground + RawMaterial` ids, e.g. `1802`, `1804`, `1806`, `1808`, `2702`...`2800` |
| Fish | `Sea + RawMaterial` ids `1201`, `1204`, `1209` |

## Farm And Woodcutter Relation Rule

There is no per-instance relation in `HAEUSER.COD` saying "this exact farm entity owns this exact field entity". The COD file describes type-level relations.

The type-level relation is:

```text
Producer:
  HouseProduction.Kind = Plantation
  HouseProduction.Rohstoff = target resource
  HouseProduction.Radius = work radius

Target tile:
  HouseProduction.Kind = RawMaterial
  HouseProduction.Ware = producer HouseProduction.Rohstoff
  Size = 1x1
  target tile is inside producer Radius
```

In short:

```text
Plantation.Rohstoff == RawMaterial.Ware
```

The visible growth state can use the sibling `RawGrowth` entries and animation fields, but the harvestable target identity comes from `RawMaterial.Ware`.

## Concrete Producer Targets

Plantation producers found:

| Producer id | Role/resource | Radius | Producer raw (`Rohstoff`) | Output (`Ware`) | Target RawMaterial tile ids |
| ---: | --- | ---: | --- | --- | --- |
| `1501` | Spice farm variant | 2 | `SpicePlant` | `Spices` | `1342` |
| `1503` | Grain farm | 1 | `Grain` | `Grain` | `1302` |
| `1505` | Cotton farm | 2 | `Cotton` | `Wool` | `1332` |
| `1507` | Tobacco farm | 2 | `TobaccoPlant` | `Tobacco` | `1336` |
| `1509` | Cocoa farm | 2 | `CocoaPlant` | `Cocoa` | `1338` |
| `1511` | Sugar cane farm | 2 | `SugarCane` | `Sugar` | `1340` |
| `1517` | Vineyard/grapes farm | 2 | `Grapes` | `Alcohol` | `1344` |
| `2001` | Woodcutter | 3 | `Tree` | `Wood` | `1304`, `1306`, `1308`, `1310`, `1312`, `1314`, `1316`, `1318`, `1320`, `1322`, `1324`, `1352`, `1354`, `1356`, `1358`, `1360`, `1362`, `1364`, `1366`, `1368`, `1370`, `1372`, `2802`, `2804`, `2806`, `2808`, `2810`, `2812`, `2814`, `2816`, `2818`, `2820`, `2822` |
| `2204` | Spice farm variant | 2 | `SpicePlant` | `Spices` | `1342` |
| `2205` | Tobacco goods farm variant | 2 | `TobaccoPlant` | `TobaccoGoods` | `1336` |
| `2234` | Spice farm variant | 2 | `SpicePlant` | `Spices` | `1342` |
| `2235` | Tobacco goods farm variant | 2 | `TobaccoPlant` | `TobaccoGoods` | `1336` |

Special case:

| Producer id | COD data | Interpretation |
| ---: | --- | --- |
| `513` | `Prodtyp=Plantation`, `Rohstoff=Stones`, `Ware=Brick`, `Radius=7`, no `RawMaterial.Ware=Stones` target found | This should not be treated as farm-field backed unless a separate stone/deposit mapping is implemented. It is not evidence for field/forest harvesting. |

## Other Raw-Resource Consumers

Other production types also reference `RawMaterial.Ware` via their `Rohstoff`, but they are not farm-field producers:

| Producer | Relation evidence | Meaning |
| --- | --- | --- |
| `Fishery 1075` | `Rohstoff=Fish` targets sea raw material tiles `1201`, `1204`, `1209` | Fishery uses fish tiles, but not plantation/farm field logic. |
| `Pasture 1513` | `Rohstoff=Grass` targets many `Ground + RawMaterial` grass ids | Pasture relation is analogous but should be modeled separately from farms/woodcutters. |
| `Craftsmanship 501` | `Rohstoff=Grain` can match grain raw tile `1302` but is a mill/processing building | Matching raw resource alone is insufficient. Must also require suitable `Prodtyp`, e.g. `Plantation` for field-backed farm/woodcutter. |

## Implementation Rules For This Project

1. Do not use `BuildSample` for gameplay classification. It is build audio/sample metadata.
2. Use `HouseProduction.Kind` (`Prodtyp`) for production class.
3. Use `HouseProduction.Rohstoff` on producers and `HouseProduction.Ware` on raw source tiles for type-level target matching.
4. Use `HouseProduction.Radius` as the target radius. This should match the visual overlay radius.
5. Treat `Kind=Forrest` as a visual category, not as wood-only. Decide tree vs farm plant from `RawMaterial.Ware`.
6. A field/tree target is valid for a producer only if:
   - producer has the right production class (`Plantation` for farms/woodcutter),
   - target has `Prodtyp=RawMaterial`,
   - target `Ware` equals producer `Rohstoff`,
   - target tile lies inside producer radius.
7. Imported savegame tiles preserve current growth visually through animation frame; gameplay state can map frame/stage to initial/growing/ready.

Current implementation state:

- Every imported COD id is registered as its own `core.BuildingType` via `core.BuildingTypeForCODID(codID)`.
- Imported savegame entities use their COD-derived `BuildingType` in `BuildingComp.Type`, rather than being collapsed to generic `core.House`/`core.Road`.
- COD-derived `core.BuildingDef` entries carry the decoded gameplay metadata needed by runtime placement: `Kind`, `Prodtyp`, `Rohstoff`, `Ware`, production timing, storage capacity, animation timing, and inputs.
- Runtime build-menu entries are selected from decoded catalog fields (`KindHeadquarters`, `ProdtypMarket`, `ProdtypResidence`, `ProdtypFishery`, `ProdtypPlantation`, `WareWood`), not by `BuildSample` and not by fixed COD-id lookup tables.
- Field target matching uses producer `OriginalBuildingComp.RawMaterial` (COD `Rohstoff`) against field `FieldComp.Resource`, which is loaded from raw source tile `OriginalBuildingComp.Produces` (COD `Ware`).
- Worker output uses producer `OriginalBuildingComp.Produces` (COD `Ware`), not the harvested field resource. Example: a tree field resource is `Tree`, the returned output is `Wood`.
- New core farm/woodcutter placement receives its raw/output resource metadata from `FieldConfig`; when an original catalog is loaded, `FieldConfig` is populated from `HAEUSER.COD`.
- `BuildSample` must not decide farm/woodcutter/hub/residence gameplay behavior. Use `Prodtyp`/COD ids/catalog metadata instead.

Legacy/import caveat:

Some old importer/test data may represent growing forest as `Kind=Forrest`, `Prodtyp=RawGrowth`, resource `Stones`. The real COD analysis shows tree harvest targets as `RawMaterial.Ware=Tree`, but the engine keeps a narrow compatibility fallback for `RawGrowth + Stones` as wood/tree. This fallback must not be generalized to `RawMaterial` entries, otherwise grain and plantation plants are misclassified as woodcutter trees.

## Open Follow-Up

The current engine code should move toward catalog-derived resource matching instead of hard-coded farm plant resource lists. `HAEUSER.COD` has enough data to derive:

```text
field-backed producer resource set = all Plantation.Rohstoff values with matching RawMaterial.Ware tiles
tree target ids = RawMaterial.Ware == Tree
farm plant target ids = RawMaterial.Ware in Plantation.Rohstoff values except Tree and unsupported Stones
```

This avoids treating all `Forrest` tiles as trees and avoids using `BuildSample`.
