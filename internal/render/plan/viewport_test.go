package plan

import (
	"os"
	"path/filepath"
	"testing"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	atlaspkg "github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	originalsave "github.com/siredmar/mdcii-engine/internal/game/load/anno1602"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/game/shipping"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

const (
	benchScreenW          = 1280
	benchScreenH          = 720
	benchTerrainChunkSize = 16
)

type tileKey struct {
	X int
	Y int
}

type buildingRenderEntry struct {
	id             ecs.EntityID
	pos            game.PositionComp
	building       game.BuildingComp
	visual         game.BuildingVisualComp
	hasVisual      bool
	animatedVisual bool
}

type benchViewport struct {
	state *game.GameState
	camX  float64
	camY  float64
	zoom  float64
	index map[tileKey][]buildingRenderEntry
}

func TestViewTileToMapTileInvertsRotateTile(t *testing.T) {
	mapW, mapH := 7, 5
	for rot := 0; rot < 4; rot++ {
		for my := 0; my < mapH; my++ {
			for mx := 0; mx < mapW; mx++ {
				vx, vy := isometric.RotateTile(mx, my, mapW, mapH, rot)
				gotX, gotY := ViewTileToMapTile(vx, vy, mapW, mapH, rot)
				if gotX != mx || gotY != my {
					t.Fatalf("rotation %d ViewTileToMapTile(%d,%d) = (%d,%d), want (%d,%d)", rot, vx, vy, gotX, gotY, mx, my)
				}
			}
		}
	}
}

func TestVisibleViewTileRangeClampsToMap(t *testing.T) {
	minX, maxX, minY, maxY := VisibleViewTileRange(0, 0, 1, 10, 8, benchScreenW, benchScreenH)
	if minX < 0 || minY < 0 || maxX >= 10 || maxY >= 8 {
		t.Fatalf("range = (%d,%d,%d,%d), want clamped to 10x8", minX, maxX, minY, maxY)
	}
	if minX > maxX || minY > maxY {
		t.Fatalf("range = (%d,%d,%d,%d), want non-empty", minX, maxX, minY, maxY)
	}
}

func TestSpriteIntersectsScreen(t *testing.T) {
	tests := []struct {
		name  string
		drawX float64
		drawY float64
		want  bool
	}{
		{name: "center", drawX: benchScreenW / 2, drawY: benchScreenH / 2, want: true},
		{name: "just left but overlapping", drawX: 8, drawY: 100, want: true},
		{name: "off left", drawX: -200, drawY: 100, want: false},
		{name: "off bottom", drawX: 100, drawY: benchScreenH + 200, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SpriteIntersectsScreen(tt.drawX, tt.drawY, 32, 64, 96, 128, 1, benchScreenW, benchScreenH)
			if got != tt.want {
				t.Fatalf("SpriteIntersectsScreen() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnchorNearScreen(t *testing.T) {
	if !AnchorNearScreen(-SpriteCullMargin, benchScreenH/2, 1, benchScreenW, benchScreenH) {
		t.Fatal("anchor at cull margin should be visible")
	}
	if AnchorNearScreen(-(SpriteCullMargin + 1), benchScreenH/2, 1, benchScreenW, benchScreenH) {
		t.Fatal("anchor beyond cull margin should be hidden")
	}
	if !AnchorNearScreen(benchScreenW+SpriteCullMargin/2, benchScreenH+SpriteCullMargin/2, 1, benchScreenW, benchScreenH) {
		t.Fatal("anchor inside positive cull margin should be visible")
	}
}

func TestLastgameSpriteCullMarginMatchesLegacyVisibleFrames(t *testing.T) {
	v := testLastgame(t)
	atlasObj := testsupport.LoadGfxAtlas(t, "/home/armin/games/anno1602")

	legacyVisible, legacyCandidates := resolveVisibleLastgameAtlasFrames(v, atlasObj, 1024)
	currentVisible, currentCandidates := resolveVisibleLastgameAtlasFrames(v, atlasObj, SpriteCullMargin)
	if currentVisible != legacyVisible {
		t.Fatalf("visible frames with margin %d = %d, want legacy margin visible count %d", SpriteCullMargin, currentVisible, legacyVisible)
	}
	if currentCandidates >= legacyCandidates {
		t.Fatalf("candidates with margin %d = %d, want less than legacy %d", SpriteCullMargin, currentCandidates, legacyCandidates)
	}
}

func TestLastgameTerrainCullMarginMatchesLegacyDrawnTiles(t *testing.T) {
	v := testLastgame(t)
	legacyDrawn, legacyCandidates := resolveVisibleLastgameTerrainTiles(v, 512)
	currentDrawn, currentCandidates := resolveVisibleLastgameTerrainTiles(v, TerrainCullMargin)
	if currentDrawn != legacyDrawn {
		t.Fatalf("drawn terrain tiles with margin %d = %d, want legacy margin drawn count %d", TerrainCullMargin, currentDrawn, legacyDrawn)
	}
	if currentCandidates >= legacyCandidates {
		t.Fatalf("terrain candidates with margin %d = %d, want less than legacy %d", TerrainCullMargin, currentCandidates, legacyCandidates)
	}
}

func TestLastgameTerrainChunksReduceDrawSubmissions(t *testing.T) {
	v := testLastgame(t)
	drawnTiles, _ := resolveVisibleLastgameTerrainTiles(v, TerrainCullMargin)
	chunks, coveredTiles := resolveVisibleLastgameTerrainChunks(v, TerrainCullMargin)
	if chunks == 0 {
		t.Fatal("expected visible terrain chunks")
	}
	if chunks >= drawnTiles {
		t.Fatalf("visible terrain chunks = %d, want less than tile draws %d", chunks, drawnTiles)
	}
	if coveredTiles < drawnTiles {
		t.Fatalf("chunk covered tiles = %d, want at least drawn tiles %d", coveredTiles, drawnTiles)
	}
}

func BenchmarkUpdateLastgameSystems(b *testing.B) {
	v := benchmarkLastgame(b)
	shippingSystem := shipping.New()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v.state.UpdateProduction(1.0 / 60.0)
		v.state.UpdateBuildingAnimations(1.0 / 60.0)
		v.state.UpdateCarts(1.0 / 60.0)
		shippingSystem.Update(v.state, 1.0/60.0)
	}
}

func BenchmarkResolveVisibleLastgameAtlasFrames(b *testing.B) {
	v := benchmarkLastgame(b)
	atlasObj := testsupport.LoadGfxAtlas(b, "/home/armin/games/anno1602")
	visibleFrames, candidates := resolveVisibleLastgameAtlasFrames(v, atlasObj, SpriteCullMargin)
	if visibleFrames == 0 {
		b.Fatal("expected visible atlas frames in lastgame viewport")
	}
	visibleSheets := countVisibleLastgameAtlasSheets(v, atlasObj, SpriteCullMargin)

	total := 0
	totalCandidates := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		visibleFrames, candidates = resolveVisibleLastgameAtlasFrames(v, atlasObj, SpriteCullMargin)
		total += visibleFrames
		totalCandidates += candidates
	}
	if total == 0 {
		b.Fatal("expected visible atlas frames")
	}
	b.ReportMetric(float64(total)/float64(b.N), "visible_frames/op")
	b.ReportMetric(float64(totalCandidates)/float64(b.N), "candidates/op")
	b.ReportMetric(float64(visibleSheets), "visible_sheets")
}

func BenchmarkResolveVisibleLastgameTerrainTiles(b *testing.B) {
	v := benchmarkLastgame(b)
	drawn, candidates := resolveVisibleLastgameTerrainTiles(v, TerrainCullMargin)
	if drawn == 0 {
		b.Fatal("expected visible terrain tiles in lastgame viewport")
	}

	totalDrawn := 0
	totalCandidates := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		drawn, candidates = resolveVisibleLastgameTerrainTiles(v, TerrainCullMargin)
		totalDrawn += drawn
		totalCandidates += candidates
	}
	if totalDrawn == 0 {
		b.Fatal("expected visible terrain tiles")
	}
	b.ReportMetric(float64(totalDrawn)/float64(b.N), "drawn_tiles/op")
	b.ReportMetric(float64(totalCandidates)/float64(b.N), "candidates/op")
}

func BenchmarkResolveVisibleLastgameTerrainChunks(b *testing.B) {
	v := benchmarkLastgame(b)
	chunks, tiles := resolveVisibleLastgameTerrainChunks(v, TerrainCullMargin)
	if chunks == 0 {
		b.Fatal("expected visible terrain chunks in lastgame viewport")
	}

	totalChunks := 0
	totalTiles := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chunks, tiles = resolveVisibleLastgameTerrainChunks(v, TerrainCullMargin)
		totalChunks += chunks
		totalTiles += tiles
	}
	if totalChunks == 0 {
		b.Fatal("expected visible terrain chunks")
	}
	b.ReportMetric(float64(totalChunks)/float64(b.N), "chunks/op")
	b.ReportMetric(float64(totalTiles)/float64(b.N), "covered_tiles/op")
}

func benchmarkLastgame(b *testing.B) *benchViewport {
	b.Helper()
	return loadLastgame(b)
}

func testLastgame(t *testing.T) *benchViewport {
	t.Helper()
	return loadLastgame(t)
}

type testingTB interface {
	Helper()
	Skipf(string, ...any)
	Fatalf(string, ...any)
}

func loadLastgame(tb testingTB) *benchViewport {
	tb.Helper()
	gameDir := "/home/armin/games/anno1602"
	savePath := filepath.Join(gameDir, "SAVEGAME", "lastgame.gam")
	if _, err := os.Stat(savePath); err != nil {
		tb.Skipf("original savegame not available: %v", err)
	}

	state, err := originalsave.LoadGameState(originalsave.Options{
		GameDir: gameDir,
		GamPath: savePath,
	})
	if err != nil {
		tb.Fatalf("load original savegame: %v", err)
	}
	cx, cy := viewportTestProjection().Project(state.Map.Width/2, state.Map.Height/2, 0)
	return &benchViewport{
		state: state,
		camX:  cx - float64(benchScreenW)/2,
		camY:  cy - float64(benchScreenH)/2,
		zoom:  1,
		index: buildRenderIndex(state),
	}
}

func buildRenderIndex(state *game.GameState) map[tileKey][]buildingRenderEntry {
	index := make(map[tileKey][]buildingRenderEntry)
	ids := state.World.QueryUnsorted("game.PositionComp", "game.BuildingComp")
	for _, id := range ids {
		pos, ok := ecs.GetComponent[game.PositionComp](state.World, id)
		if !ok {
			continue
		}
		bc, ok := ecs.GetComponent[game.BuildingComp](state.World, id)
		if !ok {
			continue
		}
		x, y := buildingRenderAnchorTile(state.World, id, pos, bc)
		entry := buildingRenderEntry{
			id:       id,
			pos:      *pos,
			building: *bc,
		}
		if vis, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id); ok {
			entry.visual = *vis
			entry.hasVisual = true
			_, entry.animatedVisual = ecs.GetComponent[game.BuildingAnimationComp](state.World, id)
		}
		index[tileKey{X: x, Y: y}] = append(index[tileKey{X: x, Y: y}], entry)
	}
	return index
}

