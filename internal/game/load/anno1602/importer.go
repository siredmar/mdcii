package anno1602

import (
	"fmt"

	"github.com/siredmar/mdcii-engine/internal/anno1602/chunks"
	buildingscod "github.com/siredmar/mdcii-engine/internal/anno1602/cod/buildings"
	files "github.com/siredmar/mdcii-engine/internal/anno1602/fs"
	"github.com/siredmar/mdcii-engine/internal/anno1602/gam"
	haeusercache "github.com/siredmar/mdcii-engine/internal/asset/anno1602/buildings"
	"github.com/siredmar/mdcii-engine/internal/asset/layout"
	"github.com/siredmar/mdcii-engine/internal/game"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
	mapgen "github.com/siredmar/mdcii-engine/internal/world"
)

const implicitGrassCODID = 0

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
	if opts.GameDir == "" {
		return nil, fmt.Errorf("original game directory is required")
	}
	if opts.GamPath == "" {
		return nil, fmt.Errorf("original savegame path is required")
	}
	if buildingCatalog == nil {
		return nil, fmt.Errorf("building catalog is required")
	}

	resolver, err := files.New(opts.GameDir)
	if err != nil {
		return nil, err
	}
	parser, err := gam.NewParser(resolver)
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

// LoadBuildingCatalog loads the cached haeuser.cod building catalog, generating
// it from the original game directory when the cache does not exist.
func LoadBuildingCatalog(gameDir string) (*buildingscod.Buildings, error) {
	return haeusercache.Load(gameDir)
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
	growthDurations := forestGrowthDurations(catalog)
	seen := make(map[int]bool)
	for _, b := range catalog.BuildingsVector {
		registerCODBuildingType(b, seen, growthDurations)
	}
	for _, b := range catalog.Buildings {
		registerCODBuildingType(b, seen, growthDurations)
	}
}

func registerCODBuildingType(b *buildingscod.Building, seen map[int]bool, growthDurations map[int]float64) {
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
	core.RegisterBuildingDef(core.BuildingDef{
		Type:            core.BuildingTypeForCODID(b.Id),
		Name:            fmt.Sprintf("COD %d %s %s", b.Id, b.Kind, prod.Kind),
		Width:           positiveOrDefault(b.Size.W, 1),
		Height:          positiveOrDefault(b.Size.H, 1),
		Production:      core.BuildingProduction{Radius: prod.Radius},
		CODID:           b.Id,
		Kind:            string(b.Kind),
		BuildSample:     string(b.BuildSample),
		ProductionKind:  string(prod.Kind),
		BuildingGroup:   prod.BGruppe,
		RawMaterial:     rawMaterial,
		Produces:        produces,
		ProduceAmount:   produceAmount,
		Inputs:          inputs,
		Capacity:        capacity,
		Interval:        float64(prod.Interval),
		AnimationMode:   int(originalAnimationMode(b)),
		AnimationSteps:  b.AnimationAmount,
		AnimationTime:   b.AnimationTime,
		GrowthDuration:  growthDurations[b.Id],
		DepositResource: originalOreDepositResource(prod),
	})
}

