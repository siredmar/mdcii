//go:build !rgfw

package raylibbackend

import (
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
)

type Backend struct{}

func New(*atlas.TextureAtlas) *Backend { return &Backend{} }

func (*Backend) EnsureTextures() {}

func (*Backend) Unload() {}

func (*Backend) DrawDeepWater(render.Camera) {}

func (*Backend) DrawOverlay(*render.Overlay) {}
