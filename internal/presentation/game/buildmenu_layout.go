package game

import (
	"github.com/siredmar/mdcii-engine/internal/presentation/game/buildmenu"
	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

const (
	buildCategoryColumns = 4
	buildCategoryRows    = 2
)

type buildMenuLayout struct {
	Categories [8]core.Rect
	Palette    core.Rect
	Title      core.Rect
	Buildings  []core.Rect
}

func calculateBuildMenuLayout(shell ShellLayout, view buildmenu.View) buildMenuLayout {
	scale := shell.Scale
	padding := shellPadding * scale
	gap := 4 * scale
	cellWidth := (shell.Sidebar.W - 2*padding - 3*gap) / buildCategoryColumns
	cellHeight := 42 * scale
	gridHeight := buildCategoryRows*cellHeight + gap
	gridY := shell.Sidebar.H - padding - gridHeight

	layout := buildMenuLayout{}
	selected := -1
	for index := range layout.Categories {
		column := float64(index % buildCategoryColumns)
		row := float64(index / buildCategoryColumns)
		layout.Categories[index] = core.Rect{
			X: shell.Sidebar.X + padding + column*(cellWidth+gap),
			Y: gridY + row*(cellHeight+gap),
			W: cellWidth,
			H: cellHeight,
		}
		if view.CategoryGrid[index].Selected {
			selected = index
		}
	}
	if selected < 0 || view.Palette == nil {
		return layout
	}

	buildingHeight := cellWidth * 0.78
	titleHeight := 24 * scale
	paletteGridWidth := float64(view.Palette.Width)*cellWidth + float64(view.Palette.Width-1)*gap
	paletteGridHeight := float64(view.Palette.Height)*buildingHeight + float64(view.Palette.Height-1)*gap
	paletteHeight := 2*padding + titleHeight + gap + paletteGridHeight
	paletteBottom := layout.Categories[0].Y - 6*scale
	paletteY := paletteBottom - paletteHeight
	minimumY := shell.Map.Y + shell.Map.H + 8*scale
	if paletteY < minimumY {
		paletteY = minimumY
	}
	paletteRight := shell.Sidebar.X + shell.Sidebar.W - padding
	layout.Palette = core.Rect{X: paletteRight - paletteGridWidth, Y: paletteY, W: paletteGridWidth, H: paletteHeight}
	layout.Title = core.Rect{X: layout.Palette.X + gap, Y: layout.Palette.Y + padding, W: layout.Palette.W - 2*gap, H: titleHeight}
	buildingY := layout.Title.Y + titleHeight + gap
	layout.Buildings = make([]core.Rect, len(view.Palette.Cells))
	for index, cell := range view.Palette.Cells {
		column := float64(cell.Building.MenuPosition.X)
		row := float64(cell.Building.MenuPosition.Y)
		layout.Buildings[index] = core.Rect{
			X: layout.Palette.X + column*(cellWidth+gap),
			Y: buildingY + row*(buildingHeight+gap),
			W: cellWidth,
			H: buildingHeight,
		}
	}
	return layout
}
