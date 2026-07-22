//go:build raylib

// Package raylib draws backend-neutral render scenes with Raylib. It is
// ebiten-free: building sprites are resolved directly from the raw texture
// atlas metadata (atlas.TextureAtlas.Images packed sheets + per-frame src-rect)
// and drawn with rl.DrawTexturePro, mirroring the mdcii-engine raylib path but
// driven by this repo's neutral render.Scene.
package raylib

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

// Backend draws a render.Scene with raylib. Call SetTarget-equivalent framing
// (rl.BeginDrawing/EndDrawing) is owned by the caller's loop; DrawScene only
// issues draw calls for the world.
type Backend struct {
	atlas     *atlas.TextureAtlas
	deepWater *deepWaterRenderer
	textures  []rl.Texture2D
	drawables []renderplan.Entry[resolved]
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
	fallback bool
	sheet    int
	srcX     int
	srcY     int
	srcW     int
	srcH     int
	drawX    float64
	drawY    float64
	radius   float64
}

// DrawScene resolves and draws every item. rl.BeginDrawing/ClearBackground must
// already be active (owned by the loop). Screen position math mirrors the
// engine raylib path: relative to camera, scaled by zoom, centered.
func (b *Backend) DrawScene(scene *render.Scene) {
	if scene == nil {
		return
	}
	b.EnsureTextures()
	cam := scene.Camera
	drawables := b.planScene(scene)

	for i := range drawables {
		d := &drawables[i]
		switch d.Item.Kind {
		case render.ItemBuilding:
			b.drawBuilding(d, cam)
		case render.ItemMarker:
			b.drawMarker(d)
		case render.ItemShip:
			// Ships have no atlas sprite in this repo's raw atlas (the ebiten
			// backend synthesizes them programmatically). Draw a marker so the
			// ship is still visible in the raylib view.
			b.drawShipMarker(d)
		}
	}
}

func (b *Backend) planScene(scene *render.Scene) []renderplan.Entry[resolved] {
	b.drawables = renderplan.BuildScene(b.drawables, scene, b.resolveDrawable)
	return b.drawables
}

func (b *Backend) resolveDrawable(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	switch it.Kind {
	case render.ItemBuilding:
		return b.resolveBuilding(it, cam)
	case render.ItemMarker:
		return resolveMarker(it, cam)
	case render.ItemShip:
		return resolveShipMarker(it, cam)
	default:
		return resolved{}, false
	}
}

