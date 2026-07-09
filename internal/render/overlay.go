package render

// Overlay is one frame's worth of backend-neutral helper UI. It intentionally
// stays small: world-space tile highlights plus screen-space labels/panels.
type Overlay struct {
	Camera       Camera
	MapWidth     int
	MapHeight    int
	TileDiamonds []TileDiamond
	Rects        []ScreenRect
	Text         []ScreenText
}

// TileDiamond is a filled isometric map-tile highlight.
type TileDiamond struct {
	TileX, TileY int
	R, G, B, A   uint8
}

// ScreenRect is a filled screen-space rectangle.
type ScreenRect struct {
	X, Y, W, H float64
	R, G, B, A uint8
}

// ScreenText is debug text drawn in screen space.
type ScreenText struct {
	X, Y       float64
	Text       string
	Size       int32
	R, G, B, A uint8
}
