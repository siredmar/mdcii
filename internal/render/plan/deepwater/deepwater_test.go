package deepwater

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/testsupport"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

func TestAtlasFramesUsesOnlyDeepwaterAtlasID(t *testing.T) {
	for _, test := range []struct {
		name string
		id   int
		want bool
	}{
		{name: "previous ID", id: AtlasID - 1},
		{name: "deepwater ID", id: AtlasID, want: true},
		{name: "next ID", id: AtlasID + 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			atlasObj := testAtlas(test.id, 1)
			if got := len(AtlasFrames(atlasObj)) > 0; got != test.want {
				t.Fatalf("AtlasFrames found ID %d = %v, want %v", test.id, got, test.want)
			}
		})
	}
}

func TestAtlasFramesUsesAllAnimationStepsFromDeepwaterAtlasID(t *testing.T) {
	const frameCount = 6
	frames := AtlasFrames(testAtlas(AtlasID, frameCount))
	if len(frames) != frameCount {
		t.Fatalf("deepwater frame count = %d, want %d", len(frames), frameCount)
	}
}

func TestCachedGfxAtlasBuildsAnimatedDeepwater(t *testing.T) {
	atlasObj := testsupport.LoadGfxAtlas(t, "")
	frames := AtlasFrames(atlasObj)
	if len(frames) != 6 {
		t.Fatalf("deepwater frame count = %d, want 6", len(frames))
	}
	wantBounds := image.Rect(0, 0, 64*PatternTiles, 32*PatternTiles)
	for index, frame := range frames {
		if frame.Bounds() != wantBounds {
			t.Fatalf("frame %d bounds = %v, want %v", index, frame.Bounds(), wantBounds)
		}
		for pixel := 3; pixel < len(frame.Pix); pixel += 4 {
			if frame.Pix[pixel] != 255 {
				t.Fatalf("frame %d contains transparent pixel %d", index, pixel/4)
			}
		}
	}
	if bytes.Equal(frames[0].Pix, frames[1].Pix) {
		t.Fatal("cached atlas deepwater frames are not animated")
	}
}

func TestBuildPatternFramesCreatesOpaqueAnimatedPattern(t *testing.T) {
	const tileWidth, tileHeight = 64, 32
	variants := make([][]image.Image, 3)
	for variantIndex := range variants {
		for frameIndex := 0; frameIndex < 6; frameIndex++ {
			variants[variantIndex] = append(variants[variantIndex], testDiamond(tileWidth, tileHeight, color.RGBA{
				R: uint8(20 + variantIndex*40),
				G: uint8(60 + frameIndex*20),
				B: 180,
				A: 255,
			}))
		}
	}

	frames := BuildPatternFrames(variants, tileWidth, tileHeight, PatternTiles)
	if len(frames) != 6 {
		t.Fatalf("frame count = %d, want 6", len(frames))
	}
	wantBounds := image.Rect(0, 0, tileWidth*PatternTiles, tileHeight*PatternTiles)
	for index, frame := range frames {
		if frame.Bounds() != wantBounds {
			t.Fatalf("frame %d bounds = %v, want %v", index, frame.Bounds(), wantBounds)
		}
		for y := frame.Bounds().Min.Y; y < frame.Bounds().Max.Y; y++ {
			for x := frame.Bounds().Min.X; x < frame.Bounds().Max.X; x++ {
				if frame.RGBAAt(x, y).A == 0 {
					t.Fatalf("frame %d has transparent gap at (%d,%d)", index, x, y)
				}
			}
		}
	}
	if frames[0].RGBAAt(32, 16) == frames[1].RGBAAt(32, 16) {
		t.Fatal("successive frames did not animate")
	}
}

func TestBuildPatternFramesKeepsStaticVariants(t *testing.T) {
	animated := []image.Image{
		testDiamond(64, 32, color.RGBA{R: 10, G: 20, B: 30, A: 255}),
		testDiamond(64, 32, color.RGBA{R: 20, G: 30, B: 40, A: 255}),
	}
	static := []image.Image{testDiamond(64, 32, color.RGBA{R: 30, G: 40, B: 50, A: 255})}
	if frames := BuildPatternFrames([][]image.Image{static, animated}, 64, 32, PatternTiles); len(frames) != 2 {
		t.Fatalf("frame count = %d, want 2", len(frames))
	}
}

func TestFrameIndex(t *testing.T) {
	if got := FrameIndex(FrameDuration*7, 6); got != 1 {
		t.Fatalf("FrameIndex = %d, want 1", got)
	}
	if got := FrameIndex(time.Second, 0); got != 0 {
		t.Fatalf("FrameIndex with no frames = %d, want 0", got)
	}
}

func TestSourceOriginWrapsNegativeCoordinates(t *testing.T) {
	x, y := SourceOrigin(-1, 129, 256, 128)
	if x != 255 || y != 1 {
		t.Fatalf("SourceOrigin = (%v,%v), want (255,1)", x, y)
	}
}

func TestViewSourceTracksCameraAndZoom(t *testing.T) {
	got := ViewSource(-1, 129, 2, 1280, 720, 256, 128)
	want := SourceRect{X: 255, Y: 1, Width: 640, Height: 360}
	if got != want {
		t.Fatalf("ViewSource = %+v, want %+v", got, want)
	}
}

func TestFrameSelectionMathDoesNotAllocate(t *testing.T) {
	allocations := testing.AllocsPerRun(1000, func() {
		_ = FrameIndex(425*time.Millisecond, 6)
		_ = ViewSource(-123.5, 456.25, 0.75, 1914, 1024, 256, 128)
	})
	if allocations != 0 {
		t.Fatalf("frame selection allocations = %v, want 0", allocations)
	}
}

func testDiamond(width, height int, fill color.RGBA) *image.RGBA {
	result := image.NewRGBA(image.Rect(0, 0, width, height))
	halfWidth := width / 2
	halfHeight := height / 2
	for y := 0; y < height; y++ {
		span := halfWidth
		if y < halfHeight {
			span = y * halfWidth / halfHeight
		} else {
			span = (height - 1 - y) * halfWidth / halfHeight
		}
		for x := halfWidth - span; x <= halfWidth+span && x < width; x++ {
			if x >= 0 {
				result.SetRGBA(x, y, fill)
			}
		}
	}
	return result
}

func testAtlas(id, frameCount int) *atlas.TextureAtlas {
	images := make([]atlas.Image, frameCount)
	for index := range images {
		images[index] = atlas.Image{
			Sprite: testDiamond(64, 32, color.RGBA{R: uint8(index + 1), G: 80, B: 160, A: 255}),
			Metadata: atlas.Metadata{
				BuildingID:     id,
				Width:          64,
				Height:         32,
				AnimationIndex: index,
			},
		}
	}
	return &atlas.TextureAtlas{ImagesMeta: map[int]*atlas.ImageSetRotation{
		id: {Animations: map[rotation.Rotation]*atlas.Animation{
			rotation.DEG0: {Images: images},
		}},
	}}
}
