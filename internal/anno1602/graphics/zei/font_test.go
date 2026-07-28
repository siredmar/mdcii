package zei

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
)

func TestLoadRejectsNonZEIData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "font.zei")
	if err := os.WriteFile(path, []byte("not a font"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted data without a ZEI signature")
	}
}

func TestRenderPlacesGlyphAndShadowPixels(t *testing.T) {
	glyphs := make([]bsh.Image, int('A'-firstCharacter)+1)
	glyphs['A'-firstCharacter] = bsh.Image{
		Header: bsh.ImageHeader{Width: 2, Height: 1, Type: 1},
		Data:   []byte{0, 2, 1, 7, 0xFF},
	}
	font := New(glyphs)
	foreground := color.RGBA{R: 202, G: 172, B: 52, A: 255}
	shadow := color.RGBA{A: 255}

	got := font.Render("AA", foreground, shadow)
	if got.Bounds().Dx() != 4 || got.Bounds().Dy() != 1 {
		t.Fatalf("bounds = %v, want 4x1", got.Bounds())
	}
	if got.RGBAAt(0, 0) != foreground || got.RGBAAt(1, 0) != shadow ||
		got.RGBAAt(2, 0) != foreground || got.RGBAAt(3, 0) != shadow {
		t.Fatalf("pixels = %v %v %v %v", got.RGBAAt(0, 0), got.RGBAAt(1, 0), got.RGBAAt(2, 0), got.RGBAAt(3, 0))
	}
}
