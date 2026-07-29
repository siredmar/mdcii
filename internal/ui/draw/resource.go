package draw

import (
	"image"

	"github.com/siredmar/mdcii-engine/internal/ui/core"
)

type ImageRef struct {
	Collection string
	Frame      int
}

func (ref ImageRef) Valid() bool {
	return ref.Collection != "" && ref.Frame >= 0
}

type FontRef string

type Font interface {
	Render(text string, size int32, color Color) image.Image
}

type ResourceCatalog interface {
	Image(ImageRef) (image.Image, bool)
	Font(FontRef) (Font, bool)
}

type Viewport struct {
	Size  core.Size
	Scale float64
}
