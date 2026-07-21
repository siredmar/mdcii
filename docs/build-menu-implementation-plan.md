# Build Menu and Building Catalog Implementation Plan

## Goal

Add a renderer-shared ImGui build menu backed by a typed building catalog. The catalog groups every required building inside a named category struct and gives every building a stable internal ID, placement reference, build graphic, and extension points for costs and future rules.

All listed buildings are visible and buildable in the first version. Visibility, locking, and progression logic are not implemented yet, but the menu query path accepts a policy so those rules can be added without changing catalog definitions or UI event IDs.

No UI display text is hard-coded. English and German YAML catalogs provide all visible labels.

The build menu is not a modal dialog. Entering build mode changes the content of the existing right sidebar. A fixed 4-by-2 category/action grid remains at the bottom. Its upper-right cell is always demolition. Clicking a building category opens a non-modal building palette slightly above the clicked category row. The game view stays visible and interactive outside the sidebar.

## Confirmed Product Decisions

- Selecting and placing a building keeps the player in build mode, in the same category, with the same palette available.
- A building remains selected for repeated placement until right-click. Right-click clears the building selection and placement mode while keeping the build context, active category, and palette open.
- Every catalog building is visible, selectable, previewable, and placeable initially. Visibility, locking, costs, and specialized placement rules come later.
- English is the default language and command-line selection initially supports en and de.
- There are seven building categories. The eighth grid cell is demolition, fixed at the upper right.
- Residential buildings are part of the public-buildings category, not a separate category.
- The menu exposes one residential placement: the basic residence/barracks. Higher residential statuses are entity progression states, not separate build-menu buildings.
- Demolition occupies the upper-right cell of the fixed 4-by-2 category/action grid.
- Building-selection controls use localized text in the first version. They are equal-sized grid cells. Later image buttons reuse the same cells and IDs without changing layout or behavior.

## Design Principles

- Building data belongs below internal/game/building, not in ImGui.
- Localization data belongs below internal/localization, not in game definitions.
- ImGui receives a completed view model and emits semantic actions.
- UI and placement reference categories/buildings through typed stable IDs, never localized text, field position, or slice index.
- Category structs provide readable direct access in code.
- Lookup indexes provide dynamic access for UI events and save/input boundaries.
- The building catalog is the single source of truth for graphics and future material costs.
- Visibility/buildability is runtime state, not a static property of a building definition.

## Typed Building Catalog

Create internal/game/building/catalog.

### Stable identifiers

    type CategoryID string
    type BuildingID string

    const (
        CategoryPublic      CategoryID = "public"
        CategoryAgriculture CategoryID = "agriculture"
        CategoryProduction  CategoryID = "production"
        CategoryMining      CategoryID = "mining"
        CategoryHarbor      CategoryID = "harbor"
        CategoryStreets     CategoryID = "streets"
        CategoryMilitary    CategoryID = "military"
    )

    const (
        BuildingResidence   BuildingID = "residence"
        BuildingMarketplace BuildingID = "marketplace"
        BuildingBakery      BuildingID = "bakery"
        BuildingDirtRoad    BuildingID = "dirt_road"
        // One constant for every required building.
    )

These IDs are the only values passed by menu actions. Localized names never identify gameplay objects.

### Per-building data

    type GraphicRef struct {
        AtlasID int
        Frame   int
    }

    type PlacementRef struct {
        BuildingType model.BuildingType
        Kind         PlacementKind
    }

    type MaterialCost struct {
        WareID string
        Amount int
    }

    type MenuPosition struct {
        X int
        Y int
    }

    type Building struct {
        ID           BuildingID
        MenuPosition MenuPosition
        Placement    PlacementRef
        Graphic      GraphicRef
        Variants     []BuildingVariant
        Costs        []MaterialCost
    }

    type BuildingVariant struct {
        Placement PlacementRef
        Graphic   GraphicRef
    }

    type Category struct {
        ID        CategoryID
        Width     int
        Height    int
        Buildings []Building
    }

