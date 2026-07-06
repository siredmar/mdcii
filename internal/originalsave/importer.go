package originalsave

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/core"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/mapgen"
	"github.com/siredmar/mdcii-engine/pkg/chunks"
	"github.com/siredmar/mdcii-engine/pkg/cod"
	buildingscod "github.com/siredmar/mdcii-engine/pkg/cod/buildings"
	"github.com/siredmar/mdcii-engine/pkg/files"
	"github.com/siredmar/mdcii-engine/pkg/gam"
)

type Options struct {
	GameDir string
	GamPath string
}

func LoadGameState(opts Options) (*game.GameState, error) {
	if opts.GameDir == "" {
		return nil, fmt.Errorf("original game directory is required")
	}
	if opts.GamPath == "" {
		return nil, fmt.Errorf("original savegame path is required")
	}

	buildingCatalog, err := LoadBuildingCatalog(opts.GameDir)
	if err != nil {
		return nil, err
	}
	return LoadGameStateWithCatalog(opts, buildingCatalog)
}

// LoadGameStateWithCatalog imports an original savegame using an already-loaded
// building catalog, so callers that need the catalog for other purposes (e.g.
// injecting cod-driven radii) do not have to parse haeuser.cod twice.
func LoadGameStateWithCatalog(opts Options, buildingCatalog *buildingscod.Buildings) (*game.GameState, error) {
	if opts.GamPath == "" {
		return nil, fmt.Errorf("original savegame path is required")
	}
	if buildingCatalog == nil {
		return nil, fmt.Errorf("building catalog is required")
	}

	parser, err := gam.NewParser()
	if err != nil {
		return nil, err
	}
	if err := parser.LoadPath(opts.GamPath); err != nil {
		return nil, err
	}
	if err := parser.Parse(buildingCatalog); err != nil {
		return nil, err
	}
	return GameStateFromParser(parser, buildingCatalog), nil
}

// LoadBuildingCatalog parses haeuser.cod from the original game directory into
// the decoded building catalog. Used by both the savegame-import path and the
// new-game path to obtain cod-driven gameplay values.
func LoadBuildingCatalog(gameDir string) (*buildingscod.Buildings, error) {
	if gameDir == "" {
		return nil, fmt.Errorf("original game directory is required")
	}
	f := files.CreateInstance(gameDir)
	haeuserPath, err := f.FindPathForFile("haeuser.cod")
	if err != nil {
		return nil, err
	}
	haeuserCod, err := cod.NewCod(haeuserPath, true)
	if err != nil {
		return nil, err
	}
	if err := haeuserCod.Parse(); err != nil {
		return nil, err
	}
	return buildingscod.NewBuildings(haeuserCod)
}

// ApplyBuildingRadii registers every decoded COD building as a core.BuildingType.
// Legacy simple BuildingDefs keep their built-in fallback radii; runtime code
// selects the COD-derived types when a catalog is available.
func ApplyBuildingRadii(catalog *buildingscod.Buildings) {
	if catalog == nil {
		return
	}
	RegisterCODBuildingTypes(catalog)
}

func RegisterCODBuildingTypes(catalog *buildingscod.Buildings) {
	if catalog == nil {
		return
	}
	seen := make(map[int]bool)
	for _, b := range catalog.BuildingsVector {
		registerCODBuildingType(b, seen)
	}
	for _, b := range catalog.Buildings {
		registerCODBuildingType(b, seen)
	}
}

