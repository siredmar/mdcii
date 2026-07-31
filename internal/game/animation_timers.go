package game

import (
	"sort"
	"time"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game/building"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
)

// AnimationTimerID is a frame duration in milliseconds. Positive values come
// from catalog animation time; always-running entries use a stable fallback.
type AnimationTimerID int

const (
	defaultAnimationTimerID     AnimationTimerID = 85
	marketplaceAnimationTimerID AnimationTimerID = 45_000
)

type animationTimer struct {
	ID      AnimationTimerID
	Tick    uint64
	Elapsed time.Duration
}

// ConfigureBuildingAnimationTimers deduplicates the timers referenced by the
// building catalog and records which building type uses each timer.
func (gs *GameState) ConfigureBuildingAnimationTimers(source *building.Catalog) {
	existing := make(map[AnimationTimerID]animationTimer, len(gs.animationTimers))
	for _, timer := range gs.animationTimers {
		existing[timer.ID] = timer
	}

	gs.animationTimerByBuilding = make(map[core.BuildingID]AnimationTimerID)
	type timerDefinition struct {
		id             core.BuildingID
		mode           building.AnimationMode
		time           int
		steps          int
		productionKind building.ProductionKind
	}
	defs := make([]timerDefinition, 0)
	if source != nil {
		definitions := source.All()
		defs = make([]timerDefinition, 0, len(definitions))
		for _, definition := range definitions {
			defs = append(defs, timerDefinition{
				id:             definition.ID,
				mode:           definition.Animation.Mode,
				time:           definition.Animation.Time,
				steps:          definition.Animation.Steps,
				productionKind: definition.Production.Kind,
			})
		}
	}

	gs.animationModeByBuilding = make(map[core.BuildingID]AnimationMode, len(defs))
	ids := make(map[AnimationTimerID]struct{})
	for _, def := range defs {
		buildingType := def.id
		mode := animationModeFromCatalog(def.mode)
		gs.animationModeByBuilding[buildingType] = mode
		if mode == AnimationByResourceStock || mode == AnimationNone {
			continue
		}
		animationTime := def.time
		if mode == AnimationAlways && animationTime <= 0 && def.steps != 0 {
			if def.productionKind == building.ProductionMarket {
				animationTime = int(marketplaceAnimationTimerID)
			} else {
				animationTime = int(defaultAnimationTimerID)
			}
		}
		if animationTime <= 0 {
			continue
		}
		id := AnimationTimerID(animationTime)
		gs.animationTimerByBuilding[buildingType] = id
		ids[id] = struct{}{}
	}

	ordered := make([]int, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, int(id))
	}
	sort.Ints(ordered)

	gs.animationTimers = make([]animationTimer, 0, len(ordered))
	gs.animationTimerIndex = make(map[AnimationTimerID]int, len(ordered))
	for _, rawID := range ordered {
		id := AnimationTimerID(rawID)
		timer := existing[id]
		timer.ID = id
		gs.animationTimerIndex[id] = len(gs.animationTimers)
		gs.animationTimers = append(gs.animationTimers, timer)
	}
}

func animationModeFromCatalog(mode building.AnimationMode) AnimationMode {
	switch mode {
	case building.AnimationDuringProduction:
		return AnimationDuringProduction
	case building.AnimationByResourceStock:
		return AnimationByResourceStock
	case building.AnimationAlways:
		return AnimationAlways
	case building.AnimationNone:
		return AnimationNone
	default:
		return AnimationDuringProduction
	}
}

// AnimationTimerForBuilding returns the global timer assigned to a building type.
func (gs *GameState) AnimationTimerForBuilding(buildingType core.BuildingID) (AnimationTimerID, bool) {
	id, ok := gs.animationTimerByBuilding[buildingType]
	return id, ok
}

// AnimationTimerTick returns the current tick of one global timer.
func (gs *GameState) AnimationTimerTick(id AnimationTimerID) (uint64, bool) {
	index, ok := gs.animationTimerIndex[id]
	if !ok {
		return 0, false
	}
	return gs.animationTimers[index].Tick, true
}

// AnimationTimerDuration returns one timer bucket's duration in seconds.
func (gs *GameState) AnimationTimerDuration(id AnimationTimerID) (float64, bool) {
	if _, ok := gs.animationTimerIndex[id]; !ok {
		return 0, false
	}
	return float64(time.Duration(id)*time.Millisecond) / float64(time.Second), true
}

