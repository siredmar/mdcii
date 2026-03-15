package gfx

import (
	"image/color"
	"math"

	"citybuilder/internal/core"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	TileWidth  = 64
	TileHeight = 32
	HW         = TileWidth / 2  // half tile width
	HH         = TileHeight / 2 // half tile height
)

// SpriteAtlas holds all programmatically generated game sprites.
type SpriteAtlas struct {
	Tiles     map[string]*ebiten.Image              // "water", "grass", "sand"
	Buildings map[core.BuildingType][4]*ebiten.Image // 4 rotations
	// FootprintY stores the Y offset in the image where the footprint diamond top starts.
	// Used for correct anchoring when drawing.
	FootprintY map[core.BuildingType]float64
	Ship       [4]*ebiten.Image
	Tree       [4]*ebiten.Image
	TreeFootY  float64
	Road       map[string]*ebiten.Image
	Cart       [4]*ebiten.Image
}

func NewSpriteAtlas() *SpriteAtlas {
	a := &SpriteAtlas{
		Tiles:      make(map[string]*ebiten.Image),
		Buildings:  make(map[core.BuildingType][4]*ebiten.Image),
		FootprintY: make(map[core.BuildingType]float64),
		Road:       make(map[string]*ebiten.Image),
	}
	a.generateTiles()
	a.generateHarbor()
	a.generateMarketplace()
	a.generateHouse()
	a.generateFisherHut()
	a.generateWoodcutter()
	a.generateShip()
	a.generateTrees()
	a.generateRoads()
	a.generateCart()
	return a
}

// ---------------------------------------------------------------------------
// Drawing primitives
// ---------------------------------------------------------------------------

func fillPath(dst *ebiten.Image, p *vector.Path, clr color.Color) {
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, p, nil, op)
}

// drawIsoDiamond draws a flat isometric diamond.
// (cx, cy) = top vertex; w, h = full diamond width/height.
func drawIsoDiamond(img *ebiten.Image, cx, cy, w, h float64, clr color.Color) {
	var p vector.Path
	p.MoveTo(f32(cx), f32(cy))
	p.LineTo(f32(cx+w/2), f32(cy+h/2))
	p.LineTo(f32(cx), f32(cy+h))
	p.LineTo(f32(cx-w/2), f32(cy+h/2))
	p.Close()
	fillPath(img, &p, clr)
}

// drawIsoBox draws a 3D isometric box (top + left wall + right wall).
// (cx, cy) = top vertex of the footprint diamond.
func drawIsoBox(img *ebiten.Image, cx, cy, footW, footH, boxH float64, top, left, right color.Color) {
	hw := footW / 2
	hh := footH / 2
	// Left wall
	quad(img, left,
		cx-hw, cy+hh,
		cx, cy+footH,
		cx, cy+footH+boxH,
		cx-hw, cy+hh+boxH)
	// Right wall
	quad(img, right,
		cx+hw, cy+hh,
		cx, cy+footH,
		cx, cy+footH+boxH,
		cx+hw, cy+hh+boxH)
	// Top face
	drawIsoDiamond(img, cx, cy, footW, footH, top)
}

func quad(img *ebiten.Image, clr color.Color, x1, y1, x2, y2, x3, y3, x4, y4 float64) {
	var p vector.Path
	p.MoveTo(f32(x1), f32(y1))
	p.LineTo(f32(x2), f32(y2))
	p.LineTo(f32(x3), f32(y3))
	p.LineTo(f32(x4), f32(y4))
	p.Close()
	fillPath(img, &p, clr)
}

func triangle(img *ebiten.Image, clr color.Color, x1, y1, x2, y2, x3, y3 float64) {
	var p vector.Path
	p.MoveTo(f32(x1), f32(y1))
	p.LineTo(f32(x2), f32(y2))
	p.LineTo(f32(x3), f32(y3))
	p.Close()
	fillPath(img, &p, clr)
}

func f32(v float64) float32 { return float32(v) }

func lighter(c color.RGBA, pct float64) color.RGBA {
	return color.RGBA{
		R: clampByte(float64(c.R) * (1 + pct)),
		G: clampByte(float64(c.G) * (1 + pct)),
		B: clampByte(float64(c.B) * (1 + pct)),
		A: c.A,
	}
}

