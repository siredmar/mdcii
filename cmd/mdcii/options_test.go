//go:build !headless

package main

import (
	"strings"
	"testing"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
)

func TestRendererForSelectsIncludedRenderer(t *testing.T) {
	want := false
	start, err := rendererFor("ebiten", map[string]rendererFunc{
		"ebiten": func(_ appcore.Options) error {
			want = true
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := start(appcore.Options{}); err != nil {
		t.Fatal(err)
	}
	if !want {
		t.Fatal("selected renderer was not called")
	}
}

func TestRendererForReportsAvailableRenderers(t *testing.T) {
	_, err := rendererFor("missing", map[string]rendererFunc{
		"raylib": nil,
		"ebiten": nil,
	})
	if err == nil || !strings.Contains(err.Error(), "available renderers: ebiten, raylib") {
		t.Fatalf("error = %v", err)
	}
}
