//go:build !headless

package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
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

func TestRunPassesScreenshotPathToRenderer(t *testing.T) {
	previousFlags, previousArgs := flag.CommandLine, os.Args
	t.Cleanup(func() {
		flag.CommandLine = previousFlags
		os.Args = previousArgs
	})
	flag.CommandLine = flag.NewFlagSet("mdcii-test", flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
	screenshotPath := filepath.Join(t.TempDir(), "frame.png")
	os.Args = []string{"mdcii", "-screenshot", screenshotPath}

	var got appcore.Options
	err := run("ebiten", map[string]rendererFunc{
		"ebiten": func(opts appcore.Options) error {
			got = opts
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ScreenshotPath != screenshotPath {
		t.Fatalf("screenshot path = %q", got.ScreenshotPath)
	}
}