func darker(c color.RGBA, pct float64) color.RGBA {
	return color.RGBA{
		R: clampByte(float64(c.R) * (1 - pct)),
		G: clampByte(float64(c.G) * (1 - pct)),
		B: clampByte(float64(c.B) * (1 - pct)),
		A: c.A,
	}
}

func clampByte(v float64) uint8 {
	if v > 255 {
		return 255
	}
	if v < 0 {
		return 0
	}
	return uint8(v)
}

// spriteSize returns image dimensions for a building spanning tw x th tiles
// with the given box height above the footprint.
func spriteSize(tw, th int, boxH float64) (imgW, imgH int) {
	footW := tw * TileWidth
	footH := th * TileHeight
	imgW = footW
	imgH = footH + int(math.Ceil(boxH))
	return
}

// ---------------------------------------------------------------------------
// Tiles
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateTiles() {
	// Grass with subtle texture lines
	{
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, HW, 0, TileWidth, TileHeight, color.RGBA{0x4a, 0x7c, 0x3f, 0xff})
		// Subtle grass lines
		for i := 0; i < 3; i++ {
			y := float64(8 + i*8)
			x := float64(HW)
			vector.StrokeLine(img, f32(x-10+float64(i*3)), f32(y), f32(x+8-float64(i*2)), f32(y+2), 0.5, color.RGBA{0x55, 0x8c, 0x4f, 0x60}, false)
		}
		a.Tiles["grass"] = img
	}
	// Water with wave lines
	{
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, HW, 0, TileWidth, TileHeight, color.RGBA{0x1a, 0x5c, 0x9c, 0xff})
		// Wave highlights
		for i := 0; i < 2; i++ {
			y := float64(10 + i*10)
			vector.StrokeLine(img, f32(float64(HW)-12+float64(i*5)), f32(y), f32(float64(HW)+8-float64(i*3)), f32(y+1), 0.7, color.RGBA{0x33, 0x88, 0xcc, 0x80}, false)
		}
		a.Tiles["water"] = img
	}
	// Sand
	{
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, HW, 0, TileWidth, TileHeight, color.RGBA{0xc2, 0xa6, 0x4e, 0xff})
		// Speckle dots
		for i := 0; i < 4; i++ {
			x := float64(20 + i*7)
			y := float64(12 + (i%2)*6)
			vector.DrawFilledCircle(img, f32(x), f32(y), 0.8, color.RGBA{0xd0, 0xb8, 0x60, 0x60}, false)
		}
		a.Tiles["sand"] = img
	}
}

// ---------------------------------------------------------------------------
// Harbor (2x3) — wooden dock/pier structure
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateHarbor() {
	tw, th := 2, 3
	boxH := 20.0
	for r := 0; r < 4; r++ {
		w, h := tw, th
		if r%2 == 1 {
			w, h = h, w
		}
		imgW, imgH := spriteSize(w, h, boxH+14) // extra for crane
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2

		footW := float64(w) * TileWidth
		footH := float64(h) * TileHeight

		// Dock platform — flat wooden base
		dockTop := color.RGBA{0xA0, 0x7A, 0x4A, 0xff}
		dockLeft := color.RGBA{0x80, 0x5A, 0x2A, 0xff}
		dockRight := color.RGBA{0x6A, 0x4A, 0x1A, 0xff}
		drawIsoBox(img, cx, 0, footW, footH, boxH, dockTop, dockLeft, dockRight)

		// Wooden planks on top (horizontal lines)
		for i := 0; i < int(footH/6); i++ {
			y := float64(2 + i*6)
			if y < footH {
				lineW := footW*0.3 - math.Abs(y-footH/2)*0.3
				vector.StrokeLine(img, f32(cx-lineW), f32(y+3), f32(cx+lineW), f32(y+3), 0.5, color.RGBA{0x70, 0x50, 0x20, 0x80}, false)
			}
		}

		// Crane/mast on top
		craneX := cx + footW*0.15
		craneBase := footH * 0.35
		vector.StrokeLine(img, f32(craneX), f32(craneBase), f32(craneX), f32(craneBase-14), 1.5, color.RGBA{0x55, 0x3A, 0x1A, 0xff}, false)
		// Crane arm
		vector.StrokeLine(img, f32(craneX), f32(craneBase-12), f32(craneX+10), f32(craneBase-14), 1.0, color.RGBA{0x55, 0x3A, 0x1A, 0xff}, false)
		// Rope
		vector.StrokeLine(img, f32(craneX+9), f32(craneBase-13), f32(craneX+9), f32(craneBase-4), 0.5, color.RGBA{0x99, 0x88, 0x55, 0xff}, false)

		// Mooring posts
		postClr := color.RGBA{0x44, 0x33, 0x11, 0xff}
		vector.DrawFilledRect(img, f32(cx-footW*0.35), f32(footH*0.3), 3, 5, postClr, false)
		vector.DrawFilledRect(img, f32(cx+footW*0.25), f32(footH*0.6), 3, 5, postClr, false)

		a.Buildings[core.Harbor] = setRotation(a.Buildings[core.Harbor], r, img)
	}
	a.FootprintY[core.Harbor] = 0
}

