package resources

import (
	"image"

	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Catalog struct {
	images map[draw.ImageRef]image.Image
	fonts  map[draw.FontRef]draw.Font
}

func NewCatalog() *Catalog {
	return &Catalog{
		images: make(map[draw.ImageRef]image.Image),
		fonts:  make(map[draw.FontRef]draw.Font),
	}
}

func (catalog *Catalog) RegisterImage(reference draw.ImageRef, source image.Image) {
	if catalog == nil {
		return
	}
	if catalog.images == nil {
		catalog.images = make(map[draw.ImageRef]image.Image)
	}
	catalog.images[reference] = source
}

func (catalog *Catalog) RegisterFont(reference draw.FontRef, font draw.Font) {
	if catalog == nil {
		return
	}
	if catalog.fonts == nil {
		catalog.fonts = make(map[draw.FontRef]draw.Font)
	}
	catalog.fonts[reference] = font
}

func (catalog *Catalog) Image(reference draw.ImageRef) (image.Image, bool) {
	if catalog == nil {
		return nil, false
	}
	source, ok := catalog.images[reference]
	return source, ok
}

func (catalog *Catalog) Font(reference draw.FontRef) (draw.Font, bool) {
	if catalog == nil {
		return nil, false
	}
	font, ok := catalog.fonts[reference]
	return font, ok
}