func buildingRenderAnchorTile(world *ecs.World, id ecs.EntityID, pos *game.PositionComp, bc *game.BuildingComp) (int, int) {
	anchorTileX, anchorTileY := pos.X, pos.Y
	if vis, ok := ecs.GetComponent[game.BuildingVisualComp](world, id); ok && bc.Type != core.Tree && bc.Type != core.Road {
		offX, offY := 0, 0
		if vis.HasAnchorOffset {
			offX, offY = vis.AnchorOffsetX, vis.AnchorOffsetY
		} else {
			def := core.BuildingDefs[bc.Type]
			offX, offY = layout.AnchorTileOffset(def.Width, def.Height, bc.Rotation)
		}
		anchorTileX += offX
		anchorTileY += offY
	}
	return anchorTileX, anchorTileY
}

func resolveVisibleLastgameAtlasFrames(v *benchViewport, atlasObj *atlaspkg.TextureAtlas, margin float64) (int, int) {
	rot := v.state.Rotation
	m := v.state.Map

	viewW, viewH := RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := VisibleViewTileRangeWithMargin(v.camX, v.camY, v.zoom, viewW, viewH, benchScreenW, benchScreenH, margin)
	visible := 0
	candidates := 0
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := ViewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			for _, entry := range v.index[tileKey{X: mx, Y: my}] {
				candidates++
				if resolvesVisibleAtlasFrame(v, atlasObj, entry, rot, vx, vy) {
					visible++
				}
			}
		}
	}
	return visible, candidates
}

