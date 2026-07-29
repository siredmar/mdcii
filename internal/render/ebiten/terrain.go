//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
	renderplan "github.com/siredmar/mdcii-engine/internal/render/plan"
	screenplan "github.com/siredmar/mdcii-engine/internal/render/plan/screen"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

// TerrainChunkSize is the width/height in tiles of one cached terrain chunk.
const TerrainChunkSize = 16

type chunkKey struct{ X, Y int }

type terrainChunk struct {
	img          *ebiten.Image
	minSX, minSY float64
	maxSX, maxSY float64
}

// TerrainRenderer bakes terrain tiles into cached chunk images (per rotation)
// and blits the visible ones. It is a backend-specific pass because the chunk
// cache holds GPU images; terrain is not part of the neutral scene.
type TerrainRenderer struct {
	m      *mapgen.GameMap
	atlas  tileImages
	chunks map[int]map[chunkKey]terrainChunk
}

// tileImages is the subset of the sprite atlas the terrain pass needs.
type tileImages interface {
	Tile(name string) *ebiten.Image
}

// NewTerrainRenderer binds a terrain renderer to a map and tile-image source.
func NewTerrainRenderer(m *mapgen.GameMap, tiles tileImages) *TerrainRenderer {
	return &TerrainRenderer{m: m, atlas: tiles, chunks: make(map[int]map[chunkKey]terrainChunk)}
}

// Invalidate drops all cached chunks (call on map change or tileset switch).
func (t *TerrainRenderer) Invalidate() {
	t.chunks = make(map[int]map[chunkKey]terrainChunk)
}

// Draw renders the visible terrain for the given camera onto target.
func (t *TerrainRenderer) Draw(target *ebiten.Image, cam render.Camera) {
	rot := cam.Rotation
	viewW, viewH := renderplan.RotatedMapSize(t.m.Width, t.m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := renderplan.VisibleViewTileRangeWithMargin(
		cam.X, cam.Y, cam.Zoom, viewW, viewH, cam.ScreenW, cam.ScreenH, renderplan.TerrainCullMargin)
	rs := cam.Zoom
	cacheRot := (4 - rot) % 4
	for chunkMinVY := (minVY / TerrainChunkSize) * TerrainChunkSize; chunkMinVY <= maxVY; chunkMinVY += TerrainChunkSize {
		for chunkMinVX := (minVX / TerrainChunkSize) * TerrainChunkSize; chunkMinVX <= maxVX; chunkMinVX += TerrainChunkSize {
			chunk := t.chunk(cacheRot, chunkMinVX, chunkMinVY)
			if chunk.img == nil {
				continue
			}
			drawX, drawY := screenplan.WorldToScreen(cam, chunk.minSX, chunk.minSY)
			w := (chunk.maxSX - chunk.minSX) * rs
			h := (chunk.maxSY - chunk.minSY) * rs
			if !screenplan.RectVisible(drawX, drawY, w, h, cam.ScreenW, cam.ScreenH) {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(rs, rs)
			op.GeoM.Translate(drawX, drawY)
			target.DrawImage(chunk.img, op)
		}
	}
}

func (t *TerrainRenderer) chunk(rot, minVX, minVY int) terrainChunk {
	if t.chunks[rot] == nil {
		t.chunks[rot] = make(map[chunkKey]terrainChunk)
	}
	key := chunkKey{X: minVX, Y: minVY}
	if c, ok := t.chunks[rot][key]; ok {
		return c
	}
	viewW, viewH := renderplan.RotatedMapSize(t.m.Width, t.m.Height, rot)
	maxVX := min(viewW-1, minVX+TerrainChunkSize-1)
	maxVY := min(viewH-1, minVY+TerrainChunkSize-1)
	c := t.buildChunk(rot, minVX, maxVX, minVY, maxVY)
	t.chunks[rot][key] = c
	return c
}

func (t *TerrainRenderer) buildChunk(rot, minVX, maxVX, minVY, maxVY int) terrainChunk {
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	minSX, minSY := math.Inf(1), math.Inf(1)
	maxSX, maxSY := math.Inf(-1), math.Inf(-1)
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			sx, sy := projection.Project(vx, vy, 0)
			minSX = math.Min(minSX, sx-float64(assetmodel.TileWidth)/2)
			minSY = math.Min(minSY, sy)
			maxSX = math.Max(maxSX, sx+float64(assetmodel.TileWidth)/2)
			maxSY = math.Max(maxSY, sy+float64(assetmodel.TileHeight))
		}
	}

	img := ebiten.NewImage(int(math.Ceil(maxSX-minSX)), int(math.Ceil(maxSY-minSY)))
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := renderplan.ViewTileToMapTile(vx, vy, t.m.Width, t.m.Height, rot)
			tileImg := t.tileImage(t.m.GetTile(mx, my))
			if tileImg == nil {
				continue
			}
			sx, sy := projection.Project(vx, vy, 0)
			op := &ebiten.DrawImageOptions{}
			bw := tileImg.Bounds().Dx()
			bh := tileImg.Bounds().Dy()
			if bw > 0 && bh > 0 {
				op.GeoM.Scale(float64(assetmodel.TileWidth)/float64(bw), float64(assetmodel.TileHeight)/float64(bh))
			}
			op.GeoM.Translate(-float64(assetmodel.TileWidth)/2, 0)
			op.GeoM.Translate(sx-minSX, sy-minSY)
			img.DrawImage(tileImg, op)
		}
	}

	return terrainChunk{img: img, minSX: minSX, minSY: minSY, maxSX: maxSX, maxSY: maxSY}
}

func (t *TerrainRenderer) tileImage(tile mapgen.TileType) *ebiten.Image {
	switch tile {
	case mapgen.TileWater:
		return t.atlas.Tile("water")
	case mapgen.TileGrass:
		return t.atlas.Tile("grass")
	case mapgen.TileSand:
		return t.atlas.Tile("sand")
	case mapgen.TileForest:
		return t.atlas.Tile("grass")
	default:
		return nil
	}
}
