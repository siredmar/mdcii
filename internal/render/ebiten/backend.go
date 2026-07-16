//go:build !raylib && !headless

// Package ebiten draws backend-neutral render scenes with Ebiten. It
// resolves each render.DrawItem to an *ebiten.Image (via the sprite atlas) and
// blits it, reproducing the original cmd/mdcii draw math exactly.
package ebiten

import (
	"image/color"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	gfx "github.com/siredmar/mdcii-engine/internal/asset/ebiten/sprite"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	iso "github.com/siredmar/mdcii-engine/internal/render/plan/isometric"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

// Backend draws a render.Scene onto an ebiten target using the sprite atlas.
type Backend struct {
	atlas     *gfx.SpriteAtlas
	deepWater *deepWaterRenderer
	target    *ebiten.Image
	drawables []resolved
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

// resolved is an item paired with its resolved sprite + anchor, ready to draw.
type resolved struct {
	item    *render.DrawItem
	img     *ebiten.Image
	anchorX float64
	anchorY float64
	drawX   float64
	drawY   float64
}

// DrawScene sorts the scene's items by (depth, layer) and draws them.
func (b *Backend) DrawScene(scene *render.Scene) {
	if b.target == nil {
		return
	}
	cam := scene.Camera
	rs := cam.Zoom

	// Resolve + cull first so the sort only touches drawable items.
	drawables := b.drawables[:0]
	for i := range scene.Items {
		it := &scene.Items[i]
		switch it.Kind {
		case render.ItemBuilding:
			if r, ok := b.resolveBuilding(it, cam); ok {
				drawables = append(drawables, r)
			}
		case render.ItemShip, render.ItemMarker:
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
			b.drawBuilding(d, rs)
		case render.ItemShip:
			b.drawShip(d.item, cam, rs)
		case render.ItemMarker:
			b.drawMarker(d.item, cam, rs)
		}
	}
}

func (b *Backend) resolveBuilding(it *render.DrawItem, cam Camera) (resolved, bool) {
	rs := cam.Zoom
	sx, sy := iso.TileToScreen(it.TileVX, it.TileVY, 0)
	drawX := (sx - cam.X) * rs
	drawY := (sy - cam.Y) * rs
	if it.HasVisual {
		drawY += it.DrawOffsetY * rs
	}
	if !renderplan.AnchorNearScreen(drawX, drawY, rs, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}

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
		img = b.atlas.Road["straight_h"]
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
	if !renderplan.SpriteIntersectsScreen(drawX, drawY, anchorX, anchorY, img.Bounds().Dx(), img.Bounds().Dy(), rs, cam.ScreenW, cam.ScreenH) {
		return resolved{}, false
	}
	return resolved{item: it, img: img, anchorX: anchorX, anchorY: anchorY, drawX: drawX, drawY: drawY}, true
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

func (b *Backend) drawBuilding(d *resolved, rs float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-(d.anchorX + float64(assetmodel.TileWidth)/2), -d.anchorY)
	op.GeoM.Scale(rs, rs)
	op.GeoM.Translate(d.drawX, d.drawY)
	if d.item.TintA != 0 {
		op.ColorScale.Scale(
			float32(d.item.TintR)/255,
			float32(d.item.TintG)/255,
			float32(d.item.TintB)/255,
			float32(d.item.TintA)/255,
		)
	}
	if d.item.Shadowed {
		op.ColorScale.Scale(shadow, shadow, shadow, 1)
	}
	b.target.DrawImage(d.img, op)
}

func (b *Backend) drawShip(it *render.DrawItem, cam Camera, rs float64) {
	img := b.atlas.Ship[cam.Rotation]
	if img == nil {
		return
	}
	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	drawX := (it.WorldX - cam.X) * rs
	drawY := (it.WorldY - cam.Y) * rs
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(iw)/2, -float64(ih)/2)
	op.GeoM.Scale(rs, rs)
	op.GeoM.Translate(drawX, drawY)
	if it.Selected {
		op.ColorScale.Scale(1.3, 1.3, 1.3, 1)
	} else if it.Shadowed {
		op.ColorScale.Scale(shadow, shadow, shadow, 1)
	}
	b.target.DrawImage(img, op)
}

func (b *Backend) drawMarker(it *render.DrawItem, cam Camera, rs float64) {
	drawX := (it.WorldX - cam.X) * rs
	drawY := (it.WorldY - cam.Y) * rs
	radius := float32(it.Radius * rs)
	if radius < float32(it.MinRadius) {
		radius = float32(it.MinRadius)
	}
	clr := color.RGBA{R: it.MR, G: it.MG, B: it.MB, A: it.MA}
	vector.DrawFilledCircle(b.target, float32(drawX), float32(drawY), radius, clr, true)
}

// Camera aliases render.Camera for local brevity.
type Camera = render.Camera

const shadow = render.RadiusShadowScale
