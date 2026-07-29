# Renderer-Neutral Widget UI Architecture

## Status

Accepted architecture. The renderer-neutral contracts, runtime, primitive
controls, layouts, GAD/BSH/ZEI adapters, and backend seams described here are
implemented under `internal/ui`. The phased product-screen migration remains
the next step. This document supersedes the widget-layer direction in
`docs/imgui-ui-plan.md`; that document remains useful historical context for
the first renderer-neutral status-panel slice.

## Goal

Create one extensible widget system for the main menu, scenario/savegame
screens, HUD, build menu, and future in-game panels. It must:

- be independent of ImGui, Ebiten, Raylib, GAD, and BSH packages;
- preserve the pixel geometry and graphics supplied by Anno 1602 GAD/BSH
  assets;
- support images, buttons, checkboxes, radio groups, scrollable lists/tables,
  panels, visibility, and tab-like compositions;
- route clicks, wheel input, keys, and other signals consistently;
- keep authoritative menu/game state outside the widget runtime;
- accept rendering and resource implementations through dependency injection;
- make new controls additive rather than requiring changes in every renderer.

## Current system and why it needs a new seam

There are currently three UI paths:

1. `internal/menu` has its own `screens.Definition`, gadget elements, text,
   click regions, hit testing, input state, and Ebiten/Raylib renderers.
2. `internal/ui` is a small backend-neutral immediate layer, but supports only
   panels, text, buttons, colored rectangles, and text draw data. A context is
   recreated while building the game frame, so it cannot retain active,
   focused, or scroll state across frames.
3. `internal/ui/imgui` directly calls cimgui for the shell, build menu, and
   controls. Feature behavior and renderer behavior are therefore mixed.

This duplication is visible in recent menu work: list row hitboxes, hover
state, wheel routing, clipping, and scroll offsets are assembled manually in
`internal/menu/state.go` and the scenario/savegame screen packages. The build
menu independently implements selected buttons and panel visibility through
direct ImGui calls.

The existing neutral render seam is a useful start, but `ui.DrawData` contains
only separate rectangle and text slices. It cannot preserve arbitrary paint
order, draw BSH images, clip a table viewport, or express widget visual states.

## Architectural decision

Use a **hybrid declarative/retained widget system**:

- Feature code declares a widget tree from authoritative menu or game state
  every frame.
- A persistent `Runtime` retains only transient interaction state, keyed by a
  stable widget ID: hot, active, focused, pointer capture, and optional local
  scroll state.
- Layout, hit testing, event dispatch, and painting are performed by the
  runtime and are tested without a graphics backend.
- Painting produces an ordered, renderer-neutral display list.
- A dependency-injected renderer consumes the display list. Renderers know
  drawing primitives, not widgets.

This gives feature code immediate-mode convenience without a mutable widget
tree becoming a second source of game truth.

```text
menu/game state
      |
      v
feature view builder ---- GAD widget blueprints / theme
      |                              |
      +---------- widget tree -------+
                     |
input frame ---> UI Runtime
               layout -> hit test -> dispatch -> paint
                     |             |
                     |             +--> typed UI outputs
                     v
              ordered display list
                     |
       injected Renderer + ResourceCatalog
                     |
          Ebiten | Raylib | ImGui | headless
```

## Dependency rules

These rules are architectural tests, not conventions:

1. Widget, layout, event, and feature-view packages never import cimgui,
   Ebiten, or Raylib.
2. Widget behavior never imports COD, GAD, BSH, palettes, or filesystem code.
3. GAD/BSH adapters produce widget blueprints, skins, and resource references;
   they do not perform input handling or rendering.
4. Renderers consume display-list primitives only. Adding a widget does not
   add a renderer method.
5. Feature views emit UI outputs. They do not mutate game state from renderer
   callbacks.
6. The runtime owns transient interaction state only. Checked values, selected
   radio values, current tabs, navigation, and gameplay choices remain in
   feature/controller state unless explicitly configured as local UI state.
7. Invisible widgets do not layout, paint, hit-test, focus, or capture input.
   Disabled widgets may layout and paint but never emit activation outputs.