// ---------------------------------------------------------------------------
// Marketplace (4x5) — large open-air market with tent roofs
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateMarketplace() {
	tw, th := 4, 5
	boxH := 14.0
	for r := 0; r < 4; r++ {
		w, h := tw, th
		if r%2 == 1 {
			w, h = h, w
		}
		imgW, imgH := spriteSize(w, h, boxH+28) // extra for tent peaks
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2

		footW := float64(w) * TileWidth
		footH := float64(h) * TileHeight

		// Stone base platform
		baseTop := color.RGBA{0xAA, 0x99, 0x77, 0xff}
		baseLeft := color.RGBA{0x88, 0x77, 0x55, 0xff}
		baseRight := color.RGBA{0x77, 0x66, 0x44, 0xff}
		drawIsoBox(img, cx, 0, footW, footH, boxH, baseTop, baseLeft, baseRight)

		// Market stalls — colored tent roofs
		tentColors := []color.RGBA{
			{0xCC, 0x33, 0x33, 0xff}, // red
			{0x33, 0x66, 0xCC, 0xff}, // blue
			{0xCC, 0x99, 0x22, 0xff}, // yellow
			{0x33, 0x99, 0x44, 0xff}, // green
		}
		stallW := footW * 0.2
		stallH := footH * 0.15
		positions := [][2]float64{
			{-footW * 0.2, footH * 0.2},
			{footW * 0.15, footH * 0.15},
			{-footW * 0.1, footH * 0.5},
			{footW * 0.1, footH * 0.45},
		}
		for i, pos := range positions {
			sx := cx + pos[0]
			sy := pos[1]
			tc := tentColors[i%len(tentColors)]
			// Tent roof (triangle pointing up)
			peakY := sy - 18
			triangle(img, tc, sx, peakY, sx-stallW/2, sy, sx+stallW/2, sy)
			// Tent sides
			triangle(img, darker(tc, 0.3), sx+stallW/2, sy, sx, peakY, sx+stallW/2, sy+stallH)
			_ = stallH
		}

		// Center fountain/well circle
		wellY := footH * 0.38
		vector.DrawFilledCircle(img, f32(cx), f32(wellY), 6, color.RGBA{0x66, 0x88, 0xAA, 0xff}, false)
		vector.StrokeCircle(img, f32(cx), f32(wellY), 7, 1, color.RGBA{0x88, 0x77, 0x55, 0xff}, false)

		a.Buildings[core.Marketplace] = setRotation(a.Buildings[core.Marketplace], r, img)
	}
	a.FootprintY[core.Marketplace] = 0
}

