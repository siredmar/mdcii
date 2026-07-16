package json

import (
	stdjson "encoding/json"
	"os"

	"github.com/siredmar/mdcii-engine/internal/world"
)

type encodedMap struct {
	Width  int              `json:"width"`
	Height int              `json:"height"`
	Seed   int64            `json:"seed"`
	Tiles  []world.TileType `json:"tiles"`
}

func Save(gameMap *world.Map, filename string) error {
	encoded := encodedMap{
		Width: gameMap.Width, Height: gameMap.Height, Seed: gameMap.Seed,
		Tiles: make([]world.TileType, gameMap.Width*gameMap.Height),
	}
	for y := 0; y < gameMap.Height; y++ {
		for x := 0; x < gameMap.Width; x++ {
			encoded.Tiles[y*gameMap.Width+x] = gameMap.Tiles[y][x]
		}
	}
	data, err := stdjson.Marshal(encoded)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0o644)
}

func Load(filename string) (*world.Map, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var encoded encodedMap
	if err := stdjson.Unmarshal(data, &encoded); err != nil {
		return nil, err
	}
	gameMap := &world.Map{Width: encoded.Width, Height: encoded.Height, Seed: encoded.Seed}
	gameMap.Tiles = make([][]world.TileType, gameMap.Height)
	for y := 0; y < gameMap.Height; y++ {
		gameMap.Tiles[y] = make([]world.TileType, gameMap.Width)
		for x := 0; x < gameMap.Width; x++ {
			gameMap.Tiles[y][x] = encoded.Tiles[y*gameMap.Width+x]
		}
	}
	return gameMap, nil
}
