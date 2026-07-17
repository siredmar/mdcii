package animation

import (
	"math"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
)

func TestSystemUsesDefaultFrameDuration(t *testing.T) {
	state := animationTestState()
	id := state.World.Spawn(game.BuildingAnimationComp{}, game.BuildingVisualComp{})
	system := New()

	system.Update(state, 0.084)
	assertFrame(t, state, id, 0)
	system.Update(state, 0.002)
	assertFrame(t, state, id, 1)
}

func TestSystemUsesPerVisualDurationAndAdvancesMultipleFrames(t *testing.T) {
	state := animationTestState()
	id := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrame: 2, AnimationFrameDuration: 0.1},
	)
	system := New()

	system.Update(state, 0.31)
	assertFrame(t, state, id, 5)
	if got := system.timers[id].elapsed; math.Abs(got-0.01) > 1e-12 {
		t.Fatalf("timer remainder = %v, want 0.01", got)
	}
	system.Update(state, 0.091)
	assertFrame(t, state, id, 6)
}

func TestSystemTracksEntitiesIndependently(t *testing.T) {
	state := animationTestState()
	fast := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 0.05},
	)
	slow := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 0.2},
	)
	unmarked := state.World.Spawn(
		game.BuildingVisualComp{AnimationFrameDuration: 0.01},
	)
	system := New()

	system.Update(state, 0.11)
	assertFrame(t, state, fast, 2)
	assertFrame(t, state, slow, 0)
	assertFrame(t, state, unmarked, 0)
	if len(system.timers) != 2 {
		t.Fatalf("timer count = %d, want 2", len(system.timers))
	}
}

func TestSystemDiscoversNewlyMarkedEntity(t *testing.T) {
	state := animationTestState()
	system := New()
	system.Update(state, 1)

	id := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 0.1},
	)
	system.Update(state, 0.1)
	assertFrame(t, state, id, 1)
}

func TestSystemPrunesUnmarkedAndRemovedEntities(t *testing.T) {
	state := animationTestState()
	unmarked := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 1},
	)
	removed := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 1},
	)
	system := New()
	system.Update(state, 0.5)

	state.World.Remove(unmarked, "game.BuildingAnimationComp")
	state.World.Despawn(removed)
	system.Update(state, 0.1)
	if len(system.timers) != 0 {
		t.Fatalf("timers after prune = %v, want empty", system.timers)
	}

	state.World.Set(unmarked, game.BuildingAnimationComp{})
	system.Update(state, 0.6)
	assertFrame(t, state, unmarked, 0)
	system.Update(state, 0.4)
	assertFrame(t, state, unmarked, 1)
}

func TestSystemHonorsDurationChanges(t *testing.T) {
	state := animationTestState()
	id := state.World.Spawn(
		game.BuildingAnimationComp{},
		game.BuildingVisualComp{AnimationFrameDuration: 1},
	)
	system := New()
	system.Update(state, 0.25)

	visual, _ := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
	visual.AnimationFrameDuration = 0.1
	ecs.SetComponent(state.World, id, *visual)
	system.Update(state, 0)
	assertFrame(t, state, id, 2)
}

func animationTestState() *game.GameState {
	return &game.GameState{World: ecs.NewWorld()}
}

func assertFrame(t *testing.T, state *game.GameState, id ecs.EntityID, want int) {
	t.Helper()
	visual, ok := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
	if !ok {
		t.Fatalf("entity %d missing visual", id)
	}
	if visual.AnimationFrame != want {
		t.Fatalf("entity %d frame = %d, want %d", id, visual.AnimationFrame, want)
	}
}
