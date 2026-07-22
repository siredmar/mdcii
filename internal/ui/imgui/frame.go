package imgui

import (
	"github.com/AllenDang/cimgui-go/imgui"

	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/localization"
	"github.com/siredmar/mdcii-engine/internal/ui/buildmenu"
)

type Frame struct {
	Texture         imgui.TextureRef
	MinimapTexture  imgui.TextureRef
	HasMinimap      bool
	FlipV           bool
	Shell           bool
	Scale           float32
	StatusText      string
	Texts           localization.Catalog
	BuildMenuActive bool
	BuildMenu       buildmenu.View
	OnReset         func()
}

type State struct {
	ImagePos         imgui.Vec2
	ImageSize        imgui.Vec2
	Hovered          bool
	Active           bool
	ControlsHovered  bool
	MinimapClicked   bool
	MinimapX         float32
	MinimapY         float32
	ToggleBuildMenu  bool
	SelectCategory   bool
	CategoryID       buildingcatalog.CategoryID
	SelectBuilding   bool
	BuildingID       buildingcatalog.BuildingID
	SelectDemolition bool
}

// ViewportContainsPoint uses the rendered game-image bounds instead of ImGui
// hover state, which may still describe the previous frame in some backends.
func (s State) ViewportContainsPoint(x, y float64) bool {
	if s.ImageSize.X <= 0 || s.ImageSize.Y <= 0 {
		return s.Hovered && !s.ControlsHovered
	}
	left, top := float64(s.ImagePos.X), float64(s.ImagePos.Y)
	right := left + float64(s.ImageSize.X)
	bottom := top + float64(s.ImageSize.Y)
	return x >= left && x <= right && y >= top && y <= bottom
}

func Draw(frame Frame) State {
	if frame.Shell {
		return drawShell(frame)
	}
	return drawFullscreen(frame)
}

func drawFullscreen(frame Frame) State {
	viewport := imgui.MainViewport()
	imgui.SetNextWindowPosV(viewport.WorkPos(), imgui.CondAlways, imgui.NewVec2(0, 0))
	imgui.SetNextWindowSizeV(viewport.WorkSize(), imgui.CondAlways)

	rootFlags := imgui.WindowFlagsNoDecoration |
		imgui.WindowFlagsNoMove |
		imgui.WindowFlagsNoResize |
		imgui.WindowFlagsNoSavedSettings |
		imgui.WindowFlagsNoBringToFrontOnFocus |
		imgui.WindowFlagsNoNavFocus |
		imgui.WindowFlagsNoBackground

	state := State{}
	if imgui.BeginV("mdcii##root", nil, rootFlags) {
		state.ImagePos = imgui.CursorScreenPos()
		state.ImageSize = imgui.ContentRegionAvail()
		uv0 := imgui.NewVec2(0, 0)
		uv1 := imgui.NewVec2(1, 1)
		if frame.FlipV {
			uv0.Y = 1
			uv1.Y = 0
		}
		transparent := imgui.NewVec4(0, 0, 0, 0)
		imgui.PushStyleColorVec4(imgui.ColButton, transparent)
		imgui.PushStyleColorVec4(imgui.ColButtonHovered, transparent)
		imgui.PushStyleColorVec4(imgui.ColButtonActive, transparent)
		imgui.ImageButtonV(
			"game-viewport",
			frame.Texture,
			state.ImageSize,
			uv0,
			uv1,
			transparent,
			imgui.NewVec4(1, 1, 1, 1),
		)
		imgui.PopStyleColorV(3)
		state.Hovered = imgui.IsItemHovered()
		state.Active = imgui.IsItemActive()
	}
	imgui.End()

	imgui.SetNextWindowPosV(
		imgui.NewVec2(viewport.WorkPos().X+16, viewport.WorkPos().Y+16),
		imgui.CondAlways,
		imgui.NewVec2(0, 0),
	)
	if imgui.Begin(frame.Texts.Menus.Main.Text + "##controls") {
		state.ControlsHovered = imgui.IsWindowHovered()
		reset := frame.Texts.Common.Actions["reset_camera"]
		if frame.OnReset != nil && imgui.ButtonV(reset.Text+"##reset", imgui.NewVec2(120, 28)) {
			frame.OnReset()
		}
	}
	imgui.End()

	return state
}

