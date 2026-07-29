//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Button is a simple clickable UI button.
type Button struct {
	X, Y, W, H float64
	Label      string
	Active     bool
	OnClick    func()
	hovered    bool
}

func (b *Button) Update() {
	mx, my := ebiten.CursorPosition()
	fx, fy := float64(mx), float64(my)
	b.hovered = fx >= b.X && fx <= b.X+b.W && fy >= b.Y && fy <= b.Y+b.H
	if b.hovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if b.OnClick != nil {
			b.OnClick()
		}
	}
}

func (b *Button) Hovered() bool { return b.hovered }

// Panel is a container for buttons and text.
type Panel struct {
	X, Y, W, H float64
	Buttons    []*Button
}

func (p *Panel) Update() {
	for _, b := range p.Buttons {
		b.Update()
	}
}

// Minimap stores the screen-space bounds for the overview map.
type Minimap struct {
	X, Y, W, H float64
}

func NewMinimap(x, y, w, h float64) *Minimap {
	return &Minimap{
		X: x, Y: y, W: w, H: h,
	}
}
