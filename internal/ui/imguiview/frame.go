package imguiview

import "github.com/AllenDang/cimgui-go/imgui"

type Frame struct {
	Texture imgui.TextureRef
	FlipV   bool
	OnReset func()
}

type State struct {
	ImagePos        imgui.Vec2
	ImageSize       imgui.Vec2
	Hovered         bool
	Active          bool
	ControlsHovered bool
}

func Draw(frame Frame) State {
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
	if imgui.Begin("ImGui controls") {
		state.ControlsHovered = imgui.IsWindowHovered()
		imgui.TextUnformatted("mdcii rendered inside ImGui")
		if frame.OnReset != nil && imgui.ButtonV("Reset camera", imgui.NewVec2(120, 28)) {
			frame.OnReset()
		}
	}
	imgui.End()

	return state
}