func resolvesVisibleAtlasFrame(v *benchViewport, atlasObj *atlaspkg.TextureAtlas, entry buildingRenderEntry, viewRotation, vx, vy int) bool {
	if !entry.hasVisual {
		return false
	}
	bc := entry.building
	vis := entry.visual
	if entry.animatedVisual {
		if current, ok := ecs.GetComponent[game.BuildingVisualComp](v.state.World, entry.id); ok {
			vis.AnimationFrame = current.AnimationFrame
		}
	}
	sx, sy := viewportTestProjection().Project(vx, vy, 0)
	drawX := (sx - v.camX) * v.zoom
	drawY := (sy - v.camY) * v.zoom
	drawY += float64(vis.DrawOffsetY) * v.zoom
	if !AnchorNearScreen(drawX, drawY, v.zoom, benchScreenW, benchScreenH) {
		return false
	}

	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		return false
	}
	atlasRot := rotation.IntToRotation((bc.Rotation - viewRotation + 4) % 4)
	anim := atlasImage.Animations[atlasRot]
	if anim == nil || len(anim.Images) == 0 {
		return false
	}
	frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
	meta := frame.Metadata
	return SpriteIntersectsScreen(drawX, drawY, float64(meta.PivotX), float64(meta.PivotY), meta.Width, meta.Height, v.zoom, benchScreenW, benchScreenH)
}

