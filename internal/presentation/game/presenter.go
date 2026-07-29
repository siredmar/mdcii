package game

import (
	"fmt"
	"strings"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/presentation/game/shell"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/layout"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/resources"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

var (
	GameImageRef    = draw.ImageRef{Collection: "game/runtime", Frame: 0}
	MinimapImageRef = draw.ImageRef{Collection: "game/runtime", Frame: 1}
)

const (
	viewportID     core.ID = "game/viewport"
	minimapID      core.ID = "game/minimap"
	resetCameraID  core.ID = "game/reset-camera"
	toggleBuildID  core.ID = "game/toggle-build"
	categoryPrefix         = "game/build/category/"
	buildingPrefix         = "game/build/building/"
	demolitionID   core.ID = "game/build/demolition"
)

type UIFrame struct {
	Viewport  core.Size
	Model     shell.Model
	FlipGameY bool
}

type UIState struct {
	Draw           draw.List
	Viewport       draw.Viewport
	GameBounds     core.Rect
	MinimapBounds  core.Rect
	CapturePointer bool
	CaptureKeys    bool
	Events         shell.Events
}

func (state UIState) ViewportContainsPoint(x, y float64) bool {
	return state.GameBounds.Contains(core.Point{X: x, Y: y})
}

type Presenter struct {
	runtime widget.Runtime
}

func (presenter *Presenter) Frame(input core.InputFrame, frame UIFrame) (UIState, error) {
	viewport := frame.Viewport
	if viewport.W <= 0 {
		viewport.W = input.Viewport.W
	}
	if viewport.H <= 0 {
		viewport.H = input.Viewport.H
	}
	viewport.W = max(1, viewport.W)
	viewport.H = max(1, viewport.H)
	input.Viewport = viewport

	root, gameBounds, minimapBounds := buildWidgetTree(frame.Model, viewport, frame.FlipGameY)
	result, err := presenter.runtime.Frame(root, input)
	if err != nil {
		return UIState{}, fmt.Errorf("render game UI: %w", err)
	}
	return UIState{
		Draw:           result.Draw,
		Viewport:       draw.Viewport{Size: viewport, Scale: shellScale(frame.Model)},
		GameBounds:     gameBounds,
		MinimapBounds:  minimapBounds,
		CapturePointer: result.CapturePointer,
		CaptureKeys:    result.CaptureKeys,
		Events:         eventsFromOutputs(result.Outputs),
	}, nil
}

func buildWidgetTree(model shell.Model, viewport core.Size, flipGameY bool) (widget.Widget, core.Rect, core.Rect) {
	rootBounds := core.Rect{W: viewport.W, H: viewport.H}
	gameSprite := theme.Sprite{Ref: GameImageRef, FlipY: flipGameY}
	if !model.Enabled {
		game := controls.NewSurface(viewportID, rootBounds, gameSprite)
		game.Base.Hit = false
		reset := actionButton(resetCameraID, core.Rect{X: 16, Y: 16, W: 120, H: 28}, resetLabel(model), false, false, shellScale(model))
		return layout.NewCanvas("game/root", rootBounds, game, reset), rootBounds, core.Rect{}
	}

	shellLayout := CalculateShellLayout(viewport.W, viewport.H, shellScale(model))
	game := controls.NewSurface(viewportID, shellLayout.Game, gameSprite)
	game.Base.Hit = false
	children := []widget.Widget{
		game,
		panel("game/sidebar", shellLayout.Sidebar, sidebarColor),
		panel("game/statusbar", shellLayout.Statusbar, statusColor),
	}
	children = append(children, shellWidgets(model, shellLayout)...)
	return layout.NewCanvas("game/root", rootBounds, children...), shellLayout.Game, shellLayout.Map
}

func shellWidgets(model shell.Model, shellLayout ShellLayout) []widget.Widget {
	scale := shellLayout.Scale
	padding := shellPadding * scale
	text := textStyle(scale)
	children := []widget.Widget{
		label("game/main-title", core.Rect{X: shellLayout.Sidebar.X + padding, Y: 14 * scale, W: shellLayout.Sidebar.W - 2*padding, H: 24 * scale}, model.Texts.Menus.Main.Text, text),
	}
	if model.HasMinimap {
		output := core.Output{Kind: core.ValueChanged, Source: minimapID}
		minimap := controls.NewSurface(minimapID, shellLayout.Map, theme.Layer{
			theme.Sprite{Ref: MinimapImageRef},
			theme.Border{Color: borderColor, Width: max(1, scale)},
		})
		minimap.Action = &output
		minimap.Normalize = true
		children = append(children, minimap)
	} else {
		children = append(children, panel("game/minimap-placeholder", shellLayout.Map, mapPlaceholderColor))
	}

	buttonGap := 6 * scale
	buttonHeight := 30 * scale
	buttonWidth := (shellLayout.Sidebar.W - 2*padding - buttonGap) / 2
	buttonTop := shellLayout.Map.Y + shellLayout.Map.H + 14*scale
	actions := []struct {
		key string
		id  core.ID
	}{
		{"build", toggleBuildID},
		{"trade", "game/trade"},
		{"fleet", "game/fleet"},
		{"people", "game/people"},
		{"ledger", "game/ledger"},
		{"options", "game/options"},
	}
	for index, action := range actions {
		column := float64(index % 2)
		row := float64(index / 2)
		bounds := core.Rect{
			X: shellLayout.Sidebar.X + padding + column*(buttonWidth+buttonGap),
			Y: buttonTop + row*(buttonHeight+buttonGap),
			W: buttonWidth,
			H: buttonHeight,
		}
		entry := model.Texts.Menus.Main.Actions[action.key]
		children = append(children, actionButton(action.id, bounds, entry.Text, action.id == toggleBuildID && model.BuildMenuActive, false, scale))
	}
	resetBounds := core.Rect{
		X: shellLayout.Sidebar.X + padding,
		Y: buttonTop + 3*(buttonHeight+buttonGap) + 4*scale,
		W: shellLayout.Sidebar.W - 2*padding,
		H: buttonHeight,
	}
	children = append(children, actionButton(resetCameraID, resetBounds, resetLabel(model), false, false, scale))
	if model.BuildMenuActive {
		children = append(children, buildMenuWidgets(shellLayout, model)...)
	}
	children = append(children, label("game/status-text", core.Rect{
		X: shellLayout.Statusbar.X + padding,
		Y: shellLayout.Statusbar.Y + 12*scale,
		W: shellLayout.Statusbar.W - 2*padding,
		H: shellLayout.Statusbar.H,
	}, model.Status(), text))
	return children
}

func buildMenuWidgets(shellLayout ShellLayout, model shell.Model) []widget.Widget {
	menuLayout := calculateBuildMenuLayout(shellLayout, model.BuildMenu)
	children := make([]widget.Widget, 0, 12+len(menuLayout.Buildings))
	for index, cell := range model.BuildMenu.CategoryGrid {
		id := demolitionID
		if !cell.Demolish {
			id = core.ID(categoryPrefix + string(cell.Category))
		}
		children = append(children, actionButton(id, menuLayout.Categories[index], cell.Label, cell.Selected, false, shellLayout.Scale))
	}
	if model.BuildMenu.Palette == nil || menuLayout.Palette.Empty() {
		return children
	}
	children = append(children,
		panel("game/build/palette", menuLayout.Palette, paletteColor),
		label("game/build/title", menuLayout.Title, model.BuildMenu.Palette.Title, textStyle(shellLayout.Scale)),
	)
	for index, cell := range model.BuildMenu.Palette.Cells {
		id := core.ID(buildingPrefix + string(cell.Building.ID))
		children = append(children, actionButton(id, menuLayout.Buildings[index], cell.Label, cell.Selected, !cell.Buildable, shellLayout.Scale))
	}
	return children
}

func actionButton(id core.ID, bounds core.Rect, text string, selected, disabled bool, scale float64) *controls.Button {
	output := core.Output{Kind: core.Activate, Source: id}
	button := controls.NewButton(id, bounds, buttonSkin(selected), controls.Action{Output: &output})
	button.Label = text
	button.Text = textStyle(scale)
	button.Text.Inset = core.Point{X: 6 * scale, Y: max(4*scale, (bounds.H-13*scale)/2)}
	button.Base.Disabled = disabled
	return button
}

func label(id core.ID, bounds core.Rect, value string, style controls.TextStyle) *controls.Text {
	return &controls.Text{Base: widget.Base{WidgetID: id, Rect: bounds}, Value: value, Style: style}
}

func panel(id core.ID, bounds core.Rect, color draw.Color) *controls.Panel {
	result := controls.NewPanel(id, bounds)
	result.Background = theme.Solid{Color: color}
	return result
}

func buttonSkin(selected bool) theme.Skin {
	normal := buttonColor
	if selected {
		normal = activeColor
	}
	return theme.Skin{States: map[core.VisualState]theme.Drawable{
		0:             theme.Solid{Color: normal},
		core.Hovered:  theme.Solid{Color: hoverColor},
		core.Pressed:  theme.Solid{Color: activeColor},
		core.Disabled: theme.Solid{Color: disabledColor},
	}}
}

func textStyle(scale float64) controls.TextStyle {
	if scale <= 0 {
		scale = 1
	}
	return controls.TextStyle{Font: resources.DefaultFont, Size: int32(max(9, 13*scale)), Color: draw.White}
}

func resetLabel(model shell.Model) string {
	return model.Texts.Common.Actions["reset_camera"].Text
}

func shellScale(model shell.Model) float64 {
	if model.Scale <= 0 {
		return 1
	}
	return float64(model.Scale)
}

func eventsFromOutputs(outputs []core.Output) shell.Events {
	var events shell.Events
	for _, output := range outputs {
		source := string(output.Source)
		switch {
		case output.Source == resetCameraID:
			events.ResetCamera = true
		case output.Source == toggleBuildID:
			events.ToggleBuildMenu = true
		case output.Source == minimapID && output.Value.Kind == core.PointValue:
			events.MinimapClicked = true
			events.MinimapX = float32(output.Value.Point.X)
			events.MinimapY = float32(output.Value.Point.Y)
		case output.Source == demolitionID:
			events.SelectDemolition = true
		case strings.HasPrefix(source, categoryPrefix):
			events.SelectCategory = true
			events.CategoryID = buildingcatalog.CategoryID(strings.TrimPrefix(source, categoryPrefix))
		case strings.HasPrefix(source, buildingPrefix):
			events.SelectBuilding = true
			events.BuildingID = buildingcatalog.BuildingID(strings.TrimPrefix(source, buildingPrefix))
		}
	}
	return events
}

var (
	sidebarColor        = draw.Color{R: 46, G: 41, B: 31, A: 255}
	statusColor         = draw.Color{R: 31, G: 26, B: 18, A: 255}
	mapPlaceholderColor = draw.Color{R: 19, G: 24, B: 28, A: 255}
	paletteColor        = draw.Color{R: 39, G: 34, B: 25, A: 255}
	buttonColor         = draw.Color{R: 77, G: 66, B: 46, A: 255}
	hoverColor          = draw.Color{R: 107, G: 87, B: 51, A: 255}
	activeColor         = draw.Color{R: 143, G: 107, B: 54, A: 255}
	disabledColor       = draw.Color{R: 55, G: 52, B: 47, A: 255}
	borderColor         = draw.Color{R: 194, G: 156, B: 79, A: 255}
)
