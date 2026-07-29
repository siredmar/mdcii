//go:build raylib

package raylib

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	imguiview "github.com/siredmar/mdcii-engine/internal/ui/imgui"
	"github.com/siredmar/mdcii-engine/internal/ui/shell"
)

func TestTranslateInputMapsViewportCoordinatesAndControls(t *testing.T) {
	native := nativeInput{
		mouseX: 350, mouseY: 175,
		wheelY: 1, dragX: 12, dragY: -8, dragging: true,
		primaryPressed: true, rightPressed: true,
		panLeft: true, panDown: true,
		rotateLeft: true, toggleDebug: true,
		resetCamera: true, minimapClicked: true, minimapX: 0.25, minimapY: 0.75,
		fps: 60,
	}
	native.buildKeys[0] = true
	input := translateInput(native, imguiview.State{
		ImagePos:  imgui.Vec2{X: 100, Y: 50},
		ImageSize: imgui.Vec2{X: 500, Y: 250},
		Hovered:   true,
	}, 1000, 500)

	if input.CursorX != 500 || input.CursorY != 250 {
		t.Fatalf("cursor = (%v,%v), want (500,250)", input.CursorX, input.CursorY)
	}
	if input.CursorOnUI {
		t.Fatal("hovered game viewport reported as UI")
	}
	if input.PanX != -1 || input.PanY != 1 || input.DragX != 24 || input.DragY != -16 {
		t.Fatalf("pan/drag = (%v,%v)/(%v,%v)", input.PanX, input.PanY, input.DragX, input.DragY)
	}
	if !input.PrimaryPressed || !input.SecondaryPressed || !input.RotateLeft || !input.ToggleDebug || input.FPS != 60 {
		t.Fatalf("button mapping incomplete: %+v", input)
	}
	if !input.ToggleBuildMenu || !input.SelectCategory || input.CategoryID != buildingcatalog.CategoryPublic ||
		!input.SelectBuilding || input.BuildingID != buildingcatalog.BuildingResidence {
		t.Fatalf("build mapping = %+v, want residence", input)
	}
	if !input.ResetCamera || !input.MinimapClicked || input.MinimapX != 0.25 || input.MinimapY != 0.75 {
		t.Fatalf("shell action mapping incomplete: %+v", input)
	}
}

func TestTranslateInputUsesSharedHotkeyPrecedence(t *testing.T) {
	native := nativeInput{}
	native.buildKeys[5] = true
	input := translateInput(native, imguiview.State{}, 100, 100)
	if !input.SelectBuilding || input.CategoryID != buildingcatalog.CategoryStreets || input.BuildingID != buildingcatalog.BuildingDirtRoad {
		t.Fatalf("road key mapping = %+v", input)
	}
	if !input.CursorOnUI {
		t.Fatal("non-hovered viewport should capture input as UI")
	}

	native.buildKeys[8] = true
	input = translateInput(native, imguiview.State{}, 100, 100)
	if !input.SelectBuilding || input.CategoryID != buildingcatalog.CategoryStreets || input.BuildingID != buildingcatalog.BuildingDirtRoad {
		t.Fatalf("lowest-number key should win: %+v", input)
	}
}

func TestTranslateInputCapturesShellControls(t *testing.T) {
	input := translateInput(nativeInput{}, imguiview.State{Hovered: true, ControlsHovered: true}, 100, 100)
	if !input.CursorOnUI {
		t.Fatal("shell controls did not capture pointer")
	}
}

func TestTranslateInputUsesViewportBoundsWhenHoverStateIsStale(t *testing.T) {
	viewport := imguiview.State{
		ImagePos:        imgui.Vec2{X: 100, Y: 50},
		ImageSize:       imgui.Vec2{X: 500, Y: 250},
		Hovered:         false,
		ControlsHovered: true,
	}
	input := translateInput(nativeInput{
		mouseX: 350, mouseY: 175, primaryPressed: true,
	}, viewport, 1000, 500)

	if input.CursorOnUI {
		t.Fatal("current pointer inside game viewport was captured by stale UI hover state")
	}
	if !input.PrimaryPressed {
		t.Fatal("first viewport press was lost")
	}
}

func TestTranslateInputCarriesBuildMenuActions(t *testing.T) {
	viewport := imguiview.State{
		Events: shell.Events{
			ToggleBuildMenu:  true,
			SelectCategory:   true,
			CategoryID:       buildingcatalog.CategoryMining,
			SelectBuilding:   true,
			BuildingID:       buildingcatalog.BuildingGoldMine,
			SelectDemolition: true,
		},
	}
	input := translateInput(nativeInput{}, viewport, 100, 100)
	if !input.ToggleBuildMenu || !input.SelectCategory || input.CategoryID != buildingcatalog.CategoryMining ||
		!input.SelectBuilding || input.BuildingID != buildingcatalog.BuildingGoldMine ||
		!input.SelectDemolition {
		t.Fatalf("build-menu actions = %+v", input)
	}
}

func TestShellRenderSizeUsesGameRegionAndDeviceScale(t *testing.T) {
	for _, test := range []struct {
		name                  string
		windowWidth           int
		windowHeight          int
		deviceScale           float32
		wantWidth, wantHeight int
	}{
		{name: "standard", windowWidth: 1280, windowHeight: 720, deviceScale: 1, wantWidth: 1020, wantHeight: 678},
		{name: "hidpi", windowWidth: 1280, windowHeight: 720, deviceScale: 2, wantWidth: 2040, wantHeight: 1356},
		{name: "invalid scale", windowWidth: 1280, windowHeight: 720, wantWidth: 1020, wantHeight: 678},
	} {
		t.Run(test.name, func(t *testing.T) {
			width, height := shellRenderSize(test.windowWidth, test.windowHeight, test.deviceScale)
			if width != test.wantWidth || height != test.wantHeight {
				t.Fatalf("shell render size = %dx%d, want %dx%d", width, height, test.wantWidth, test.wantHeight)
			}
		})
	}
}
