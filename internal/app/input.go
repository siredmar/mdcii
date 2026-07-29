package app

import (
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/presentation/game/shell"
)

const BuildHotkeyCount = 9

// HostInput is a backend-independent snapshot of native controls. Coordinates
// and drag deltas use window pixels; TranslateInput maps them to render pixels.
type HostInput struct {
	PointerX, PointerY float64
	WheelY             float64
	DragX, DragY       float64
	Dragging           bool
	MiddleDrag         bool
	SecondaryDrag      bool
	PrimaryPressed     bool
	SecondaryPressed   bool
	PanLeft            bool
	PanRight           bool
	PanUp              bool
	PanDown            bool
	RotateLeft         bool
	RotateRight        bool
	Cancel             bool
	SelectRoad         bool
	SelectDelete       bool
	ToggleResources    bool
	ToggleDebug        bool
	BuildKeys          [BuildHotkeyCount]bool
	FPS                int
}

// ShellInput contains one-frame actions produced by renderer-neutral UI.
type ShellInput = shell.Events

// ViewportState describes the game image in window coordinates. Hovered and
// ControlsHovered are used only until the image has a non-zero size.
type ViewportState struct {
	X, Y                     float64
	Width, Height            float64
	Hovered                  bool
	ControlsHovered          bool
	AdditionalPointerCapture bool
}

// ContainsPoint reports whether a window-coordinate point belongs to the game
// image. Bounds are inclusive to match the existing backend behavior.
func (v ViewportState) ContainsPoint(x, y float64) bool {
	if v.Width <= 0 || v.Height <= 0 {
		return v.Hovered && !v.ControlsHovered
	}
	return x >= v.X && x <= v.X+v.Width && y >= v.Y && y <= v.Y+v.Height
}

// RenderMetrics names the render-target dimensions independently from window
// and viewport dimensions.
type RenderMetrics struct {
	Width  int
	Height int
}

// InputFrame contains everything needed to translate one input snapshot.
type InputFrame struct {
	Host            HostInput
	Shell           ShellInput
	Viewport        ViewportState
	Render          RenderMetrics
	BuildMenuActive bool
	CanRightDrag    bool
}

// TranslateInput converts backend-independent host and shell input into the
// semantic input consumed by App. It has no renderer state or side effects.
func TranslateInput(frame InputFrame) Input {
	host := frame.Host
	viewport := frame.Viewport
	cursorX, cursorY := mapViewportPoint(host.PointerX, host.PointerY, viewport, frame.Render)

	input := Input{
		CursorX:          cursorX,
		CursorY:          cursorY,
		CursorOnUI:       viewport.AdditionalPointerCapture || !viewport.ContainsPoint(host.PointerX, host.PointerY),
		WheelY:           host.WheelY,
		PrimaryPressed:   host.PrimaryPressed,
		SecondaryPressed: host.SecondaryPressed,
		RotateLeft:       host.RotateLeft,
		RotateRight:      host.RotateRight,
		Cancel:           host.Cancel,
		SelectRoad:       host.SelectRoad,
		SelectDelete:     host.SelectDelete,
		ToggleResources:  host.ToggleResources,
		ToggleDebug:      host.ToggleDebug,
		ResetCamera:      frame.Shell.ResetCamera,
		MinimapClicked:   frame.Shell.MinimapClicked,
		MinimapX:         frame.Shell.MinimapX,
		MinimapY:         frame.Shell.MinimapY,
		ToggleBuildMenu:  frame.Shell.ToggleBuildMenu,
		SelectCategory:   frame.Shell.SelectCategory,
		CategoryID:       frame.Shell.CategoryID,
		SelectBuilding:   frame.Shell.SelectBuilding,
		BuildingID:       frame.Shell.BuildingID,
		SelectDemolition: frame.Shell.SelectDemolition,
		FPS:              host.FPS,
	}
	if host.PanLeft {
		input.PanX--
	}
	if host.PanRight {
		input.PanX++
	}
	if host.PanUp {
		input.PanY--
	}
	if host.PanDown {
		input.PanY++
	}
	if host.Dragging || host.MiddleDrag || host.SecondaryDrag && frame.CanRightDrag {
		input.DragX, input.DragY = mapViewportDelta(host.DragX, host.DragY, viewport, frame.Render)
	}

	if hotkey, ok := firstBuildHotkey(host.BuildKeys); ok {
		if !frame.BuildMenuActive {
			input.ToggleBuildMenu = true
		}
		input.SelectCategory = true
		input.CategoryID = hotkey.category
		input.SelectBuilding = true
		input.BuildingID = hotkey.building
	}
	return input
}

func mapViewportPoint(x, y float64, viewport ViewportState, render RenderMetrics) (float64, float64) {
	if viewport.Width <= 0 || viewport.Height <= 0 {
		return x, y
	}
	return (x - viewport.X) * float64(render.Width) / viewport.Width,
		(y - viewport.Y) * float64(render.Height) / viewport.Height
}

func mapViewportDelta(x, y float64, viewport ViewportState, render RenderMetrics) (float64, float64) {
	if viewport.Width <= 0 || viewport.Height <= 0 {
		return x, y
	}
	return x * float64(render.Width) / viewport.Width,
		y * float64(render.Height) / viewport.Height
}

type buildHotkey struct {
	category buildingcatalog.CategoryID
	building buildingcatalog.BuildingID
}

var buildHotkeys = [BuildHotkeyCount]buildHotkey{
	{buildingcatalog.CategoryPublic, buildingcatalog.BuildingResidence},
	{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingForester},
	{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainFarm},
	{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingGrainField},
	{buildingcatalog.CategoryAgriculture, buildingcatalog.BuildingTreeField},
	{buildingcatalog.CategoryStreets, buildingcatalog.BuildingDirtRoad},
	{buildingcatalog.CategoryHarbor, buildingcatalog.BuildingWarehouse},
	{buildingcatalog.CategoryPublic, buildingcatalog.BuildingMarketplace},
	{buildingcatalog.CategoryHarbor, buildingcatalog.BuildingFisherHut},
}

func firstBuildHotkey(pressed [BuildHotkeyCount]bool) (buildHotkey, bool) {
	for index, isPressed := range pressed {
		if isPressed {
			return buildHotkeys[index], true
		}
	}
	return buildHotkey{}, false
}