// ---------------------------------------------------------------------------
// House (2x2) — residential building with pitched roof
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateHouse() {
	tw, th := 2, 2
	wallH := 16.0
	roofH := 14.0
	for r := 0; r < 4; r++ {
		w, h := tw, th
		if r%2 == 1 {
			w, h = h, w
		}
		imgW, imgH := spriteSize(w, h, wallH+roofH+2)
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2

		footW := float64(w) * TileWidth
		footH := float64(h) * TileHeight
		hw := footW / 2
		hh := footH / 2

		// Walls
		wallTop := color.RGBA{0xDD, 0xCC, 0xAA, 0xff}
		wallLeft := color.RGBA{0xCC, 0xBB, 0x88, 0xff}
		wallRight := color.RGBA{0xAA, 0x99, 0x66, 0xff}
		drawIsoBox(img, cx, roofH, footW, footH, wallH, wallTop, wallLeft, wallRight)

		// Window on left wall
		winClr := color.RGBA{0x88, 0xBB, 0xDD, 0xCC}
		vector.DrawFilledRect(img, f32(cx-hw*0.6), f32(roofH+hh+wallH*0.2), 5, 5, winClr, false)

		// Door on right wall
		doorClr := color.RGBA{0x66, 0x44, 0x22, 0xff}
		vector.DrawFilledRect(img, f32(cx+hw*0.3), f32(roofH+hh+wallH*0.3), 5, 8, doorClr, false)

		// Pitched roof (two triangular faces)
		roofDark := color.RGBA{0x88, 0x44, 0x22, 0xff}
		roofLight := color.RGBA{0xAA, 0x55, 0x33, 0xff}
		// Roof peak runs along the building's long axis
		peakY := 0.0
		// Left roof face
		quad(img, roofLight,
			cx, peakY,           // peak front
			cx-hw, roofH+hh,     // bottom-left of wall top
			cx, roofH+footH,     // bottom-center
			cx, peakY+roofH*0.7) // peak back
		// Right roof face
		quad(img, roofDark,
			cx, peakY,
			cx+hw, roofH+hh,
			cx, roofH+footH,
			cx, peakY+roofH*0.7)

		// Chimney
		chimX := cx + hw*0.25
		chimY := peakY + 2
		vector.DrawFilledRect(img, f32(chimX), f32(chimY), 4, 8, color.RGBA{0x77, 0x55, 0x44, 0xff}, false)

		a.Buildings[core.House] = setRotation(a.Buildings[core.House], r, img)
	}
	a.FootprintY[core.House] = 14 // roofH
}

// ---------------------------------------------------------------------------
// Fisher Hut (1x1) — small hut near water with fishing net
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateFisherHut() {
	wallH := 12.0
	roofH := 10.0
	for r := 0; r < 4; r++ {
		imgW, imgH := spriteSize(1, 1, wallH+roofH+2)
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2

		// Small wooden hut
		hutTop := color.RGBA{0x77, 0xAA, 0xBB, 0xff}
		hutLeft := color.RGBA{0x66, 0x99, 0xAA, 0xff}
		hutRight := color.RGBA{0x55, 0x88, 0x99, 0xff}
		drawIsoBox(img, cx, roofH, TileWidth, TileHeight, wallH, hutTop, hutLeft, hutRight)

		// Thatched roof
		roofClr := color.RGBA{0x99, 0x88, 0x55, 0xff}
		roofDark := color.RGBA{0x77, 0x66, 0x33, 0xff}
		triangle(img, roofClr, cx, 0, cx-HW-2, roofH+HH+2, cx, roofH+TileHeight+2)
		triangle(img, roofDark, cx, 0, cx+HW+2, roofH+HH+2, cx, roofH+TileHeight+2)

		// Fishing net/pole
		poleX := cx + HW*0.6
		poleY := roofH + HH*0.5
		vector.StrokeLine(img, f32(poleX), f32(poleY), f32(poleX+6), f32(poleY-10), 1, color.RGBA{0x66, 0x55, 0x33, 0xff}, false)
		// Net lines
		vector.StrokeLine(img, f32(poleX+5), f32(poleY-8), f32(poleX+8), f32(poleY-2), 0.5, color.RGBA{0x88, 0x88, 0x77, 0x99}, false)
		vector.StrokeLine(img, f32(poleX+3), f32(poleY-6), f32(poleX+7), f32(poleY-1), 0.5, color.RGBA{0x88, 0x88, 0x77, 0x99}, false)

		a.Buildings[core.FisherHut] = setRotation(a.Buildings[core.FisherHut], r, img)
	}
	a.FootprintY[core.FisherHut] = 10 // roofH
}

