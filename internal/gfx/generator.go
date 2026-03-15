package gfx

import (
	"image/color"

	"citybuilder/internal/core"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	TileWidth  = 64
	TileHeight = 32
)

// SpriteAtlas holds all programmatically generated game sprites.
type SpriteAtlas struct {
	Tiles     map[string]*ebiten.Image              // "water", "grass", "sand"
	Buildings map[core.BuildingType][4]*ebiten.Image // 4 rotations
	Ship      [4]*ebiten.Image                      // 4 rotations
	Tree      [4]*ebiten.Image                      // 4 rotations (same image)
	Road      map[string]*ebiten.Image              // "straight_h", "straight_v", "corner_ne", etc.
	Cart      [4]*ebiten.Image
}

// NewSpriteAtlas generates all game graphics and returns a populated atlas.
func NewSpriteAtlas() *SpriteAtlas {
	a := &SpriteAtlas{
		Tiles:     make(map[string]*ebiten.Image),
		Buildings: make(map[core.BuildingType][4]*ebiten.Image),
		Road:      make(map[string]*ebiten.Image),
	}

	a.generateTiles()
	a.generateBuildings()
	a.generateShip()
	a.generateTree()
	a.generateRoads()
	a.generateCart()

	return a
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// fillPath fills the given vector.Path on dst with the specified color.
func fillPath(dst *ebiten.Image, p *vector.Path, clr color.Color) {
	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(clr)
	vector.FillPath(dst, p, nil, op)
}

// drawIsoDiamond draws a filled isometric diamond on img.
// (x,y) is the top-center of the diamond; w and h are the full diamond dims.
func drawIsoDiamond(img *ebiten.Image, x, y, w, h float64, clr color.Color) {
	var p vector.Path
	p.MoveTo(float32(x), float32(y))
	p.LineTo(float32(x+w/2), float32(y+h/2))
	p.LineTo(float32(x), float32(y+h))
	p.LineTo(float32(x-w/2), float32(y+h/2))
	p.Close()
	fillPath(img, &p, clr)
}

// drawIsoBox draws a 3-faced isometric box on img.
// (x,y) is the top-center of the footprint diamond.
// tileW/tileH: footprint diamond size; boxHeight: pixel height of the walls.
func drawIsoBox(img *ebiten.Image, x, y, tileW, tileH, boxHeight float64, topClr, leftClr, rightClr color.Color) {
	hw := tileW / 2
	hh := tileH / 2

	// Left face (quad)
	{
		var p vector.Path
		p.MoveTo(float32(x-hw), float32(y+hh))
		p.LineTo(float32(x), float32(y+tileH))
		p.LineTo(float32(x), float32(y+tileH+boxHeight))
		p.LineTo(float32(x-hw), float32(y+hh+boxHeight))
		p.Close()
		fillPath(img, &p, leftClr)
	}

	// Right face (quad)
	{
		var p vector.Path
		p.MoveTo(float32(x+hw), float32(y+hh))
		p.LineTo(float32(x), float32(y+tileH))
		p.LineTo(float32(x), float32(y+tileH+boxHeight))
		p.LineTo(float32(x+hw), float32(y+hh+boxHeight))
		p.Close()
		fillPath(img, &p, rightClr)
	}

	// Top face (diamond)
	drawIsoDiamond(img, x, y, tileW, tileH, topClr)
}

// ---------------------------------------------------------------------------
// Tiles
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateTiles() {
	type tileDef struct {
		name string
		clr  color.RGBA
	}
	defs := []tileDef{
		{"grass", color.RGBA{0x4a, 0x7c, 0x3f, 0xff}},
		{"water", color.RGBA{0x22, 0x66, 0xaa, 0xff}},
		{"sand", color.RGBA{0xc2, 0xa6, 0x4e, 0xff}},
	}
	for _, d := range defs {
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, TileWidth/2, 0, TileWidth, TileHeight, d.clr)
		a.Tiles[d.name] = img
	}
}

// ---------------------------------------------------------------------------
// Buildings
// ---------------------------------------------------------------------------

