# Renderer-Agnostic App Unification Plan

Status: Implemented. Shared runtime, input translation, shell contracts, and thin backend files are in place.

## AREA

`internal/app` already contains a renderer-neutral game core, but the two graphical hosts still duplicate application orchestration. The main duplication is in `internal/app/ebiten/app.go` (437 lines) and `internal/app/raylib/app.go` (504 lines). The combined 941 lines mix shared decisions with native event-loop, input, texture, and resource-lifetime code.

Verdict: the implementations can be substantially unified. The useful boundary is not a large renderer interface or one shared event loop. Extract shared state transitions, semantic input, shell data, and frame orchestration; retain native polling, loop ordering, GPU resources, and concrete rendering in each backend.

## ENTRY POINTS

- `cmd/mdcii/main.go`: default Ebiten command entry point and CLI option parsing.
- `cmd/mdcii/main_raylib.go`: Raylib-tagged command entry point with nearly identical options.
- `internal/app/ebiten.Run`: creates the Ebiten session, window, UI, viewport, and event loop.
- `internal/app/raylib.Run`: creates the Raylib session, window, UI, resources, and event loop.

The headless validation path is separate and should remain separate.

## CORE MODULES

- `internal/app/app.go`: neutral `Input`, `Frame`, `Renderer`, `App.Update`, `BuildFrame`, `Render`, and `Resize`.
- `internal/app/session.go`: neutral `Session`, `NewSession`, and `ApplyMenuCommand`; owns menu/game state changes.
- `internal/app/interactions.go`: gameplay interaction rules used by the neutral app.
- `internal/app/frame.go`: neutral frame construction.
- `internal/app/overlays.go`: neutral overlay construction.
- `internal/app/ebiten/app.go`: Ebiten host, input translation, shell coordination, rendering, and graphics resources.
- `internal/app/raylib/app.go`: Raylib host, input translation, shell coordination, rendering, and graphics resources.
- `internal/ui/imgui`: immediate-mode shell layout and drawing, currently exposing cimgui types in its public frame/state model.
- `internal/render/ebiten` and `internal/render/raylib`: concrete frame renderers.
- `internal/menu/renderer/ebiten` and `internal/menu/renderer/raylib`: concrete menu renderers.

## FLOW

```text
cmd/mdcii/{main,main_raylib}.go
  -> backend Run
     -> app.NewSession
     -> menu input + MenuState.Update
     -> Session.ApplyMenuCommand
        -> menu remains active | game starts | exit requested
     -> native input polling
     -> shared semantic input decisions (currently duplicated)
     -> app.App.Update
     -> app.App.BuildFrame
     -> concrete renderer
     -> backend GPU target / window
```

The desired flow moves menu transitions, semantic input translation, shell events, resize decisions, and frame orchestration into a neutral controller. Backend hosts then poll native state, manage native resources, and drive their native loop.

## CALLERS

- `cmd/mdcii/main.go` calls the Ebiten host.
- `cmd/mdcii/main_raylib.go` calls the Raylib host under the Raylib build tag.
- Tests in `internal/app/ebiten` and `internal/app/raylib` exercise backend helpers. Raylib currently has much stronger pure input-translation coverage.

## HIDDEN COUPLING

- `internal/ui/imgui.Frame` and `State` contain `imgui.TextureRef` and `imgui.Vec2`. Moving those types into `internal/app` would only relocate renderer coupling. A neutral shell model must not import cimgui.
- `App.PointerCaptured` and `App.CanRightDragCamera` affect input translation. The shared controller must own those semantic decisions; native adapters should only report raw host state.
- DPI handling mixes window, UI, viewport, and render coordinates. New value types must name each coordinate space explicitly.
- Both hosts discard render errors. The shared runtime must propagate or latch them.
- Raylib requires explicit GPU destruction order during menu-to-game transitions and shutdown. Resource cleanup remains backend-owned.
- Ebiten updates a newly started game in the same host update; Raylib starts updating it on the next callback. The neutral runtime must define and test one transition timing.
- Numeric build-key precedence differs: Ebiten selects the first matching key; Raylib currently lets a later key win. The shared translator must define deterministic precedence and cover simultaneous keys.

## DUPLICATION TO REMOVE

