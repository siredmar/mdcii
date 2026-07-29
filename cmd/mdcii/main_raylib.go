//go:build raylib && !allrenderers && !headless

package main

import (
	"log"

	raylibapp "github.com/siredmar/mdcii-engine/internal/app/raylib"
)

func main() {
	if err := run("raylib", map[string]rendererFunc{"raylib": raylibapp.Run}); err != nil {
		log.Fatal(err)
	}
}