func countVisibleLastgameAtlasSheets(v *benchViewport, atlasObj *atlaspkg.TextureAtlas, margin float64) int {
	rot := v.state.Rotation
	m := v.state.Map

	viewW, viewH := RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := VisibleViewTileRangeWithMargin(v.camX, v.camY, v.zoom, viewW, viewH, benchScreenW, benchScreenH, margin)
	sheets := make(map[int]struct{})
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := ViewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			for _, entry := range v.index[tileKey{X: mx, Y: my}] {
				if sheet, ok := visibleAtlasSheet(v, atlasObj, entry, rot, vx, vy); ok {
					sheets[sheet] = struct{}{}
				}
			}
		}
	}
	return len(sheets)
}

func visibleAtlasSheet(v *benchViewport, atlasObj *atlaspkg.TextureAtlas, entry buildingRenderEntry, viewRotation, vx, vy int) (int, bool) {
	if !entry.hasVisual {
		return 0, false
	}
	bc := entry.building
	vis := entry.visual
	if entry.animatedVisual {
		if current, ok := ecs.GetComponent[game.BuildingVisualComp](v.state.World, entry.id); ok {
			vis.AnimationFrame = current.AnimationFrame
		}
	}
	sx, sy := viewportTestProjection().Project(vx, vy, 0)
	drawX := (sx - v.camX) * v.zoom
	drawY := (sy - v.camY) * v.zoom
	drawY += float64(vis.DrawOffsetY) * v.zoom
	if !AnchorNearScreen(drawX, drawY, v.zoom, benchScreenW, benchScreenH) {
		return 0, false
	}

	atlasImage, ok := atlasObj.ImagesMeta[vis.AtlasID]
	if !ok {
		return 0, false
	}
	atlasRot := rotation.IntToRotation((bc.Rotation - viewRotation + 4) % 4)
	anim := atlasImage.Animations[atlasRot]
	if anim == nil || len(anim.Images) == 0 {
		return 0, false
	}
	frame := anim.Images[vis.AnimationFrame%len(anim.Images)]
	meta := frame.Metadata
	if !SpriteIntersectsScreen(drawX, drawY, float64(meta.PivotX), float64(meta.PivotY), meta.Width, meta.Height, v.zoom, benchScreenW, benchScreenH) {
		return 0, false
	}
	return meta.PNGIndex, true
}