GraphicRef.AtlasID matches the existing renderer contract. Frame defaults to zero. If menu icons later differ from world build graphics, replace Graphic with a small Graphics struct containing Menu, Preview, and World references without changing BuildingID.

Costs is empty initially. It establishes the intended location for later material requirements without adding cost behavior now.

PlacementRef.Kind distinguishes ordinary buildings, roads, bridges, areas/places, and fields. The UI still emits only BuildingID; the application resolves placement through the catalog.

### Named nested category structs

Use named structs so definitions are separated and directly discoverable:

    type Public struct {
        Category      Category
        Residence     Building
        Marketplace   Building
        Chapel        Building
        Tavern        Building
        School        Building
        FireStation   Building
        Doctor        Building
        Church        Building
        Bathhouse     Building
        University    Building
        Theater       Building
        Palace        Building
        Cathedral     Building
        TriumphalArch Building
        Monument      Building
    }

    // Equivalent named structs for Agriculture, Production, Mining,
    // Harbor, Streets, and Military.

    type Categories struct {
        Public      Public
        Agriculture Agriculture
        Production  Production
        Mining      Mining
        Harbor      Harbor
        Streets     Streets
        Military    Military
    }

    type Catalog struct {
        Categories Categories

        orderedCategories []CategoryID
        categoryIndex     map[CategoryID][]BuildingID
        buildingIndex     map[BuildingID]*Building
    }

This gives both forms of access:

    bakery := catalog.Categories.Production.Bakery
    bakery, ok := catalog.Building(catalogpkg.BuildingBakery)
    buildings := catalog.Buildings(catalogpkg.CategoryProduction)

Public lookup API:

    func Default() (*Catalog, error)
    func (c *Catalog) Category(id CategoryID) (Category, bool)
    func (c *Catalog) Building(id BuildingID) (Building, bool)
    func (c *Catalog) CategoriesInOrder() []CategoryID
    func (c *Catalog) Buildings(id CategoryID) []BuildingID
    func (c *Catalog) Validate(hasAtlasID func(int) bool) error

Construction builds indexes once and rejects duplicate IDs, missing placement types, invalid graphics, empty categories, non-positive grid dimensions, out-of-bounds menu positions, overlapping menu positions, and buildings registered in more than one category.

## Complete Building Definitions

The default catalog contains every building from the requirements:

1. Public and residential: basic residence/barracks, marketplace, chapel, tavern, school, fire station, doctor, church, bathhouse, university, theater, palace, cathedral, triumphal arch, monument.
2. Agriculture: forester, hunting lodge, sheep farm, cattle farm, grain farm, tobacco plantation, sugarcane plantation, spice plantation, vineyard, cotton plantation, cocoa plantation, associated fields.
3. Production: weaving hut, butcher, stonemason, mill, bakery, rum distillery, tobacco products, ore smelter, tool smith, sword smith, weaving mill, tailor, cannon foundry, goldsmith, musket maker.
4. Mining: quarry, ore mine, deep ore mine, gold mine.
5. Harbor: warehouse/kontor, fisher hut, pier, small shipyard, large shipyard.
6. Streets: dirt road, paved road, wooden bridge, stone bridge, plazas.
7. Military: palisade, wooden gate, wooden watchtower, stone wall, gate, watchtower, castle, large castle, fortress.

Before UI integration, map every entry to:

- one or more concrete placement variants, each pairing a model.BuildingType with its graphic;
- the correct Anno COD ID for each variant where applicable;
- one valid atlas graphic per variant;
- a positive footprint registered in model.BuildingDefs;
- a placement kind.

Do not silently disable an incomplete entry. Startup/catalog validation fails with its BuildingID if any definition cannot be built. This enforces the requirement that all entries are buildable.

For original Anno buildings, derive BuildingType with model.BuildingTypeForCODID and register decoded dimensions/production metadata. Explicit catalog definitions select the correct COD/atlas IDs; localized names are never inferred from COD metadata.

The existing six-field BuildMenuTypes and separate assets/building-visuals.json become redundant. Migrate their consumers to the complete catalog, then remove them after equivalence tests pass.

### Residential progression boundary

