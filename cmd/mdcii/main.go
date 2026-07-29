//go:build !raylib && !headless

package main

import (
	"log"

	ebitenapp "github.com/siredmar/mdcii-engine/internal/app/ebiten"
)

func main() {
	if err := run("ebiten", map[string]rendererFunc{"ebiten": ebitenapp.Run}); err != nil {
		log.Fatal(err)
	}
}