func forestGrowthDurations(catalog *buildingscod.Buildings) map[int]float64 {
	buildingsByID := make(map[int]*buildingscod.Building)
	for _, building := range catalog.BuildingsVector {
		if building != nil {
			buildingsByID[building.Id] = building
		}
	}
	for id, building := range catalog.Buildings {
		if building != nil {
			buildingsByID[id] = building
		}
	}

	durations := make(map[int]float64)
	for id, building := range buildingsByID {
		if building.Kind != buildingscod.KindForrest || building.HouseProduction.Interval <= 0 {
			continue
		}
		if building.AnimationAmount <= 0 {
			panic(fmt.Sprintf("forest growth building %d has interval %d but animation amount %d", id, building.HouseProduction.Interval, building.AnimationAmount))
		}
		transitions := building.AnimationAmount - 1
		if transitions <= 0 {
			transitions = 1
		}
		duration := float64(building.HouseProduction.Interval) / float64(transitions)
		durations[id] = duration
		if material := buildingsByID[id+1]; material != nil && material.HouseProduction.Kind == buildingscod.ProdtypRawMaterial {
			durations[material.Id] = duration
		}
	}
	return durations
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
	growthDurations := forestGrowthDurations(catalog)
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
		if tree := rawGrowthFieldForPlantation(catalog, woodcutter); tree != nil {
			cfg.TreeMaxStage = tree.AnimationAmount - 1
			if duration := growthDurations[tree.Id]; duration > 0 {
				cfg.TreeGrowthDuration = duration
			}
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
		if duration := growthDurations[field.Id]; duration > 0 {
			cfg.GrowthDuration = duration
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
		if originalWareName(b.HouseProduction.Ware) != want && originalRawMaterialName(b.HouseProduction.Rohstoff) != want {
			continue
		}
		if b.HouseProduction.Kind == buildingscod.ProdtypRawGrowth {
			return b
		}
		if growth := catalogBuildingByID(catalog, b.Id-1); growth != nil && growth.HouseProduction.Kind == buildingscod.ProdtypRawGrowth {
			return growth
		}
	}
	return nil
}

func catalogBuildingByID(catalog *buildingscod.Buildings, id int) *buildingscod.Building {
	if building := catalog.Buildings[id]; building != nil {
		return building
	}
	for _, building := range catalog.BuildingsVector {
		if building != nil && building.Id == id {
			return building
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
	// Buildings and roads are spawned directly during island import, so
	// repopulate their derived indexes before computing road connectivity.
	state.RebuildBuildingOccupancy()
	state.RebuildRoadIndex()
	if err := state.ConfigureDefaultBuildingRequirements(); err != nil {
		panic(err)
	}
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
	// INSELHAUS is sparse: an empty field means ordinary grass, not water.
	// Explicit terrain objects below replace that implicit island surface.
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			wx, wy := island.Posx+x, island.Posy+y
			if m.InBounds(wx, wy) {
				m.SetTile(wx, wy, mapgen.TileGrass)
			}
		}
	}

	buildingMask := overlayBuildingMask(island, buildingCatalog)
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			field := island.BaseField(x, y)
			if field.Id == 0xFFFF {
				continue
			}
			if codBuilding, err := buildingCatalog.GetBuilding(field.Id); err == nil {
				width, height := positiveSize(codBuilding.Size.W, codBuilding.Size.H)
				drawW, drawH := game.RotatedFootprint(width, height, field.Orientation%4)
				setIslandTerrainFootprint(m, island, x, y, drawW, drawH, tileTypeForKind(codBuilding.Kind))
			} else {
				setIslandTerrainFootprint(m, island, x, y, 1, 1, mapgen.TileGrass)
			}
		}
	}
	for y := range buildingMask {
		for x, covered := range buildingMask[y] {
			if covered && m.GetTile(island.Posx+x, island.Posy+y) == mapgen.TileForest {
				m.SetTile(island.Posx+x, island.Posy+y, mapgen.TileGrass)
			}
		}
	}
}

func spawnIslandVisuals(state *game.GameState, island *chunks.Island5, buildingCatalog *buildingscod.Buildings) {
	claimedDeposits := make(map[int]bool)
	buildingMask := overlayBuildingMask(island, buildingCatalog)
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			if !island.HasSeparatedLayers() {
				spawnIslandFieldVisual(state, island, buildingCatalog, island.BaseField(x, y), x, y, claimedDeposits)
				continue
			}

			base := island.BaseField(x, y)
			overlay, hasOverlay := island.OverlayField(x, y)
			if buildingMask[y][x] && baseNeedsImplicitGrass(base, buildingCatalog) {
				spawnIslandFieldVisual(state, island, buildingCatalog, chunks.Field{Id: implicitGrassCODID, Posx: x, Posy: y}, x, y, claimedDeposits)
			}
			if base.Id != 0xFFFF && ((!hasOverlay && !buildingMask[y][x]) || retainBaseVisual(base, buildingMask[y][x], buildingCatalog)) {
				spawnIslandFieldVisual(state, island, buildingCatalog, base, x, y, claimedDeposits)
			}
			if hasOverlay {
				spawnIslandFieldVisual(state, island, buildingCatalog, overlay, x, y, claimedDeposits)
			}
		}
	}
}

func spawnIslandFieldVisual(state *game.GameState, island *chunks.Island5, buildingCatalog *buildingscod.Buildings, field chunks.Field, x, y int, claimedDeposits map[int]bool) {
	if field.Id == 0xFFFF {
		return
	}
	codBuilding, err := buildingCatalog.GetBuilding(field.Id)
	if err != nil {
		return
	}

	wx, wy := island.Posx+x, island.Posy+y
	width, height := positiveSize(codBuilding.Size.W, codBuilding.Size.H)
	rot := field.Orientation % 4
	drawW, drawH := game.RotatedFootprint(width, height, rot)
	anchorX, anchorY := layout.AnchorTileOffset(width, height, rot)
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
	animationFrame := field.AnimationCount
	animationMode := originalAnimationMode(codBuilding)
	if animationMode == game.AnimationAlways || (production != nil && animationMode == game.AnimationDuringProduction) {
		animationFrame = 0
	}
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
			AtlasID:         field.Id,
			AnimationFrame:  animationFrame,
			AnchorOffsetX:   anchorX,
			AnchorOffsetY:   anchorY,
			DrawOffsetY:     importedVisualDrawOffsetY(codBuilding.PositionOffset),
			HasAnchorOffset: true,
		},
		game.IslandComp{IslandID: islandID},
		game.OriginalBuildingComp{
			CODID:          codBuilding.Id,
			Kind:           codBuilding.Kind.String(),
			BuildSample:    string(codBuilding.BuildSample),
			ProductionKind: string(codBuilding.HouseProduction.Kind),
			BuildingGroup:  codBuilding.HouseProduction.BGruppe,
			Produces:       produces,
			RawMaterial:    rawMaterial,
			AnimationSteps: codBuilding.AnimationAmount,
			GrowthDuration: core.BuildingDefs[buildingType].GrowthDuration,
		},
	}
	if buildingResource != nil {
		components = append(components, *buildingResource)
	}
	if production != nil {
		components = append(components, *production)
	}
	if animationMode == game.AnimationAlways {
		if timerID, ok := state.AnimationTimerForBuilding(buildingType); ok {
			startedTick, _ := state.AnimationTimerTick(timerID)
			components = append(components, game.BuildingAnimationComp{TimerID: timerID, StartedTick: startedTick})
		}
	}
	if isRoad {
		// Imported roads must participate in pathfinding just like
		// player-placed ones. Connection flags are recomputed after
		// import via RebuildRoadIndex/ConfigureDefaultBuildingRequirements.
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
		state.World.Set(id, game.NewBuildRangeComp(codBuilding.HouseProduction.Radius, wx, wy, drawW, drawH))
	}
}

