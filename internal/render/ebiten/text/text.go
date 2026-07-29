//go:build (!raylib || allrenderers) && !headless

package text

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	ebitentext "github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

var face = ebitentext.NewGoXFace(basicfont.Face7x13)

// Draw renders the built-in debug face at the requested pixel size.
func Draw(target *ebiten.Image, value string, x, y float64, size int32, clr color.Color) {
	if target == nil || value == "" {
		return
	}
	op := &ebitentext.DrawOptions{}
	scale, translateX, translateY := layout(x, y, size)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(translateX, translateY)
	op.ColorScale.ScaleWithColor(clr)
	ebitentext.Draw(target, value, face, op)
}
