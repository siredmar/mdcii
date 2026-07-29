package resources

import (
	"image"
	"image/color"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	uidraw "github.com/siredmar/mdcii-engine/internal/ui/draw"
)

const (
	DefaultFont  uidraw.FontRef = "ui/default"
	baseFontSize                = 13
)

type BasicFont struct{}

func (BasicFont) Render(value string, size int32, foreground uidraw.Color) image.Image {
	if value == "" {
		return nil
	}
	face := basicfont.Face7x13
	width := max(1, font.MeasureString(face, value).Ceil())
	height := max(1, face.Metrics().Height.Ceil())
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	drawer := font.Drawer{
		Dst:  source,
		Src:  image.NewUniform(color.RGBA{R: foreground.R, G: foreground.G, B: foreground.B, A: foreground.A}),
		Face: face,
		Dot:  fixed.P(0, face.Metrics().Ascent.Ceil()),
	}
	drawer.DrawString(value)
	if size <= 0 || size == baseFontSize {
		return source
	}
	targetWidth := max(1, width*int(size)/baseFontSize)
	targetHeight := max(1, height*int(size)/baseFontSize)
	target := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.NearestNeighbor.Scale(target, target.Bounds(), source, source.Bounds(), xdraw.Over, nil)
	return target
}

func NewDefaultCatalog() *Catalog {
	catalog := NewCatalog()
	catalog.RegisterFont(DefaultFont, BasicFont{})
	return catalog
}
