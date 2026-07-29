//go:build (!raylib || allrenderers) && !headless

// Package ebiten draws backend-neutral render scenes with Ebiten. It
// resolves each render.DrawItem to an *ebiten.Image (via the sprite atlas) and
// blits it, reproducing the original cmd/mdcii draw math exactly.
package ebiten

import (
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

// Backend draws a render.Scene onto an ebiten target using the sprite atlas.
type Backend struct {
	atlas     *gfx.SpriteAtlas
	deepWater *deepWaterRenderer
	target    *ebiten.Image
	drawables []renderplan.Entry[resolved]
}

// New returns an ebiten backend bound to the resolved and raw sprite atlases.
// Set the per-frame target with SetTarget before drawing.
func New(spriteAtlas *gfx.SpriteAtlas, atlasObj *atlas.TextureAtlas) *Backend {
	return &Backend{atlas: spriteAtlas, deepWater: newDeepWaterRenderer(atlasObj)}
}

// SetTarget selects the image DrawScene renders into for this frame.
func (b *Backend) SetTarget(target *ebiten.Image) { b.target = target }

func (b *Backend) DrawDeepWater(cam render.Camera) {
	b.deepWater.draw(b.target, cam)
}

// Tile returns a named programmatic terrain tile image (implements the
// terrain renderer's tileImages source).
func (b *Backend) Tile(name string) *ebiten.Image { return b.atlas.Tiles[name] }

// resolved is the concrete Ebiten data needed to draw a planned scene item.
type resolved struct {
	img   *ebiten.Image
	drawX float64
	drawY float64
}

// DrawScene draws the shared, stably ordered scene plan.
func (b *Backend) DrawScene(scene *render.Scene) {
	if b.target == nil || scene == nil {
		return
	}
	cam := scene.Camera
	rs := cam.Zoom
	drawables := b.planScene(scene)

	for i := range drawables {
		d := &drawables[i]
		switch d.Item.Kind {
		case render.ItemBuilding:
			b.drawBuilding(d, rs)
		case render.ItemShip:
			b.drawShip(d, rs)
		case render.ItemMarker:
			b.drawMarker(d, rs)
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
	case render.ItemShip:
		return b.resolveShip(it, cam)
	case render.ItemMarker:
		return resolveMarker(it, cam)
	default:
		return resolved{}, false
	}
}

func (b *Backend) resolveBuilding(it *render.DrawItem, cam Camera) (resolved, bool) {
	rs := cam.Zoom

	var img *ebiten.Image
	anchorX, anchorY := 0.0, 0.0
	hasAtlasAnchor := false
	hasTileAnchor := false

	if atlasImg, ax, ay, ok := b.atlasBuildingFrame(it); ok {
		img = atlasImg
		anchorX, anchorY = ax, ay
		hasAtlasAnchor = true
	} else if it.IsTree {
		img = b.atlas.Tree[cam.Rotation]
	} else if it.IsRoad {
		connections := render.RoadConnectionsForView(it.RoadConnections, it.ViewRotation)
		img = b.atlas.Road[strconv.Itoa(int(connections))]
		hasTileAnchor = true
	} else if imgs, ok := b.atlas.Buildings[core.BuildingType(it.BuildingType)]; ok {
		viewRot := (it.BuildingRot - cam.Rotation + 4) % 4
		img = imgs[viewRot]
	}
	if img == nil {
		return resolved{}, false
	}

	if !hasAtlasAnchor && !hasTileAnchor && anchorX == 0 {
		anchorX = float64(img.Bounds().Dx()) / 2
	}
	if !hasAtlasAnchor && !hasTileAnchor {
		if it.IsTree {
			anchorY = b.atlas.TreeFootY
		} else if !it.IsRoad {
			anchorY = b.atlas.FootprintY[core.BuildingType(it.BuildingType)]
		}
	}
	drawX, drawY := screenplan.BuildingAnchor(*it, anchorX, anchorY, cam)
	if !screenplan.RectVisible(drawX, drawY, float64(img.Bounds().Dx())*rs, float64(img.Bounds().Dy())*rs, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{img: img, drawX: drawX, drawY: drawY}, true
}

func (b *Backend) resolveShip(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	img := b.atlas.Ship[cam.Rotation]
	if img == nil {
		return resolved{}, false
	}
	centerX, centerY := screenplan.WorldToScreen(cam, it.WorldX, it.WorldY)
	width := float64(img.Bounds().Dx()) * cam.Zoom
	height := float64(img.Bounds().Dy()) * cam.Zoom
	if !screenplan.RectVisible(centerX-width/2, centerY-height/2, width, height, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{img: img, drawX: centerX, drawY: centerY}, true
}

func resolveMarker(it *render.DrawItem, cam render.Camera) (resolved, bool) {
	centerX, centerY := screenplan.WorldToScreen(cam, it.WorldX, it.WorldY)
	radius := markerRadius(it, cam.Zoom)
	if !screenplan.RectVisible(centerX-radius, centerY-radius, radius*2, radius*2, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{drawX: centerX, drawY: centerY}, true
}

func markerRadius(it *render.DrawItem, zoom float64) float64 {
	radius := it.Radius * zoom
	if radius < it.MinRadius {
		return it.MinRadius
	}
	return radius
}

// AtlasBuildingImage resolves an animation-atlas sprite to an image + pivot for
// callers outside the scene path (e.g. the build preview). Returns (nil,0,0) if
// unavailable.
func (b *Backend) AtlasBuildingImage(atlasID, buildingRotation, viewRotation, animationFrame int) (*ebiten.Image, float64, float64) {
	if b.atlas.Animations == nil {
		return nil, 0, 0
	}
	atlasRot := rotation.IntToRotation((buildingRotation - viewRotation + 4) % 4)
	byRotation, ok := b.atlas.Animations.Animations[atlasID]
	if !ok {
		return nil, 0, 0
	}
	anim := byRotation[atlasRot]
	if anim == nil || len(anim.Frames) == 0 {
		return nil, 0, 0
	}
	frame := animationFrame % len(anim.Frames)
	meta := anim.FrameMeta[frame]
	return anim.Frames[frame], float64(meta.PivotX), float64(meta.PivotY)
}

func (b *Backend) atlasBuildingFrame(it *render.DrawItem) (*ebiten.Image, float64, float64, bool) {
	if !it.HasVisual || b.atlas.Animations == nil {
		return nil, 0, 0, false
	}
	atlasRot := rotation.IntToRotation((it.BuildingRot - it.ViewRotation + 4) % 4)
	byRotation, ok := b.atlas.Animations.Animations[it.AtlasID]
	if !ok {
		return nil, 0, 0, false
	}
	anim := byRotation[atlasRot]
	if anim == nil || len(anim.Frames) == 0 {
		return nil, 0, 0, false
	}
	frame := it.Frame % len(anim.Frames)
	meta := anim.FrameMeta[frame]
	return anim.Frames[frame], float64(meta.PivotX), float64(meta.PivotY), true
}

func (b *Backend) drawBuilding(entry *renderplan.Entry[resolved], rs float64) {
	d := &entry.Drawable
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(rs, rs)
	op.GeoM.Translate(d.drawX, d.drawY)
	clr := drawItemRGBA(screenplan.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, entry.Item)
	if clr != (screenplan.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
		scaleWithRGBA(&op.ColorScale, clr)
	}
	b.target.DrawImage(d.img, op)
}

func (b *Backend) drawShip(entry *renderplan.Entry[resolved], rs float64) {
	d := &entry.Drawable
	it := entry.Item
	img := d.img
	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(iw)/2, -float64(ih)/2)
	op.GeoM.Scale(rs, rs)
	op.GeoM.Translate(d.drawX, d.drawY)
	if it.Selected {
		op.ColorScale.Scale(1.3, 1.3, 1.3, 1)
	} else if it.Shadowed {
		scaleWithRGBA(&op.ColorScale, screenplan.ShadeRGBA(
			screenplan.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			shadow,
		))
	}
	b.target.DrawImage(img, op)
}

func (b *Backend) drawMarker(entry *renderplan.Entry[resolved], rs float64) {
	d := &entry.Drawable
	it := entry.Item
	radius := float32(markerRadius(it, rs))
	clr := color.RGBA{R: it.MR, G: it.MG, B: it.MB, A: it.MA}
	vector.DrawFilledCircle(b.target, float32(d.drawX), float32(d.drawY), radius, clr, true)
}

func drawItemRGBA(base screenplan.RGBA, item *render.DrawItem) screenplan.RGBA {
	if item == nil {
		return base
	}
	return screenplan.DrawItemRGBA(base, *item)
}

func scaleWithRGBA(scale *ebiten.ColorScale, value screenplan.RGBA) {
	scale.Scale(
		float32(value.R)/0xff,
		float32(value.G)/0xff,
		float32(value.B)/0xff,
		float32(value.A)/0xff,
	)
}

// Camera aliases render.Camera for local brevity.
type Camera = render.Camera

const shadow = render.RadiusShadowScale
