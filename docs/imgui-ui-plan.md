# ImGui-Style UI Plan

Status: design note. No dependency or implementation decision made yet.

## Goal

Replace the duplicated Ebiten and raylib HUD/debug panel code with one
immediate-mode UI layer that can render through both backends.

The useful target is "ImGui-style" first, not necessarily "bind Dear ImGui
directly" first. The shared layer should describe UI every frame from game
state, own hit-testing/input capture, and emit backend-neutral draw commands.
Backends should only translate those commands to Ebiten or raylib draw calls.

## Current State

- World rendering is already split correctly:
  - `internal/render.Scene` describes world draw items.
  - `internal/render/ebitenbackend` consumes the same scene as
    `internal/render/raylibbackend`.
- HUD/debug/helper UI is only partly shared:
  - `internal/render.Overlay` supports tile diamonds, rectangles, and text.
  - Ebiten and raylib both draw that overlay.
  - The actual panel layout/content is still duplicated in `cmd/mdcii/main.go`
    and `cmd/mdcii-raylib/main.go`.
- `internal/ui` is not backend-neutral because it imports Ebiten input directly.

## Proposed Shape

Create a new backend-neutral UI package, likely `internal/imguiui` or
`internal/ui/immediate`, with three layers:

1. Frame input

   ```go
   type InputFrame struct {
       MouseX, MouseY float64
       MouseDown      [MouseButtonCount]bool
       MousePressed   [MouseButtonCount]bool
       MouseWheelY    float64
       KeysDown       map[Key]bool
       KeysPressed    map[Key]bool
       TextInput      []rune
       DeltaSeconds   float64
       ScreenW, ScreenH int
   }
   ```

   Ebiten and raylib each build this from their native input APIs.

2. Immediate UI context

   ```go
   type Context struct {
       // internal hot/active/focus state
   }

   func (ctx *Context) BeginFrame(input InputFrame)
   func (ctx *Context) BeginWindow(id string, rect Rect, flags WindowFlags) bool
   func (ctx *Context) Text(text string)
   func (ctx *Context) Button(id, label string) bool
   func (ctx *Context) Checkbox(id, label string, value *bool) bool
   func (ctx *Context) Selectable(id, label string, selected bool) bool
   func (ctx *Context) EndWindow()
   func (ctx *Context) EndFrame() DrawData
   func (ctx *Context) WantCaptureMouse() bool
   func (ctx *Context) WantCaptureKeyboard() bool
   ```

   Game code calls this once per frame to declare the HUD. It gets events back
   immediately, e.g. `if ui.Button("build-house", "House") { ... }`.

3. Draw data

   ```go
   type DrawData struct {
       Commands []DrawCommand
   }

   type DrawCommand struct {
       Clip Rect
       Rects []ColoredRect
       Text  []TextRun
       Images []ImageQuad
       Triangles []ColoredTriangle
   }
   ```

   Start with rectangles and text. Add image quads for icons/minimap tiles only
   when the first UI needs them. Keep world tile diamonds in `render.Overlay`
   until a real reason exists to merge them.

## Backend Adapters

Add a small UI renderer per backend:

- `internal/ui/ebitenrenderer`
  - owns a font atlas `*ebiten.Image`;
  - draws rects with vector/fill primitives;
  - draws text with the chosen font path;
  - applies clip rects where supported, or conservatively skips clipping in the
    first spike if panels do not overflow.

- `internal/ui/raylibrenderer`
  - owns/upload font texture if needed;
  - draws rects/text/image quads with raylib;
  - maps clip rects to raylib scissor mode.

The backend app loops become:

```go
input := backendInputFrame()
ui.BeginFrame(input)
buildGameUI(ui, state, camera)
drawData := ui.EndFrame()

drawWorld()
drawWorldOverlay()
uiRenderer.Draw(drawData)

if ui.WantCaptureMouse() {
    skip world click/drag handling
}
```

Input capture should run before world actions. This replaces ad hoc
`isMouseOnUI` / `cursorOnUI` bounds lists.

## Game UI Ownership

Put shared UI declaration code in a package that does not import Ebiten or
raylib, for example:

```go
package gameui

type Model struct {
    State *game.GameState
    Camera render.Camera
    Debug DebugState
}

type Actions struct {
    SetMode func(game.Mode)
    SelectBuildingType func(core.BuildingType)
    ToggleDebugOverlay func()
    DeleteSelection func()
}

func Build(ctx *ui.Context, model Model, actions Actions)
```

This keeps UI rendering separate from gameplay mutation. The command packages
wire actions to `GameState`.

## Dear ImGui Binding Question

There are two viable paths:

1. Native Go immediate UI first.

   Implement a small subset of ImGui semantics directly in Go. This is the
   lowest-risk path for both Ebiten and raylib because it avoids OpenGL context
   ownership issues and keeps draw data in normal Go structs.

2. Dear ImGui draw data later.

   Use a Dear ImGui/cimgui binding only if the project needs mature widgets
   beyond panels, buttons, lists, sliders, popups, docking, or text editing.
   The integration should still terminate in backend-specific renderers for
   ImGui draw data. Do not let Dear ImGui own the window or input loop; Ebiten
   and raylib already own those.

Recommendation: start with path 1 and keep the API close enough to ImGui that
path 2 remains possible.

### Current Go Binding Survey

Checked 2026-07-10:

- `github.com/inkyblackness/imgui-go` should not be a new dependency. The
  repository is archived and its README says it is no longer maintained as of
  2022-12-31.
- `github.com/AllenDang/cimgui-go` is the serious Dear ImGui candidate. Its
  README describes it as an auto-generated Go wrapper for Dear ImGui and lists
  default backends for Ebitengine and RayLib.
