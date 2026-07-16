//go:build !raylib

package raylib

import (
	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render"
)

type Backend struct{}

func New(*atlas.TextureAtlas) *Backend { return &Backend{} }

func (*Backend) EnsureTextures() {}

func (*Backend) Unload() {}

func (*Backend) DrawDeepWater(render.Camera) {}

func (*Backend) DrawOverlay(*render.Overlay) {}
