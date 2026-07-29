package app

import (
	"testing"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
)

func TestTranslateInputMapsViewportCoordinatesAndControls(t *testing.T) {
	host := HostInput{
		PointerX: 350, PointerY: 175,
		WheelY: 2, DragX: 12, DragY: -8, Dragging: true,
		PrimaryPressed: true, SecondaryPressed: true,
		PanLeft: true, PanDown: true,
		RotateLeft: true, RotateRight: true,
		Cancel: true, SelectRoad: true, SelectDelete: true,
		ToggleResources: true, ToggleDebug: true,
		FPS: 60,
	}
	shell := ShellInput{
		ResetCamera: true, MinimapClicked: true, MinimapX: 0.25, MinimapY: 0.75,
		ToggleBuildMenu: true,
		SelectCategory:  true, CategoryID: buildingcatalog.CategoryAgriculture,
		SelectBuilding: true, BuildingID: buildingcatalog.BuildingForester,
		SelectDemolition: true,
	}
	input := TranslateInput(InputFrame{
		Host: host, Shell: shell,
		Viewport: ViewportState{X: 100, Y: 50, Width: 500, Height: 250},
		Render:   RenderMetrics{Width: 1000, Height: 500},
	})

	if input.CursorX != 500 || input.CursorY != 250 {
		t.Fatalf("cursor = (%v,%v), want (500,250)", input.CursorX, input.CursorY)
	}
	if input.CursorOnUI {
		t.Fatal("point inside game viewport reported as UI")
	}
	if input.WheelY != 2 || input.PanX != -1 || input.PanY != 1 || input.DragX != 24 || input.DragY != -16 {
		t.Fatalf("wheel/pan/drag mapping incomplete: %+v", input)
	}
	if !input.PrimaryPressed || !input.SecondaryPressed || !input.RotateLeft || !input.RotateRight ||
		!input.Cancel || !input.SelectRoad || !input.SelectDelete || !input.ToggleResources || !input.ToggleDebug || input.FPS != 60 {
		t.Fatalf("host control mapping incomplete: %+v", input)
	}
	if !input.ResetCamera || !input.MinimapClicked || input.MinimapX != 0.25 || input.MinimapY != 0.75 {
		t.Fatalf("shell action mapping incomplete: %+v", input)
	}
	if !input.ToggleBuildMenu || !input.SelectCategory || input.CategoryID != buildingcatalog.CategoryAgriculture ||
		!input.SelectBuilding || input.BuildingID != buildingcatalog.BuildingForester || !input.SelectDemolition {
		t.Fatalf("build-menu action mapping incomplete: %+v", input)
	}
}

func TestTranslateInputPointerCapture(t *testing.T) {
	tests := []struct {
		name     string
		host     HostInput
		viewport ViewportState
		wantUI   bool
	}{
		{
			name:     "outside image",
			host:     HostInput{PointerX: 9, PointerY: 20},
			viewport: ViewportState{X: 10, Y: 20, Width: 30, Height: 40},
			wantUI:   true,
		},
		{
			name:     "inclusive lower bound",
			host:     HostInput{PointerX: 10, PointerY: 20},
			viewport: ViewportState{X: 10, Y: 20, Width: 30, Height: 40},
		},
		{
			name:     "inclusive upper bound",
			host:     HostInput{PointerX: 40, PointerY: 60},
			viewport: ViewportState{X: 10, Y: 20, Width: 30, Height: 40},
		},
		{
			name:     "backend-neutral UI capture",
			host:     HostInput{PointerX: 20, PointerY: 30},
			viewport: ViewportState{X: 10, Y: 20, Width: 30, Height: 40, AdditionalPointerCapture: true},
			wantUI:   true,
		},
		{
			name:     "hover fallback",
			viewport: ViewportState{Hovered: true},
		},
		{
			name:     "controls override hover fallback",
			viewport: ViewportState{Hovered: true, ControlsHovered: true},
			wantUI:   true,
		},
		{
			name:     "no hover fallback",
			viewport: ViewportState{},
			wantUI:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := TranslateInput(InputFrame{Host: test.host, Viewport: test.viewport})
			if input.CursorOnUI != test.wantUI {
				t.Fatalf("CursorOnUI = %t, want %t", input.CursorOnUI, test.wantUI)
			}
		})
	}
}

func TestTranslateInputWithoutViewportKeepsWindowCoordinates(t *testing.T) {
	input := TranslateInput(InputFrame{
		Host:     HostInput{PointerX: 17, PointerY: 23, DragX: 5, DragY: -3, Dragging: true},
		Viewport: ViewportState{Hovered: true},
		Render:   RenderMetrics{Width: 1000, Height: 500},
	})
	if input.CursorX != 17 || input.CursorY != 23 || input.DragX != 5 || input.DragY != -3 {
		t.Fatalf("unmapped input = %+v", input)
	}
}