- `github.com/ebitenui/ebitenui` is useful prior art for Ebitengine UI, but it
  is not a shared Ebiten/raylib path.

This makes the decision sharper:

1. For a real Dear ImGui integration spike, test `cimgui-go` first because it
   already claims both required backend families.
2. Keep it behind build tags until it proves acceptable. It brings C/C++ and
   precompiled-library concerns, so default `go test ./...` should not become
   dependent on Dear ImGui or raylib.
3. Still keep a project-owned UI seam (`InputFrame`, `DrawData`, action wiring)
   around it. If `cimgui-go` is too heavy or conflicts with either backend, the
   game UI code should survive by targeting the native Go immediate layer.

## Migration Phases

1. Extract input capture

   Add backend-neutral `InputFrame` and use it to answer `WantCaptureMouse`.
   Keep existing overlay drawing. This removes duplicated UI hit-test bounds.

2. Extract status/debug panel declaration

   Move status panel, selected building panel, island resources panel, and debug
   panel content into shared `gameui.Build`.

3. Add UI draw data and renderers

   Replace screen-space `Overlay.Rects` + `Overlay.Text` panel drawing with UI
   draw data. Keep `Overlay.TileDiamonds` for world-space highlights.

4. Move build menu controls

   Convert build mode buttons/hotkey hints to shared immediate widgets. Wire
   actions in each command package.

5. Add richer widgets only when needed

   Tables for ware storage, collapsible debug sections, sliders/toggles for
   debug options, and image buttons for building icons.

## Risks

- Ebiten and raylib use different coordinate scaling rules. UI draw data should
  always be physical screen-space pixels after each backend has reported its
  actual screen size.
- Text rendering can diverge visually. Pick one font atlas strategy and make
  both renderers use it.
- Clip rects are easy to skip until scrollable panels exist. Once scrolling is
  added, clipping must become part of the renderer contract.
- A direct Dear ImGui backend can fight Ebiten's window/render lifecycle. Avoid
  any integration that assumes ownership of GLFW/OpenGL state.
- Immediate UI IDs must be stable. Use explicit string IDs, not labels alone,
  for repeated rows.

## First Spike

Build the smallest native vertical slice first:

- `internal/ui/immediate`: `InputFrame`, `Context`, `BeginFrame`, `EndFrame`,
  `Text`, `Button`, `Panel`, `WantCaptureMouse`.
- `internal/ui/uirender`: backend-neutral `DrawData` structs.
- Ebiten and raylib renderers for filled rects and text.
- Port only the status panel and one button-like build action.

Success criteria:

- same shared UI code renders in both command packages;
- clicking UI blocks world selection in both backends;
- existing world `render.Scene` and world `render.Overlay` remain unchanged;
- default `go test ./...` still avoids raylib cgo requirements.

Then run a separate Dear ImGui spike:

- create `cmd/ui-imgui-spike` or a temporary branch;
- import only `cimgui-go` plus one backend at a time;
- prove Ebitengine and RayLib examples build on this machine;
- inspect whether both backends can coexist in one module without linker or
  build-tag pain;
- compare the draw/input lifecycle against the native seam above.

Adopt `cimgui-go` only if the spike proves it can render in both backends
without taking over the game loop or breaking default non-raylib tests.

## First Implementation PR

The first real PR should not start with cimgui-go. It should create the project
seam that either a native immediate layer or Dear ImGui can occupy later.

Package layout:

```text
internal/ui/immediate/
  input.go      # backend-neutral InputFrame and key/mouse enums
  context.go    # BeginFrame/EndFrame, capture state, ID stack
  widgets.go    # Text, Button, Panel for the first slice
  draw.go       # DrawData, Rect, TextRun, command structs
```

Do not use `internal/ui/ui.go` as the base. It currently imports Ebiten and is
therefore the wrong dependency direction for shared UI.

First API:

```go
type Context struct { /* private hot/active/capture state */ }

func (c *Context) BeginFrame(input InputFrame)
func (c *Context) EndFrame() DrawData
func (c *Context) WantCaptureMouse() bool

func (c *Context) Panel(id string, r Rect)
func (c *Context) EndPanel()
func (c *Context) Text(text string)
func (c *Context) Button(id, label string) bool
```

First renderer adapters:

```text
internal/ui/ebitenui/
  renderer.go   # Draw(*ebiten.Image, immediate.DrawData)

internal/ui/raylibui/
  renderer.go   # //go:build raylib; Draw(immediate.DrawData)
  stub.go       # //go:build !raylib; compile-only no-op
```

First app integration:

1. Add `InputFrame` builders in `cmd/mdcii` and `cmd/mdcii-raylib`.
2. Render one shared UI panel through both adapters.
3. Use `WantCaptureMouse` to suppress world left-click handling.
4. Leave existing `render.Overlay` world highlights in place.
5. Do not migrate minimap, radius overlay, or debug tile highlights in this PR.

Best first panel: status panel only. It is always visible, low risk, and has
simple text/rect rendering. Build menu buttons are tempting, but they change
gameplay input and should come after capture and drawing are proven.

Acceptance checks:

- `go test ./...` passes without raylib or cimgui build tags.
- `go test -tags raylib ./cmd/mdcii-raylib` passes.
- `go build -tags raylib ./cmd/mdcii-raylib` passes.
- Ebiten status panel and raylib status panel are produced from the same shared
  UI function.
- Clicking the shared panel does not select/move/place/delete in the world in
  either backend.

Do not add image widgets, scrolling, text input, font atlases, or cimgui-go in
this PR. Those are second-slice concerns once the backend-neutral lifecycle is
proven.