The build catalog contains exactly one residential definition with BuildingID residence. The English text is Barracks and the German text is Baracke. At startup its placement variants are derived from parsed `haeuser.cod` entries whose `HAUS_PRODTYP.Kind` is `WOHNUNG` and whose `BGruppe` is `1`; these variants do not create additional menu buttons.

Placement always creates one of these basic barracks variants. More advanced residential appearances/statuses are not additional BuildingIDs and never create extra build-menu buttons.

Prepare an optional progression reference without implementing progression:

    type ProgressionRef struct {
        FamilyID    string
        InitialTier string
    }

    type Building struct {
        ID          BuildingID
        Placement   PlacementRef
        Graphic     GraphicRef
        Variants    []BuildingVariant
        Costs       []MaterialCost
        Progression *ProgressionRef
    }

Only the residence sets Progression to a residential family with the basic initial tier. Later simulation logic may advance a placed entity's tier and visual while retaining its catalog BuildingID and residential family.

## Future Visibility and Locking

Do not put Visible or Enabled booleans in static building definitions. They will eventually depend on player/progression state.

Prepare this query boundary:

    type Access struct {
        Visible   bool
        Buildable bool
    }

    type AccessPolicy func(BuildingID) Access

    func AllAccessible(BuildingID) Access {
        return Access{Visible: true, Buildable: true}
    }

The first version always injects AllAccessible, so every building is shown and selectable.

Later logic can return:

- Visible false to omit an undiscovered building.
- Visible true and Buildable false to show a locked building.
- Both true when unlocked.

Catalog order and IDs remain unchanged.

## YAML Localization

### Package and files

Create:

- internal/localization/catalog.go
- internal/localization/load.go
- internal/localization/embed.go
- internal/localization/texts/en.yaml
- internal/localization/texts/de.yaml

Use go.yaml.in/yaml/v3 as a direct dependency. Embed built-in language files in the binary, while keeping the loader based on fs.FS so tests or later mods can supply another filesystem.

### YAML schema

Use stable internal kind values and separate display text values:

    language:
      kind: en
      text: English

    common:
      actions:
        back:
          kind: back
          text: Back
        close:
          kind: close
          text: Close
        cancel:
          kind: cancel
          text: Cancel

    menus:
      main:
        kind: main
        text: City Command
        actions:
          build:
            kind: build
            text: Build
          trade:
            kind: trade
            text: Trade

      build:
        kind: build
        text: Build menu
        actions:
          demolish:
            kind: demolish
            text: Demolish
        category:
          public:
            kind: public
            text: Public buildings
            building:
              residence:
                kind: residence
                text: Barracks
          production:
            kind: production
            text: Production buildings
            building:
              bakery:
                kind: bakery
                text: Bakery

    status:
      ready:
        kind: ready
        text: Ready

de.yaml has the identical structure and kind values with German text values.

The hierarchy is extensible. A text entry may later gain short_text, description, tooltip, plural forms, or accessibility text without changing building definitions.

### Go text model

    type Entry struct {
        Kind string
        Text string
    }

    type BuildingTexts struct {
        Kind catalog.BuildingID
        Text string
    }

    type CategoryTexts struct {
        Kind     catalog.CategoryID
        Text     string
        Building map[string]BuildingTexts
    }

    type BuildMenuTexts struct {
        Kind     string
        Text     string
        Actions  map[string]Entry
        Category map[string]CategoryTexts
    }

    type TextCatalog struct {
        Language LanguageTexts
        Common   CommonTexts
        Menus    MenuTexts
        Status   StatusTexts
    }

The actual structs receive matching yaml tags.

Loader validation rejects:

- duplicate or empty kind;
- empty display text;
- map key and kind mismatch;
- a missing category/building from the building catalog;
- extra unknown category/building IDs;
- structural differences between en and de.

UI code obtains strings through typed lookup methods:

    func (t *TextCatalog) Category(id catalog.CategoryID) string
    func (t *TextCatalog) Building(id catalog.BuildingID) string
    func (t *TextCatalog) CommonAction(id ActionID) string

No renderer or menu transition compares localized text.