type buildingSpec struct {
	typ       core.BuildingType
	tilesW    int
	tilesH    int
	boxHeight float64
	topClr    color.RGBA
	leftClr   color.RGBA
	rightClr  color.RGBA
}

func (a *SpriteAtlas) generateBuildings() {
	specs := []buildingSpec{
		{
			typ: core.Harbor, tilesW: 2, tilesH: 3, boxHeight: 28,
			topClr:   color.RGBA{0x9B, 0x79, 0x24, 0xff},
			leftClr:  color.RGBA{0x8B, 0x69, 0x14, 0xff},
			rightClr: color.RGBA{0x6B, 0x49, 0x04, 0xff},
		},
		{
			typ: core.Marketplace, tilesW: 4, tilesH: 5, boxHeight: 36,
			topClr:   color.RGBA{0xBA, 0x76, 0x43, 0xff},
			leftClr:  color.RGBA{0xAA, 0x66, 0x33, 0xff},
			rightClr: color.RGBA{0x8A, 0x46, 0x13, 0xff},
		},
		{
			typ: core.House, tilesW: 2, tilesH: 2, boxHeight: 24,
			topClr:   color.RGBA{0x77, 0x44, 0x22, 0xff},
			leftClr:  color.RGBA{0xCC, 0x88, 0x44, 0xff},
			rightClr: color.RGBA{0xAA, 0x66, 0x22, 0xff},
		},
		{
			typ: core.FisherHut, tilesW: 1, tilesH: 1, boxHeight: 16,
			topClr:   color.RGBA{0x76, 0xA9, 0xBA, 0xff},
			leftClr:  color.RGBA{0x66, 0x99, 0xAA, 0xff},
			rightClr: color.RGBA{0x46, 0x79, 0x8A, 0xff},
		},
		{
			typ: core.Woodcutter, tilesW: 1, tilesH: 1, boxHeight: 16,
			topClr:   color.RGBA{0x65, 0x7B, 0x3F, 0xff},
			leftClr:  color.RGBA{0x55, 0x6B, 0x2F, 0xff},
			rightClr: color.RGBA{0x35, 0x4B, 0x0F, 0xff},
		},
	}

	for _, s := range specs {
		var rotations [4]*ebiten.Image
		for r := 0; r < 4; r++ {
			tw, th := s.tilesW, s.tilesH
			if r%2 == 1 {
				tw, th = th, tw
			}
			rotations[r] = generateBuildingImage(tw, th, s.boxHeight, s.topClr, s.leftClr, s.rightClr)
		}
		a.Buildings[s.typ] = rotations
	}
}

func generateBuildingImage(tilesW, tilesH int, boxHeight float64, topClr, leftClr, rightClr color.RGBA) *ebiten.Image {
	footW := float64(tilesW) * TileWidth
	footH := float64(tilesH) * TileHeight

	imgW := int(footW)
	imgH := int(footH + boxHeight)

	img := ebiten.NewImage(imgW, imgH)

	cx := footW / 2
	cy := 0.0

	drawIsoBox(img, cx, cy, footW, footH, boxHeight, topClr, leftClr, rightClr)

	return img
}

// ---------------------------------------------------------------------------
// Ship
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateShip() {
	imgW := 2 * TileWidth
	imgH := TileHeight + 24

	hullClr := color.RGBA{0x8B, 0x45, 0x13, 0xff}
	sailClr := color.RGBA{0xFF, 0xFF, 0xEE, 0xff}

	for r := 0; r < 4; r++ {
		img := ebiten.NewImage(imgW, imgH)
		cx := float32(imgW) / 2
		baseY := float32(imgH) - float32(TileHeight)

		// Hull
		{
			var p vector.Path
			if r%2 == 0 {
				p.MoveTo(cx, baseY)
				p.LineTo(cx+40, baseY+8)
				p.LineTo(cx+32, baseY+16)
				p.LineTo(cx-32, baseY+16)
				p.LineTo(cx-40, baseY+8)
			} else {
				p.MoveTo(cx, baseY-4)
				p.LineTo(cx+24, baseY+8)
				p.LineTo(cx, baseY+24)
				p.LineTo(cx-24, baseY+8)
			}
			p.Close()
			fillPath(img, &p, hullClr)
		}

		// Sail
		{
			var p vector.Path
			p.MoveTo(cx, baseY-20)
			p.LineTo(cx+12, baseY)
			p.LineTo(cx-12, baseY)
			p.Close()
			fillPath(img, &p, sailClr)
		}

		a.Ship[r] = img
	}
}

