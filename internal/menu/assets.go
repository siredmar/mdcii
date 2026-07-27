package menu

import (
	"fmt"
	"image"
	"os"
	"sort"
	"strconv"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
	"github.com/siredmar/mdcii-engine/internal/anno1602/cod/basegad"
	annofs "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/bsh"
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/palette"
)

const (
	MainShipID         = 101
	MainSinglePlayerID = 2
	MainMultiplayerID  = 3
	MainCreditsID      = 4
	MainIntroID        = 5
	MainExitID         = 6

	SingleTableID      = 1001
	SingleNewGameID    = 1002
	SingleLoadGameID   = 1003
	SingleContinueID   = 1004
	SingleMainMenuID   = 1005
	SingleScrollUpID   = 1011
	SingleScrollDownID = 1012
)

var (
	mainGadgetIDs = []int{
		MainShipID,
		MainSinglePlayerID,
		MainMultiplayerID,
		MainCreditsID,
		MainIntroID,
		MainExitID,
	}
	singlePlayerGadgetIDs = []int{
		SingleTableID,
		SingleNewGameID,
		SingleLoadGameID,
		SingleContinueID,
		SingleMainMenuID,
		SingleScrollUpID,
		SingleScrollDownID,
	}
)

type Gadget struct {
	ID       int
	GFX      int
	PressOff int
	Position Point
	Width    int
	Height   int
}

type Assets struct {
	Images       map[int]image.Image
	Gadgets      map[int]Gadget
	LastGamePath string
}

func LoadAssets(originalGameDir string) (*Assets, error) {
	resolver, err := annofs.New(originalGameDir)
	if err != nil {
		return nil, err
	}
	basePath, err := resolver.FindPathForFile("gaddata/base.gad")
	if err != nil {
		return nil, err
	}
	hostPath, err := resolver.FindPathForFile("gaddata/host.gad")
	if err != nil {
		return nil, err
	}
	startPath, err := resolver.FindPathForFile("toolgfx/start.bsh")
	if err != nil {
		return nil, err
	}
	palettePath, err := resolver.FindPathForFile("toolgfx/stadtfld.col")
	if err != nil {
		return nil, err
	}

	base, err := loadGadgets(resolver, basePath)
	if err != nil {
		return nil, fmt.Errorf("load BASE.GAD: %w", err)
	}
	host, err := loadGadgets(resolver, hostPath)
	if err != nil {
		return nil, fmt.Errorf("load HOST.GAD: %w", err)
	}

	assets := &Assets{
		Images:  make(map[int]image.Image),
		Gadgets: make(map[int]Gadget),
	}
	for _, id := range mainGadgetIDs {
		if err := assets.addGadget(base, id); err != nil {
			return nil, fmt.Errorf("main menu gadget %d: %w", id, err)
		}
	}
	for _, id := range singlePlayerGadgetIDs {
		if err := assets.addGadget(host, id); err != nil {
			return nil, fmt.Errorf("single-player gadget %d: %w", id, err)
		}
	}

	indices := map[int]struct{}{0: {}}
	for _, gadget := range assets.Gadgets {
		indices[gadget.GFX] = struct{}{}
		if gadget.PressOff != 0 {
			indices[gadget.GFX+gadget.PressOff] = struct{}{}
		}
	}
	if err := assets.loadImages(startPath, palettePath, indices); err != nil {
		return nil, err
	}
	for id, gadget := range assets.Gadgets {
		img := assets.Images[gadget.GFX]
		bounds := img.Bounds()
		gadget.Width = bounds.Dx()
		gadget.Height = bounds.Dy()
		assets.Gadgets[id] = gadget
	}

	if lastGamePath, findErr := resolver.FindPathForFile("savegame/lastgame.gam"); findErr == nil {
		assets.LastGamePath = lastGamePath
	}
	return assets, nil
}

func loadGadgets(resolver *annofs.Resolver, path string) (*basegad.Basegad, error) {
	parser, err := cod.NewCodWithResolver(resolver, path, false)
	if err != nil {
		return nil, err
	}
	if err := parser.Parse(); err != nil {
		return nil, err
	}
	return basegad.NewBasegad(parser)
}

func (a *Assets) addGadget(source *basegad.Basegad, id int) error {
	gadget, err := source.GetGadget(id)
	if err != nil {
		return err
	}
	a.Gadgets[id] = Gadget{
		ID:       gadget.Id,
		GFX:      gadget.Gfxnr,
		PressOff: gadget.Pressoff,
		Position: Point{X: gadget.Pos.X, Y: gadget.Pos.Y},
		Width:    gadget.Size.W,
		Height:   gadget.Size.H,
	}
	return nil
}

func (a *Assets) loadImages(startPath, palettePath string, indices map[int]struct{}) error {
	data, err := os.ReadFile(startPath)
	if err != nil {
		return fmt.Errorf("read START.BSH: %w", err)
	}
	images, err := bsh.ParseBsh(data)
	if err != nil {
		return fmt.Errorf("parse START.BSH: %w", err)
	}
	pal, err := palette.NewPalette(palettePath)
	if err != nil {
		return fmt.Errorf("load menu palette: %w", err)
	}

	ordered := make([]int, 0, len(indices))
	for index := range indices {
		if index < 0 || index >= len(images) {
			return fmt.Errorf("START.BSH image %d out of bounds", index)
		}
		ordered = append(ordered, index)
	}
	sort.Ints(ordered)
	opts := []bsh.PngOption{bsh.WithBshImages(images), bsh.WithPalette(pal)}
	for _, index := range ordered {
		opts = append(opts, bsh.WithConvertIndex(index))
	}
	decoded, err := bsh.NewPng(opts...)
	if err != nil {
		return fmt.Errorf("decode START.BSH: %w", err)
	}
	for _, index := range ordered {
		img, ok := decoded.Images[strconv.Itoa(index)]
		if !ok {
			return fmt.Errorf("START.BSH image %d was not decoded", index)
		}
		a.Images[index] = img
	}
	return nil
}