## Package structure

```text
internal/ui/
  core/
    geometry.go       Rect, Point, Size, Insets, Constraints
    id.go             stable hierarchical widget IDs
    input.go          pointer, wheel, key, text, and navigation input
    event.go          normalized events and feature outputs
    state.go          visual/interactivity state flags

  draw/
    command.go        ordered fill, image, text, clip commands
    resource.go       ImageRef, FontRef, ResourceCatalog
    renderer.go       Renderer interface

  widget/
    widget.go         Widget contract and child traversal
    runtime.go        frame lifecycle and persistent transient state
    dispatch.go       hit testing, capture, focus, signal routing
    paint.go          widget tree to display list

  layout/
    canvas.go         absolute/pixel-perfect GAD placement
    stack.go          horizontal and vertical stacks
    grid.go           fixed and adaptive grids
    overlay.go        layered children
    viewport.go       clipped drawable/scrollable area

  controls/
    image.go          plain image
    text.go           text label
    button.go         activation control
    toggle.go         checkbox/toggle control
    radio.go          exclusive selection group
    list.go           virtualized selectable list/table
    panel.go          styled drawable container
    tabs.go           selection + conditional panel convenience

  theme/
    drawable.go       solid, sprite, nine-slice, and composite drawables
    skin.go           visual-state resolution with fallbacks
    typography.go     font and text styles

  gadget/
    catalog.go        GAD gadget lookup independent of screen semantics
    blueprint.go      gadget geometry + skin blueprint
    adapter.go        GAD/BSH/palette to blueprint/resource conversion
    screen.go         explicit semantic mapping of gadget IDs to controls

  backend/
    ebiten/           Renderer and input adapter
    raylib/           Renderer and input adapter; raylib build tag
    imgui/            optional Renderer/input host, no feature widgets
    headless/         recording renderer for tests

  testkit/
    input.go          pointer/key event fixtures
    recorder.go       display-list and output assertions

internal/presentation/
  menu/               main, single-player, scenario, savegame views
  game/               HUD and general in-game panels
  buildmenu/          build-menu view composition
```

The generic toolkit stays under `internal/ui`. Product-specific trees live in
`internal/presentation`; they may import game/menu models and the toolkit, but
the toolkit never imports product features.

Avoid one package per tiny implementation detail. The directories above are
cohesive packages; split a control into multiple files inside `controls` when
it grows.

## Core contracts

The exact Go API can evolve during implementation, but the dependency shape
must remain equivalent to this contract.

```go
type Widget interface {
    ID() core.ID
    Measure(*LayoutContext, core.Constraints) core.Size
    Layout(*LayoutContext, core.Rect)
    Handle(*EventContext, core.Event) core.EventResult
    Paint(*PaintContext)
    Children() []Widget
}

type Runtime struct {
    // private persistent state keyed by core.ID
}

func (r *Runtime) Frame(root Widget, input core.InputFrame) FrameResult

type FrameResult struct {
    Draw           draw.List
    Outputs        []core.Output
    CapturePointer bool
    CaptureKeys    bool
}
```

`Widget` is intentionally small. Most controls embed shared behavior helpers
for state resolution, activation, focus, and child traversal rather than
reimplementing those rules.

### Stable IDs

IDs are hierarchical and must be stable across frames:

```text
menu/single-player/scenarios/list/AlkoholM
game/build-menu/categories/residential
```

List items use domain keys, not visible row indices. Duplicate IDs are a frame
validation error in debug/tests. Runtime state for IDs absent from the tree is
garbage-collected after a small grace period.

### Inputs and event dispatch

`InputFrame` normalizes backend input into pointer movement, pointer buttons,
wheel deltas, keys, text, viewport size, and elapsed time. The runtime derives
ordered events and dispatches them using reverse paint order and active clip
rectangles.

Pointer activation follows one rule everywhere:

1. pointer down over an enabled control makes it active and captures pointer;
2. pointer move updates hot state while capture remains active;
3. pointer release emits activation only if release is still over the control;
4. pointer capture is cleared on release, cancellation, invisibility, or
   removal.