func resolveVisibleLastgameTerrainTiles(v *benchViewport, margin float64) (int, int) {
	rot := v.state.Rotation
	m := v.state.Map
	viewW, viewH := RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := VisibleViewTileRangeWithMargin(v.camX, v.camY, v.zoom, viewW, viewH, benchScreenW, benchScreenH, margin)

	drawn := 0
	candidates := 0
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			candidates++
			sx, sy := viewportTestProjection().Project(vx, vy, 0)
			drawX := (sx - v.camX) * v.zoom
			drawY := (sy - v.camY) * v.zoom
			if drawX < -float64(assetmodel.TileWidth)*v.zoom || drawX > float64(benchScreenW)+float64(assetmodel.TileWidth)*v.zoom {
				continue
			}
			if drawY < -float64(assetmodel.TileHeight)*v.zoom*2 || drawY > float64(benchScreenH)+float64(assetmodel.TileHeight)*v.zoom*2 {
				continue
			}
			drawn++
		}
	}
	return drawn, candidates
}

func resolveVisibleLastgameTerrainChunks(v *benchViewport, margin float64) (int, int) {
	rot := v.state.Rotation
	m := v.state.Map
	viewW, viewH := RotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := VisibleViewTileRangeWithMargin(v.camX, v.camY, v.zoom, viewW, viewH, benchScreenW, benchScreenH, margin)

	chunks := 0
	coveredTiles := 0
	for chunkMinVY := 0; chunkMinVY < viewH; chunkMinVY += benchTerrainChunkSize {
		chunkMaxVY := min(viewH-1, chunkMinVY+benchTerrainChunkSize-1)
		for chunkMinVX := 0; chunkMinVX < viewW; chunkMinVX += benchTerrainChunkSize {
			chunkMaxVX := min(viewW-1, chunkMinVX+benchTerrainChunkSize-1)
			if chunkMaxVX < minVX || chunkMinVX > maxVX || chunkMaxVY < minVY || chunkMinVY > maxVY {
				continue
			}
			minSX, minSY, maxSX, maxSY := terrainChunkScreenBounds(chunkMinVX, chunkMaxVX, chunkMinVY, chunkMaxVY)
			drawX := (minSX - v.camX) * v.zoom
			drawY := (minSY - v.camY) * v.zoom
			w := (maxSX - minSX) * v.zoom
			h := (maxSY - minSY) * v.zoom
			if drawX+w < 0 || drawY+h < 0 || drawX > float64(benchScreenW) || drawY > float64(benchScreenH) {
				continue
			}
			chunks++
			coveredTiles += (chunkMaxVX - chunkMinVX + 1) * (chunkMaxVY - chunkMinVY + 1)
		}
	}
	return chunks, coveredTiles
}

func terrainChunkScreenBounds(minVX, maxVX, minVY, maxVY int) (float64, float64, float64, float64) {
	minSX, minSY := 1e30, 1e30
	maxSX, maxSY := -1e30, -1e30
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			sx, sy := viewportTestProjection().Project(vx, vy, 0)
			minSX = min(minSX, sx-float64(assetmodel.TileWidth)/2)
			minSY = min(minSY, sy)
			maxSX = max(maxSX, sx+float64(assetmodel.TileWidth)/2)
			maxSY = max(maxSY, sy+float64(assetmodel.TileHeight))
		}
	}
	return minSX, minSY, maxSX, maxSY
}

func viewportTestProjection() isometric.Projection {
	return isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
}
