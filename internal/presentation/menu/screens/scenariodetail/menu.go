package scenariodetail

import (
	"image/color"
	"strings"

	"github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
)

const ID screens.ID = "scenario-detail"

const (
	StartID          = 2001
	BackID           = 2002
	MissionID        = 2003
	HighscoreID      = 2004
	HighscoreTableID = 2005
	ScrollUpID       = 2006
	ScrollDownID     = 2007
	EasyID           = 2011
	AverageID        = 2012
	DemandingID      = 2013
	HardID           = 2014
)

var gold = color.RGBA{R: 202, G: 172, B: 52, A: 255}

func New(selected scenario.Scenario, backScreenID screens.ID) screens.Definition {
	start := screens.Element{GadgetID: StartID, OnClick: func() screens.Command { return nil }}
	if selected.Startable() {
		start.Button = true
		start.OnClick = func() screens.Command { return startScenario(selected.Path) }
	}
	definition := screens.Definition{
		ID: ID,
		Elements: []screens.Element{
			start,
			{GadgetID: BackID, Button: true, OnClick: func() screens.Command {
				return goBack(backScreenID)
			}},
			{GadgetID: MissionID},
			{GadgetID: HighscoreID},
			{GadgetID: HighscoreTableID},
			{GadgetID: ScrollUpID},
			{GadgetID: ScrollDownID},
			difficultyElement(EasyID, 0, selected.Stars),
			difficultyElement(AverageID, 1, selected.Stars),
			difficultyElement(DemandingID, 2, selected.Stars),
			difficultyElement(HardID, 3, selected.Stars),
		},
		Texts: []screens.Text{
			{Value: "Einfach", X: 194, Y: 414, Size: 18, Color: color.RGBA{R: 245, G: 245, B: 235, A: 255}},
			{Value: "Durchschnittlich", X: 194, Y: 446, Size: 18, Color: color.RGBA{R: 245, G: 245, B: 235, A: 255}},
			{Value: "Fordernd", X: 194, Y: 478, Size: 18, Color: color.RGBA{R: 245, G: 245, B: 235, A: 255}},
			{Value: "Schwer", X: 194, Y: 510, Size: 18, Color: color.RGBA{R: 245, G: 245, B: 235, A: 255}},
			{Value: "Keine Einträge", X: 470, Y: 655, Size: 18, Color: gold},
		},
	}

	for index, line := range wrap(selected.Description, 50) {
		definition.Texts = append(definition.Texts, screens.Text{
			Value: line, X: 457, Y: 390 + index*21, Size: 18, Color: gold,
		})
	}
	return definition
}

func difficultyElement(id, value, selected int) screens.Element {
	offset := 0
	if value == selected {
		offset = 1
	}
	return screens.Element{GadgetID: id, GFXOffset: offset}
}

func wrap(value string, maxRunes int) []string {
	var lines []string
	for _, paragraph := range strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, words[0])
		for _, word := range words[1:] {
			last := len(lines) - 1
			if len([]rune(lines[last]))+1+len([]rune(word)) <= maxRunes {
				lines[last] += " " + word
				continue
			}
			lines = append(lines, word)
		}
	}
	return lines
}