// AdvanceAnimationTimers advances the small, deduplicated set of global timers.
func (gs *GameState) AdvanceAnimationTimers(dt float64) {
	if dt <= 0 {
		return
	}
	delta := time.Duration(dt * float64(time.Second))
	if delta <= 0 {
		return
	}
	for index := range gs.animationTimers {
		timer := &gs.animationTimers[index]
		duration := time.Duration(timer.ID) * time.Millisecond
		if duration <= 0 {
			continue
		}
		timer.Elapsed += delta
		if timer.Elapsed < duration {
			continue
		}
		advance := uint64(timer.Elapsed / duration)
		timer.Tick += advance
		timer.Elapsed -= time.Duration(advance) * duration
	}
}

func (gs *GameState) savedAnimationTimers() []SavedAnimationTimer {
	saved := make([]SavedAnimationTimer, len(gs.animationTimers))
	for index, timer := range gs.animationTimers {
		saved[index] = SavedAnimationTimer{
			ID:           timer.ID,
			Tick:         timer.Tick,
			ElapsedNanos: int64(timer.Elapsed),
		}
	}
	return saved
}

func (gs *GameState) restoreAnimationTimers(saved []SavedAnimationTimer) {
	for _, value := range saved {
		index, ok := gs.animationTimerIndex[value.ID]
		if !ok {
			index = len(gs.animationTimers)
			gs.animationTimerIndex[value.ID] = index
			gs.animationTimers = append(gs.animationTimers, animationTimer{ID: value.ID})
		}
		gs.animationTimers[index].Tick = value.Tick
		gs.animationTimers[index].Elapsed = time.Duration(value.ElapsedNanos)
	}
}

// normalizeLoadedBuildingAnimations migrates marker-only legacy saves and
// enforces the idle frame for production buildings saved while inactive.
func (gs *GameState) normalizeLoadedBuildingAnimations() {
	for _, id := range ecs.Query2Unsorted[BuildingAnimationComp, BuildingComp](gs.World) {
		animation, _ := ecs.GetComponent[BuildingAnimationComp](gs.World, id)
		building, _ := ecs.GetComponent[BuildingComp](gs.World, id)
		mode := gs.animationModeByBuilding[building.Type]
		if mode == AnimationByResourceStock || mode == AnimationNone {
			gs.World.Remove(id, "game.BuildingAnimationComp")
			continue
		}
		if animation.TimerID > 0 {
			if _, ok := gs.AnimationTimerTick(animation.TimerID); ok {
				continue
			}
		}
		timerID, ok := gs.AnimationTimerForBuilding(building.Type)
		if !ok {
			gs.World.Remove(id, "game.BuildingAnimationComp")
			continue
		}
		startedTick, _ := gs.AnimationTimerTick(timerID)
		animation.TimerID = timerID
		animation.StartedTick = startedTick
		ecs.SetComponent(gs.World, id, *animation)
	}
	for _, id := range ecs.Query2Unsorted[BuildingComp, BuildingVisualComp](gs.World) {
		building, _ := ecs.GetComponent[BuildingComp](gs.World, id)
		if gs.animationModeByBuilding[building.Type] == AnimationAlways {
			gs.setBuildingAnimationActive(id, true)
		}
	}

	for _, id := range ecs.Query1Unsorted[ProductionComp](gs.World) {
		production, _ := ecs.GetComponent[ProductionComp](gs.World, id)
		switch production.AnimationMode {
		case AnimationByResourceStock, AnimationNone:
			gs.World.Remove(id, "game.BuildingAnimationComp")
			continue
		case AnimationAlways:
			gs.setBuildingAnimationActive(id, true)
		case AnimationDuringProduction:
			if production.Active {
				gs.setBuildingAnimationActive(id, true)
			} else {
				gs.resetBuildingAnimation(id)
			}
		}
	}
	for _, id := range ecs.Query1Unsorted[ProducerComp](gs.World) {
		producer, _ := ecs.GetComponent[ProducerComp](gs.World, id)
		if producer.Stock >= producer.MaxStock {
			gs.resetBuildingAnimation(id)
		}
	}
}

func (gs *GameState) resetBuildingAnimation(id ecs.EntityID) {
	gs.World.Remove(id, "game.BuildingAnimationComp")
	if visual, ok := ecs.GetComponent[BuildingVisualComp](gs.World, id); ok && visual.AnimationFrame != 0 {
		visual.AnimationFrame = 0
		ecs.SetComponent(gs.World, id, *visual)
	}
}
