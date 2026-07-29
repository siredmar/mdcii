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
	"github.com/siredmar/mdcii-engine/internal/anno1602/graphics/zei"
	"github.com/siredmar/mdcii-engine/internal/anno1602/savegame"
	annoscenario "github.com/siredmar/mdcii-engine/internal/anno1602/scenario"
	"github.com/siredmar/mdcii-engine/internal/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/menu/screens/singleplayer"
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
	Font         *zei.Font
	LastGamePath string
	Savegames    []savegame.Savegame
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
	missionPath, err := resolver.FindPathForFile("gaddata/mission.gad")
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
	fontPath, err := resolver.FindPathForFile("toolgfx/zei20v.zei")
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
	mission, err := loadGadgets(resolver, missionPath)
	if err != nil {
		return nil, fmt.Errorf("load MISSION.GAD: %w", err)
	}

	assets := &Assets{
		Images:  make(map[int]image.Image),
		Gadgets: make(map[int]Gadget),
	}
	assets.Font, err = zei.Load(fontPath)
	if err != nil {
		return nil, fmt.Errorf("load ZEI20V.ZEI: %w", err)
	}
	if err := assets.addScreenGadgets(base, mainmenu.New(singleplayer.ID)); err != nil {
		return nil, fmt.Errorf("main menu: %w", err)
	}
	if err := assets.addScreenGadgets(host, singleplayer.New("", mainmenu.ID)); err != nil {
		return nil, fmt.Errorf("single-player menu: %w", err)
	}
	if err := assets.addScreenGadgets(mission, scenariodetail.New(annoscenario.Scenario{}, singleplayer.ID)); err != nil {
		return nil, fmt.Errorf("scenario detail: %w", err)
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
	assets.Savegames, err = savegame.Load(originalGameDir)
	if err != nil {
		return nil, fmt.Errorf("load savegames: %w", err)
	}
	return assets, nil
}

func (a *Assets) addScreenGadgets(source *basegad.Basegad, definition screens.Definition) error {
	for _, element := range definition.Elements {
		if err := a.addGadget(source, element.GadgetID); err != nil {
			return fmt.Errorf("gadget %d: %w", element.GadgetID, err)
		}
	}
	return nil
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
