//go:build !raylib

// Package raylibbackend's default (non-raylib) build: a stub so the package and
// its importers compile without the cgo raylib dependency. Build with
// -tags=raylib for the real backend.
package raylibbackend

import (
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/pkg/texture/atlas"
)

// Backend is a no-op placeholder outside the raylib build.
type Backend struct{}

// New returns a stub backend.
func New(_ *atlas.TextureAtlas) *Backend { return &Backend{} }

// EnsureTextures is a no-op in the stub build.
func (b *Backend) EnsureTextures() {}

// Unload is a no-op in the stub build.
func (b *Backend) Unload() {}

// DrawOverlay is a no-op in the stub build.
func (b *Backend) DrawOverlay(_ *render.Overlay) {}
