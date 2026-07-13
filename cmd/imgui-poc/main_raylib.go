//go:build raylib

package main

import (
	"log"

	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/raylibbackend"
)

func main() {
	imguiBackend := raylibbackend.NewRaylibBackend()
	if _, err := backend.CreateBackend[raylibbackend.RaylibBackendFlags](imguiBackend); err != nil {
		log.Fatal(err)
	}

	state := demoState{choices: []string{"First", "Second", "Third"}}
	imguiBackend.CreateWindow("ImGui POC - raylib", 960, 640)
	imguiBackend.Run(func() {
		drawDemo(&state)
	})
}