// ---------------------------------------------------------------------------
// Tree
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateTree() {
	imgW := TileWidth
	imgH := TileHeight + 24

	trunkClr := color.RGBA{0x6B, 0x4A, 0x2A, 0xff}
	crownClr := color.RGBA{0x2D, 0x7A, 0x2D, 0xff}

	img := ebiten.NewImage(imgW, imgH)
	cx := float32(imgW) / 2

	// Trunk
	vector.DrawFilledRect(img, cx-2, float32(imgH-TileHeight-4), 4, 12, trunkClr, true)

	// Crown
	{
		var p vector.Path
		p.MoveTo(cx, 0)
		p.LineTo(cx+14, float32(imgH-TileHeight-2))
		p.LineTo(cx-14, float32(imgH-TileHeight-2))
		p.Close()
		fillPath(img, &p, crownClr)
	}

	for r := 0; r < 4; r++ {
		a.Tree[r] = img
	}
}

// ---------------------------------------------------------------------------
// Roads
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateRoads() {
	roadClr := color.RGBA{0x88, 0x77, 0x66, 0xff}
	lineClr := color.RGBA{0x99, 0x88, 0x77, 0xff}

	baseRoad := func() *ebiten.Image {
		img := ebiten.NewImage(TileWidth, TileHeight)
		drawIsoDiamond(img, TileWidth/2, 0, TileWidth, TileHeight, roadClr)
		return img
	}

	// Straight horizontal
	{
		img := baseRoad()
		vector.DrawFilledRect(img, float32(TileWidth/2-20), float32(TileHeight/2-1), 40, 2, lineClr, true)
		a.Road["straight_h"] = img
	}

	// Straight vertical
	{
		img := baseRoad()
		vector.DrawFilledRect(img, float32(TileWidth/2-1), float32(TileHeight/2-10), 2, 20, lineClr, true)
		a.Road["straight_v"] = img
	}

	// Corners
	for _, c := range []string{"corner_ne", "corner_nw", "corner_se", "corner_sw"} {
		img := baseRoad()
		var ox, oy float32
		switch c {
		case "corner_ne":
			ox, oy = float32(TileWidth/2+6), float32(TileHeight/2-4)
		case "corner_nw":
			ox, oy = float32(TileWidth/2-10), float32(TileHeight/2-4)
		case "corner_se":
			ox, oy = float32(TileWidth/2+6), float32(TileHeight/2+2)
		case "corner_sw":
			ox, oy = float32(TileWidth/2-10), float32(TileHeight/2+2)
		}
		vector.DrawFilledRect(img, ox, oy, 4, 4, lineClr, true)
		a.Road[c] = img
	}
}

// ---------------------------------------------------------------------------
// Cart
// ---------------------------------------------------------------------------

func (a *SpriteAtlas) generateCart() {
	cartClr := color.RGBA{0x8B, 0x6B, 0x4B, 0xff}
	wheelClr := color.RGBA{0x55, 0x44, 0x33, 0xff}

	imgW := 20
	imgH := 14

	for r := 0; r < 4; r++ {
		img := ebiten.NewImage(imgW, imgH)

		vector.DrawFilledRect(img, 2, 0, float32(imgW-4), float32(imgH-4), cartClr, true)
		vector.DrawFilledRect(img, 1, float32(imgH-4), 4, 4, wheelClr, true)
		vector.DrawFilledRect(img, float32(imgW-5), float32(imgH-4), 4, 4, wheelClr, true)

		a.Cart[r] = img
	}
}
