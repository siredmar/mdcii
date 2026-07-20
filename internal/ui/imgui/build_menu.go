package imgui

import (
	"fmt"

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
	Buildings  [buildmenu.PalettePageSize]Rect
	Previous   Rect
	Next       Rect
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
	footerHeight := 24 * scale
	paletteHeight := titleHeight + gap + 2*buildingHeight + gap + footerHeight + 2*padding
	paletteBottom := layout.Categories[0].Y - 6*scale
	paletteY := paletteBottom - paletteHeight
	minimumY := shell.Map.Y + shell.Map.Height + 8*scale
	if paletteY < minimumY {
		paletteY = minimumY
	}
	layout.Palette = Rect{
		X:      shell.Sidebar.X + padding,
		Y:      paletteY,
		Width:  shell.Sidebar.Width - 2*padding,
		Height: paletteHeight,
	}
	layout.Title = Rect{X: layout.Palette.X + gap, Y: layout.Palette.Y + gap, Width: layout.Palette.Width - 2*gap, Height: titleHeight}
	buildingY := layout.Title.Y + titleHeight + gap
	for i := range layout.Buildings {
		column := float32(i % buildmenu.PaletteColumns)
		row := float32(i / buildmenu.PaletteColumns)
		layout.Buildings[i] = Rect{
			X:     layout.Palette.X + column*(cellWidth+gap),
			Y:     buildingY + row*(buildingHeight+gap),
			Width: cellWidth, Height: buildingHeight,
		}
	}
	footerY := buildingY + 2*(buildingHeight+gap)
	navWidth := (layout.Palette.Width - 2*gap) / 3
	layout.Previous = Rect{X: layout.Palette.X, Y: footerY, Width: navWidth, Height: footerHeight}
	layout.Next = Rect{X: layout.Palette.X + layout.Palette.Width - navWidth, Y: footerY, Width: navWidth, Height: footerHeight}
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

	imgui.SetCursorPos(imgui.NewVec2(layout.Previous.X, layout.Previous.Y))
	imgui.BeginDisabledV(view.Palette.Page == 0)
	if imgui.ButtonV(view.Palette.PreviousLabel+"##build-page-previous", imgui.NewVec2(layout.Previous.Width, layout.Previous.Height)) {
		state.PreviousBuildPage = true
	}
	imgui.EndDisabled()
	indicator := fmt.Sprintf("%d / %d", view.Palette.Page+1, view.Palette.PageCount)
	indicatorSize := imgui.CalcTextSize(indicator)
	imgui.SetCursorPos(imgui.NewVec2(
		layout.Palette.X+(layout.Palette.Width-indicatorSize.X)/2,
		layout.Previous.Y+(layout.Previous.Height-indicatorSize.Y)/2,
	))
	imgui.TextUnformatted(indicator)
	imgui.SetCursorPos(imgui.NewVec2(layout.Next.X, layout.Next.Y))
	imgui.BeginDisabledV(view.Palette.Page+1 >= view.Palette.PageCount)
	if imgui.ButtonV(view.Palette.NextLabel+"##build-page-next", imgui.NewVec2(layout.Next.Width, layout.Next.Height)) {
		state.NextBuildPage = true
	}
	imgui.EndDisabled()
}
