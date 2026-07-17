package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
	atlaspkg "github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/world/rotation"
)

type debugBuildingPlacement struct {
	Type core.BuildingType
	Name string
}

var debugPlacementBuildings = []debugBuildingPlacement{
	{Type: core.Harbor, Name: "harbor"},
	{Type: core.Marketplace, Name: "marketplace"},
	{Type: core.House, Name: "house"},
	{Type: core.FisherHut, Name: "fisher_hut"},
	{Type: core.Woodcutter, Name: "woodcutter"},
}

func main() {
	outPath := flag.String("out", "/tmp/mdcii-placement-debug.png", "output PNG path")
	flag.Parse()
	if err := writePlacementDebugScreenshot(*outPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(*outPath)
}

func writePlacementDebugScreenshot(path string) error {
	atlasObj, err := atlaspkg.LoadAtlasFromJSON(filepath.Join("assets", "gfx-stadtfld.json"))
	if err != nil {
		return err
	}
	catalog, err := game.LoadBuildingVisualCatalog(filepath.Join("assets", "building-visuals.json"))
	if err != nil {
		return err
	}

	const cellW = 320
	const cellH = 240
	projection := isometric.Projection{TileWidth: float64(assetmodel.TileWidth), TileHeight: float64(assetmodel.TileHeight)}
	img := image.NewRGBA(image.Rect(0, 0, cellW*4, cellH*len(debugPlacementBuildings)))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{0xee, 0xee, 0xee, 0xff}), image.Point{}, draw.Src)

	for row, entry := range debugPlacementBuildings {
		def := core.BuildingDefs[entry.Type]
		atlasID := catalog[entry.Type].AtlasID
		for rot := 0; rot < 4; rot++ {
			origin := image.Point{X: rot*cellW + 150, Y: row*cellH + 70}
			w, h := game.RotatedFootprint(def.Width, def.Height, rot)
			for dy := 0; dy < h; dy++ {
				for dx := 0; dx < w; dx++ {
					sx, sy := projection.Project(dx, dy, 0)
					drawDebugDiamond(img, origin.X+int(sx), origin.Y+int(sy), color.RGBA{0x00, 0xff, 0x00, 0x70})
				}
			}

			frame, meta, err := debugAtlasFrame(atlasObj, atlasID, rot)
			if err != nil {
				return fmt.Errorf("%s rot %d: %w", entry.Name, rot, err)
			}
			def := core.BuildingDefs[entry.Type]
			offX, offY := layout.AnchorTileOffset(def.Width, def.Height, rot)
			anchorSX, anchorSY := projection.Project(offX, offY, 0)
			dst := image.Point{
				X: origin.X + int(anchorSX) - meta.PivotX - assetmodel.TileWidth/2,
				Y: origin.Y + int(anchorSY) - meta.PivotY,
			}
			drawDebugGhost(img, frame, dst, 0xb8)
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	return png.Encode(out, img)
}

func debugAtlasFrame(atlasObj *atlaspkg.TextureAtlas, atlasID, rot int) (image.Image, atlaspkg.Metadata, error) {
	set := atlasObj.ImagesMeta[atlasID]
	if set == nil {
		return nil, atlaspkg.Metadata{}, fmt.Errorf("atlas id %d missing", atlasID)
	}
	anim := set.Animations[rotation.IntToRotation(rot)]
	if anim == nil || len(anim.Images) == 0 {
		return nil, atlaspkg.Metadata{}, fmt.Errorf("atlas id %d rotation %d missing", atlasID, rot)
	}
	meta := anim.Images[0].Metadata
	sheetPath := filepath.Join("assets", fmt.Sprintf("gfx-stadtfld-%04d.png", meta.PNGIndex))
	sheetFile, err := os.Open(sheetPath)
	if err != nil {
		return nil, atlaspkg.Metadata{}, err
	}
	defer sheetFile.Close()
	sheet, _, err := image.Decode(sheetFile)
	if err != nil {
		return nil, atlaspkg.Metadata{}, err
	}
	sub, ok := sheet.(interface {
		SubImage(r image.Rectangle) image.Image
	})
	if !ok {
		return nil, atlaspkg.Metadata{}, fmt.Errorf("atlas sheet does not support SubImage")
	}
	return sub.SubImage(image.Rect(meta.X, meta.Y, meta.X+meta.Width, meta.Y+meta.Height)), meta, nil
}

func drawDebugDiamond(dst *image.RGBA, x, y int, clr color.RGBA) {
	hw := assetmodel.TileWidth / 2
	hh := assetmodel.TileHeight / 2
	for py := y; py <= y+assetmodel.TileHeight; py++ {
		for px := x - hw; px <= x+hw; px++ {
			dx := absInt(px - x)
			dy := absInt(py - (y + hh))
			if dx*hh+dy*hw <= hw*hh {
				dst.Set(px, py, alphaOver(dst.At(px, py), clr))
			}
		}
	}
}

func drawDebugGhost(dst *image.RGBA, src image.Image, pt image.Point, alpha uint8) {
	mask := image.NewUniform(color.Alpha{A: alpha})
	rect := image.Rectangle{Min: pt, Max: pt.Add(src.Bounds().Size())}
	draw.DrawMask(dst, rect, src, src.Bounds().Min, mask, image.Point{}, draw.Over)
}

func alphaOver(bg color.Color, fg color.RGBA) color.RGBA {
	br, bgc, bb, ba := bg.RGBA()
	a := uint32(fg.A)
	ia := uint32(0xff) - a
	return color.RGBA{
		R: uint8((uint32(fg.R)*a + (br>>8)*ia) / 0xff),
		G: uint8((uint32(fg.G)*a + (bgc>>8)*ia) / 0xff),
		B: uint8((uint32(fg.B)*a + (bb>>8)*ia) / 0xff),
		A: uint8(a + (ba>>8)*ia/0xff),
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
