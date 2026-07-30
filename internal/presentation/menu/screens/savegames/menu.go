package savegames

import (
	"image/color"

	"github.com/siredmar/mdcii-engine/internal/anno1602/savegame"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
)

const (
	firstSavegameID = 60001
	visibleRows     = 10
)

var gold = color.RGBA{R: 202, G: 172, B: 52, A: 255}
var highlight = color.RGBA{R: 255, G: 236, B: 150, A: 255}

func Populate(definition screens.Definition, catalogue []savegame.Savegame, offset int) screens.Definition {
	if len(catalogue) == 0 {
		definition.Texts = append(definition.Texts, screens.Text{
			Value: "Keine Spielstände gefunden", X: 525, Y: 430, Size: 18, Color: gold,
		})
		return definition
	}

	offset = clampOffset(catalogue, offset)
	end := offset + visibleRows
	if end > len(catalogue) {
		end = len(catalogue)
	}
	for visibleIndex, entry := range catalogue[offset:end] {
		id := firstSavegameID + offset + visibleIndex
		y := 430 + visibleIndex*28
		definition.Texts = append(definition.Texts, screens.Text{
			ID: id, Value: entry.Name, X: 545, Y: y, Size: 18, Color: gold, HoverColor: highlight,
		})
		selected := entry
		definition.Regions = append(definition.Regions, screens.Region{
			ID: id, X: 518, Y: y, Width: 410, Height: 26,
			OnClick: func() screens.Command { return singleplayer.OpenGame{Path: selected.Path} },
		})
	}
	return definition
}

func MoveOffset(catalogue []savegame.Savegame, offset, delta int) int {
	return clampOffset(catalogue, offset+delta)
}

func clampOffset(catalogue []savegame.Savegame, offset int) int {
	maximum := len(catalogue) - visibleRows
	if maximum < 0 {
		maximum = 0
	}
	if offset < 0 {
		return 0
	}
	if offset > maximum {
		return maximum
	}
	return offset
}