Wheel events bubble from the deepest hit widget toward ancestors. A list or
scroll viewport consumes the wheel only inside its clipped bounds. Unconsumed
wheel events may reach a parent viewport.

Keyboard focus and controller navigation are part of the core event model even
if the first migration only wires mouse input. This prevents controls from
being redesigned later.

### Outputs and internal signals

Widgets emit neutral outputs; feature controllers convert them to typed menu or
game commands.

```go
type Output struct {
    Source core.ID
    Kind   OutputKind // Activate, Toggle, Select, ValueChanged
    Value  Value      // small tagged value: bool, int, string, domain key
}
```

Internal control-to-control behavior uses targeted signals handled by the
runtime, not domain callbacks:

```go
controls.Button{
    ID: scrollDownID,
    Activate: core.Signal{Target: scenarioListID, Kind: core.ScrollBy, Int: 1},
}
```

The same list therefore responds to a scroll button, mouse wheel, keyboard,
or controller navigation through one `ScrollBy` path. Feature code receives a
selection output only when an item is activated.

## Renderer and resource injection

The display list is ordered and contains only backend-neutral primitives:

```go
type List struct {
    Commands []Command
}

// Command variants:
// FillRect, StrokeRect, Image, Text, PushClip, PopClip.

type ImageRef struct {
    Collection string // e.g. "menu/start.bsh"
    Frame      int
}

type Renderer interface {
    Render(Viewport, List, ResourceCatalog) error
}
```

`ResourceCatalog` exposes decoded standard-library images, font data, and
metadata by stable references. Each renderer owns its GPU texture/font cache.
The widget tree and display list never contain `*ebiten.Image`, Raylib texture
IDs, or `imgui.TextureRef`.

Dependency injection occurs at the application composition root:

```go
uiRuntime := widget.NewRuntime()
uiDriver := widget.NewDriver(uiRuntime, renderer, resources)
```

A headless recording renderer makes UI behavior and display lists testable
without opening a window. ImGui is an optional backend/host. Product views must
not call `imgui.Button`, `imgui.Checkbox`, or other ImGui widgets directly.
Wrapping ImGui controls would delegate state/layout semantics to ImGui and make
pixel-exact GAD skins and non-ImGui backends second-class.

## Themes, GAD, and BSH integration

### Resource layer

The BSH/palette loader registers decoded frames under an `ImageRef` collection.
It does not decide whether a frame is a button, checkbox, or picture.

### Gadget blueprint layer

A GAD record currently supplies ID, position, size, base graphic, press
offset, and flags. It does not reliably encode all product semantics. The
adapter therefore produces a neutral blueprint:

```go
type Blueprint struct {
    GadgetID int
    Bounds   core.Rect
    Base     draw.ImageRef
    PressOff int
    Flags    Flags
}
```

### Explicit semantic mapping

Each product screen maps gadget IDs to widget meaning explicitly:

```go
screen.Button(NewGameID, NewGameAction)
screen.Image(ShipID)
screen.List(TableID, scenarioModel)
screen.RadioGroup(DifficultyIDs, selectedDifficulty)
```

The builder combines declared meaning with GAD geometry and a skin derived
from BSH frames. It must never infer “button” merely from a nonzero press
offset.

### Visual states

One extensible state mask covers common controls:

```go
type VisualState uint16

const (
    Hovered VisualState = 1 << iota
    Pressed
    Disabled
    Checked
    Selected
    Focused
)

type Skin struct {
    States map[VisualState]theme.Drawable
}
```

Skin resolution uses deterministic fallbacks, for example
`Checked|Pressed -> Checked|Hovered -> Checked -> Pressed -> Normal`.
Drawables may be a BSH sprite, solid fill, nine-slice, or layered composition.
This supports classic Anno graphics and modern/debug UI with the same control
behavior.

## Widget behavior

### Image

- Paints a drawable in fixed, fitted, or intrinsic bounds.
- Does not hit-test or capture input unless wrapped by an interactive control.
- Replaces plain menu gadget elements and viewport/minimap pictures.