// resolveBuilding looks up the atlas frame (sheet + src-rect + pivot) for an
// ItemBuilding using the same key chain as the ebiten backend: AtlasID ->
// atlas rotation -> frame. Non-atlas trees/roads fall back to simple raylib
// primitives so the scene contract still renders programmatic items.
func (b *Backend) resolveBuilding(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	if !it.HasVisual || b.atlas == nil {
		if it.IsRoad || it.IsTree {
			screenX, screenY := fallbackBuildingAnchor(it, cam)
			if !fallbackBuildingIntersectsScreen(it, cam, screenX, screenY) {
				return resolved{}, false
			}
			return resolved{fallback: true, drawX: screenX, drawY: screenY}, true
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
	screenX, screenY := screenplan.BuildingAnchor(*it, float64(m.PivotX), float64(m.PivotY), cam)
	if !screenplan.RectVisible(screenX, screenY, float64(m.Width)*cam.Zoom, float64(m.Height)*cam.Zoom, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{
		sheet: m.PNGIndex,
		srcX:  m.X, srcY: m.Y, srcW: m.Width, srcH: m.Height,
		drawX: screenX, drawY: screenY,
	}, true
}

func fallbackBuildingIntersectsScreen(it *render.DrawItem, cam render.Camera, screenX, screenY float64) bool {
	if it.IsRoad {
		hw := float64(cam.TileWidth) / 2 * cam.Zoom
		h := float64(cam.TileHeight) * cam.Zoom
		return screenplan.RectVisible(screenX-hw, screenY, hw*2, h, cam.ScreenW, cam.ScreenH)
	}
	radius := 9.0 * cam.Zoom
	if radius < 5 {
		radius = 5
	}
	centerY := screenY + float64(cam.TileHeight)/2*cam.Zoom
	return screenplan.RectVisible(screenX-radius, centerY-radius, radius*2, radius*2, cam.ScreenW, cam.ScreenH)
}

func resolveMarker(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	screenX, screenY := screenplan.WorldToScreen(cam, it.WorldX, it.WorldY)
	radius := markerRadius(it, cam.Zoom)
	if !screenplan.RectVisible(screenX-radius, screenY-radius, radius*2, radius*2, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{drawX: screenX, drawY: screenY, radius: radius}, true
}

func resolveShipMarker(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	screenX, screenY := screenplan.WorldToScreen(cam, it.WorldX, it.WorldY)
	radius := shipMarkerRadius(cam.Zoom)
	if !screenplan.RectVisible(screenX-radius, screenY-radius, radius*2, radius*2, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{drawX: screenX, drawY: screenY, radius: radius}, true
}

func markerRadius(it *render.DrawItem, zoom float64) float64 {
	radius := it.Radius * zoom
	if radius < it.MinRadius {
		return it.MinRadius
	}
	return radius
}

func shipMarkerRadius(zoom float64) float64 {
	radius := 6 * zoom
	if radius < 4 {
		return 4
	}
	return radius
}

func fallbackBuildingAnchor(item *render.DrawItem, camera render.Camera) (float64, float64) {
	return screenplan.BuildingAnchor(*item, -float64(camera.TileWidth)/2, item.DrawOffsetY, camera)
}

func (b *Backend) drawBuilding(entry *renderplan.Entry[resolved], cam render.Camera) {
	d := &entry.Drawable
	if d.fallback {
		b.drawFallbackBuilding(entry.Item, d, cam)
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

	src := rl.NewRectangle(float32(d.srcX), float32(d.srcY), float32(d.srcW), float32(d.srcH))
	dst := rl.NewRectangle(float32(d.drawX), float32(d.drawY), float32(float64(d.srcW)*zoom), float32(float64(d.srcH)*zoom))
	tint := drawItemTint(rl.White, entry.Item)
	rl.DrawTexturePro(tex, src, dst, rl.Vector2Zero(), 0, tint)
}

func (b *Backend) drawFallbackBuilding(it *render.DrawItem, d *resolved, cam render.Camera) {
	zoom := cam.Zoom
	x, y := float32(d.drawX), float32(d.drawY)
	hw := float32(float64(cam.TileWidth) / 2 * zoom)
	hh := float32(float64(cam.TileHeight) / 2 * zoom)

	clr := rl.NewColor(0x68, 0x68, 0x68, 0xFF)
	if it.IsTree {
		clr = rl.NewColor(0x2E, 0x72, 0x34, 0xFF)
	}
	clr = drawItemTint(clr, it)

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
		connections := render.RoadConnectionsForView(it.RoadConnections, it.ViewRotation)
		center := rl.NewVector2(x, y+hh)
		endpoints := [...]rl.Vector2{
			rl.NewVector2(x, y),
			rl.NewVector2(x+hw, y+hh),
			rl.NewVector2(x, y+2*hh),
			rl.NewVector2(x-hw, y+hh),
		}
		lineColor := drawItemTint(rl.NewColor(0x4F, 0x46, 0x35, 0xFF), it)
		for direction, endpoint := range endpoints {
			if connections&(1<<direction) != 0 {
				rl.DrawLineEx(center, endpoint, float32(5*zoom), lineColor)
			}
		}
		rl.DrawCircleV(center, float32(3*zoom), lineColor)
		return
	}

	radius := float32(9 * zoom)
	if radius < 5 {
		radius = 5
	}
	rl.DrawCircle(int32(x), int32(y+hh), radius, clr)
}

func drawItemTint(base rl.Color, item *render.DrawItem) rl.Color {
	if item == nil {
		return base
	}
	return raylibRGBA(screenplan.DrawItemRGBA(
		screenplan.RGBA{R: base.R, G: base.G, B: base.B, A: base.A},
		*item,
	))
}

func (b *Backend) drawMarker(entry *renderplan.Entry[resolved]) {
	d := &entry.Drawable
	it := entry.Item
	rl.DrawCircle(int32(d.drawX), int32(d.drawY), float32(d.radius), rl.NewColor(it.MR, it.MG, it.MB, it.MA))
}

func (b *Backend) drawShipMarker(entry *renderplan.Entry[resolved]) {
	d := &entry.Drawable
	it := entry.Item
	clr := rl.NewColor(0xF0, 0xF0, 0xF0, 0xFF)
	if it.Selected {
		clr = rl.NewColor(0xFF, 0xFF, 0x60, 0xFF)
	} else if it.Shadowed {
		clr = shadowColor(clr)
	}
	rl.DrawCircle(int32(d.drawX), int32(d.drawY), float32(d.radius), clr)
}

func shadowColor(c rl.Color) rl.Color {
	return raylibRGBA(screenplan.ShadeRGBA(
		screenplan.RGBA{R: c.R, G: c.G, B: c.B, A: c.A},
		render.RadiusShadowScale,
	))
}

func raylibRGBA(value screenplan.RGBA) rl.Color {
	return rl.NewColor(value.R, value.G, value.B, value.A)
}
