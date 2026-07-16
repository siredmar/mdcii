//go:build raylib

// Package raylib draws backend-neutral render scenes with Raylib. It is
// ebiten-free: building sprites are resolved directly from the raw texture
// atlas metadata (atlas.TextureAtlas.Images packed sheets + per-frame src-rect)
// and drawn with rl.DrawTexturePro, mirroring the mdcii-engine raylib path but
// driven by this repo's neutral render.Scene.
package raylib

import (
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

// Backend draws a render.Scene with raylib. Call SetTarget-equivalent framing
// (rl.BeginDrawing/EndDrawing) is owned by the caller's loop; DrawScene only
// issues draw calls for the world.
type Backend struct {
	atlas     *atlas.TextureAtlas
	deepWater *deepWaterRenderer
	textures  []rl.Texture2D
	drawables []resolved
	uploaded  bool
}

// New returns a raylib backend bound to a raw texture atlas.
func New(atlasObj *atlas.TextureAtlas) *Backend {
	return &Backend{atlas: atlasObj, deepWater: newDeepWaterRenderer(atlasObj)}
}

// EnsureTextures uploads the atlas sheets to the GPU once. Call after the
// raylib window/GL context exists (i.e. inside the render loop, post InitWindow).
func (b *Backend) EnsureTextures() {
	if b.uploaded || b.atlas == nil {
		return
	}
	b.textures = make([]rl.Texture2D, len(b.atlas.Images))
	for i, sheet := range b.atlas.Images {
		if sheet == nil {
			continue
		}
		tex := loadTexture(sheet)
		if rl.IsTextureValid(tex) {
			rl.SetTextureFilter(tex, rl.FilterPoint)
			rl.SetTextureWrap(tex, rl.WrapClamp)
		}
		b.textures[i] = tex
	}
	b.uploaded = true
}

// Unload releases GPU textures.
func (b *Backend) Unload() {
	b.deepWater.unload()
	for _, t := range b.textures {
		if rl.IsTextureValid(t) {
			rl.UnloadTexture(t)
		}
	}
	b.textures = nil
	b.uploaded = false
}

func (b *Backend) DrawDeepWater(cam render.Camera) {
	b.deepWater.draw(cam)
}

type resolved struct {
	item     *render.DrawItem
	fallback bool
	sheet    int
	srcX     int
	srcY     int
	srcW     int
	srcH     int
	pivX     float64
	pivY     float64
}

// DrawScene resolves and draws every item. rl.BeginDrawing/ClearBackground must
// already be active (owned by the loop). Screen position math mirrors the
// engine raylib path: relative to camera, scaled by zoom, centered.
func (b *Backend) DrawScene(scene *render.Scene) {
	b.EnsureTextures()
	cam := scene.Camera

	// Resolve building sprites; keep ships/markers as-is.
	drawables := b.drawables[:0]
	for i := range scene.Items {
		it := &scene.Items[i]
		switch it.Kind {
		case render.ItemBuilding:
			if r, ok := b.resolveBuilding(it, cam); ok {
				drawables = append(drawables, r)
			}
		case render.ItemMarker, render.ItemShip:
			drawables = append(drawables, resolved{item: it})
		}
	}
	b.drawables = drawables
	sort.SliceStable(drawables, func(i, j int) bool {
		return renderplan.DrawBefore(
			drawables[i].item.Depth, drawables[i].item.Layer,
			drawables[j].item.Depth, drawables[j].item.Layer)
	})

	for i := range drawables {
		d := &drawables[i]
		switch d.item.Kind {
		case render.ItemBuilding:
			b.drawBuilding(d, cam)
		case render.ItemMarker:
			b.drawMarker(d.item, cam)
		case render.ItemShip:
			// Ships have no atlas sprite in this repo's raw atlas (the ebiten
			// backend synthesizes them programmatically). Draw a marker so the
			// ship is still visible in the raylib view.
			b.drawShipMarker(d.item, cam)
		}
	}
}

// resolveBuilding looks up the atlas frame (sheet + src-rect + pivot) for an
// ItemBuilding using the same key chain as the ebiten backend: AtlasID ->
// atlas rotation -> frame. Non-atlas trees/roads fall back to simple raylib
// primitives so the scene contract still renders programmatic items.
func (b *Backend) resolveBuilding(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	if !it.HasVisual || b.atlas == nil {
		if it.IsRoad || it.IsTree {
			if !fallbackBuildingIntersectsScreen(it, cam) {
				return resolved{}, false
			}
			return resolved{item: it, fallback: true}, true
		}
		return resolved{}, false
	}
	set, ok := b.atlas.ImagesMeta[it.AtlasID]
	if !ok || set == nil {
		return resolved{}, false
	}
	atlasRot := rotation.IntToRotation((it.BuildingRot - it.ViewRotation + 4) % 4)
	anim := set.Animations[atlasRot]
	if anim == nil || len(anim.Images) == 0 {
		return resolved{}, false
	}
	frame := it.Frame % len(anim.Images)
	if frame < 0 {
		frame = 0
	}
	m := anim.Images[frame].Metadata
	if m.Width <= 0 || m.Height <= 0 {
		return resolved{}, false
	}
	screenX, screenY := buildingScreenAnchor(it, float64(m.PivotX), float64(m.PivotY), cam)
	if !screenRectIntersects(screenX, screenY, float64(m.Width)*cam.Zoom, float64(m.Height)*cam.Zoom, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{
		item:  it,
		sheet: m.PNGIndex,
		srcX:  m.X, srcY: m.Y, srcW: m.Width, srcH: m.Height,
		pivX: float64(m.PivotX), pivY: float64(m.PivotY),
	}, true
}

func buildingScreenAnchor(it *render.DrawItem, pivX, pivY float64, cam render.Camera) (float64, float64) {
	sx, sy := iso.TileToScreen(it.TileVX, it.TileVY, 0)
	worldX := sx - (pivX + float64(cam.TileWidth)/2)
	worldY := sy - pivY + it.DrawOffsetY
	return raylibScreen(worldX, cam.X, cam.Zoom, cam.ScreenW), raylibScreen(worldY, cam.Y, cam.Zoom, cam.ScreenH)
}

func fallbackBuildingIntersectsScreen(it *render.DrawItem, cam render.Camera) bool {
	sx, sy := iso.TileToScreen(it.TileVX, it.TileVY, 0)
	screenX := raylibScreen(sx, cam.X, cam.Zoom, cam.ScreenW)
	screenY := raylibScreen(sy, cam.Y, cam.Zoom, cam.ScreenH)
	if it.IsRoad {
		hw := float64(cam.TileWidth) / 2 * cam.Zoom
		h := float64(cam.TileHeight) * cam.Zoom
		return screenRectIntersects(screenX-hw, screenY, hw*2, h, cam.ScreenW, cam.ScreenH)
	}
	radius := 9.0 * cam.Zoom
	if radius < 5 {
		radius = 5
	}
	centerY := screenY + float64(cam.TileHeight)/2*cam.Zoom
	return screenRectIntersects(screenX-radius, centerY-radius, radius*2, radius*2, cam.ScreenW, cam.ScreenH)
}

func raylibScreen(world, cam, zoom float64, _ int) float64 {
	return (world - cam) * zoom
}

func screenRectIntersects(x, y, w, h float64, screenW, screenH int) bool {
	return x+w >= 0 && y+h >= 0 && x <= float64(screenW) && y <= float64(screenH)
}

func (b *Backend) drawBuilding(d *resolved, cam render.Camera) {
	if d.fallback {
		b.drawFallbackBuilding(d.item, cam)
		return
	}
	if d.sheet < 0 || d.sheet >= len(b.textures) {
		return
	}
	tex := b.textures[d.sheet]
	if !rl.IsTextureValid(tex) {
		return
	}
	zoom := cam.Zoom
	screenX, screenY := buildingScreenAnchor(d.item, d.pivX, d.pivY, cam)

	src := rl.NewRectangle(float32(d.srcX), float32(d.srcY), float32(d.srcW), float32(d.srcH))
	dst := rl.NewRectangle(float32(screenX), float32(screenY), float32(float64(d.srcW)*zoom), float32(float64(d.srcH)*zoom))
	tint := drawItemTint(rl.White, d.item)
	if d.item.Shadowed {
		tint = shadowColor(tint)
	}
	rl.DrawTexturePro(tex, src, dst, rl.Vector2Zero(), 0, tint)
}

func (b *Backend) drawFallbackBuilding(it *render.DrawItem, cam render.Camera) {
	zoom := cam.Zoom
	sx, sy := iso.TileToScreen(it.TileVX, it.TileVY, 0)
	x := float32(raylibScreen(sx, cam.X, zoom, cam.ScreenW))
	y := float32(raylibScreen(sy, cam.Y, zoom, cam.ScreenH))
	hw := float32(float64(cam.TileWidth) / 2 * zoom)
	hh := float32(float64(cam.TileHeight) / 2 * zoom)

	clr := rl.NewColor(0x68, 0x68, 0x68, 0xFF)
	if it.IsTree {
		clr = rl.NewColor(0x2E, 0x72, 0x34, 0xFF)
	}
	clr = drawItemTint(clr, it)
	if it.Shadowed {
		clr = shadowColor(clr)
	}

	if it.IsRoad {
		rl.DrawTriangle(
			rl.NewVector2(x, y),
			rl.NewVector2(x+hw, y+hh),
			rl.NewVector2(x-hw, y+hh),
			clr,
		)
		rl.DrawTriangle(
			rl.NewVector2(x, y+2*hh),
			rl.NewVector2(x-hw, y+hh),
			rl.NewVector2(x+hw, y+hh),
			clr,
		)
		return
	}

	radius := float32(9 * zoom)
	if radius < 5 {
		radius = 5
	}
	rl.DrawCircle(int32(x), int32(y+hh), radius, clr)
}

func drawItemTint(base rl.Color, item *render.DrawItem) rl.Color {
	if item == nil || item.TintA == 0 {
		return base
	}
	return rl.NewColor(
		uint8(uint16(base.R)*uint16(item.TintR)/255),
		uint8(uint16(base.G)*uint16(item.TintG)/255),
		uint8(uint16(base.B)*uint16(item.TintB)/255),
		uint8(uint16(base.A)*uint16(item.TintA)/255),
	)
}

func (b *Backend) drawMarker(it *render.DrawItem, cam render.Camera) {
	zoom := cam.Zoom
	screenX := float32(raylibScreen(it.WorldX, cam.X, zoom, cam.ScreenW))
	screenY := float32(raylibScreen(it.WorldY, cam.Y, zoom, cam.ScreenH))
	radius := float32(it.Radius * zoom)
	if radius < float32(it.MinRadius) {
		radius = float32(it.MinRadius)
	}
	rl.DrawCircle(int32(screenX), int32(screenY), radius, rl.NewColor(it.MR, it.MG, it.MB, it.MA))
}

func (b *Backend) drawShipMarker(it *render.DrawItem, cam render.Camera) {
	zoom := cam.Zoom
	screenX := float32(raylibScreen(it.WorldX, cam.X, zoom, cam.ScreenW))
	screenY := float32(raylibScreen(it.WorldY, cam.Y, zoom, cam.ScreenH))
	radius := float32(6 * zoom)
	if radius < 4 {
		radius = 4
	}
	clr := rl.NewColor(0xF0, 0xF0, 0xF0, 0xFF)
	if it.Selected {
		clr = rl.NewColor(0xFF, 0xFF, 0x60, 0xFF)
	} else if it.Shadowed {
		clr = shadowColor(clr)
	}
	rl.DrawCircle(int32(screenX), int32(screenY), radius, clr)
}

func shadowColor(c rl.Color) rl.Color {
	scale := render.RadiusShadowScale
	return rl.NewColor(
		uint8(float64(c.R)*scale),
		uint8(float64(c.G)*scale),
		uint8(float64(c.B)*scale),
		c.A,
	)
}