func registerCODBuildingType(b *buildingscod.Building, seen map[int]bool) {
	if b == nil || b.Id < 0 || seen[b.Id] {
		return
	}
	seen[b.Id] = true
	prod := b.HouseProduction
	rawMaterial := originalRawMaterialName(prod.Rohstoff)
	produces := originalWareName(prod.Ware)
	produceAmount := float64(prod.Prodmenge)
	if produceAmount <= 0 {
		produceAmount = 1
	}
	capacity := float64(prod.Maxlager)
	if capacity <= 0 {
		capacity = 1
	}
	inputs := map[string]float64{}
	if raw := originalRawMaterialName(prod.Rohstoff); raw != "" && originalRawMaterialRequiresStorage(prod.Rohstoff, prod.Ware) {
		amount := float64(prod.Rohmenge)
		if amount <= 0 {
			amount = 1
		}
		inputs[raw] = amount
	}
	if material := originalMaterialName(prod.Workstoff); material != "" {
		amount := float64(prod.Workmenge)
		if amount <= 0 {
			amount = 1
		}
		inputs[material] += amount
	}
	animationFrameDuration := importedVisualAnimationFrameDuration(b.AnimationTime)
	core.RegisterBuildingDef(core.BuildingDef{
		Type:                   core.BuildingTypeForCODID(b.Id),
		Name:                   fmt.Sprintf("COD %d %s %s", b.Id, b.Kind, prod.Kind),
		Width:                  positiveOrDefault(b.Size.W, 1),
		Height:                 positiveOrDefault(b.Size.H, 1),
		Production:             core.BuildingProduction{Radius: prod.Radius},
		CODID:                  b.Id,
		Kind:                   string(b.Kind),
		BuildSample:            string(b.BuildSample),
		ProductionKind:         string(prod.Kind),
		RawMaterial:            rawMaterial,
		Produces:               produces,
		ProduceAmount:          produceAmount,
		Inputs:                 inputs,
		Capacity:               capacity,
		Interval:               float64(prod.Interval),
		AnimationMode:          int(originalAnimationMode(b)),
		AnimationSteps:         b.AnimationAmount,
		AnimationFrameDuration: animationFrameDuration,
		DepositResource:        originalOreDepositResource(prod),
	})
}

