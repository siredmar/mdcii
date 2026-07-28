package scenarios

import (
	"image/color"
	"strings"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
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
	heading    string
	scenario   scenario.Scenario
	selectable bool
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
		Texts: []screens.Text{{Value: "Szenarien", X: 525, Y: 390, Size: 24, Color: gold}},
	}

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
		if !current.selectable {
			definition.Texts = append(definition.Texts, screens.Text{
				Value: current.heading, X: 525, Y: y, Size: 18, Color: highlight,
			})
			continue
		}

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
			ID: id, X: 518, Y: y - 20, Width: 410, Height: 26,
			OnClick: func() screens.Command { return showDetails(selected) },
		})
	}
	return definition
}

func MoveOffset(catalogue []scenario.Scenario, offset, delta int) int {
	return clampOffset(buildRows(catalogue), offset+delta)
}

func buildRows(catalogue []scenario.Scenario) []row {
	rows := make([]row, 0, len(catalogue)+4)
	var previous scenario.Category
	for _, entry := range catalogue {
		if entry.Category != previous {
			rows = append(rows, row{heading: categoryHeading(entry.Category)})
			previous = entry.Category
		}
		rows = append(rows, row{scenario: entry, selectable: true})
	}
	return rows
}

func categoryHeading(category scenario.Category) string {
	switch category {
	case scenario.Endless:
		return "Endlosspiele"
	case scenario.Original:
		return "Originalmissionen"
	case scenario.Addon:
		return "Zusatzmissionen"
	case scenario.Campaign:
		return "Kampagnen"
	default:
		return string(category)
	}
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