| Concern | Ebiten | Raylib | Target owner |
|---|---|---|---|
| Menu update and session transition | `launcher.Update` | `adapter.updateMenu` | `internal/app.Runtime` |
| Shell frame/model construction | `gameViewport.Update` | callback in `Run` | neutral shell model/runtime |
| Reset and minimap event buffering | viewport fields | pending fields | returned `ShellEvents` |
| Viewport coordinate mapping | `viewportPoint` | `translateInput` | shared pure input translator |
| Pan, drag, rotation, cancel, delete, toggles | `input`, `applyDrag` | `pollInput`, `translateInput` | shared pure input translator |
| Build hotkeys | `ebitenBuildHotkey` | key loop | shared hotkey table/policy |
| Resize and render metrics decisions | `LayoutF`, `resizeGame` | render-texture sizing helpers | runtime value types and policy |
| Session/profile/bootstrap | `Run`/constructors | `Run`/constructors | small common bootstrap |

Render order looks similar, but extraction is lower priority. Ebiten terrain revision caching, Raylib direct drawing, target orientation, and texture lifetimes differ enough that the concrete frame renderers should remain backend-specific initially.

## TARGET DESIGN

Avoid a broad `Platform` interface that mirrors Ebiten and Raylib APIs. Use data-oriented boundaries and phase methods.

### Neutral runtime

Add `internal/app/runtime.go` with a `Runtime` that owns:

- `Session` and active menu/game mode;
- menu command application and transition timing;
- shared semantic input translation;
- neutral shell content and shell-event consumption;
- game update, resize, frame construction, and render-error policy.

Illustrative phase API:

```go
type Directive struct {
	Exit        bool
	GameStarted bool
}

func (r *Runtime) UpdateMenu(input MenuInput) (Directive, error)
func (r *Runtime) UpdateGame(dt time.Duration, host HostInput, view ViewportState, metrics RenderMetrics) error
func (r *Runtime) ShellContent() shell.Model
func (r *Runtime) ApplyShellEvents(shell.Events)
func (r *Runtime) BuildFrame() app.Frame
```

Exact names can change during implementation. Required property: no backend library types cross this boundary.

### Neutral value types

Add explicit values for:

- `HostInput`: backend-independent key/button/wheel/pointer state;
- `ViewportState`: viewport origin, size, pointer capture, and drag availability;
- `RenderMetrics`: window size, UI scale, render size, and device scale;
- `shell.Model`: table/text/status/build-menu content without cimgui types;
- `shell.Events`: reset, minimap position, and other shell actions;
- `Directive`: host actions such as exit or game-started.

### ImGui adapter

Add `internal/ui/shell/model.go`. Change `internal/ui/imgui` to consume the neutral model and return neutral events. Keep `imgui.TextureRef`, `imgui.Vec2`, UV flip, and texture registration inside the ImGui/backend adapter.

### Thin backend hosts

Split each monolithic `app.go` into small responsibility files:

```text
internal/app/ebiten/
  run.go       native loop and lifecycle
  input.go     Ebiten polling -> HostInput
  surface.go   images, textures, minimap, resize
  renderer.go  concrete Frame renderer

internal/app/raylib/
  run.go       native loop, hooks, lifecycle
  input.go     Raylib polling -> HostInput
  surface.go   render target, textures, cleanup
  renderer.go  concrete Frame renderer
```

The event loops remain separate. Ebiten keeps `Update`/`Draw`/`Layout`; Raylib keeps its ImGui before/after ordering and explicit destruction.

## IMPLEMENTATION PHASES

### 0. Characterize current behavior

Add parity tests before moving code:

- menu commands and menu-to-game transition traces;
- same-tick versus next-tick game start;
- viewport mapping at normal and HiDPI scales;
- pointer/UI capture and right-drag eligibility;
- pan, drag scaling, wheel, rotation, cancel/delete/toggles;
- reset and minimap shell events;
- numeric build keys, including simultaneous-key precedence;
- render-error handling.

Gate: tests describe both existing hosts, and every intentional divergence has an explicit target behavior.

### 1. Introduce the neutral shell contract

Files:

- add `internal/ui/shell/model.go` and tests;
- update `internal/ui/imgui/frame.go` and layout/draw callers;
- update both hosts to pass backend texture configuration separately.