func positiveOrDefault(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func FieldConfigFromCatalog(catalog *buildingscod.Buildings) game.FieldConfig {
	cfg := game.DefaultFieldConfig()
	if catalog == nil {
		return cfg
	}
	farm := firstFarmPlantationBuilding(catalog)
	if farm == nil {
		return cfg
	}
	if woodcutter := firstWoodcutterPlantationBuilding(catalog); woodcutter != nil {
		cfg.WoodcutterCODID = woodcutter.Id
		if resource := originalRawMaterialName(woodcutter.HouseProduction.Rohstoff); resource != "" {
			cfg.TreeResource = resource
		}
		if output := originalWareName(woodcutter.HouseProduction.Ware); output != "" {
			cfg.TreeOutput = output
		}
	}
	cfg.FarmCODID = farm.Id
	cfg.FarmType = core.Farm
	cfg.Resource = originalRawMaterialName(farm.HouseProduction.Rohstoff)
	if cfg.Resource == "" {
		cfg.Resource = originalWareName(farm.HouseProduction.Ware)
	}
	cfg.ResourceOutput = originalWareName(farm.HouseProduction.Ware)
	if cfg.ResourceOutput == "" {
		cfg.ResourceOutput = cfg.Resource
	}
	if farm.HouseProduction.Interval > 0 {
		cfg.GrowthDuration = float64(farm.HouseProduction.Interval)
	}
	if farm.HouseProduction.Radius > 0 {
		core.SetBuildingRadius(core.Farm, farm.HouseProduction.Radius)
	}
	if field := rawGrowthFieldForPlantation(catalog, farm); field != nil {
		cfg.FieldCODID = field.Id
		// AnimationAmount is the growth-frame count; MaxStage is the last frame
		// index, so a ready field shows the final mature frame instead of
		// wrapping back to the bare initial frame.
		if field.AnimationAmount > 1 {
			cfg.MaxStage = field.AnimationAmount - 1
		}
		if field.AnimationTime > 0 {
			cfg.GrowthDuration = importedVisualAnimationFrameDuration(field.AnimationTime)
		}
	} else if farm.AnimationAmount > 1 {
		cfg.MaxStage = farm.AnimationAmount - 1
	}
	if cfg.MaxStage <= 0 {
		cfg.MaxStage = 1
	}
	return cfg
}

func ApplyFieldConfig(state *game.GameState, catalog *buildingscod.Buildings) {
	if state == nil {
		return
	}
	state.SetFieldConfig(FieldConfigFromCatalog(catalog))
}

type BuildMenuTypes struct {
	Harbor      core.BuildingType
	Marketplace core.BuildingType
	House       core.BuildingType
	FisherHut   core.BuildingType
	Woodcutter  core.BuildingType
	Farm        core.BuildingType
}

func BuildMenuTypesFromCatalog(catalog *buildingscod.Buildings) BuildMenuTypes {
	types := BuildMenuTypes{
		Harbor:      core.Harbor,
		Marketplace: core.Marketplace,
		House:       core.House,
		FisherHut:   core.FisherHut,
		Woodcutter:  core.Woodcutter,
		Farm:        core.Farm,
	}
	if catalog == nil {
		return types
	}
	for _, b := range catalog.BuildingsVector {
		if b == nil {
			continue
		}
		btype := core.BuildingTypeForCODID(b.Id)
		switch {
		case types.Harbor == core.Harbor && b.Kind == buildingscod.KindHeadquarters:
			types.Harbor = btype
		case types.Marketplace == core.Marketplace && b.HouseProduction.Kind == buildingscod.ProdtypMarket:
			types.Marketplace = btype
		case types.House == core.House && b.HouseProduction.Kind == buildingscod.ProdtypResidence:
			types.House = btype
		case types.FisherHut == core.FisherHut && b.HouseProduction.Kind == buildingscod.ProdtypFishery:
			types.FisherHut = btype
		case types.Woodcutter == core.Woodcutter && b.HouseProduction.Kind == buildingscod.ProdtypPlantation && b.HouseProduction.Ware == buildingscod.WareWood:
			types.Woodcutter = btype
		}
	}
	for _, b := range catalog.BuildingsVector {
		if b == nil || b.HouseProduction.Kind != buildingscod.ProdtypPlantation || b.HouseProduction.Ware == buildingscod.WareWood {
			continue
		}
		if rawGrowthFieldForPlantation(catalog, b) == nil {
			continue
		}
		types.Farm = core.BuildingTypeForCODID(b.Id)
		break
	}
	return types
}

func firstWoodcutterPlantationBuilding(catalog *buildingscod.Buildings) *buildingscod.Building {
	for _, b := range catalog.BuildingsVector {
		if b != nil && b.HouseProduction.Kind == buildingscod.ProdtypPlantation && b.HouseProduction.Ware == buildingscod.WareWood {
			return b
		}
	}
	return nil
}

func firstFarmPlantationBuilding(catalog *buildingscod.Buildings) *buildingscod.Building {
	for _, b := range catalog.BuildingsVector {
		if b == nil || b.HouseProduction.Kind != buildingscod.ProdtypPlantation || b.HouseProduction.Ware == buildingscod.WareWood {
			continue
		}
		if rawGrowthFieldForPlantation(catalog, b) != nil {
			return b
		}
	}
	return nil
}

func rawGrowthFieldForPlantation(catalog *buildingscod.Buildings, farm *buildingscod.Building) *buildingscod.Building {
	want := originalRawMaterialName(farm.HouseProduction.Rohstoff)
	if want == "" {
		want = originalWareName(farm.HouseProduction.Ware)
	}
	for _, b := range catalog.BuildingsVector {
		if b == nil {
			continue
		}
		switch b.HouseProduction.Kind {
		case buildingscod.ProdtypRawGrowth, buildingscod.ProdtypRawMaterial:
		default:
			continue
		}
		if originalWareName(b.HouseProduction.Ware) == want || originalRawMaterialName(b.HouseProduction.Rohstoff) == want {
			return b
		}
	}
	return nil
}

func GameStateFromParser(parser *gam.GamParser, buildingCatalog *buildingscod.Buildings) *game.GameState {
	RegisterCODBuildingTypes(buildingCatalog)
	gameMap := newMapForIslands(parser.Islands5)
	for _, island := range parser.Islands5 {
		copyIslandTiles(gameMap, island, buildingCatalog)
	}

	state := game.NewGameStateWithOptions(gameMap, game.GameStateOptions{SpawnForestTrees: false})
	ApplyFieldConfig(state, buildingCatalog)
	for _, island := range parser.Islands5 {
		spawnIslandVisuals(state, island, buildingCatalog)
	}
	importKontor2Stock(state, parser)
	// Roads are spawned directly during island import, so populate the tile
	// index that HasRoad/FindPath rely on, then compute building connectivity.
	state.RebuildRoadIndex()
	state.RefreshRoadConnections()
	return state
}

func newMapForIslands(islands []*chunks.Island5) *mapgen.GameMap {
	width, height := 1, 1
	for _, island := range islands {
		if island.Posx+island.Width > width {
			width = island.Posx + island.Width
		}
		if island.Posy+island.Height > height {
			height = island.Posy + island.Height
		}
	}
	m := &mapgen.GameMap{Width: width, Height: height}
	m.Tiles = make([][]mapgen.TileType, height)
	for y := range m.Tiles {
		m.Tiles[y] = make([]mapgen.TileType, width)
		for x := range m.Tiles[y] {
			m.Tiles[y][x] = mapgen.TileWater
		}
	}
	return m
}

func copyIslandTiles(m *mapgen.GameMap, island *chunks.Island5, buildingCatalog *buildingscod.Buildings) {
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			field := island.Layers.Top.Get(x, y)
			if field.Id == 0xFFFF {
				continue
			}
			wx, wy := island.Posx+x, island.Posy+y
			if !m.InBounds(wx, wy) {
				continue
			}
			if codBuilding, err := buildingCatalog.GetBuilding(field.Id); err == nil {
				m.SetTile(wx, wy, tileTypeForKind(codBuilding.Kind))
			} else {
				m.SetTile(wx, wy, mapgen.TileGrass)
			}
		}
	}
}