func drawShell(frame Frame) State {
	viewport := imgui.MainViewport()
	layout := CalculateShellLayout(viewport.WorkSize().X, viewport.WorkSize().Y, frame.Scale)
	imgui.SetNextWindowPosV(viewport.WorkPos(), imgui.CondAlways, imgui.NewVec2(0, 0))
	imgui.SetNextWindowSizeV(viewport.WorkSize(), imgui.CondAlways)
	imgui.PushStyleVarVec2(imgui.StyleVarWindowPadding, imgui.NewVec2(0, 0))
	imgui.PushStyleVarVec2(imgui.StyleVarItemSpacing, imgui.NewVec2(0, 0))

	flags := imgui.WindowFlagsNoDecoration |
		imgui.WindowFlagsNoMove |
		imgui.WindowFlagsNoResize |
		imgui.WindowFlagsNoSavedSettings |
		imgui.WindowFlagsNoBringToFrontOnFocus |
		imgui.WindowFlagsNoNavFocus |
		imgui.WindowFlagsNoScrollbar |
		imgui.WindowFlagsNoScrollWithMouse |
		imgui.WindowFlagsNoBackground

	state := State{}
	if imgui.BeginV("mdcii##shell", nil, flags) {
		origin := viewport.WorkPos()
		drawList := imgui.WindowDrawList()
		drawList.AddRectFilled(
			imgui.NewVec2(origin.X+layout.Sidebar.X, origin.Y+layout.Sidebar.Y),
			imgui.NewVec2(origin.X+layout.Sidebar.X+layout.Sidebar.Width, origin.Y+layout.Sidebar.Y+layout.Sidebar.Height),
			imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.18, 0.16, 0.12, 1)),
		)
		drawList.AddRectFilled(
			imgui.NewVec2(origin.X+layout.Statusbar.X, origin.Y+layout.Statusbar.Y),
			imgui.NewVec2(origin.X+layout.Statusbar.X+layout.Statusbar.Width, origin.Y+layout.Statusbar.Y+layout.Statusbar.Height),
			imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.12, 0.10, 0.07, 1)),
		)
		imgui.SetCursorPos(imgui.NewVec2(layout.Game.X, layout.Game.Y))
		state.ImagePos = imgui.CursorScreenPos()
		state.ImageSize = imgui.NewVec2(layout.Game.Width, layout.Game.Height)
		uv0 := imgui.NewVec2(0, 0)
		uv1 := imgui.NewVec2(1, 1)
		if frame.FlipV {
			uv0.Y = 1
			uv1.Y = 0
		}
		imgui.ImageV(frame.Texture, state.ImageSize, uv0, uv1)
		state.Hovered = imgui.IsItemHovered()
		state.Active = imgui.IsItemActive()
		drawList.AddRectV(
			imgui.NewVec2(origin.X+layout.Game.X, origin.Y+layout.Game.Y),
			imgui.NewVec2(origin.X+layout.Game.X+layout.Game.Width, origin.Y+layout.Game.Y+layout.Game.Height),
			imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.62, 0.48, 0.23, 1)),
			0,
			0,
			1*layout.Scale,
		)

		padding := shellPadding * layout.Scale
		imgui.SetCursorPos(imgui.NewVec2(layout.Sidebar.X+padding, 14*layout.Scale))
		imgui.TextUnformatted(frame.Texts.Menus.Main.Text)
		imgui.SetCursorPos(imgui.NewVec2(layout.Map.X, layout.Map.Y))
		if frame.HasMinimap {
			imgui.ImageV(frame.MinimapTexture, imgui.NewVec2(layout.Map.Width, layout.Map.Height), imgui.NewVec2(0, 0), imgui.NewVec2(1, 1))
		} else {
			imgui.Dummy(imgui.NewVec2(layout.Map.Width, layout.Map.Height))
		}
		if frame.HasMinimap && imgui.IsItemClicked() {
			mouse := imgui.MousePos()
			state.MinimapClicked = true
			state.MinimapX, state.MinimapY = normalizedRectPoint(
				layout.Map,
				mouse.X-origin.X,
				mouse.Y-origin.Y,
			)
		}
		drawList.AddRectV(
			imgui.NewVec2(origin.X+layout.Map.X, origin.Y+layout.Map.Y),
			imgui.NewVec2(origin.X+layout.Map.X+layout.Map.Width, origin.Y+layout.Map.Y+layout.Map.Height),
			imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.76, 0.61, 0.31, 1)),
			0,
			0,
			2*layout.Scale,
		)

		buttonGap := 8 * layout.Scale
		buttonWidth := (layout.Sidebar.Width - 2*padding - buttonGap) / 2
		buttonHeight := 38 * layout.Scale
		buttonTop := layout.Map.Y + layout.Map.Height + 18*layout.Scale
		imgui.PushStyleColorVec4(imgui.ColButton, imgui.NewVec4(0.30, 0.26, 0.18, 1))
		imgui.PushStyleColorVec4(imgui.ColButtonHovered, imgui.NewVec4(0.42, 0.34, 0.20, 1))
		imgui.PushStyleColorVec4(imgui.ColButtonActive, imgui.NewVec4(0.56, 0.42, 0.21, 1))
		mainActions := []localization.Entry{
			frame.Texts.Menus.Main.Actions["build"],
			frame.Texts.Menus.Main.Actions["trade"],
			frame.Texts.Menus.Main.Actions["fleet"],
			frame.Texts.Menus.Main.Actions["people"],
			frame.Texts.Menus.Main.Actions["ledger"],
			frame.Texts.Menus.Main.Actions["options"],
		}
		for index, action := range mainActions {
			column := float32(index % 2)
			row := float32(index / 2)
			imgui.SetCursorPos(imgui.NewVec2(
				layout.Sidebar.X+padding+column*(buttonWidth+buttonGap),
				buttonTop+row*(buttonHeight+buttonGap),
			))
			if index == 0 && frame.BuildMenuActive {
				imgui.PushStyleColorVec4(imgui.ColButton, imgui.NewVec4(0.56, 0.42, 0.21, 1))
			}
			clicked := imgui.ButtonV(action.Text+"##main-"+action.Kind, imgui.NewVec2(buttonWidth, buttonHeight))
			if index == 0 && frame.BuildMenuActive {
				imgui.PopStyleColor()
			}
			if index == 0 && clicked {
				state.ToggleBuildMenu = true
			}
		}
		imgui.SetCursorPos(imgui.NewVec2(layout.Sidebar.X+padding, buttonTop+3*(buttonHeight+buttonGap)+4*layout.Scale))
		reset := frame.Texts.Common.Actions["reset_camera"]
		if imgui.ButtonV(reset.Text+"##reset", imgui.NewVec2(layout.Sidebar.Width-2*padding, buttonHeight)) && frame.OnReset != nil {
			frame.OnReset()
		}
		imgui.PopStyleColorV(3)
		if frame.BuildMenuActive {
			drawBuildMenu(layout, frame.BuildMenu, &state, drawList)
		}

		statusText := frame.StatusText
		if statusText == "" {
			statusText = frame.Texts.Status.Ready.Text
		}
		textSize := imgui.CalcTextSize(statusText)
		imgui.SetCursorPos(imgui.NewVec2(
			14*layout.Scale,
			layout.Statusbar.Y+(layout.Statusbar.Height-textSize.Y)/2,
		))
		imgui.TextUnformatted(statusText)
		state.ControlsHovered = !state.Hovered && imgui.IsWindowHovered()
	}
	imgui.End()
	imgui.PopStyleVarV(2)
	return state
}
