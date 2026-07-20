package imgui

import (
	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/siredmar/mdcii-engine/internal/ui/buildmenu"
)

const (
	buildCategoryColumns = 4
	buildCategoryRows    = 2
)

type buildMenuLayout struct {
	Categories [8]Rect
	Palette    Rect
	Title      Rect
	Buildings  []Rect
}

func calculateBuildMenuLayout(shell ShellLayout, view buildmenu.View) buildMenuLayout {
	scale := shell.Scale
	padding := shellPadding * scale
	gap := 4 * scale
	cellWidth := (shell.Sidebar.Width - 2*padding - 3*gap) / buildCategoryColumns
	cellHeight := 42 * scale
	gridHeight := buildCategoryRows*cellHeight + gap
	gridY := shell.Sidebar.Height - padding - gridHeight

	layout := buildMenuLayout{}
	selected := -1
	for i := range layout.Categories {
		column := float32(i % buildCategoryColumns)
		row := float32(i / buildCategoryColumns)
		layout.Categories[i] = Rect{
			X:     shell.Sidebar.X + padding + column*(cellWidth+gap),
			Y:     gridY + row*(cellHeight+gap),
			Width: cellWidth, Height: cellHeight,
		}
		if view.CategoryGrid[i].Selected {
			selected = i
		}
	}
	if selected < 0 || view.Palette == nil {
		return layout
	}

	buildingHeight := cellWidth * 0.78
	titleHeight := 24 * scale
	paletteGridWidth := float32(view.Palette.Width)*cellWidth + float32(view.Palette.Width-1)*gap
	paletteGridHeight := float32(view.Palette.Height)*buildingHeight + float32(view.Palette.Height-1)*gap
	paletteHeight := 2*padding + titleHeight + gap + paletteGridHeight
	paletteBottom := layout.Categories[0].Y - 6*scale
	paletteY := paletteBottom - paletteHeight
	minimumY := shell.Map.Y + shell.Map.Height + 8*scale
	if paletteY < minimumY {
		paletteY = minimumY
	}
	paletteRight := shell.Sidebar.X + shell.Sidebar.Width - padding
	layout.Palette = Rect{
		X:      paletteRight - paletteGridWidth,
		Y:      paletteY,
		Width:  paletteGridWidth,
		Height: paletteHeight,
	}
	layout.Title = Rect{X: layout.Palette.X + gap, Y: layout.Palette.Y + padding, Width: layout.Palette.Width - 2*gap, Height: titleHeight}
	buildingY := layout.Title.Y + titleHeight + gap
	layout.Buildings = make([]Rect, len(view.Palette.Cells))
	for i, cell := range view.Palette.Cells {
		column := float32(cell.Building.MenuPosition.X)
		row := float32(cell.Building.MenuPosition.Y)
		layout.Buildings[i] = Rect{
			X:     layout.Palette.X + column*(cellWidth+gap),
			Y:     buildingY + row*(buildingHeight+gap),
			Width: cellWidth, Height: buildingHeight,
		}
	}
	return layout
}

func drawBuildMenu(shell ShellLayout, view buildmenu.View, state *State, drawList *imgui.DrawList) {
	layout := calculateBuildMenuLayout(shell, view)
	for i, cell := range view.CategoryGrid {
		rect := layout.Categories[i]
		imgui.SetCursorPos(imgui.NewVec2(rect.X, rect.Y))
		if cell.Selected {
			imgui.PushStyleColorVec4(imgui.ColButton, imgui.NewVec4(0.56, 0.42, 0.21, 1))
		}
		id := string(cell.Category)
		if cell.Demolish {
			id = "demolish"
		}
		clicked := imgui.ButtonV(cell.Label+"##build-category-"+id, imgui.NewVec2(rect.Width, rect.Height))
		if cell.Selected {
			imgui.PopStyleColor()
		}
		if !clicked {
			continue
		}
		if cell.Demolish {
			state.SelectDemolition = true
		} else {
			state.SelectCategory = true
			state.CategoryID = cell.Category
		}
	}
	if view.Palette == nil {
		return
	}

	drawList.AddRectFilled(
		imgui.NewVec2(layout.Palette.X, layout.Palette.Y),
		imgui.NewVec2(layout.Palette.X+layout.Palette.Width, layout.Palette.Y+layout.Palette.Height),
		imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.13, 0.11, 0.08, 0.98)),
	)
	drawList.AddRectV(
		imgui.NewVec2(layout.Palette.X, layout.Palette.Y),
		imgui.NewVec2(layout.Palette.X+layout.Palette.Width, layout.Palette.Y+layout.Palette.Height),
		imgui.ColorConvertFloat4ToU32(imgui.NewVec4(0.76, 0.61, 0.31, 1)),
		0, 0, shell.Scale,
	)
	imgui.SetCursorPos(imgui.NewVec2(layout.Title.X, layout.Title.Y))
	imgui.TextUnformatted(view.Palette.Title)
	for i, cell := range view.Palette.Cells {
		rect := layout.Buildings[i]
		imgui.SetCursorPos(imgui.NewVec2(rect.X, rect.Y))
		imgui.BeginDisabledV(!cell.Buildable)
		if cell.Selected {
			imgui.PushStyleColorVec4(imgui.ColButton, imgui.NewVec4(0.56, 0.42, 0.21, 1))
		}
		clicked := imgui.ButtonV(cell.Label+"##building-"+string(cell.Building.ID), imgui.NewVec2(rect.Width, rect.Height))
		if cell.Selected {
			imgui.PopStyleColor()
		}
		imgui.EndDisabled()
		if clicked && cell.Buildable {
			state.SelectBuilding = true
			state.BuildingID = cell.Building.ID
		}
	}
}