func spawnIslandVisuals(state *game.GameState, island *chunks.Island5, buildingCatalog *buildingscod.Buildings) {
	claimedDeposits := make(map[int]bool)
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			field := island.Layers.Top.Get(x, y)
			if field.Id == 0xFFFF {
				continue
			}
			codBuilding, err := buildingCatalog.GetBuilding(field.Id)
			if err != nil {
				continue
			}

			wx, wy := island.Posx+x, island.Posy+y
			width, height := positiveSize(codBuilding.Size.W, codBuilding.Size.H)
			rot := field.Orientation % 4
			drawW, drawH := game.RotatedFootprint(width, height, rot)
			anchorX, anchorY := game.AtlasBuildingAnchorTileOffsetForFootprint(width, height, rot)
			islandID := 0
			if state.Map.InBounds(wx, wy) {
				islandID = state.IslandIDs[wy][wx]
			}

			buildingResource, production := originalResourceComponents(codBuilding)
			if production != nil && production.DepositResource != "" {
				production.DepositRemaining = originalDepositStock(island, x, y, claimedDeposits)
			}

			// A growing raw-growth crop tile carries no crop identity of its
			// own; its ripe partner at CODID+1 does. Adopt the ripe crop's
			// ware/raw-material so the tile is typed as farmland, not wood,
			// while keeping the growing building's graphic and animation.
			produces := originalWareName(codBuilding.HouseProduction.Ware)
			rawMaterial := originalRawMaterialName(codBuilding.HouseProduction.Rohstoff)
			if ripe := resolveGrowingCropCODBuilding(buildingCatalog, codBuilding); ripe != nil {
				if r := originalRawMaterialName(ripe.HouseProduction.Rohstoff); r != "" {
					rawMaterial = r
				}
				if w := originalWareName(ripe.HouseProduction.Ware); w != "" {
					produces = w // e.g. Grain / Cotton / TobaccoPlant
					if rawMaterial == "" {
						rawMaterial = w
					}
				}
			}
			buildingType := core.BuildingTypeForCODID(codBuilding.Id)
			isRoad := codBuilding.Kind.IsRoad()
			components := []any{
				game.PositionComp{X: wx, Y: wy},
				game.BuildingComp{
					Type:     buildingType,
					Width:    drawW,
					Height:   drawH,
					Rotation: rot,
					Built:    true,
				},
				game.BuildingVisualComp{
					AtlasID:                field.Id,
					AnimationFrame:         field.AnimationCount,
					AnimationFrameDuration: importedVisualAnimationFrameDuration(codBuilding.AnimationTime),
					AnchorOffsetX:          anchorX,
					AnchorOffsetY:          anchorY,
					DrawOffsetY:            importedVisualDrawOffsetY(codBuilding.PositionOffset),
					HasAnchorOffset:        true,
				},
				game.IslandComp{IslandID: islandID},
				game.OriginalBuildingComp{
					CODID:          codBuilding.Id,
					Kind:           codBuilding.Kind.String(),
					BuildSample:    string(codBuilding.BuildSample),
					ProductionKind: string(codBuilding.HouseProduction.Kind),
					Produces:       produces,
					RawMaterial:    rawMaterial,
					AnimationSteps: codBuilding.AnimationAmount,
				},
			}
			if buildingResource != nil {
				components = append(components, *buildingResource)
			}
			if production != nil {
				components = append(components, *production)
			}
			if importedVisualAnimates(codBuilding) && production == nil {
				components = append(components, game.BuildingAnimationComp{})
			}
			if isRoad {
				// Imported roads must participate in pathfinding just like
				// player-placed ones. Connection flags are recomputed after
				// import via RebuildRoadIndex/RefreshRoadConnections.
				components = append(components, game.RoadComp{})
			}
			if !importedVisualBlocksBuild(codBuilding.Kind) {
				components = append(components, game.NonBlockingComp{})
			}
			id := state.World.Spawn(components...)
			if providerType, ok := originalCapacityProviderType(codBuilding); ok {
				state.ConfigureCapacityProviderBuilding(id, islandID, wx, wy, drawW, drawH, providerType, codBuilding.HouseProduction.Radius)
			} else if !isRoad && codBuilding.HouseProduction.Radius > 0 {
				// Every imported building projects its own COD coverage radius.
				// Hubs get their BuildRangeComp above.
				state.World.Set(id, game.BuildRangeComp{
					Range:   codBuilding.HouseProduction.Radius,
					CenterX: wx + drawW/2,
					CenterY: wy + drawH/2,
				})
			}
		}
	}
}