func TestTranslateInputIgnoresDragDeltaUnlessDragging(t *testing.T) {
	input := TranslateInput(InputFrame{
		Host:     HostInput{DragX: 12, DragY: -8},
		Viewport: ViewportState{Width: 100, Height: 100, Hovered: true},
		Render:   RenderMetrics{Width: 200, Height: 200},
	})
	if input.DragX != 0 || input.DragY != 0 {
		t.Fatalf("idle drag = (%v,%v), want zero", input.DragX, input.DragY)
	}
}

func TestTranslateInputAppliesSharedDragPolicy(t *testing.T) {
	frame := InputFrame{
		Host:     HostInput{DragX: 12, DragY: -8, SecondaryDrag: true},
		Viewport: ViewportState{Width: 100, Height: 50},
		Render:   RenderMetrics{Width: 200, Height: 100},
	}
	if input := TranslateInput(frame); input.DragX != 0 || input.DragY != 0 {
		t.Fatalf("blocked right drag = (%v,%v)", input.DragX, input.DragY)
	}
	frame.CanRightDrag = true
	if input := TranslateInput(frame); input.DragX != 24 || input.DragY != -16 {
		t.Fatalf("allowed right drag = (%v,%v)", input.DragX, input.DragY)
	}
	frame.Host.SecondaryDrag = false
	frame.Host.MiddleDrag = true
	frame.CanRightDrag = false
	if input := TranslateInput(frame); input.DragX != 24 || input.DragY != -16 {
		t.Fatalf("middle drag = (%v,%v)", input.DragX, input.DragY)
	}
}

func TestTranslateInputOpposingPanDirectionsCancel(t *testing.T) {
	input := TranslateInput(InputFrame{Host: HostInput{
		PanLeft: true, PanRight: true, PanUp: true, PanDown: true,
	}})
	if input.PanX != 0 || input.PanY != 0 {
		t.Fatalf("pan = (%v,%v), want zero", input.PanX, input.PanY)
	}
}

func TestTranslateInputBuildHotkeys(t *testing.T) {
	want := []struct {
		category buildingcatalog.CategoryID
		building buildingcatalog.BuildingID
	}{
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
	for index, expected := range want {
		t.Run(string(rune('1'+index)), func(t *testing.T) {
			var keys [BuildHotkeyCount]bool
			keys[index] = true
			input := TranslateInput(InputFrame{Host: HostInput{BuildKeys: keys}})
			if !input.ToggleBuildMenu || !input.SelectCategory || input.CategoryID != expected.category ||
				!input.SelectBuilding || input.BuildingID != expected.building {
				t.Fatalf("hotkey %d = %+v", index+1, input)
			}
		})
	}
}

func TestTranslateInputBuildHotkeyDoesNotToggleActiveMenu(t *testing.T) {
	var keys [BuildHotkeyCount]bool
	keys[0] = true
	input := TranslateInput(InputFrame{Host: HostInput{BuildKeys: keys}, BuildMenuActive: true})
	if input.ToggleBuildMenu {
		t.Fatal("active build menu was toggled")
	}
	if !input.SelectBuilding || input.BuildingID != buildingcatalog.BuildingResidence {
		t.Fatalf("hotkey selection lost: %+v", input)
	}
}

func TestTranslateInputLowestBuildHotkeyWins(t *testing.T) {
	var keys [BuildHotkeyCount]bool
	keys[8] = true
	keys[5] = true
	keys[0] = true
	input := TranslateInput(InputFrame{Host: HostInput{BuildKeys: keys}})
	if input.CategoryID != buildingcatalog.CategoryPublic || input.BuildingID != buildingcatalog.BuildingResidence {
		t.Fatalf("simultaneous hotkeys selected (%q,%q), want key 1", input.CategoryID, input.BuildingID)
	}
}

func TestTranslateInputHotkeyOverridesShellSelection(t *testing.T) {
	var keys [BuildHotkeyCount]bool
	keys[1] = true
	input := TranslateInput(InputFrame{
		Host: HostInput{BuildKeys: keys},
		Shell: ShellInput{
			SelectCategory: true, CategoryID: buildingcatalog.CategoryHarbor,
			SelectBuilding: true, BuildingID: buildingcatalog.BuildingFisherHut,
		},
	})
	if input.CategoryID != buildingcatalog.CategoryAgriculture || input.BuildingID != buildingcatalog.BuildingForester {
		t.Fatalf("selection = (%q,%q), want key 2", input.CategoryID, input.BuildingID)
	}
}
