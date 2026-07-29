//go:build raylib && allrenderers && !headless

package main

import (
	"log"

	ebitenapp "github.com/siredmar/mdcii-engine/internal/app/ebiten"
	raylibapp "github.com/siredmar/mdcii-engine/internal/app/raylib"
)

func main() {
	if err := run("raylib", map[string]rendererFunc{
		"ebiten": ebitenapp.Run,
		"raylib": raylibapp.Run,
	}); err != nil {
		log.Fatal(err)
	}
}
