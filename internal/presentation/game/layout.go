package game

import "github.com/siredmar/mdcii-engine/internal/ui/core"

const (
	shellSidebarWidth    = 260
	shellStatusbarHeight = 42
	shellPadding         = 14
	shellMapTop          = 52
	shellMapMaxSize      = 220
)

type ShellLayout struct {
	Sidebar   core.Rect
	Game      core.Rect
	Statusbar core.Rect
	Map       core.Rect
	Scale     float64
}

func CalculateShellLayout(width, height, scale float64) ShellLayout {
	if scale <= 0 {
		scale = 1
	}
	width = max(1, width)
	height = max(1, height)

	sidebarWidth := shellSidebarWidth * scale
	if maximum := width * 0.32; sidebarWidth > maximum {
		sidebarWidth = maximum
	}
	statusbarHeight := shellStatusbarHeight * scale
	if maximum := height * 0.2; statusbarHeight > maximum {
		statusbarHeight = maximum
	}
	gameHeight := max(1, height-statusbarHeight)
	gameWidth := max(1, width-sidebarWidth)
	mapSize := sidebarWidth - 2*shellPadding*scale
	if maximum := shellMapMaxSize * scale; mapSize > maximum {
		mapSize = maximum
	}
	mapSize = max(1, mapSize)
	mapX := (sidebarWidth - mapSize) / 2

	return ShellLayout{
		Sidebar:   core.Rect{X: gameWidth, W: sidebarWidth, H: gameHeight},
		Game:      core.Rect{W: gameWidth, H: gameHeight},
		Statusbar: core.Rect{Y: gameHeight, W: width, H: statusbarHeight},
		Map:       core.Rect{X: gameWidth + mapX, Y: shellMapTop * scale, W: mapSize, H: mapSize},
		Scale:     scale,
	}
}
