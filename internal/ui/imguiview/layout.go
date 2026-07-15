package imguiview

const (
	shellSidebarWidth    = 260
	shellStatusbarHeight = 42
	shellPadding         = 14
	shellMapTop          = 52
	shellMapMaxSize      = 220
)

type Rect struct {
	X, Y          float32
	Width, Height float32
}

type ShellLayout struct {
	Sidebar   Rect
	Game      Rect
	Statusbar Rect
	Map       Rect
	Scale     float32
}

func CalculateShellLayout(width, height, scale float32) ShellLayout {
	if scale <= 0 {
		scale = 1
	}
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	sidebarWidth := shellSidebarWidth * scale
	if maximum := width * 0.32; sidebarWidth > maximum {
		sidebarWidth = maximum
	}
	statusbarHeight := shellStatusbarHeight * scale
	if maximum := height * 0.2; statusbarHeight > maximum {
		statusbarHeight = maximum
	}
	gameHeight := height - statusbarHeight
	if gameHeight < 1 {
		gameHeight = 1
	}
	gameWidth := width - sidebarWidth
	if gameWidth < 1 {
		gameWidth = 1
	}

	mapSize := sidebarWidth - 2*shellPadding*scale
	if maximum := shellMapMaxSize * scale; mapSize > maximum {
		mapSize = maximum
	}
	if mapSize < 1 {
		mapSize = 1
	}
	mapX := (sidebarWidth - mapSize) / 2

	return ShellLayout{
		Sidebar:   Rect{X: gameWidth, Width: sidebarWidth, Height: gameHeight},
		Game:      Rect{Width: gameWidth, Height: gameHeight},
		Statusbar: Rect{Y: gameHeight, Width: width, Height: statusbarHeight},
		Map:       Rect{X: gameWidth + mapX, Y: shellMapTop * scale, Width: mapSize, Height: mapSize},
		Scale:     scale,
	}
}

func normalizedRectPoint(rect Rect, x, y float32) (float32, float32) {
	return clampUnit((x - rect.X) / rect.Width), clampUnit((y - rect.Y) / rect.Height)
}

func clampUnit(value float32) float32 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