// ---------------------------------------------------------------------------
// Woodcutter (1x1) — log cabin with axe and log pile
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateWoodcutter() {
	wallH := 12.0
	roofH := 10.0
	for r := 0; r < 4; r++ {
		imgW, imgH := spriteSize(1, 1, wallH+roofH+2)
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2

		// Log cabin — darker wood
		cabinTop := color.RGBA{0x77, 0x6B, 0x3F, 0xff}
		cabinLeft := color.RGBA{0x66, 0x55, 0x2F, 0xff}
		cabinRight := color.RGBA{0x55, 0x44, 0x1F, 0xff}
		drawIsoBox(img, cx, roofH, TileWidth, TileHeight, wallH, cabinTop, cabinLeft, cabinRight)

		// Dark green roof
		roofClr := color.RGBA{0x44, 0x66, 0x33, 0xff}
		roofDark := color.RGBA{0x33, 0x55, 0x22, 0xff}
		triangle(img, roofClr, cx, 0, cx-HW-2, roofH+HH+2, cx, roofH+TileHeight+2)
		triangle(img, roofDark, cx, 0, cx+HW+2, roofH+HH+2, cx, roofH+TileHeight+2)

		// Log pile (small brown circles at side)
		logClr := color.RGBA{0x8B, 0x6B, 0x3A, 0xff}
		vector.DrawFilledCircle(img, f32(cx-HW*0.5), f32(roofH+HH+wallH*0.6), 3, logClr, false)
		vector.DrawFilledCircle(img, f32(cx-HW*0.5+4), f32(roofH+HH+wallH*0.55), 3, logClr, false)
		vector.DrawFilledCircle(img, f32(cx-HW*0.5+2), f32(roofH+HH+wallH*0.4), 3, darker(logClr, 0.15), false)

		// Axe
		axeX := cx + HW*0.4
		axeY := roofH + HH*0.7
		vector.StrokeLine(img, f32(axeX), f32(axeY), f32(axeX), f32(axeY+10), 1, color.RGBA{0x66, 0x55, 0x33, 0xff}, false)
		// Axe head
		triangle(img, color.RGBA{0x88, 0x88, 0x99, 0xff}, axeX-3, axeY, axeX+3, axeY, axeX, axeY+4)

		a.Buildings[core.Woodcutter] = setRotation(a.Buildings[core.Woodcutter], r, img)
	}
	a.FootprintY[core.Woodcutter] = 10 // roofH
}

// ---------------------------------------------------------------------------
// Ship — sailing vessel with hull and sails
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateShip() {
	imgW := TileWidth + 32
	imgH := TileHeight + 36

	for r := 0; r < 4; r++ {
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2
		cy := float64(imgH) - float64(TileHeight)/2

		hullClr := color.RGBA{0x8B, 0x55, 0x23, 0xff}
		hullDark := color.RGBA{0x6B, 0x35, 0x13, 0xff}
		deckClr := color.RGBA{0xAA, 0x77, 0x44, 0xff}

		var bowX, bowY, sternX, sternY float64
		switch r {
		case 0: // facing NE
			bowX, bowY = cx+20, cy-14
			sternX, sternY = cx-20, cy+14
		case 1: // facing SE
			bowX, bowY = cx+20, cy+14
			sternX, sternY = cx-20, cy-14
		case 2: // facing SW
			bowX, bowY = cx-20, cy+14
			sternX, sternY = cx+20, cy-14
		case 3: // facing NW
			bowX, bowY = cx-20, cy-14
			sternX, sternY = cx+20, cy+14
		}

		// Hull body
		beamL := 8.0
		quad(img, hullClr,
			bowX, bowY,
			cx+beamL, cy,
			sternX, sternY,
			cx-beamL, cy)
		// Hull keel (darker bottom edge)
		quad(img, hullDark,
			cx+beamL, cy,
			sternX, sternY,
			sternX, sternY+4,
			cx+beamL, cy+3)
		quad(img, hullDark,
			cx-beamL, cy,
			sternX, sternY,
			sternX, sternY+4,
			cx-beamL, cy+3)

		// Deck
		quad(img, deckClr,
			bowX, bowY-1,
			cx+beamL-1, cy-1,
			sternX, sternY-1,
			cx-beamL+1, cy-1)

		// Mast
		mastX, mastY := cx, cy-4
		vector.StrokeLine(img, f32(mastX), f32(mastY), f32(mastX), f32(mastY-28), 1.5, color.RGBA{0x55, 0x3A, 0x1A, 0xff}, false)

		// Main sail
		sailClr := color.RGBA{0xF5, 0xF0, 0xE0, 0xff}
		sailShadow := color.RGBA{0xDD, 0xD8, 0xC8, 0xff}
		switch r {
		case 0, 2:
			quad(img, sailClr, mastX-1, mastY-26, mastX+14, mastY-18, mastX+14, mastY-4, mastX-1, mastY-4)
			quad(img, sailShadow, mastX+1, mastY-26, mastX-12, mastY-18, mastX-12, mastY-4, mastX+1, mastY-4)
		case 1, 3:
			quad(img, sailClr, mastX, mastY-26, mastX, mastY-4, mastX+12, mastY-10, mastX+12, mastY-20)
			quad(img, sailShadow, mastX, mastY-26, mastX, mastY-4, mastX-12, mastY-10, mastX-12, mastY-20)
		}

		// Flag at top
		flagClr := color.RGBA{0xCC, 0x22, 0x22, 0xff}
		triangle(img, flagClr, mastX, mastY-28, mastX+6, mastY-26, mastX, mastY-24)

		a.Ship[r] = img
	}
}

