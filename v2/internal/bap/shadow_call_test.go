package bap

import (
	"context"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShadowCallSourceBindingsAndBossPopulation(t *testing.T) {
	t.Parallel()
	spec := shadowCallSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	scene, err := destinationPackageScene(spec.Catalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	_, commands, err := shadowCallInitialize(scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if _, err := command.sensorKey(spec.Catalog); err != nil {
			t.Fatal(err)
		}
	}
	if scenes[8].ID != "spire" {
		t.Fatal("missing spire scene")
	}
	for _, phase := range []string{"ascent", "wizards", "failed"} {
		batch, err := shadowCallPopulation(map[string]any{"phase": phase}, phase == "failed")
		if err != nil {
			t.Fatal(err)
		}
		bosses := int16(0)
		for _, command := range batch {
			if command.Name == "sq_hive_major_wizard_boss" {
				if squad, ok := command.State.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, n := range *squad.DesiredMemberCounts {
						bosses += n
					}
				}
			}
			if actor, ok := command.State.(ActorSensorState); ok && actor.Enabled {
				t.Fatal("dynamic boss also enabled fixed clone")
			}
		}
		want := int16(0)
		if phase == "wizards" {
			want = 3
		}
		if bosses != want {
			t.Fatal("wrong final Wizard population", phase, bosses)
		}
	}
}

func TestShadowCallRetryClockWaitsForCheckpointLoadCompletion(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	definition := game.Definition{Activity: "shadow-call", Source: `(function(ctx) {
        ctx.on("fixture.waiting", function() {
            ctx.state.scene="spire"; ctx.state.phase="waiting";
            ctx.state.sceneEpoch=2; ctx.state.observationEpoch=0; ctx.state.deadline=0;
        });
        ctx.on("strike.shadow.start", function(event) {
            ctx.state.phase="ascent"; ctx.state.deadline=event.atUnixMilli+240000;
        });
    })`}
	runtime, err := game.OpenDefinition(ctx, t.Name(), "owner", definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Dispatch(ctx, game.Event{ID: "waiting", Type: "fixture.waiting"}); err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{kind: "shadow-call", game: runtime}
	activity.sockets[0] = &Session{}
	activity.checkpoint.state = &sceneCheckpoint{step: 5}
	activity.mu.Lock()
	activity.scheduleShadowCall(ctx)
	activity.mu.Unlock()
	t.Cleanup(func() {
		activity.mu.Lock()
		defer activity.mu.Unlock()
		activity.cancelMissionDeadline()
	})
	time.Sleep(50 * time.Millisecond)
	if state := runtime.Snapshot().State; state["phase"] != "waiting" || state["deadline"] != float64(0) {
		t.Fatal("retry spent its new clock before the reset finished", state)
	}
	activity.mu.Lock()
	activity.checkpoint.state.step = 7
	activity.scheduleShadowCall(ctx)
	activity.mu.Unlock()
	until := time.Now().Add(time.Second)
	for runtime.Snapshot().State["phase"] == "waiting" && time.Now().Before(until) {
		time.Sleep(time.Millisecond)
	}
	state := runtime.Snapshot().State
	if state["phase"] != "ascent" || state["deadline"].(float64) < float64(time.Now().Add(239*time.Second).UnixMilli()) {
		t.Fatal("completed reset did not release a fresh four-minute race", state)
	}
}

func TestObjectiveDeadlineSamplesLatePublicationWithoutRenewingTime(t *testing.T) {
	t.Parallel()
	objective := initialPlayerObjectiveState()
	objective.Timer = &ActivityTimerState{Running: true, MaxElapsedTicks: 12000, RemainingTicks: 12000, Rate: 1}
	record, err := missionCommandRecord(objective, true)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{shadowCallMission, 32, 3}
	records := []orderedInitialSensorRecord{{Key: key, initialSensorRecord: record}}
	stage := missionPublicationStage{objectiveTimers: []missionObjectiveTimerPublication{{index: 0, state: objective, deadlineUnixMilli: 241000}}}
	changed, err := stage.bindObjectiveTimerPublications(records, 901, time.UnixMilli(240000))
	if err != nil {
		t.Fatal(err)
	}
	actual := changed[key].(PlayerObjectiveState).Timer
	if actual.RemainingTicks != int32(time.Second/sensorClockTick) || actual.SampleTick != 901 {
		t.Fatal("timer renewed or used old clock", actual)
	}
	changed, err = stage.bindObjectiveTimerPublications(records, 1001, time.UnixMilli(250000))
	if err != nil || changed[key].(PlayerObjectiveState).Timer.RemainingTicks != 0 {
		t.Fatal("late reconnect renewed expired deadline", changed, err)
	}
	if objective.Timer.RemainingTicks != 12000 || objective.Timer.SampleTick != 0 {
		t.Fatal("sampling mutated prior immutable authority")
	}
}
