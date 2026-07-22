package render

// Overlay is one frame's worth of backend-neutral helper UI. It intentionally
// stays small: world-space tile highlights plus screen-space labels/panels.
type Overlay struct {
	Camera       Camera
	MapWidth     int
	MapHeight    int
	TileDiamonds []TileDiamond
	TileEdges    []TileEdge
	Rects        []ScreenRect
	Text         []ScreenText
}

// TileEdge is one edge of an isometric tile diamond. Edge 0 starts at the
// top vertex; subsequent edges continue clockwise.
type TileEdge struct {
	TileX, TileY int
	Edge         uint8
	Thickness    float64
	R, G, B, A   uint8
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
