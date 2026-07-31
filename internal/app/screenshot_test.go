package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteScreenshotRGBA(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "frame.png")
	pixels := []byte{
		0xff, 0x00, 0x00, 0xff,
		0x00, 0xff, 0x00, 0xff,
	}
	if err := WriteScreenshotRGBA(path, 2, 1, pixels); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds().Dx() != 2 || got.Bounds().Dy() != 1 {
		t.Fatalf("screenshot bounds = %v, want 2x1", got.Bounds())
	}
	if r, g, b, a := got.At(1, 0).RGBA(); r != 0 || g != 0xffff || b != 0 || a != 0xffff {
		t.Fatalf("second pixel = (%#x,%#x,%#x,%#x), want opaque green", r, g, b, a)
	}
	if err := VerifyScreenshot(path); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareScreenshotRequiresPNG(t *testing.T) {
	if err := PrepareScreenshot(filepath.Join(t.TempDir(), "frame.jpg")); err == nil {
		t.Fatal("non-PNG screenshot path accepted")
	}
}

func TestWriteScreenshotRGBARejectsWrongPixelCount(t *testing.T) {
	err := WriteScreenshotRGBA(filepath.Join(t.TempDir(), "frame.png"), 2, 2, make([]byte, 4))
	if err == nil {
		t.Fatal("invalid pixel count accepted")
	}
}
