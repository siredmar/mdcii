package mapgen

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"

	opensimplex "github.com/ojrac/opensimplex-go"
)

type TileType int

const (
	TileWater  TileType = iota
	TileGrass
	TileSand
	TileForest // grass with tree
)

type GameMap struct {
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Tiles  [][]TileType `json:"-"`
	Seed   int64      `json:"seed"`
}

type islandCenter struct {
	x, y   float64
	radius float64
}

// jsonMap is the serialization format with tiles as a flat array.
type jsonMap struct {
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Seed   int64      `json:"seed"`
	Tiles  []TileType `json:"tiles"`
}

func GenerateMap(width, height int, seed int64) *GameMap {
	m := &GameMap{
		Width:  width,
		Height: height,
		Seed:   seed,
	}

	m.Tiles = make([][]TileType, height)
	for y := range m.Tiles {
		m.Tiles[y] = make([]TileType, width)
	}

	rng := rand.New(rand.NewSource(seed))
	noise := opensimplex.New(seed)

	// Generate 3-6 island centers spread across the map.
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
		noiseScale = 0.04
		octaves    = 3
		landThresh = 0.1
		innerThresh = 0.3
	)

	// First pass: generate base terrain from noise + island gradients.
	elevation := make([][]float64, height)
	for y := range elevation {
		elevation[y] = make([]float64, width)
		for x := 0; x < width; x++ {
			// Multi-octave noise sampling.
			var n float64
			amp := 1.0
			freq := noiseScale
			totalAmp := 0.0
			for o := 0; o < octaves; o++ {
				n += amp * noise.Eval2(float64(x)*freq, float64(y)*freq)
				totalAmp += amp
				amp *= 0.5
				freq *= 2.0
			}
			n /= totalAmp // normalize to [-1, 1]

			// Combine with radial gradients from island centers.
			var gradient float64
			for _, isl := range islands {
				dx := float64(x) - isl.x
				dy := float64(y) - isl.y
				dist := math.Sqrt(dx*dx+dy*dy) / isl.radius
				if dist < 1.0 {
					// Smooth falloff: 1 at center, 0 at edge.
					g := 1.0 - dist*dist
					if g > gradient {
						gradient = g
					}
				}
			}

			// Combined elevation: gradient shapes the island, noise adds variety.
			elevation[y][x] = gradient + n*0.4
		}
	}

	// Second pass: assign tile types based on elevation.
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			e := elevation[y][x]
			if e > innerThresh {
				m.Tiles[y][x] = TileGrass
			} else if e > landThresh {
				m.Tiles[y][x] = TileGrass
			} else {
				m.Tiles[y][x] = TileWater
			}
		}
	}

	// Third pass: place sand at land/water borders (1-2 tile beach).
	sandMap := make([][]bool, height)
	for y := range sandMap {
		sandMap[y] = make([]bool, width)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if m.Tiles[y][x] != TileGrass {
				continue
			}
			if adjacentToWater(m, x, y, 2) {
				sandMap[y][x] = true
			}
		}
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if sandMap[y][x] {
				m.Tiles[y][x] = TileSand
			}
		}
	}

	// Fourth pass: place forests on inner grass tiles (30% chance).
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if m.Tiles[y][x] == TileGrass && rng.Float64() < 0.30 {
				m.Tiles[y][x] = TileForest
			}
		}
	}

	return m
}

// adjacentToWater returns true if any tile within radius Manhattan distance is water.
func adjacentToWater(m *GameMap, cx, cy, radius int) bool {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := cx+dx, cy+dy
			if !m.InBounds(nx, ny) || m.Tiles[ny][nx] == TileWater {
				return true
			}
		}
	}
	return false
}

func (m *GameMap) InBounds(x, y int) bool {
	return x >= 0 && x < m.Width && y >= 0 && y < m.Height
}

func (m *GameMap) GetTile(x, y int) TileType {
	if !m.InBounds(x, y) {
		return TileWater
	}
	return m.Tiles[y][x]
}

func (m *GameMap) SetTile(x, y int, t TileType) {
	if m.InBounds(x, y) {
		m.Tiles[y][x] = t
	}
}

func (m *GameMap) IsLand(x, y int) bool {
	t := m.GetTile(x, y)
	return t == TileGrass || t == TileForest || t == TileSand
}

func (m *GameMap) IsWater(x, y int) bool {
	return m.GetTile(x, y) == TileWater
}

func (m *GameMap) Save(filename string) error {
	jm := jsonMap{
		Width:  m.Width,
		Height: m.Height,
		Seed:   m.Seed,
		Tiles:  make([]TileType, m.Width*m.Height),
	}
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			jm.Tiles[y*m.Width+x] = m.Tiles[y][x]
		}
	}
	data, err := json.Marshal(jm)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func LoadMap(filename string) (*GameMap, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var jm jsonMap
	if err := json.Unmarshal(data, &jm); err != nil {
		return nil, err
	}
	m := &GameMap{
		Width:  jm.Width,
		Height: jm.Height,
		Seed:   jm.Seed,
	}
	m.Tiles = make([][]TileType, m.Height)
	for y := 0; y < m.Height; y++ {
		m.Tiles[y] = make([]TileType, m.Width)
		for x := 0; x < m.Width; x++ {
			m.Tiles[y][x] = jm.Tiles[y*m.Width+x]
		}
	}
	return m, nil
}
