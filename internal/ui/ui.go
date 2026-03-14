package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Button is a simple clickable UI button.
type Button struct {
	X, Y, W, H float64
	Label       string
	Active      bool
	OnClick     func()
	hovered     bool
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

func (b *Button) Draw(screen *ebiten.Image) {
	var bg color.RGBA
	switch {
	case b.Active:
		bg = color.RGBA{0x33, 0x77, 0xBB, 0xDD}
	case b.hovered:
		bg = color.RGBA{0x55, 0x55, 0x55, 0xCC}
	default:
		bg = color.RGBA{0x33, 0x33, 0x33, 0xBB}
	}
	vector.DrawFilledRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), bg, false)
	vector.StrokeRect(screen, float32(b.X), float32(b.Y), float32(b.W), float32(b.H), 1, color.RGBA{0xAA, 0xAA, 0xAA, 0xFF}, false)
	ebitenutil.DebugPrintAt(screen, b.Label, int(b.X)+4, int(b.Y)+4)
}

// Panel is a container for buttons and text.
type Panel struct {
	X, Y, W, H float64
	Buttons     []*Button
}

func (p *Panel) Update() {
	for _, b := range p.Buttons {
		b.Update()
	}
}

func (p *Panel) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), color.RGBA{0x22, 0x22, 0x22, 0xCC}, false)
	for _, b := range p.Buttons {
		b.Draw(screen)
	}
}

// InfoBar draws status information at the top of the screen.
type InfoBar struct {
	Text string
}

func (ib *InfoBar) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, float32(screen.Bounds().Dx()), 20, color.RGBA{0x11, 0x11, 0x11, 0xDD}, false)
	ebitenutil.DebugPrintAt(screen, ib.Text, 4, 2)
}

// Minimap draws a small overview of the world.
type Minimap struct {
	X, Y, W, H float64
	Image       *ebiten.Image
}

func NewMinimap(x, y, w, h float64) *Minimap {
	return &Minimap{
		X: x, Y: y, W: w, H: h,
		Image: ebiten.NewImage(int(w), int(h)),
	}
}

func (mm *Minimap) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, float32(mm.X)-1, float32(mm.Y)-1, float32(mm.W)+2, float32(mm.H)+2, color.RGBA{0x00, 0x00, 0x00, 0xFF}, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(mm.X, mm.Y)
	screen.DrawImage(mm.Image, op)
}

// Tooltip displays text at mouse position.
type Tooltip struct {
	Text    string
	Visible bool
}

func (t *Tooltip) Draw(screen *ebiten.Image) {
	if !t.Visible || t.Text == "" {
		return
	}
	mx, my := ebiten.CursorPosition()
	x, y := float32(mx+10), float32(my-15)
	w := float32(len(t.Text)*7 + 8)
	vector.DrawFilledRect(screen, x, y, w, 18, color.RGBA{0x00, 0x00, 0x00, 0xCC}, false)
	ebitenutil.DebugPrintAt(screen, t.Text, int(x)+4, int(y)+2)
}

// DrawStorageInfo draws storage contents at the given screen position.
func DrawStorageInfo(screen *ebiten.Image, x, y int, wares map[int]float64, wareNames map[int]string) {
	line := 0
	for wt, amount := range wares {
		name := wareNames[wt]
		if name == "" {
			name = fmt.Sprintf("Ware %d", wt)
		}
		text := fmt.Sprintf("%s: %.0f", name, amount)
		ebitenutil.DebugPrintAt(screen, text, x, y+line*14)
		line++
	}
}