func importedVisualBlocksBuild(kind buildingscod.Kind) bool {
	return kind.IsBuilding()
}

func importedVisualAnimates(codBuilding *buildingscod.Building) bool {
	return codBuilding.AnimationTime > 0 && codBuilding.AnimationAmount > 1
}

func originalCapacityProviderType(codBuilding *buildingscod.Building) (core.BuildingType, bool) {
	switch {
	case codBuilding.Kind == buildingscod.KindHeadquarters:
		return core.Harbor, true
	case codBuilding.HouseProduction.Kind == buildingscod.ProdtypMarket:
		return core.Marketplace, true
	default:
		return core.House, false
	}
}

func originalResourceComponents(codBuilding *buildingscod.Building) (*game.BuildingResourceComp, *game.OriginalProductionComp) {
	p := codBuilding.HouseProduction
	if originalProductionIsRawSource(p.Kind) {
		return nil, nil
	}
	produces := originalWareName(p.Ware)
	if produces == "" || p.Interval <= 0 {
		return nil, nil
	}
	capacity := float64(p.Maxlager)
	if capacity <= 0 {
		capacity = 1
	}
	produceAmount := float64(p.Prodmenge)
	if produceAmount <= 0 {
		produceAmount = 1
	}
	inputs := make(map[string]float64)
	if raw := originalRawMaterialName(p.Rohstoff); raw != "" && originalRawMaterialRequiresStorage(p.Rohstoff, p.Ware) {
		amount := float64(p.Rohmenge)
		if amount <= 0 {
			amount = 1
		}
		inputs[raw] = amount
	}
	if material := originalMaterialName(p.Workstoff); material != "" {
		amount := float64(p.Workmenge)
		if amount <= 0 {
			amount = 1
		}
		inputs[material] += amount
	}
	return &game.BuildingResourceComp{
			Wares:    make(map[string]float64),
			Inbox:    make(map[string]float64),
			Outbox:   make(map[string]float64),
			Capacity: capacity,
		}, &game.OriginalProductionComp{
			Produces:        produces,
			ProduceAmount:   produceAmount,
			Inputs:          inputs,
			DepositResource: originalOreDepositResource(p),
			Interval:        float64(p.Interval),
			AnimationMode:   originalAnimationMode(codBuilding),
			AnimationSteps:  codBuilding.AnimationAmount,
			Radius:          float64(p.Radius),
		}
}

