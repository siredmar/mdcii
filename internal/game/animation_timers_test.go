package game

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	core "github.com/siredmar/mdcii-engine/internal/game/model"
)

func TestConfigureBuildingAnimationTimersDeduplicatesCatalogValues(t *testing.T) {
	state := &GameState{World: ecs.NewWorld()}
	state.ConfigureBuildingAnimationTimers(map[core.BuildingType]core.BuildingDef{
		101: {AnimationTime: -1},
		102: {AnimationTime: 90},
		103: {AnimationTime: 130},
		104: {AnimationTime: 130},
		105: {AnimationTime: 220},
		106: {AnimationTime: -1, AnimationSteps: 4, AnimationMode: int(AnimationAlways)},
	})

	if len(state.animationTimers) != 4 {
		t.Fatalf("timer bucket count = %d, want 4", len(state.animationTimers))
	}
	if _, ok := state.AnimationTimerForBuilding(101); ok {
		t.Fatal("TIMENEVER building unexpectedly has a timer")
	}
	if first, _ := state.AnimationTimerForBuilding(103); first != 130 {
		t.Fatalf("building 3 timer = %d, want 130", first)
	}
	if second, _ := state.AnimationTimerForBuilding(104); second != 130 {
		t.Fatalf("building 4 timer = %d, want shared 130", second)
	}
	if fallback, _ := state.AnimationTimerForBuilding(106); fallback != defaultAnimationTimerID {
		t.Fatalf("TIMENEVER always-running timer = %d, want fallback %d", fallback, defaultAnimationTimerID)
	}
}

func TestAdvanceAnimationTimersKeepsPerBucketRemainders(t *testing.T) {
	state := &GameState{World: ecs.NewWorld()}
	state.ConfigureBuildingAnimationTimers(map[core.BuildingType]core.BuildingDef{
		1: {AnimationTime: 90},
		2: {AnimationTime: 130},
	})

	state.AdvanceAnimationTimers(0.12)
	assertAnimationTimerTick(t, state, 90, 1)
	assertAnimationTimerTick(t, state, 130, 0)
	state.AdvanceAnimationTimers(0.01)
	assertAnimationTimerTick(t, state, 90, 1)
	assertAnimationTimerTick(t, state, 130, 1)
}

func TestNormalizeLoadedBuildingAnimationsMigratesLegacyMarkerAndIdleFrame(t *testing.T) {
	state := &GameState{World: ecs.NewWorld()}
	alwaysType := core.BuildingType(999)
	fieldDrivenType := core.BuildingType(1000)
	state.ConfigureBuildingAnimationTimers(map[core.BuildingType]core.BuildingDef{
		core.House:      {AnimationTime: 130},
		alwaysType:      {AnimationTime: -1, AnimationSteps: 3, AnimationMode: int(AnimationAlways)},
		fieldDrivenType: {AnimationTime: 90, AnimationSteps: 5, AnimationMode: int(AnimationNone)},
	})
	state.AdvanceAnimationTimers(0.26)
	activeID := state.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AnimationFrame: 3},
		BuildingAnimationComp{},
	)
	idleID := state.World.Spawn(
		BuildingComp{Type: core.House, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{AnimationFrame: 4},
		OriginalProductionComp{AnimationMode: AnimationDuringProduction, Active: false},
	)
	alwaysID := state.World.Spawn(
		BuildingComp{Type: alwaysType, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{},
	)
	fieldDrivenID := state.World.Spawn(
		BuildingComp{Type: fieldDrivenType, Width: 1, Height: 1, Built: true},
		BuildingVisualComp{},
		BuildingAnimationComp{TimerID: 90},
	)

	state.normalizeLoadedBuildingAnimations()

	animation, ok := ecs.GetComponent[BuildingAnimationComp](state.World, activeID)
	if !ok || animation.TimerID != 130 || animation.StartedTick != 2 {
		t.Fatalf("migrated animation = %+v found=%v, want timer 130 at tick 2", animation, ok)
	}
	idleVisual, _ := ecs.GetComponent[BuildingVisualComp](state.World, idleID)
	if idleVisual.AnimationFrame != 0 {
		t.Fatalf("loaded inactive frame = %d, want idle 0", idleVisual.AnimationFrame)
	}
	alwaysAnimation, ok := ecs.GetComponent[BuildingAnimationComp](state.World, alwaysID)
	if !ok || alwaysAnimation.TimerID != defaultAnimationTimerID {
		t.Fatalf("loaded always animation = %+v found=%v, want fallback timer %d", alwaysAnimation, ok, defaultAnimationTimerID)
	}
	if _, ok := ecs.GetComponent[BuildingAnimationComp](state.World, fieldDrivenID); ok {
		t.Fatal("field-driven visual retained a time-driven animation component")
	}
}

func assertAnimationTimerTick(t *testing.T, state *GameState, timerID AnimationTimerID, want uint64) {
	t.Helper()
	got, ok := state.AnimationTimerTick(timerID)
	if !ok || got != want {
		t.Fatalf("timer %d tick = %d found=%v, want %d", timerID, got, ok, want)
	}
}