// ---------------------------------------------------------------------------
// Trees — varied tree shapes
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateTrees() {
	trunkClr := color.RGBA{0x6B, 0x4A, 0x2A, 0xff}

	for r := 0; r < 4; r++ {
		imgW := TileWidth
		imgH := TileHeight + 28
		img := ebiten.NewImage(imgW, imgH)
		cx := float64(imgW) / 2
		treeTop := float64(imgH) - float64(TileHeight) // where trunk meets ground

		// Trunk
		vector.DrawFilledRect(img, f32(cx-1.5), f32(treeTop-10), 3, 12, trunkClr, false)

		// Layered crown (3 triangles for fullness)
		crownColors := []color.RGBA{
			{0x2D, 0x7A, 0x2D, 0xff},
			{0x35, 0x8B, 0x35, 0xff},
			{0x22, 0x66, 0x22, 0xff},
		}
		// Bottom layer (widest)
		triangle(img, crownColors[2], cx, treeTop-12, cx-12, treeTop-2, cx+12, treeTop-2)
		// Middle layer
		triangle(img, crownColors[0], cx, treeTop-20, cx-10, treeTop-8, cx+10, treeTop-8)
		// Top layer (smallest)
		triangle(img, crownColors[1], cx, treeTop-26, cx-7, treeTop-14, cx+7, treeTop-14)

		a.Tree[r] = img
	}
	a.TreeFootY = 28 // imgH - TileHeight = the extra above the tile footprint
}

// ---------------------------------------------------------------------------
// Roads — flat isometric paths
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateRoads() {
	roadBase := color.RGBA{0x99, 0x88, 0x66, 0xff}
	roadLine := color.RGBA{0x77, 0x66, 0x44, 0xff}

	makeRoad := func() *ebiten.Image {
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, HW, 0, TileWidth, TileHeight, roadBase)
		// Cobblestone-like dots
		for i := 0; i < 6; i++ {
			x := float64(18 + (i%3)*10)
			y := float64(10 + (i/3)*8)
			vector.DrawFilledCircle(img, f32(x), f32(y), 1.2, roadLine, false)
		}
		return img
	}

	a.Road["straight_h"] = makeRoad()
	a.Road["straight_v"] = makeRoad()
	a.Road["corner_ne"] = makeRoad()
	a.Road["corner_nw"] = makeRoad()
	a.Road["corner_se"] = makeRoad()
	a.Road["corner_sw"] = makeRoad()
}

// ---------------------------------------------------------------------------
// Cart — small transport vehicle
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateCart() {
	for r := 0; r < 4; r++ {
		imgW, imgH := 18, 14
		img := ebiten.NewImage(imgW, imgH)

		bodyClr := color.RGBA{0x8B, 0x6B, 0x4B, 0xff}
		wheelClr := color.RGBA{0x44, 0x33, 0x22, 0xff}

		// Cart body
		vector.DrawFilledRect(img, 3, 1, float32(imgW-6), float32(imgH-5), bodyClr, false)
		// Cargo indicator
		vector.DrawFilledRect(img, 5, 2, float32(imgW-10), float32(imgH-8), color.RGBA{0xAA, 0x88, 0x55, 0xff}, false)
		// Wheels
		vector.DrawFilledCircle(img, 4, float32(imgH-3), 2.5, wheelClr, false)
		vector.DrawFilledCircle(img, float32(imgW-4), float32(imgH-3), 2.5, wheelClr, false)

		a.Cart[r] = img
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func setRotation(arr [4]*ebiten.Image, r int, img *ebiten.Image) [4]*ebiten.Image {
	arr[r] = img
	return arr
}