func overlayBuildingMask(island *chunks.Island5, buildingCatalog *buildingscod.Buildings) [][]bool {
	mask := make([][]bool, island.Height)
	for y := range mask {
		mask[y] = make([]bool, island.Width)
	}
	if !island.HasSeparatedLayers() {
		return mask
	}
	for y := 0; y < island.Height; y++ {
		for x := 0; x < island.Width; x++ {
			field, ok := island.OverlayField(x, y)
			if !ok {
				continue
			}
			codBuilding, err := buildingCatalog.GetBuilding(field.Id)
			if err != nil || !codBuilding.Kind.IsBuilding() {
				continue
			}
			width, height := positiveSize(codBuilding.Size.W, codBuilding.Size.H)
			drawW, drawH := game.RotatedFootprint(width, height, field.Orientation%4)
			for dy := 0; dy < drawH; dy++ {
				for dx := 0; dx < drawW; dx++ {
					if x+dx >= 0 && x+dx < island.Width && y+dy >= 0 && y+dy < island.Height {
						mask[y+dy][x+dx] = true
					}
				}
			}
		}
	}
	return mask
}

func retainBaseVisual(field chunks.Field, coveredByBuilding bool, buildingCatalog *buildingscod.Buildings) bool {
	if !coveredByBuilding {
		return false
	}
	codBuilding, err := buildingCatalog.GetBuilding(field.Id)
	return err == nil && (codBuilding.Kind.IsGround() || codBuilding.Kind.IsWater())
}

func baseNeedsImplicitGrass(field chunks.Field, buildingCatalog *buildingscod.Buildings) bool {
	if field.Id == 0xFFFF {
		return true
	}
	codBuilding, err := buildingCatalog.GetBuilding(field.Id)
	return err != nil || (!codBuilding.Kind.IsGround() && !codBuilding.Kind.IsWater())
}

func setIslandTerrainFootprint(m *mapgen.GameMap, island *chunks.Island5, x, y, width, height int, tile mapgen.TileType) {
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			wx, wy := island.Posx+x+dx, island.Posy+y+dy
			if m.InBounds(wx, wy) {
				m.SetTile(wx, wy, tile)
			}
		}
	}
}

func importedVisualBlocksBuild(kind buildingscod.Kind) bool {
	return kind.IsBuilding()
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

// originalAnimationMode applies the animation flags in their gameplay order:
// ambient water and river visuals loop continuously, resource-stock visuals
// follow inventory, and other positive animation times run during production.
func originalAnimationMode(codBuilding *buildingscod.Building) game.AnimationMode {
	if codBuilding.AnimationAmount == 0 {
		return game.AnimationNone
	}
	if codBuilding.Kind == buildingscod.KindForrest {
		switch codBuilding.HouseProduction.Kind {
		case buildingscod.ProdtypRawGrowth, buildingscod.ProdtypRawMaterial:
			return game.AnimationNone
		}
	}
	if codBuilding.HouseProduction.LagAniFlg != 0 {
		return game.AnimationByResourceStock
	}
	if ambientWaterVisualAnimates(codBuilding) {
		return game.AnimationAlways
	}
	if codBuilding.HouseProduction.Anicontflg != 0 || codBuilding.AnimationTime == buildingscod.TIMENEVER {
		return game.AnimationAlways
	}
	if codBuilding.AnimationTime > 0 {
		return game.AnimationDuringProduction
	}
	return game.AnimationNone
}

func ambientWaterVisualAnimates(codBuilding *buildingscod.Building) bool {
	if codBuilding.AnimationTime <= 0 || codBuilding.AnimationAmount <= 1 {
		return false
	}
	switch codBuilding.Kind {
	case buildingscod.KindSea,
		buildingscod.KindSurf,
		buildingscod.KindBurnCorner,
		buildingscod.KindEstuary,
		buildingscod.KindSlopeSpring,
		buildingscod.KindBeachMouth,
		buildingscod.KindRiver,
		buildingscod.KindRiverCorner:
		return true
	default:
		return false
	}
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
	case kind.IsBeach():
		return mapgen.TileSand
	case kind.IsForrest():
		return mapgen.TileForest
	case kind.IsGround():
		return mapgen.TileGrass
	default:
		return mapgen.TileGrass
	}
}
