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
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens"
	mainmenu "github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/main"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/scenariodetail"
	"github.com/siredmar/mdcii-engine/internal/presentation/menu/screens/singleplayer"
	"github.com/siredmar/mdcii-engine/internal/ui/draw"
	"github.com/siredmar/mdcii-engine/internal/ui/widget/gadget"
)

const imageCollection = "menu/start.bsh"

const fontReference draw.FontRef = "menu/zei20v"

type Assets struct {
	Catalog      gadget.Catalog
	Resources    *gadget.Resources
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

	blueprints := make(map[int]gadget.Blueprint)
	indices := map[int]struct{}{0: {}}
	if err := addScreenBlueprints(base, mainmenu.New(singleplayer.ID), blueprints, indices); err != nil {
		return nil, fmt.Errorf("main menu: %w", err)
	}
	if err := addScreenBlueprints(host, singleplayer.New("", mainmenu.ID), blueprints, indices); err != nil {
		return nil, fmt.Errorf("single-player menu: %w", err)
	}
	for stars := 0; stars < 4; stars++ {
		definition := scenariodetail.New(annoscenario.Scenario{Stars: stars}, singleplayer.ID)
		if err := addScreenBlueprints(mission, definition, blueprints, indices); err != nil {
			return nil, fmt.Errorf("scenario detail: %w", err)
		}
	}

	images, err := loadImages(startPath, palettePath, indices)
	if err != nil {
		return nil, err
	}
	orderedBlueprints := make([]gadget.Blueprint, 0, len(blueprints))
	ids := make([]int, 0, len(blueprints))
	for id := range blueprints {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		blueprint := blueprints[id]
		source := images[blueprint.Base.Frame]
		if source == nil {
			return nil, fmt.Errorf("menu gadget %d image %d missing", id, blueprint.Base.Frame)
		}
		bounds := source.Bounds()
		blueprint.Bounds.W = float64(bounds.Dx())
		blueprint.Bounds.H = float64(bounds.Dy())
		orderedBlueprints = append(orderedBlueprints, blueprint)
	}

	font, err := zei.Load(fontPath)
	if err != nil {
		return nil, fmt.Errorf("load ZEI20V.ZEI: %w", err)
	}
	resources := gadget.NewResources()
	resources.RegisterImages(imageCollection, images)
	resources.RegisterFont(fontReference, gadget.NewZEIFont(font))
	assets := &Assets{
		Catalog:   gadget.NewCatalogFromBlueprints(orderedBlueprints...),
		Resources: resources,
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

func addScreenBlueprints(
	source *basegad.Basegad,
	definition screens.Definition,
	blueprints map[int]gadget.Blueprint,
	indices map[int]struct{},
) error {
	for _, element := range definition.Elements {
		entry, err := source.GetGadget(element.GadgetID)
		if err != nil {
			return fmt.Errorf("gadget %d: %w", element.GadgetID, err)
		}
		blueprint := gadget.BlueprintFrom(*entry, imageCollection)
		blueprints[element.GadgetID] = blueprint
		indices[blueprint.Base.Frame] = struct{}{}
		indices[blueprint.Base.Frame+element.GFXOffset] = struct{}{}
		if blueprint.PressOff != 0 {
			indices[blueprint.Base.Frame+blueprint.PressOff] = struct{}{}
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

func loadImages(startPath, palettePath string, indices map[int]struct{}) (map[int]image.Image, error) {
	data, err := os.ReadFile(startPath)
	if err != nil {
		return nil, fmt.Errorf("read START.BSH: %w", err)
	}
	images, err := bsh.ParseBsh(data)
	if err != nil {
		return nil, fmt.Errorf("parse START.BSH: %w", err)
	}
	pal, err := palette.NewPalette(palettePath)
	if err != nil {
		return nil, fmt.Errorf("load menu palette: %w", err)
	}

	ordered := make([]int, 0, len(indices))
	for index := range indices {
		if index < 0 || index >= len(images) {
			return nil, fmt.Errorf("START.BSH image %d out of bounds", index)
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
		return nil, fmt.Errorf("decode START.BSH: %w", err)
	}
	result := make(map[int]image.Image, len(ordered))
	for _, index := range ordered {
		img, ok := decoded.Images[strconv.Itoa(index)]
		if !ok {
			return nil, fmt.Errorf("START.BSH image %d was not decoded", index)
		}
		result[index] = img
	}
	return result, nil
}
