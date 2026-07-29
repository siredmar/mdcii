// Package shell defines renderer-independent game-shell content and actions.
package shell

import (
	buildingcatalog "github.com/siredmar/mdcii-engine/internal/game/building/catalog"
	"github.com/siredmar/mdcii-engine/internal/localization"
	"github.com/siredmar/mdcii-engine/internal/presentation/game/buildmenu"
)

// Model contains the content needed to draw the game shell.
type Model struct {
	Enabled         bool
	Scale           float32
	StatusText      string
	Texts           localization.Catalog
	BuildMenuActive bool
	BuildMenu       buildmenu.View
	HasMinimap      bool
}

// Status returns the explicit status text or the localized ready text.
func (m Model) Status() string {
	if m.StatusText != "" {
		return m.StatusText
	}
	return m.Texts.Status.Ready.Text
}

// Events contains actions emitted while drawing a shell model.
type Events struct {
	ResetCamera      bool
	MinimapClicked   bool
	MinimapX         float32
	MinimapY         float32
	ToggleBuildMenu  bool
	SelectCategory   bool
	CategoryID       buildingcatalog.CategoryID
	SelectBuilding   bool
	BuildingID       buildingcatalog.BuildingID
	SelectDemolition bool
}
