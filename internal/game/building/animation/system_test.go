package animation

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/ecs"
	"github.com/siredmar/mdcii-engine/internal/game"
	"github.com/siredmar/mdcii-engine/internal/game/building"
)

func TestSystemAdvancesDeduplicatedGlobalTimers(t *testing.T) {
	state := animationTestState()
	id := state.World.Spawn(
		game.BuildingAnimationComp{TimerID: 90},
		game.BuildingVisualComp{AnimationFrame: 2},
	)
	system := New()

	system.Update(state, 0.31)
	assertTimerTick(t, state, 90, 3)
	assertTimerTick(t, state, 130, 2)
	assertTimerTick(t, state, 220, 1)
	visual, _ := ecs.GetComponent[game.BuildingVisualComp](state.World, id)
	if visual.AnimationFrame != 2 {
		t.Fatalf("stored frame = %d, want unchanged 2", visual.AnimationFrame)
	}
}

func TestSystemDoesNotMoveTimersBackwards(t *testing.T) {
	state := animationTestState()
	system := New()
	system.Update(state, 1)
	want, _ := state.AnimationTimerTick(90)
	system.Update(state, -0.5)
	assertTimerTick(t, state, 90, want)
}

func TestFrameAtUsesTimerTicks(t *testing.T) {
	visual := game.BuildingVisualComp{AnimationFrame: 2}
	animation := game.BuildingAnimationComp{TimerID: 90, StartedTick: 10}

	if got := FrameAt(13, visual, animation); got != 5 {
		t.Fatalf("frame = %d, want 5", got)
	}
}

func TestFrameAtKeepsIndependentStartPhases(t *testing.T) {
	visual := game.BuildingVisualComp{}
	first := game.BuildingAnimationComp{TimerID: 90, StartedTick: 10}
	second := game.BuildingAnimationComp{TimerID: 90, StartedTick: 12}

	if got := FrameAt(14, visual, first); got != 4 {
		t.Fatalf("first frame = %d, want 4", got)
	}
	if got := FrameAt(14, visual, second); got != 2 {
		t.Fatalf("second frame = %d, want 2", got)
	}
}

func BenchmarkSystemUpdateWithManyAnimatedBuildings(b *testing.B) {
	state := animationTestState()
	for range 40_000 {
		state.World.Spawn(
			game.BuildingAnimationComp{TimerID: 90},
			game.BuildingVisualComp{},
		)
	}
	system := New()
	b.ResetTimer()
	for range b.N {
		system.Update(state, 1.0/60.0)
	}
}

func animationTestState() *game.GameState {
	state := &game.GameState{World: ecs.NewWorld()}
	catalog, err := building.NewCatalog("animation-test", building.Source{Format: "test", SHA256: "test", ParsedSHA256: "test"}, []building.Definition{
		{ID: "test:1", Name: "1", Kind: building.KindBuilding, Width: 1, Height: 1, Animation: building.Animation{Time: 90}},
		{ID: "test:2", Name: "2", Kind: building.KindBuilding, Width: 1, Height: 1, Animation: building.Animation{Time: 130}},
		{ID: "test:3", Name: "3", Kind: building.KindBuilding, Width: 1, Height: 1, Animation: building.Animation{Time: 130}},
		{ID: "test:4", Name: "4", Kind: building.KindBuilding, Width: 1, Height: 1, Animation: building.Animation{Time: 220}},
	})
	if err != nil {
		panic(err)
	}
	state.ConfigureBuildingAnimationTimers(catalog)
	return state
}

func assertTimerTick(t *testing.T, state *game.GameState, timerID game.AnimationTimerID, want uint64) {
	t.Helper()
	got, ok := state.AnimationTimerTick(timerID)
	if !ok || got != want {
		t.Fatalf("timer %d tick = %d found=%v, want %d", timerID, got, ok, want)
	}
}