// originalAnimationMode maps the decoded haeuser.cod Anicontflg onto the
// engine's animation modes: continuous (sails spin while working) when the
// flag is set, otherwise good-based (sprite ticks per produced unit).
func originalAnimationMode(codBuilding *buildingscod.Building) game.AnimationMode {
	if codBuilding.HouseProduction.Anicontflg != 0 && codBuilding.AnimationTime != buildingscod.TIMENEVER {
		return game.AnimationContinuous
	}
	return game.AnimationOnProduce
}

func importKontor2Stock(state *game.GameState, parser *gam.GamParser) {
	if parser.Kontor2 == nil {
		return
	}
	islandsByOriginalNumber := make(map[int]*chunks.Island5)
	for _, island := range parser.Islands5 {
		islandsByOriginalNumber[island.IslandNumber] = island
	}
	for _, entry := range parser.Kontor2.Entries {
		island, ok := islandsByOriginalNumber[entry.IslandNumber]
		if !ok {
			continue
		}
		wx, wy := island.Posx+entry.LocalX, island.Posy+entry.LocalY
		if !state.Map.InBounds(wx, wy) {
			continue
		}
		islandID := state.IslandIDs[wy][wx]
		if islandID == 0 {
			continue
		}
		for _, slot := range entry.StockSlots {
			ware := originalKontorWareName(slot.WareCode)
			if ware == "" {
				continue
			}
			state.AddIslandWareName(islandID, ware, slot.Tons())
		}
	}
}

func originalKontorWareName(code uint16) string {
	switch code {
	case 0x0961:
		return string(buildingscod.WareIronOre)
	case 0x0965:
		return string(buildingscod.WareGold)
	case 0x05e1:
		return string(buildingscod.WareWool)
	case 0x05e7:
		return string(buildingscod.WareSugarCane)
	case 0x05e3:
		return string(buildingscod.WareTobacco)
	case 0x05e9:
		return string(buildingscod.WareMeat)
	case 0x05df:
		return string(buildingscod.WareGrain)
	case 0x01f5:
		return string(buildingscod.WareFlour)
	case 0x0209:
		return string(buildingscod.WareIron)
	case 0x0205:
		return string(buildingscod.WareSwords)
	case 0x0211:
		return string(buildingscod.WareMusket)
	case 0x020f:
		return string(buildingscod.WareCannons)
	case 0x0433:
		return string(buildingscod.WareFood)
	case 0x020d:
		return string(buildingscod.WareTobaccoGoods)
	case 0x05dd:
		return string(buildingscod.WareSpices)
	case 0x05e5:
		return string(buildingscod.WareCocoa)
	case 0x0207:
		return string(buildingscod.WareAlcohol)
	case 0x01fb:
		return string(buildingscod.WareCloth)
	case 0x01f9:
		return string(buildingscod.WareClothing)
	case 0x0215:
		return string(buildingscod.WareJewelry)
	case 0x0203:
		return string(buildingscod.WareTool)
	case 0x07d1:
		return string(buildingscod.WareWood)
	case 0x0201:
		return string(buildingscod.WareStones)
	default:
		return ""
	}
}

func originalProductionIsRawSource(kind buildingscod.Prodtyp) bool {
	switch kind {
	case buildingscod.ProdtypRawMaterial, buildingscod.ProdtypRawGrowth, buildingscod.ProdtypRawOre:
		return true
	default:
		return false
	}
}

func originalOreDepositResource(p buildingscod.HouseProductionType) string {
	if p.Erzbergnr == "" || p.Erzbergnr == buildingscod.OreMountainUnset {
		return ""
	}
	return originalWareName(p.Ware)
}