### Button

- Emits `Activate` or sends a targeted signal.
- Resolves normal, hovered, pressed, focused, and disabled visuals from its
  skin.
- Optional label/icon content is composed as children.
- Activation semantics live in the runtime and are identical across backends.

### Checkbox / toggle

- Receives a controlled `Checked` value.
- Emits `Toggle` with the proposed new value.
- Resolves checked/unchecked combinations through the state-mask skin.
- The feature controller applies or rejects the change; the runtime does not
  own authoritative settings.

### Radio group

- The group receives one selected option key.
- Options emit `Select(key)`; exclusivity is enforced by the group/controller,
  not by independently mutable radio widgets.
- Keyboard/controller navigation moves within the group as one focus scope.

### List / table

- Owns a clipped viewport and a model with stable row keys.
- Builds only visible rows plus optional overscan.
- Supports fixed or measured row height, selected/hot visuals, optional
  columns, and an empty-state widget.
- Accepts `ScrollBy`, `ScrollTo`, wheel, keyboard, and controller signals.
- Clamps offset in one place and exposes scrollbar state when needed.
- Emits `Select(rowKey)` or `Activate(rowKey)`.
- Scroll buttons target the list ID, so buttons and wheel input cannot diverge.

### Panel, drawable area, and tabs

- `Panel` paints a background/border and owns children.
- `Canvas` places children at absolute coordinates, required for GAD screens.
- `Overlay` controls paint order for layered graphics and controls.
- `Viewport` clips children and optionally scrolls them.
- `Visible(condition, child)` removes a subtree from layout, paint, and input.
- `Tabs` is a convenience composition of a radio-like selection group and
  conditional panels. Tab content is not a renderer feature.

## Feature-state ownership

The toolkit must not absorb application state.

| State | Owner |
|---|---|
| hovered, active, focused, pointer capture | widget runtime |
| local list offset when explicitly requested | widget runtime |
| current screen/navigation | menu controller |
| selected scenario/savegame | menu controller |
| checkbox setting | feature/controller state |
| selected radio/tab value | feature/controller state |
| selected build category/building | build-menu/game state |
| visibility derived from game mode | feature view model |

Views are pure mappings from feature state to widget trees. Outputs are applied
by controllers before the next frame.

## Migration map

| Current code | Target |
|---|---|
| `menu/screens.Definition` | product widget-tree builders |
| `menu/screens.Element` | `controls.Image` or `controls.Button` from gadget blueprint |
| `menu/screens.Text` and `Region` | list row widgets and text controls |
| `menu.State` hover/press/wheel code | generic `widget.Runtime` |
| `menu.Assets` | gadget blueprint catalog + resource catalog |
| `menu/renderer/{ebiten,raylib}` | `ui/backend/{ebiten,raylib}` |
| current `ui.Context` | replaced by persistent widget runtime |
| `ui/ebiten/legacy.go` | delete after migration |
| direct controls in `ui/imgui` | product views + optional ImGui backend |
| `ui/buildmenu` state/view mixture | controller state + presentation builder |

## Implementation phases

### Phase 0: contracts and guardrails

- Add the new leaf packages (`core`, `draw`) and architecture tests that forbid
  renderer imports outside backend packages.
- Add ordered display-list, image reference, and clip commands.
- Add headless resource and renderer test doubles.
- Keep all current UI paths running.

Gate: pure package tests prove command ordering, clipping stack validation, and
backend-free imports.

### Phase 1: runtime and primitive controls

- Implement stable IDs, persistent runtime state, event derivation, hit
  testing, pointer capture, visibility, and output collection.
- Implement canvas, overlay, panel, image, text, and button.
- Implement Ebiten and Raylib display-list renderers.

Gate: the same scripted input trace produces the same outputs/display list with
the headless, Ebiten, and Raylib adapters.

### Phase 2: GAD/BSH adapter and main menu

- Build resource catalog and gadget blueprints from existing loaders.
- Define explicit semantic screen mappings.
- Migrate the main menu first, preserving pixel coordinates and actions.
- Run old and new views behind a temporary switch for visual comparison.

