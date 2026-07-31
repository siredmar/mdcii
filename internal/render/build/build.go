package build

import (
	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	buildinganimation "github.com/siredmar/mdcii-engine/internal/game/building/animation"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
)

// Shadower answers the radius-overlay dimming queries the builder needs. The
// host (which owns the radius overlay state) supplies it so this package stays
// free of overlay bookkeeping.
type Shadower interface {
	// BuildingShadowed reports whether a building footprint center (in map-tile
	// coordinates) is outside the active radius and should be dimmed.
	BuildingShadowed(centerX, centerY float64) bool
	// WorldPointShadowed reports whether a world-space pixel position is outside
	// the active radius.
	WorldPointShadowed(worldX, worldY float64) bool
}

// buildingEntry is the cached per-building render data (mirrors the former
// cmd/mdcii buildingRenderEntry). It is rebuilt only when the world changes.
type buildingEntry struct {
	id              ecs.EntityID
	pos             game.PositionComp
	building        game.BuildingComp
	visual          game.BuildingVisualComp
	hasVisual       bool
	nonBlocking     bool
	isRoad          bool
	roadConnections uint8
}

type tileKey struct{ X, Y int }

// SceneBuilder adapts a GameState into a Scene each frame. It caches the
// building render index (keyed by anchor tile) so actor collection avoids a
// full ECS re-query every frame; call Invalidate when buildings change.
type SceneBuilder struct {
	state      *game.GameState
	index      map[tileKey][]buildingEntry
	indexDirty bool
	scene      render.Scene
}

// NewSceneBuilder returns a builder bound to a GameState.
func NewSceneBuilder(state *game.GameState) *SceneBuilder {
	return &SceneBuilder{state: state, indexDirty: true}
}

// Invalidate marks the cached building render index stale (call after
// placing/deleting buildings, loading, or importing).
func (b *SceneBuilder) Invalidate() { b.indexDirty = true }

// Build produces the actor Scene for the given camera and shadow state.
func (b *SceneBuilder) Build(cam render.Camera, shadow Shadower) *render.Scene {
	b.scene.Camera = cam
	b.scene.Items = b.scene.Items[:0]
	b.scene.Items = b.buildings(b.scene.Items, cam, shadow)
	b.scene.Items = b.ships(b.scene.Items, shadow)
	b.scene.Items = b.fieldWorkers(b.scene.Items, shadow)
	b.scene.Items = b.carts(b.scene.Items, shadow)
	return &b.scene
}

func (b *SceneBuilder) ensureIndex() {
	if !b.indexDirty && b.index != nil {
		return
	}
	b.index = make(map[tileKey][]buildingEntry)
	world := b.state.World
	for _, id := range ecs.Query2Unsorted[game.PositionComp, game.BuildingComp](world) {
		pos, ok := ecs.GetComponent[game.PositionComp](world, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](world, id)
		if !ok {
			continue
		}
		x, y := b.anchorTile(id, pos, bc)
		entry := buildingEntry{id: id, pos: *pos, building: *bc}
		entry.isRoad = bc.Type == core.Road
		if road, ok := ecs.GetComponent[game.RoadComp](world, id); ok {
			entry.isRoad = true
			entry.roadConnections = road.Connections
		}
		if vis, ok := ecs.GetComponent[game.BuildingVisualComp](world, id); ok {
			entry.visual = *vis
			entry.hasVisual = true
		}
		if _, ok := ecs.GetComponent[game.NonBlockingComp](world, id); ok {
			entry.nonBlocking = true
		}
		key := tileKey{X: x, Y: y}
		b.index[key] = append(b.index[key], entry)
	}
	b.indexDirty = false
}

func (b *SceneBuilder) anchorTile(id ecs.EntityID, pos *game.PositionComp, bc *game.BuildingComp) (int, int) {
	ax, ay := pos.X, pos.Y
	world := b.state.World
	if vis, ok := ecs.GetComponent[game.BuildingVisualComp](world, id); ok && bc.Type != core.Tree && !b.isRoad(id, bc) {
		offX, offY := 0, 0
		if vis.HasAnchorOffset {
			offX, offY = vis.AnchorOffsetX, vis.AnchorOffsetY
		} else {
			if def, ok := b.state.BuildingDefinition(bc.Type); ok {
				offX, offY = layout.AnchorTileOffset(def.Width, def.Height, bc.Rotation)
			}
		}
		ax += offX
		ay += offY
	}
	return ax, ay
}

func (b *SceneBuilder) isRoad(id ecs.EntityID, bc *game.BuildingComp) bool {
	if bc != nil && bc.Type == core.Road {
		return true
	}
	_, ok := ecs.GetComponent[game.RoadComp](b.state.World, id)
	return ok
}

func (b *SceneBuilder) buildings(items []render.DrawItem, cam render.Camera, shadow Shadower) []render.DrawItem {
	b.ensureIndex()
	m := b.state.Map
	rot := cam.Rotation
	viewW, viewH := renderplan.RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		cam.X, cam.Y, cam.Zoom, viewW, viewH, cam.ScreenW, cam.ScreenH, renderplan.SpriteCullMargin)

	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := renderplan.ViewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			for _, entry := range b.index[tileKey{X: mx, Y: my}] {
				items = append(items, b.buildingItem(entry, cam, shadow, vx, vy))
			}
		}
	}
	return items
}

