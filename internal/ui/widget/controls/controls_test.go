package controls_test

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
	"github.com/siredmar/mdcii-engine/internal/ui/widget"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/controls"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/layout"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/theme"
)

func TestTabsExposeOnlySelectedContent(t *testing.T) {
	firstOption := controls.NewRadioOption("root/tabs/first-option", "", core.Rect{W: 10, H: 10}, "", false, theme.Skin{})
	secondOption := controls.NewRadioOption("root/tabs/second-option", "", core.Rect{X: 10, W: 10, H: 10}, "", false, theme.Skin{})
	firstContent := layout.NewCanvas("root/tabs/first-content", core.Rect{Y: 10, W: 100, H: 90})
	secondContent := layout.NewCanvas("root/tabs/second-content", core.Rect{Y: 10, W: 100, H: 90})
	tabs := controls.NewTabs("root/tabs", core.Rect{W: 100, H: 100}, "second",
		controls.Tab{Key: "first", Option: firstOption, Content: firstContent},
		controls.Tab{Key: "second", Option: secondOption, Content: secondContent},
	)

	children := tabs.Children()
	if len(children) != 2 || children[1].ID() != secondContent.ID() {
		t.Fatalf("tab children = %+v", widgetIDs(children))
	}
	if firstOption.Selected || !secondOption.Selected {
		t.Fatalf("tab selection: first=%v second=%v", firstOption.Selected, secondOption.Selected)
	}
}

func widgetIDs(widgets []widget.Widget) []core.ID {
	ids := make([]core.ID, len(widgets))
	for index, current := range widgets {
		ids[index] = current.ID()
	}
	return ids
}
