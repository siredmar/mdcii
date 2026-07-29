# Generic UI Parity and Context Restructure

## Status

Implemented. The game shell and build menu now render through the generic
widget runtime on Ebiten and Raylib. The feature-level ImGui and legacy
immediate UI paths were removed.

## Decision

Do not relocate the current `internal/ui/imgui` feature implementation. Replace
it with the generic widget framework, prove behavior parity, and delete it.

The graphical hosts use their native Ebiten and Raylib loops. No feature
widget, shell model, input state, presentation package, or production host
exposes or calls ImGui.

## Target structure

```text
internal/ui/
  architecture_test.go
  core/                      geometry, input, events, IDs, state
  draw/                      display list, resources, renderer contract
  widget/                    widget contract and persistent runtime
    controls/                reusable controls and interactive surfaces
    layout/                  reusable layout containers
    theme/                   skins and drawables
    gadget/                  GAD/BSH/ZEI-to-widget adapters
  backend/
    ebiten/                  display-list renderer and native image binding
    raylib/                  display-list renderer and native texture binding
    headless/                interaction/display-list test backend

internal/presentation/game/
  view.go                    generic game-shell widget tree
  layout.go                  responsive shell geometry
  resources.go              shell palette/font/image references
  buildmenu/                 build-menu state and generic widget composition
  shell/                     neutral model, events, and frame result
```

Removed after parity:

- `internal/ui/imgui`;
- the root `internal/ui` immediate context/draw types;
- backend `ImmediateRenderer` adapters;
- `app.Frame.ImmediateUI` and `internal/ui/game`.

## Existing framework coverage

Already implemented:

- stable widget IDs and persistent hot/active/focus state;
- pointer hit testing and capture flags;
- ordered draw commands and clipping;
- image, text, panel, button, toggle/radio, list, tabs;
- canvas, overlay, viewport, stack, and grid layouts;
- theme/skin resolution;
- Ebiten, Raylib, and headless renderers.

## Missing parity pieces

### 1. Interactive image/surface control

Add a reusable hit-testable surface that receives pointer move/down/up events
with global and local coordinates. It must support:

- game viewport hover/active/capture;
- minimap click coordinates normalized to `[0,1]`;
- future drag handling without app-side ImGui state.

Extend neutral outputs with a point value rather than encoding coordinates in
strings or backend-specific types.

### 2. Dynamic native images

Static `ResourceCatalog.Image` values are cached forever and cannot represent
the live game render target efficiently.

- Add backend composition APIs to bind externally owned images/textures to a
  `draw.ImageRef`.
- Keep external resources separate from renderer-owned caches so Raylib does
  not unload application-owned textures.
- Add vertical image flipping to the neutral image command for Raylib render
  textures.

### 3. Default text resource

Provide a renderer-neutral basic font resource for shell/status/build-menu
labels. Product presentation selects a `draw.FontRef`; renderers continue to
consume the existing `draw.Font` contract.

### 4. Generic game-shell composition

Reuse the tested shell and build-menu geometry, but emit a stable widget tree:

- fullscreen game surface;
- shell background, status bar, sidebar, game viewport, and minimap;
- menu action and camera-reset buttons;
- build-category grid, palette, disabled/locked building cells;
- localized labels with stable IDs;
- neutral frame result containing viewport bounds, capture state, minimap
  coordinates, and shell actions.

Headless interaction tests must cover the same behaviors currently tested in
`internal/ui/imgui` and `internal/app/raylib`.

## Implementation sequence

### Phase 1 — reorganize the generic toolkit

Move:

- `controls` -> `widget/controls`;
- `layout` -> `widget/layout`;
- `theme` -> `widget/theme`;
- `gadget` -> `widget/gadget`.

Keep `core`, `draw`, `widget`, and `backend` stable. Update imports and run all
pure UI tests.

### Phase 2 — implement parity primitives

Implement pointer-event routing, interactive surfaces, point outputs, native
image binding, image flipping, and the basic font catalog. Add headless and
backend-specific contract tests before changing application behavior.

### Phase 3 — build product presentation

Move neutral `buildmenu` and `shell` models to `internal/presentation/game`.
Replace the ImGui drawing functions with generic widget-tree builders and
headless golden/interaction tests.

### Phase 4 — integrate both graphical hosts

- Keep one persistent `widget.Runtime` and display-list renderer per game host.
- Bind the current game target and minimap texture as external image resources.
- Feed backend-neutral input into the widget runtime.
- Convert widget outputs into existing application shell/build-menu actions.
- Render the generic shell in the same frame stage currently occupied by
  ImGui.

### Phase 5 — remove superseded UI paths

After both renderers pass parity tests:

- delete `internal/ui/imgui`;
- delete the immediate context, draw data, and immediate backend adapters;
- remove `ImmediateUI` from the application frame;
- move the remaining game status composition into presentation widgets;
- enforce that every non-backend package under `internal/ui` is renderer-free
  and cannot import `internal/presentation`;
- update canonical architecture documentation.

Do not add forwarding packages at old paths. All consumers are internal and
will move atomically.

## Validation gates

At each phase:

- format changed Go files;
- run affected pure/headless tests;
- search for stale imports before continuing;
- run `git diff --check`.

Final gates:

- no direct `imgui.` calls below `internal/ui` or `internal/presentation`;
- no `internal/ui/imgui`, root immediate UI, or backend immediate adapters;
- `go test -exec /usr/bin/true ./...`;
- `go test -tags allrenderers -exec /usr/bin/true ./...`;
- `go test -tags raylib -skip TestLoadGameStateFromInstalledAnnoSavegame ./...`.

## Risks and controls

- Dynamic texture ownership is backend-specific. Separate external bindings
  from owned caches and test `Close` behavior.
- Pointer translation errors affect world input. Preserve the existing
  viewport-scaling tests and add headless local-coordinate tests.
- Shell parity can drift visually. Keep the current layout calculations and
  assert emitted rectangles before deleting ImGui tests.
- The Raylib host now owns a native window/update/draw loop; cimgui is not a
  runtime or module dependency.
- The preceding renderer cleanup is uncommitted. Preserve it as the baseline
  and validate the combined diff throughout.
