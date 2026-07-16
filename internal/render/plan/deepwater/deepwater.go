package deepwater

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

const (
	AtlasID      = 1201
	PatternTiles = 4
)

const FrameDuration = 85 * time.Millisecond

type SourceRect struct {
	X, Y          float64
	Width, Height float64
}

func AtlasFrames(atlasObj *atlas.TextureAtlas) []*image.RGBA {
	if atlasObj == nil {
		return nil
	}

	var variants [][]image.Image
	tileWidth := 0
	set := atlasObj.ImagesMeta[AtlasID]
	if set == nil {
		return nil
	}
	animation := set.Animations[rotation.DEG0]
	if animation == nil || len(animation.Images) == 0 {
		return nil
	}
	width := animation.Images[0].Metadata.Width
	if width <= 0 {
		return nil
	}
	frames := make([]image.Image, 0, len(animation.Images))
	for _, frame := range animation.Images {
		if frame.Sprite == nil || frame.Metadata.Width != width {
			return nil
		}
		frames = append(frames, frame.Sprite)
	}
	tileWidth = width
	variants = append(variants, frames)
	return BuildPatternFrames(variants, tileWidth, tileWidth/2, PatternTiles)
}

func BuildPatternFrames(variants [][]image.Image, tileWidth, tileHeight, patternTiles int) []*image.RGBA {
	if len(variants) == 0 || tileWidth <= 0 || tileHeight <= 0 || patternTiles <= 0 {
		return nil
	}
	frameCount := 0
	for _, variant := range variants {
		if len(variant) == 0 {
			return nil
		}
		if len(variant) > frameCount {
			frameCount = len(variant)
		}
	}
	if frameCount == 0 {
		return nil
	}

	patternWidth := tileWidth * patternTiles
	patternHeight := tileHeight * patternTiles
	halfWidth := tileWidth / 2
	halfHeight := tileHeight / 2
	frames := make([]*image.RGBA, frameCount)
	for frameIndex := range frames {
		pattern := image.NewRGBA(image.Rect(0, 0, patternWidth, patternHeight))
		background, ok := averageOpaqueColor(variants, frameIndex)
		if !ok {
			return nil
		}
		draw.Draw(pattern, pattern.Bounds(), &image.Uniform{C: background}, image.Point{}, draw.Src)
		limit := patternTiles * 3
		for tileY := -limit; tileY <= limit; tileY++ {
			for tileX := -limit; tileX <= limit; tileX++ {
				topX := (tileX - tileY) * halfWidth
				topY := (tileX + tileY) * halfHeight
				if topX+halfWidth <= 0 || topX-halfWidth >= patternWidth || topY+tileHeight <= 0 || topY >= patternHeight {
					continue
				}
				patternX := positiveMod(tileX, patternTiles)
				patternY := positiveMod(tileY, patternTiles)
				variantIndex := (patternX*5 + patternY*3) % len(variants)
				phase := (patternX + patternY*2) % frameCount
				variant := variants[variantIndex]
				sprite := variant[(frameIndex+phase)%len(variant)]
				destination := image.Rect(topX-halfWidth, topY, topX-halfWidth+sprite.Bounds().Dx(), topY+sprite.Bounds().Dy())
				draw.Draw(pattern, destination, sprite, sprite.Bounds().Min, draw.Over)
			}
		}
		frames[frameIndex] = pattern
	}
	return frames
}

func SourceOrigin(cameraX, cameraY float64, patternWidth, patternHeight int) (float64, float64) {
	if patternWidth <= 0 || patternHeight <= 0 {
		return 0, 0
	}
	return positiveModFloat(cameraX, float64(patternWidth)), positiveModFloat(cameraY, float64(patternHeight))
}

func ViewSource(cameraX, cameraY, zoom float64, screenWidth, screenHeight, patternWidth, patternHeight int) SourceRect {
	if zoom <= 0 || screenWidth <= 0 || screenHeight <= 0 || patternWidth <= 0 || patternHeight <= 0 {
		return SourceRect{}
	}
	x, y := SourceOrigin(cameraX, cameraY, patternWidth, patternHeight)
	return SourceRect{
		X:      x,
		Y:      y,
		Width:  float64(screenWidth) / zoom,
		Height: float64(screenHeight) / zoom,
	}
}

func FrameIndex(elapsed time.Duration, frameCount int) int {
	if frameCount <= 1 || elapsed <= 0 {
		return 0
	}
	return int(elapsed/FrameDuration) % frameCount
}

func positiveMod(value, modulus int) int {
	result := value % modulus
	if result < 0 {
		result += modulus
	}
	return result
}

func positiveModFloat(value, modulus float64) float64 {
	result := math.Mod(value, modulus)
	if result < 0 {
		result += modulus
	}
	return result
}

func averageOpaqueColor(variants [][]image.Image, frameIndex int) (color.RGBA, bool) {
	var red, green, blue, count uint64
	for _, variant := range variants {
		frame := variant[frameIndex%len(variant)]
		bounds := frame.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				r, g, b, a := frame.At(x, y).RGBA()
				if a == 0 {
					continue
				}
				red += uint64(r)
				green += uint64(g)
				blue += uint64(b)
				count++
			}
		}
	}
	if count == 0 {
		return color.RGBA{}, false
	}
	return color.RGBA{
		R: uint8(red / count >> 8),
		G: uint8(green / count >> 8),
		B: uint8(blue / count >> 8),
		A: 255,
	}, true
}