Gate: gadget bounds, frame selection, hover/press behavior, and navigation are
equivalent; visual screenshots match within an approved tolerance.

### Phase 3: lists and single-player screens

- Implement viewport, list/table model, row selection, targeted scroll
  signals, and wheel bubbling.
- Migrate scenario/savegame lists and scenario details.
- Remove list-specific offsets, hit regions, and wheel logic from menu state.

Gate: buttons and wheel operate the same list state; wheel is consumed only
inside the table; rows retain stable identity while scrolling.

### Phase 4: selection controls and conditional areas

- Implement checkbox/toggle, radio group, grid, visible container, and tabs.
- Add custom selected/checked visual-state mappings from BSH frames.
- Migrate menu difficulty controls and the build-category/building selections.

Gate: checkbox state graphics, radio exclusivity, disabled behavior, focus, and
hidden subtree input suppression have pure runtime tests.

### Phase 5: in-game UI and ImGui isolation

- Rebuild HUD, build menu, minimap controls, and shell panels as product widget
  trees.
- Retain ImGui only as an optional host/backend until no direct feature widget
  calls remain.
- Inject the selected renderer/resource catalog at each app composition root.

Gate: all in-game controls work through the same widget/runtime path in Ebiten
and Raylib; game packages have no cimgui dependency.

### Phase 6: deletion and consolidation

- Delete old menu renderers/state hit testing, the old immediate context, and
  the Ebiten legacy widgets after parity is proven.
- Move product UI into `internal/presentation` and enforce dependency rules.
- Update prior UI plans to point to this architecture as implemented.

Gate: no duplicate widget behavior remains, both renderer builds pass, and a
headless interaction suite covers all common controls.

## Testing strategy

1. **Runtime unit tests:** input traces, capture, focus, visibility, disabled
   state, signal routing, and stable IDs.
2. **Control contract tests:** buttons activate on release-inside; toggles emit
   proposed state; radio groups remain exclusive; list offsets clamp.
3. **Layout tests:** constraints, absolute GAD coordinates, grids, overlays,
   and nested clip rectangles.
4. **Display-list golden tests:** exact ordered commands and resource refs.
5. **Gadget adapter tests:** real decoded fixture records map to expected
   bounds and normal/pressed images.
6. **Backend contract tests:** every backend handles the same command set and
   clip semantics.
7. **Feature interaction tests:** menu navigation, scenario/savegame lists,
   difficulty choice, build categories, and tabs.
8. **Visual regression tests:** selected reference screens for both graphical
   backends.
9. **Dependency tests:** fail if renderer libraries leak into core, controls,
   layouts, or product views.

## Completion criteria

The architecture is implemented only when all of these are true:

- menu and in-game controls use the shared runtime and widget set;
- images, buttons, toggles, radio groups, lists/tables, panels, visibility, and
  tabs have shared implementations and tests;
- lists scroll from targeted buttons and wheel/key/controller input through one
  path;
- GAD/BSH assets feed skins and geometry through the adapter layer;
- application composition injects the UI renderer and resources;
- feature/widget packages contain no renderer-specific imports;
- Ebiten and Raylib pass the same headless interaction contract suite;
- direct ImGui product-control calls and legacy duplicate widget systems have
  been removed.

## Rejected alternatives

### Wrap ImGui widgets

Rejected because ImGui would own control semantics, IDs, layout, and rendering.
Pixel-exact GAD/BSH skins and non-ImGui renderers would become adapters to
ImGui rather than peers.

### Put a `DrawButton` method on every renderer

Rejected because each new widget would expand every backend. Renderers should
draw primitives; controls should compose primitives.

### Store authoritative state inside widgets

Rejected because menu/game state and widget state would diverge. Only
transient interaction state belongs in the runtime.

### Infer widget types from GAD fields

Rejected because the parsed GAD schema does not encode enough semantics.
Explicit screen mappings are readable, testable, and safe to extend.

### Keep separate menu and game widget systems

Rejected because it preserves the duplicated hit testing, scrolling, visual
state, and renderer work this architecture is intended to remove.
