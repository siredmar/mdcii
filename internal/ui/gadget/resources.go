package gadget

import (
	"image"

	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Resources struct {
	images map[draw.ImageRef]image.Image
	fonts  map[draw.FontRef]draw.Font
}

func NewResources() *Resources {
	return &Resources{
		images: make(map[draw.ImageRef]image.Image),
		fonts:  make(map[draw.FontRef]draw.Font),
	}
}

func (resources *Resources) RegisterImages(collection string, images map[int]image.Image) {
	if resources.images == nil {
		resources.images = make(map[draw.ImageRef]image.Image)
	}
	for frame, source := range images {
		resources.images[draw.ImageRef{Collection: collection, Frame: frame}] = source
	}
}

func (resources *Resources) RegisterFont(reference draw.FontRef, font draw.Font) {
	if resources.fonts == nil {
		resources.fonts = make(map[draw.FontRef]draw.Font)
	}
	resources.fonts[reference] = font
}

func (resources *Resources) Image(reference draw.ImageRef) (image.Image, bool) {
	result, ok := resources.images[reference]
	return result, ok
}

func (resources *Resources) Font(reference draw.FontRef) (draw.Font, bool) {
	result, ok := resources.fonts[reference]
	return result, ok
}