### Language selection

Add Language string to app.Options and a -language command-line flag to both executable variants. Load en by default; accept de. Unsupported languages fail with a message listing available language IDs.

The Options menu can change language later by replacing the active TextCatalog and rebuilding view models. No game state or building IDs change.

Move all currently visible static ImGui shell strings into YAML as part of this work: main command labels, reset, ready/status labels, build-menu actions, categories, and buildings. Do not introduce display literals in ImGui rendering functions.

## Build Menu Presentation

Create internal/ui/buildmenu.

It owns:

- normal-sidebar/build-context and active-palette presentation state;
- pure semantic actions;
- a view model combining catalog IDs, localized text, graphics, selected mode, and access-policy results.

    type Action struct {
        Kind       ActionKind
        CategoryID catalog.CategoryID
        BuildingID catalog.BuildingID
    }

    type BuildingView struct {
        ID        catalog.BuildingID
        Text      string
        Graphic   catalog.GraphicRef
        Selected  bool
        Buildable bool
    }

ImGui renders BuildingView and returns a semantic action containing BuildingID. It never receives model.BuildingType and never looks up placement details. The first renderer uses BuildingView.Text as the button content. BuildingView.Graphic is retained so a later image-button renderer can replace the cell content without changing the view model or action.

The view model also supplies:

- ordered category views for the persistent 4-by-2 category/action grid;
- the selected category ID;
- an optional anchored building-palette view;
- the selected category's grid width and height;
- each visible building's stable X/Y position within that grid;
- the anchor row/rectangle needed to place the palette above the clicked category row;
- demolition state for the fixed upper-right action cell, plus cancel/close state outside the grid.

The palette is ordinary sidebar content/popover, not an ImGui modal. It must not dim the game, block the render loop, or require modal confirmation.

## Placement Flow

1. ImGui emits a typed BuildingID.
2. internal/app resolves it through Catalog.Building.
3. The application chooses a placement variant; entries without explicit variants use their primary PlacementRef and GraphicRef.
4. PlacementRef selects build, road, bridge, area, or field behavior.
5. GameState stores the concrete model.BuildingType.
6. Preview/rendering resolves GraphicRef.AtlasID from the selected variant.
7. Placement writes the same type/graphic pair used by the preview. After a successful repeated placement, the next variant is chosen.

This removes numeric shortcut arrays and localized-name switches. Keyboard shortcuts, if retained, map directly to BuildingID constants and use the same action path as ImGui.

## Menu Interaction State Machine

| Current state | Action | Result |
|---|---|---|
| Normal sidebar | Main Build | Enter build context; show the persistent 4-by-2 category grid; no palette yet |
| Build context, no palette | Category | Keep category grid visible; open its building palette above the clicked row |
| Palette open | Building | Keep palette and category grid visible; select BuildingID; enter its placement mode |
| Building placed | Placement succeeds | Stay in build mode; retain selected category, palette, and building selection |
| Palette open | Another building | Replace selection through the same ID lookup |
| Palette open | Another category | Re-anchor and replace the palette with the new category; clear current placement |
| Build context | Demolish | Close palette; clear building selection; enter delete mode; highlight demolition |
| Palette open, building selected | Right-click | Keep build context, category, and palette open; clear the selected building and return to normal world interaction |
| Build context, no palette | Right-click | Stay in build context; no category change |
| Palette open | Escape | Clear selection and collapse the palette; category/action grid remains visible |
| Build context, no palette | Escape | Leave build context; restore normal sidebar; clear build/delete mode |
| Build context | Cancel | Clear placement/delete mode; retain category grid and current palette |
| Build context | Main Build/Close | Leave build context; restore normal sidebar; clear build/delete mode |

All buildings are visible/buildable in version one. The state machine still consumes AccessPolicy so later hidden/locked states require no event-model change.

## ImGui Layout

