package gameui

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/immediate"
)

type StatusPanel struct {
	Rect          immediate.Rect
	Title         string
	Mode          string
	Population    int
	TileX, TileY  int
	Zoom          float64
	ViewRotation  int
	BuildRotation int
}

func StatusPanelRect() immediate.Rect {
	return immediate.Rect{X: 8, Y: 8, W: 310, H: 92}
}

func BuildStatusPanel(ctx *immediate.Context, panel StatusPanel) {
	title := panel.Title
	if title == "" {
		title = "mdcii"
	}
	if panel.Rect == (immediate.Rect{}) {
		panel.Rect = StatusPanelRect()
	}
	ctx.Panel("status", panel.Rect)
	ctx.Text(title)
	ctx.Text(fmt.Sprintf("Mode: %s", panel.Mode))
	ctx.Text(fmt.Sprintf("Pop: %d  Tile: %d,%d", panel.Population, panel.TileX, panel.TileY))
	ctx.Text(fmt.Sprintf("Zoom: %.2fx  View: %d  Build: %d", panel.Zoom, panel.ViewRotation, panel.BuildRotation))
	ctx.EndPanel()
}
