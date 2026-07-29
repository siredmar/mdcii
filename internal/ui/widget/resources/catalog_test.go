package resources

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

func TestDefaultCatalogProvidesRenderableFont(t *testing.T) {
	catalog := NewDefaultCatalog()
	font, ok := catalog.Font(DefaultFont)
	if !ok {
		t.Fatal("default font not registered")
	}
	image := font.Render("Status", 13, draw.Color{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF})
	if image == nil || image.Bounds().Empty() {
		t.Fatal("default font produced no image")
	}
}