Replace reset/minimap callbacks and pending fields with returned `shell.Events`.

Gate: neutral shell package imports no cimgui, Ebiten, or Raylib packages; current UI behavior remains unchanged.

### 2. Extract pure input translation

Files:

- add `internal/app/input.go` and `internal/app/input_test.go`;
- reduce backend input files to native polling and normalization;
- migrate Raylib first because its existing translator is already pure and well tested, then Ebiten.

Choose and document numeric-key precedence. Recommended: lowest-number pressed key wins, matching Ebiten and user expectation for a single action per tick.

Gate: identical `HostInput`, `ViewportState`, and `RenderMetrics` produce identical `app.Input` for both adapters.

### 3. Extract the shared runtime

Files:

- add `internal/app/runtime.go` and `internal/app/runtime_test.go`;
- move session/menu orchestration and game-start timing out of both hosts;
- centralize shell model creation, event consumption, resize, game update, and error policy.

Recommended transition rule: a successful start command creates the game and allows its first update on the same runtime tick. Tests must lock this down.

Render failures must be returned to the host or latched for orderly shutdown; never discard them.

Gate: no menu/session transition logic remains in either backend.

### 4. Thin the Ebiten host

Split `internal/app/ebiten/app.go` into native loop, polling, surface, and renderer files. Remove duplicated transition, semantic-input, shell-model, and resize-policy state. Preserve animation/atlas setup and terrain cache invalidation.

Gate: default build and tests pass; menu-to-game, resize, minimap, reset, drag, and build-menu smoke test passes.

### 5. Thin the Raylib host

Split `internal/app/raylib/app.go` similarly. Preserve hook ordering, render-target orientation, explicit texture lifetime, and cleanup ordering.

Gate: Raylib-tagged build and tests pass; the same smoke path passes without resource errors.

### 6. Optional render-pipeline extraction

Only extract common clear/deep-water/terrain/scene/overlay/UI sequencing if the resulting API is smaller and clearer than the two concrete render methods. Do not introduce a method-per-primitive platform facade.

Gate: measurable code reduction without exposing backend resources to neutral packages.

### 7. Cleanup command options

Move duplicated CLI option definition/parsing from the two tagged command mains into a common `cmd/mdcii/options.go`. Leave tagged mains responsible only for renderer availability checks and host selection.

Gate: both binaries retain the same CLI behavior and help text.

## VALIDATION

Run after each relevant phase:

```text
go test ./internal/app ./internal/ui/...
go test -tags raylib ./internal/app/... ./internal/ui/...
go build ./cmd/mdcii
go build -tags raylib ./cmd/mdcii
```

Also run race tests for the pure runtime/input packages and live smoke tests with real assets on both backends. Smoke coverage: menu-to-game transition, resize/HiDPI, pointer capture, right drag, minimap navigation, reset, wheel/zoom, build hotkeys, and shutdown cleanup.

Add an import-boundary test or static check ensuring neutral `internal/app` runtime/input and `internal/ui/shell` do not import cimgui, Ebiten, or Raylib.

## ACCEPTANCE CRITERIA

- Menu/session transition logic exists only in the neutral runtime.
- Build-key policy, viewport mapping, drag scaling, shell construction, reset events, and minimap events are not duplicated.
- Neutral runtime, input, and shell packages import no cimgui, Ebiten, or Raylib packages.
- Each backend host contains only native loop integration, native polling, concrete rendering, and GPU/resource lifecycle code.
- A scripted neutral input trace yields the same semantic `app.Input` and runtime directives regardless of backend.
- Render errors are not silently discarded.
- Raylib cleanup ordering and Ebiten terrain caching remain correct.
- Default and Raylib-tagged tests/builds pass, followed by live smoke tests on both hosts.

## RISKS AND MIGRATION RULES

- Preserve behavior with characterization tests before moving code; do not combine behavioral changes with structural moves silently.
- Keep coordinate spaces explicit. Never pass an unqualified width, height, or pointer position across the runtime boundary.
- Do not make GPU resources runtime-owned.
- Keep the host API phase-based so each native loop controls when polling, updating, ImGui, rendering, presenting, and cleanup happen.
- Treat hotkey precedence, transition timing, and render errors as explicit product decisions, not incidental backend behavior.
