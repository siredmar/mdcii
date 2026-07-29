//go:build !raylib

package raylib

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/ui/draw"
)

type Renderer struct{}

var _ draw.Renderer = (*Renderer)(nil)

func New() *Renderer {
	return &Renderer{}
}

func (*Renderer) Render(draw.Viewport, draw.List, draw.ResourceCatalog) error {
	return fmt.Errorf("widget raylib renderer requires the raylib build tag")
}

func (*Renderer) Close() {}
