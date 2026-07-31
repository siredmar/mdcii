package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func PrepareScreenshot(path string) error {
	if strings.ToLower(filepath.Ext(path)) != ".png" {
		return fmt.Errorf("screenshot path %q must use the .png extension", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create screenshot directory: %w", err)
	}
	return nil
}

func WriteScreenshotRGBA(path string, width, height int, pixels []byte) error {
	if err := PrepareScreenshot(path); err != nil {
		return err
	}
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid screenshot dimensions %dx%d", width, height)
	}
	want := width * height * 4
	if len(pixels) != want {
		return fmt.Errorf("screenshot pixel data has %d bytes, want %d", len(pixels), want)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create screenshot: %w", err)
	}
	screenshot := &image.RGBA{
		Pix:    pixels,
		Stride: width * 4,
		Rect:   image.Rect(0, 0, width, height),
	}
	if err := png.Encode(file, screenshot); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode screenshot: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close screenshot: %w", err)
	}
	return nil
}

func VerifyScreenshot(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("verify screenshot: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("verify screenshot: %q is empty", path)
	}
	return nil
}
