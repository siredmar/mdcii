package generate

import (
	"math"
	"math/rand"

	opensimplex "github.com/ojrac/opensimplex-go"
	"github.com/siredmar/mdcii-engine/internal/world"
)

type islandCenter struct {
	x, y   float64
	radius float64
}

func Generate(width, height int, seed int64) *world.Map {
	m := &world.Map{Width: width, Height: height, Seed: seed}
	m.Tiles = make([][]world.TileType, height)
	for y := range m.Tiles {
		m.Tiles[y] = make([]world.TileType, width)
	}

	rng := rand.New(rand.NewSource(seed))
	noise := opensimplex.New(seed)
	numIslands := 3 + rng.Intn(4)
	islands := make([]islandCenter, numIslands)
	margin := float64(width) * 0.15
	for i := range islands {
		islands[i] = islandCenter{
			x:      margin + rng.Float64()*(float64(width)-2*margin),
			y:      margin + rng.Float64()*(float64(height)-2*margin),
			radius: float64(width)*0.10 + rng.Float64()*float64(width)*0.12,
		}
	}

	const (
		noiseScale  = 0.04
		octaves     = 3
		landThresh  = 0.1
		innerThresh = 0.3
	)
	elevation := make([][]float64, height)
	for y := range elevation {
		elevation[y] = make([]float64, width)
		for x := 0; x < width; x++ {
			var n float64
			amp := 1.0
			freq := noiseScale
			totalAmp := 0.0
			for range octaves {
				n += amp * noise.Eval2(float64(x)*freq, float64(y)*freq)
				totalAmp += amp
				amp *= 0.5
				freq *= 2.0
			}
			n /= totalAmp
			var gradient float64
			for _, island := range islands {
				dx := float64(x) - island.x
				dy := float64(y) - island.y
				distance := math.Sqrt(dx*dx+dy*dy) / island.radius
				if distance < 1 {
					value := 1 - distance*distance
					if value > gradient {
						gradient = value
					}
				}
			}
			elevation[y][x] = gradient + n*0.4
		}
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			e := elevation[y][x]
			if e > innerThresh || e > landThresh {
				m.Tiles[y][x] = world.TileGrass
			} else {
				m.Tiles[y][x] = world.TileWater
			}
		}
	}

	sand := make([][]bool, height)
	for y := range sand {
		sand[y] = make([]bool, width)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if m.Tiles[y][x] == world.TileGrass && adjacentToWater(m, x, y, 2) {
				sand[y][x] = true
			}
		}
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if sand[y][x] {
				m.Tiles[y][x] = world.TileSand
			}
		}
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if m.Tiles[y][x] == world.TileGrass && rng.Float64() < 0.30 {
				m.Tiles[y][x] = world.TileForest
			}
		}
	}
	return m
}

func adjacentToWater(m *world.Map, centerX, centerY, radius int) bool {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			x, y := centerX+dx, centerY+dy
			if !m.InBounds(x, y) || m.Tiles[y][x] == world.TileWater {
				return true
			}
		}
	}
	return false
}