func (b *SceneBuilder) buildingItem(entry buildingEntry, cam render.Camera, shadow Shadower, vx, vy int) render.DrawItem {
	pos := entry.pos
	bc := entry.building
	layer := 1
	if entry.nonBlocking {
		layer = 0
	}
	shadowed := shadow.BuildingShadowed(
		float64(pos.X)+float64(bc.Width)/2-0.5,
		float64(pos.Y)+float64(bc.Height)/2-0.5,
	)
	// Read stock-driven frames live and resolve continuous frames from the
	// shared clock only for buildings that survived viewport culling.
	frame := entry.visual.AnimationFrame
	if entry.hasVisual {
		if cur, ok := ecs.GetComponent[game.BuildingVisualComp](b.state.World, entry.id); ok {
			frame = cur.AnimationFrame
			if animation, ok := ecs.GetComponent[game.BuildingAnimationComp](b.state.World, entry.id); ok {
				if timerTick, ok := b.state.AnimationTimerTick(animation.TimerID); ok {
					frame = buildinganimation.FrameAt(timerTick, *cur, *animation)
				}
			}
		}
	}
	drawOffsetY := 0.0
	if entry.hasVisual {
		drawOffsetY = float64(entry.visual.DrawOffsetY)
	}
	return render.DrawItem{
		Kind:            render.ItemBuilding,
		Depth:           game.BuildingDrawDepth(pos, bc, b.state.Map.Width, b.state.Map.Height, cam.Rotation),
		Layer:           layer,
		TileVX:          vx,
		TileVY:          vy,
		DrawOffsetY:     drawOffsetY,
		AtlasID:         entry.visual.AtlasID,
		Frame:           frame,
		HasVisual:       entry.hasVisual,
		BuildingRot:     bc.Rotation,
		ViewRotation:    cam.Rotation,
		BuildingID:      string(bc.Type),
		IsRoad:          entry.isRoad,
		RoadConnections: entry.roadConnections,
		IsTree:          bc.Type == core.Tree,
		Shadowed:        shadowed,
	}
}

func (b *SceneBuilder) ships(items []render.DrawItem, shadow Shadower) []render.DrawItem {
	world := b.state.World
	ids := ecs.Query2[game.ShipComp, game.WorldPosComp](world)
	for _, id := range ids {
		wp, ok := ecs.GetComponent[game.WorldPosComp](world, id)
		if !ok {
			continue
		}
		items = append(items, render.DrawItem{
			Kind:     render.ItemShip,
			Depth:    wp.Y,
			Layer:    2,
			WorldX:   wp.X,
			WorldY:   wp.Y,
			Selected: b.state.SelectedShip == id,
			Shadowed: shadow.WorldPointShadowed(wp.X, wp.Y),
		})
	}
	return items
}

func (b *SceneBuilder) fieldWorkers(items []render.DrawItem, shadow Shadower) []render.DrawItem {
	world := b.state.World
	ids := ecs.Query2[game.FieldWorkerComp, game.WorldPosComp](world)
	for _, id := range ids {
		wp, ok := ecs.GetComponent[game.WorldPosComp](world, id)
		if !ok {
			continue
		}
		r, g, bl, a := uint8(0x20), uint8(0x80), uint8(0xFF), uint8(0xFF)
		if shadow.WorldPointShadowed(wp.X, wp.Y) {
			r, g, bl = dim(r), dim(g), dim(bl)
		}
		items = append(items, render.DrawItem{
			Kind:      render.ItemMarker,
			Depth:     wp.Y,
			Layer:     2,
			WorldX:    wp.X,
			WorldY:    wp.Y,
			MR:        r,
			MG:        g,
			MB:        bl,
			MA:        a,
			Radius:    4,
			MinRadius: 3,
		})
	}
	return items
}

func (b *SceneBuilder) carts(items []render.DrawItem, shadow Shadower) []render.DrawItem {
	world := b.state.World
	ids := ecs.Query2[game.CartComp, game.WorldPosComp](world)
	for _, id := range ids {
		cart, ok := ecs.GetComponent[game.CartComp](world, id)
		if !ok || cart.State == game.CartIdle {
			continue
		}
		wp, ok := ecs.GetComponent[game.WorldPosComp](world, id)
		if !ok {
			continue
		}
		// Hub carts render red; producer-owned input collectors render yellow.
		r, g, bl, a := uint8(0xE0), uint8(0x20), uint8(0x20), uint8(0xFF)
		if cart.Kind == game.CartProducerCollector {
			r, g, bl = 0xF5, 0xD0, 0x20
		}
		if shadow.WorldPointShadowed(wp.X, wp.Y) {
			r, g, bl = dim(r), dim(g), dim(bl)
		}
		items = append(items, render.DrawItem{
			Kind:      render.ItemMarker,
			Depth:     wp.Y,
			Layer:     2,
			WorldX:    wp.X,
			WorldY:    wp.Y,
			MR:        r,
			MG:        g,
			MB:        bl,
			MA:        a,
			Radius:    4,
			MinRadius: 3,
		})
	}
	return items
}

func dim(c uint8) uint8 { return uint8(float64(c) * render.RadiusShadowScale) }