- Keep the existing main Build command button.
- Normal sidebar: retain the current main command grid.
- Build context: attach all build-menu content to the existing right sidebar; do not create a centered window or full-screen overlay.
- Pin the category/action grid to the bottom of the sidebar in a fixed 4-column by 2-row layout.
- Reserve the upper-right cell for demolition in every category-grid state.
- The category/action grid remains visible while a building palette is open.
- Clicking a category opens a palette with its bottom edge slightly above the clicked category row. Anchor to the button rectangle/row, then clamp the palette inside the sidebar.
- Render each category palette using its catalog-defined Width and Height. The default catalog currently uses four columns and enough rows to display the complete category.
- Every building-selection button has exactly the same width and height. Compute one cell size from the persistent category grid, fixed gaps, and device scale.
- Use square or consistently proportioned cells; never size a cell from its localized label.
- The first version centers/wraps localized text inside each cell. Long text must clip or wrap within the fixed bounds without resizing the button.
- Place every building at its catalog-defined MenuPosition. Hidden buildings leave an empty slot; remaining buttons never reflow.
- Grow taller palettes upward. Grow palettes wider than four columns leftward while keeping their right edge anchored to the sidebar. Clamp the top below the minimap.
- Keep a small localized category/title strip associated with the palette so its source category is clear.
- Put demolition in the upper-right grid cell. Keep Cancel/Close outside the grid.
- Later, render each building's catalog image inside the same fixed cell and move the localized name to a label/tooltip. Do not change cell dimensions, catalog positions, widget IDs, or selection behavior.
- All eight category/action buttons also use equal dimensions within their fixed 4-by-2 grid.
- Highlight active category, selected building, and demolition mode.
- Use BuildingID/CategoryID values in ImGui widget IDs.
- Capture pointer input so menu clicks never place/delete in the world.
- Do not dim, freeze, or otherwise modalize the game view. World placement remains available whenever the pointer is outside sidebar UI.

## Input and Right-Click Handling

Recommended behavior:

- Normal sidebar: preserve current right-drag camera pan.
- Build context active: right-click ends the current building placement without closing the selected category or palette. With no selected building, it leaves the build-menu state unchanged.
- Once placement ends, right-drag camera panning is available again even while the category palette remains open.
- Escape owns palette collapse and build-context exit.
- Middle-drag remains available for camera panning while build context is active.
- Menu actions are applied before world interactions.

## Files to Add

1. internal/game/building/catalog/ids.go
2. internal/game/building/catalog/catalog.go
3. internal/game/building/catalog/categories.go
4. internal/game/building/catalog/default.go
5. internal/game/building/catalog/catalog_test.go
6. internal/localization/catalog.go
7. internal/localization/load.go
8. internal/localization/embed.go
9. internal/localization/catalog_test.go
10. internal/localization/texts/en.yaml
11. internal/localization/texts/de.yaml
12. internal/ui/buildmenu/state.go
13. internal/ui/buildmenu/view.go
14. internal/ui/buildmenu/state_test.go
15. internal/ui/buildmenu/view_test.go
16. internal/ui/imgui/build_menu.go

## Files to Modify

1. go.mod / go.sum: make one YAML v3 module direct and remove duplicate YAML dependency if safe.
2. internal/game/model/types.go: register complete catalog-derived building metadata.
3. internal/game/state.go: hold/access the composed building catalog.
4. internal/game/building_visual.go: resolve graphics through catalog definitions.
5. internal/game/building.go: resolve placement metadata by catalog definition.
6. internal/game/load/anno1602/importer.go: register every mapping and retire partial BuildMenuTypes.
7. internal/game/load/anno1602/importer_test.go: verify every required mapping.
8. internal/app/app.go: compose catalog, localization, menu state, language option, and ID-based input.
9. internal/app/interactions.go: resolve BuildingID to placement and enforce menu transitions.
10. internal/app/frame.go: resolve preview graphic through selected catalog building.
11. internal/app/app_test.go: cover ID-based selection and all-building placement.
12. internal/ui/imgui/frame.go: replace hard-coded strings and connect build-menu rendering.
13. internal/ui/imgui/layout.go / layout_test.go.
14. internal/app/ebiten/app.go / app_test.go.
15. internal/app/raylib/app.go / app_test.go.
16. cmd/mdcii/main.go / main_raylib.go: add language selection.
17. assets/building-visuals.json: remove after catalog equivalence and atlas validation.

