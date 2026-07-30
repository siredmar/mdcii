package scenarios

import (
	"image/color"
	"strings"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
)

const ID screens.ID = "scenarios"

const (
	TableID      = 1001
	BackID       = 1005
	ScrollUpID   = 1011
	ScrollDownID = 1012

	firstScenarioID = 50001
	visibleRows     = 10
)

var gold = color.RGBA{R: 202, G: 172, B: 52, A: 255}
var highlight = color.RGBA{R: 255, G: 236, B: 150, A: 255}

type row struct {
	scenario scenario.Scenario
}

func New(catalogue []scenario.Scenario, backScreenID screens.ID, offset int) screens.Definition {
	definition := screens.Definition{
		ID: ID,
		Elements: []screens.Element{
			{GadgetID: TableID},
			{GadgetID: BackID, Button: true, OnClick: func() screens.Command {
				return goBack(backScreenID)
			}},
			{GadgetID: ScrollUpID, Button: true, OnClick: func() screens.Command { return scroll(-1) }},
			{GadgetID: ScrollDownID, Button: true, OnClick: func() screens.Command { return scroll(1) }},
		},
	}
	return Populate(definition, catalogue, offset)
}

func Populate(definition screens.Definition, catalogue []scenario.Scenario, offset int) screens.Definition {
	rows := buildRows(catalogue)
	if len(rows) == 0 {
		definition.Texts = append(definition.Texts, screens.Text{
			Value: "Keine Szenarien gefunden", X: 525, Y: 430, Size: 18, Color: gold,
		})
		return definition
	}

	offset = clampOffset(rows, offset)
	end := offset + visibleRows
	if end > len(rows) {
		end = len(rows)
	}
	for visibleIndex, current := range rows[offset:end] {
		y := 430 + visibleIndex*28
		id := firstScenarioID + offset + visibleIndex
		definition.Texts = append(definition.Texts, screens.Text{
			ID: id, Value: current.scenario.Name,
			X: 545, Y: y, Size: 18, Color: gold, HoverColor: highlight,
		})
		if current.scenario.Stars > 0 {
			definition.Texts = append(definition.Texts, screens.Text{
				ID: id, Value: strings.Repeat("*", current.scenario.Stars),
				X: 875, Y: y, Size: 18, Color: gold, HoverColor: highlight,
			})
		}
		selected := current.scenario
		definition.Regions = append(definition.Regions, screens.Region{
			ID: id, X: 518, Y: y, Width: 410, Height: 26,
			OnClick: func() screens.Command { return showDetails(selected) },
		})
	}
	return definition
}

func MoveOffset(catalogue []scenario.Scenario, offset, delta int) int {
	return clampOffset(buildRows(catalogue), offset+delta)
}

func buildRows(catalogue []scenario.Scenario) []row {
	rows := make([]row, 0, len(catalogue))
	for _, entry := range catalogue {
		rows = append(rows, row{scenario: entry})
	}
	return rows
}

func clampOffset(rows []row, offset int) int {
	if offset < 0 {
		return 0
	}
	maximum := len(rows) - visibleRows
	if maximum < 0 {
		maximum = 0
	}
	if offset > maximum {
		return maximum
	}
	return offset
}
