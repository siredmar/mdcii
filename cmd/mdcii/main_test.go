package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/gfx"
	"github.com/siredmar/mdcii-engine/internal/iso"
	"github.com/siredmar/mdcii-engine/internal/originalsave"
	atlaspkg "github.com/siredmar/mdcii-engine/pkg/texture/atlas"
	"github.com/siredmar/mdcii-engine/pkg/world/rotation"
)

func TestViewTileToMapTileInvertsRotateTile(t *testing.T) {
	mapW, mapH := 7, 5
	for rot := 0; rot < 4; rot++ {
		for my := 0; my < mapH; my++ {
			for mx := 0; mx < mapW; mx++ {
				vx, vy := iso.RotateTile(mx, my, mapW, mapH, rot)
				gotX, gotY := viewTileToMapTile(vx, vy, mapW, mapH, rot)
				if gotX != mx || gotY != my {
					t.Fatalf("rotation %d viewTileToMapTile(%d,%d) = (%d,%d), want (%d,%d)", rot, vx, vy, gotX, gotY, mx, my)
				}
			}
		}
	}
}

func TestVisibleViewTileRangeClampsToMap(t *testing.T) {
	minX, maxX, minY, maxY := visibleViewTileRange(0, 0, 1, 10, 8)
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
		{name: "center", drawX: screenW / 2, drawY: screenH / 2, want: true},
		{name: "just left but overlapping", drawX: 8, drawY: 100, want: true},
		{name: "off left", drawX: -200, drawY: 100, want: false},
		{name: "off bottom", drawX: 100, drawY: screenH + 200, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := spriteIntersectsScreen(tt.drawX, tt.drawY, 32, 64, 96, 128, 1)
			if got != tt.want {
				t.Fatalf("spriteIntersectsScreen() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnchorNearScreen(t *testing.T) {
	if !anchorNearScreen(-1024, screenH/2, 1) {
		t.Fatal("anchor at cull margin should be visible")
	}
	if anchorNearScreen(-1025, screenH/2, 1) {
		t.Fatal("anchor beyond cull margin should be hidden")
	}
	if !anchorNearScreen(screenW+512, screenH+512, 1) {
		t.Fatal("anchor inside positive cull margin should be visible")
	}
}

func BenchmarkCollectBuildingDrawsLastgame(b *testing.B) {
	g := benchmarkLastgame(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = g.collectBuildingDraws()
	}
}

func BenchmarkUpdateBuildingAnimationsLastgame(b *testing.B) {
	g := benchmarkLastgame(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.state.UpdateBuildingAnimations(1.0 / 60.0)
	}
}

func BenchmarkResolveVisibleLastgameAtlasFrames(b *testing.B) {
	g := benchmarkLastgame(b)
	atlasObj, err := atlaspkg.LoadAtlasFromJSON(filepath.Join("..", "..", "assets", "gfx-stadtfld.json"))
	if err != nil {
		b.Fatalf("load atlas metadata: %v", err)
	}
	visibleFrames, candidates := resolveVisibleLastgameAtlasFrames(g, atlasObj)
	if visibleFrames == 0 {
		b.Fatal("expected visible atlas frames in lastgame viewport")
	}

	total := 0
	totalCandidates := 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		visibleFrames, candidates = resolveVisibleLastgameAtlasFrames(g, atlasObj)
		total += visibleFrames
		totalCandidates += candidates
	}
	if total == 0 {
		b.Fatal("expected visible atlas frames")
	}
	b.ReportMetric(float64(total)/float64(b.N), "visible_frames/op")
	b.ReportMetric(float64(totalCandidates)/float64(b.N), "candidates/op")
}

func benchmarkLastgame(b *testing.B) *Game {
	b.Helper()

	gameDir := "/home/armin/games/anno1602"
	savePath := filepath.Join(gameDir, "SAVEGAME", "lastgame.gam")
	if _, err := os.Stat(savePath); err != nil {
		b.Skipf("original savegame not available: %v", err)
	}

	state, err := originalsave.LoadGameState(originalsave.Options{
		GameDir: gameDir,
		GamPath: savePath,
	})
	if err != nil {
		b.Fatalf("load original savegame: %v", err)
	}
	cx, cy := iso.TileToScreen(state.Map.Width/2, state.Map.Height/2, 0)
	g := &Game{
		state: state,
		atlas: &gfx.SpriteAtlas{},
		camX:  cx - float64(screenW)/2,
		camY:  cy - float64(screenH)/2,
		zoom:  1,
	}
	g.markBuildingRenderIndexDirty()
	return g
}

func resolveVisibleLastgameAtlasFrames(g *Game, atlasObj *atlaspkg.TextureAtlas) (int, int) {
	rot := g.state.Rotation
	m := g.state.Map

	g.ensureBuildingRenderIndex()
	viewW, viewH := rotatedMapSize(m.Width, m.Height, (4-rot)%4)
	minVX, maxVX, minVY, maxVY := visibleViewTileRangeWithMargin(g.camX, g.camY, g.zoom, viewW, viewH, 1024)
	visible := 0
	candidates := 0
	for vy := minVY; vy <= maxVY; vy++ {
		for vx := minVX; vx <= maxVX; vx++ {
			mx, my := viewTileToMapTile(vx, vy, m.Width, m.Height, (4-rot)%4)
			for _, id := range g.buildingRenderIndex[tileKey{X: mx, Y: my}] {
				candidates++
				if resolvesVisibleAtlasFrame(g, atlasObj, id, rot, vx, vy) {
					visible++
				}
			}
		}
	}
	return visible, candidates
}

func resolvesVisibleAtlasFrame(g *Game, atlasObj *atlaspkg.TextureAtlas, id ecs.EntityID, viewRotation, vx, vy int) bool {
	bc, ok := ecs.GetComponent[game.BuildingComp](g.state.World, id)
	if !ok {
		return false
	}
	vis, ok := ecs.GetComponent[game.BuildingVisualComp](g.state.World, id)
	if !ok {
		return false
	}
	sx, sy := iso.TileToScreen(vx, vy, 0)
	drawX := (sx - g.camX) * g.zoom
	drawY := (sy - g.camY) * g.zoom
	if !anchorNearScreen(drawX, drawY, g.zoom) {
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
	return spriteIntersectsScreen(drawX, drawY, float64(meta.PivotX), float64(meta.PivotY), meta.Width, meta.Height, g.zoom)
}