## Implementation Order and Commits

1. feat(building): add typed building catalog
   - IDs, nested category structs, all definitions, indexes, validation.
2. feat(i18n): add YAML text catalogs
   - Loader, embedded en/de, parity validation, language option.
3. refactor(building): use catalog graphics and placement refs
   - Migrate visual/menu mappings; make every definition buildable.
4. feat(buildmenu): add localized menu state and view model
   - Pure navigation, access policy, ID-based actions.
5. feat(imgui): render categorized build menu
   - Graphics, localized labels, scrolling, selection styling.
6. feat(app): connect build menu placement
   - App transitions and both adapters, including Escape/right-click.
7. test(buildmenu): verify bilingual placement flows
   - Acceptance matrix, all-building placement, both renderers.

Each commit compiles independently. Do not begin ImGui work until the catalog validates every building and both language files validate against it.

## Verification

### Catalog

- Every required category has one typed ID and one named nested struct.
- Every required building has one typed ID and appears exactly once.
- Direct struct access and indexed lookup return the same definition.
- Every definition has a concrete placement type, positive footprint, valid graphic, and future-safe costs.
- Every atlas reference exists and has drawable frames.
- No partial/locked fallback is accepted in version one.

### Localization

- en.yaml and de.yaml parse.
- Their kind trees are structurally identical.
- Every category/building has exactly one translation per language.
- Every visible shell/build-menu label comes from localization.
- Switching language changes text but not IDs or placement.
- Unknown language and missing/duplicate/mismatched keys fail clearly.

### Menu and placement

- Main Build enters the sidebar build context without opening a modal.
- A 4-by-2 category/action grid stays visible at the bottom of the sidebar, with demolition fixed in the upper-right cell.
- No category palette is shown until a category is clicked.
- Clicking a category opens its non-modal palette above the clicked row without hiding the category grid.
- Every category shows only its catalog buildings.
- Every building is visible and selectable.
- Selection passes BuildingID, resolves the correct BuildingType, and shows the correct graphic.
- Building-selection buttons are equal-sized and remain at their catalog-defined grid positions in both languages.
- Text-only and future image-button variants emit the same BuildingID action.
- Every building can be previewed and placed.
- Selection is unique; demolition is mutually exclusive.
- Successful placement retains build mode, category, palette, and building selection.
- Cancel, Close, Escape, and right-click follow their documented distinct behavior.
- Policy tests prove future hidden and visible-but-locked states.
- Menu clicks never trigger world placement/deletion.
- Clicking/placing in the world remains possible while the non-modal palette is visible.
- Category palettes grow from their configured dimensions without covering the minimap.
- Ebiten and Raylib produce the same actions and localized contents.

### Gates

- go test -tags headless ./...
- go test -tags raylib ./...
- focused default-display ImGui/Ebiten tests
- default and Raylib cmd/mdcii builds
- go vet on changed packages
- git diff --check
- live Ebiten and Raylib runs in both languages

## Risks

- All-buildable scope requires verified COD/atlas/footprint mappings for every building. Missing mappings are blockers, not hidden entries.
- Roads, bridges, places, and fields need distinct placement kinds even if specialized gameplay rules remain minimal.
- A separate visual manifest would duplicate GraphicRef; remove it after migration.
- Locale files duplicate the category/building ID tree by language. Strict validation is mandatory.
- Right-drag camera movement is disabled only while a building is actively selected for placement. It resumes after right-click clears that selection.
- The anchored palette must be clamped for small windows and HiDPI scaling while remaining visually tied to the clicked category row.
- Very large configured grids can exceed the available vertical space; default dimensions must fit below the minimap and future overflow handling must preserve catalog positions.
- German and English labels have different lengths. Fixed cell dimensions must remain identical across languages; wrapping/clipping cannot affect grid geometry.
- Global mutable model.BuildingDefs remains a compatibility concern; the catalog should become authoritative.

## Remaining Questions

None. Product behavior is sufficiently specified to begin implementation on a new branch.
