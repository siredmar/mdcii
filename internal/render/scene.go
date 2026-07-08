// Package render defines a backend-neutral description of one rendered frame
// (a Scene of DrawItems) plus the Renderer interface that consumes it. It
// imports only core game/geometry packages — never a specific graphics backend
// (ebiten, raylib) — so the same Scene can be drawn by any backend.
//
// The scene builder (BuildScene) adapts this repo's internal/ecs world into a
// Scene; concrete backends (e.g. internal/render/ebitenbackend) resolve each
// DrawItem to a real texture and draw it. Core game logic is never modified:
// coupling flows one way, builder -> core.
package render

// ItemKind identifies what a DrawItem represents so a backend can pick the
// right sprite source and drawing primitive.
type ItemKind int

const (
	// ItemBuilding is a building/tree/road tile. The backend runs the sprite
	// resolve chain (animation atlas -> programmatic fallback) using the
	// building fields below, computes the anchor, culls, and draws.
	ItemBuilding ItemKind = iota
	// ItemShip is the programmatic ship sprite at a world-space position.
	ItemShip
	// ItemMarker is a solid-color world-space circle (field workers, carts).
	ItemMarker
)

// DrawItem is one renderable in WORLD/TILE space (never pre-projected to
// screen), so an alternate-projection backend can reproject. Screen position is
// derived by the backend from Scene.Camera + the shared isometric projection.
type DrawItem struct {
	Kind ItemKind

	// Depth and Layer drive the painter's-algorithm sort (see renderplan).
	Depth float64
	Layer int

	// --- ItemBuilding ---
	// View-space tile coordinates (already rotated); screen origin is
	// TileToScreen(TileVX, TileVY).
	TileVX, TileVY int
	DrawOffsetY    float64 // extra world-space vertical offset (visual)
	AtlasID        int     // BuildingVisualComp.AtlasID
	Frame          int     // live animation frame
	HasVisual      bool
	BuildingRot    int // BuildingComp.Rotation
	ViewRotation   int // current world rotation (0-3)
	BuildingType   int // core.BuildingType as int
	IsRoad         bool
	IsTree         bool
	Shadowed       bool // outside the active radius overlay -> dim

	// --- ItemShip ---
	Selected bool // ship selection highlight

	// --- ItemShip / ItemMarker: world-space pixel position ---
	WorldX, WorldY float64

	// --- ItemMarker ---
	MR, MG, MB, MA uint8   // marker color (already shadow-adjusted)
	Radius         float64 // world-space radius before zoom
	MinRadius      float64 // clamp floor in screen px
}

// Camera is the view state a backend needs to project world -> screen. It
// carries tile size explicitly so a backend never reads projection globals.
type Camera struct {
	X, Y       float64 // top-left world-space pixel offset
	Zoom       float64 // continuous render scale (renderScale())
	Rotation   int     // 0-3 world rotation
	TileWidth  int     // active tileset tile width in px
	TileHeight int     // active tileset tile height in px
	ScreenW    int
	ScreenH    int
}

// Scene is one frame's worth of world draw items plus the camera. Items are
// unsorted; the backend sorts by (Depth, Layer). HUD/overlays are not part of
// the scene — they stay backend-specific screen-space passes.
type Scene struct {
	Items  []DrawItem
	Camera Camera
}

// Renderer is a pluggable graphics backend. A backend owns its target surface
// and texture resolution; it draws a Scene each frame.
type Renderer interface {
	// DrawScene renders every item in the scene to the current target.
	DrawScene(scene *Scene)
}