func originalDepositStock(island *chunks.Island5, localX, localY int, claimed map[int]bool) float64 {
	bestIndex := -1
	bestDistance := int(^uint(0) >> 1)
	for index, deposit := range append(island.Eisenberg[:], island.Vulkanberg[:]...) {
		if claimed[index] || deposit.Stock <= 0 {
			continue
		}
		distance := abs(localX-deposit.Posx) + abs(localY-deposit.Posy)
		if distance < bestDistance {
			bestIndex = index
			bestDistance = distance
		}
	}
	if bestIndex < 0 {
		return 0
	}
	claimed[bestIndex] = true
	const stockUnitsPerTon = 256
	deposits := append(island.Eisenberg[:], island.Vulkanberg[:]...)
	return float64(deposits[bestIndex].Stock) / stockUnitsPerTon
}

func importedVisualDrawOffsetY(positionOffset int) int {
	const groundPositionOffset = 20
	return groundPositionOffset - positionOffset
}

func importedVisualAnimationFrameDuration(animationTime int) float64 {
	if animationTime <= 0 {
		return 0
	}
	// AnimTime is milliseconds per frame in haeuser.cod (mill=90, windmill=130),
	// so convert to seconds. The previous /10 made mills advance one frame every
	// ~9s instead of ~0.09s.
	return float64(animationTime) / 1000
}

func positiveSize(width, height int) (int, int) {
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}
	return width, height
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// resolveGrowingCropCODBuilding returns the ripe-stage building whose crop this
// growing raw-growth tile represents, or nil if it is wood/not a crop. Every
// crop/tree in haeuser.cod exists as a consecutive (growing, ripe) id pair; the
// growing stage carries no crop identity, so we look up the ripe partner at
// CODID+1 to distinguish a crop (Grain, Cotton, …) from wood (Tree/Wood).
func resolveGrowingCropCODBuilding(cat *buildingscod.Buildings, b *buildingscod.Building) *buildingscod.Building {
	if b.Kind != buildingscod.KindForrest {
		return nil
	}
	if b.HouseProduction.Kind != buildingscod.ProdtypRawGrowth {
		return nil
	}
	ripe, err := cat.GetBuilding(b.Id + 1)
	if err != nil {
		return nil
	}
	if ripe.HouseProduction.Kind != buildingscod.ProdtypRawMaterial {
		return nil
	}
	switch ripe.HouseProduction.Ware {
	case buildingscod.WareTree, buildingscod.WareWood, buildingscod.WareNoWare, "":
		return nil // wood or empty -> leave as forest
	}
	return ripe
}

func originalWareName(ware buildingscod.Ware) string {
	switch ware {
	case "", buildingscod.WareUnset, buildingscod.WareNoWare, buildingscod.WareAll:
		return ""
	default:
		return string(ware)
	}
}

func originalRawMaterialName(raw buildingscod.RawMaterial) string {
	switch raw {
	case "", buildingscod.RawMaterialUnset, buildingscod.RawMaterialNoWare, buildingscod.RawMaterialAll:
		return ""
	default:
		return string(raw)
	}
}

func originalRawMaterialRequiresStorage(raw buildingscod.RawMaterial, produces buildingscod.Ware) bool {
	if string(raw) == string(produces) {
		return false
	}
	switch raw {
	case buildingscod.RawMaterialTree,
		buildingscod.RawMaterialFish,
		buildingscod.RawMaterialGrass,
		buildingscod.RawMaterialWild,
		buildingscod.RawMaterialSpicePlant,
		buildingscod.RawMaterialTobaccoPlant,
		buildingscod.RawMaterialCocoaPlant,
		buildingscod.RawMaterialSugarCane,
		buildingscod.RawMaterialCotton,
		buildingscod.RawMaterialGrapes:
		return false
	default:
		return true
	}
}

func originalMaterialName(material buildingscod.Material) string {
	switch material {
	case "", buildingscod.MaterialUnset:
		return ""
	default:
		return string(material)
	}
}

func tileTypeForKind(kind buildingscod.Kind) mapgen.TileType {
	switch {
	case kind.IsWater():
		return mapgen.TileWater
	case kind.IsForrest():
		return mapgen.TileForest
	case kind.IsGround():
		return mapgen.TileGrass
	default:
		return mapgen.TileGrass
	}
}
