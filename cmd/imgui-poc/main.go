package main

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"
)

type demoState struct {
	clicks      int
	showDetails bool
	progress    int32
	name        string
	choice      int
	choices     []string
}

func drawDemo(state *demoState) {
	imgui.SetNextWindowSizeV(imgui.NewVec2(430, 390), imgui.CondOnce)
	if !imgui.Begin("ImGui POC") {
		imgui.End()
		return
	}

	imgui.TextUnformatted("The same widgets run on Ebiten and raylib.")
	imgui.Separator()

	if imgui.ButtonV("Click me", imgui.NewVec2(110, 32)) {
		state.clicks++
	}
	imgui.SameLine()
	imgui.Text(fmt.Sprintf("Clicks: %d", state.clicks))

	imgui.Checkbox("Show details", &state.showDetails)
	imgui.SliderInt("Progress", &state.progress, 0, 100)
	imgui.InputTextWithHint("Name", "type here", &state.name, 0, nil)

	if imgui.BeginCombo("Choice", state.choices[state.choice]) {
		for index, choice := range state.choices {
			selected := index == state.choice
			if imgui.SelectableBoolPtr(choice, &selected) && selected {
				state.choice = index
			}
		}
		imgui.EndCombo()
	}

	if state.showDetails {
		imgui.Separator()
		imgui.Text(fmt.Sprintf("Hello, %s", state.name))
		imgui.Text(fmt.Sprintf("Selected: %s", state.choices[state.choice]))
	}

	imgui.End()
}
