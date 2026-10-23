package bap

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var cerberusMusicKey = StorySensorKey{0x83f52850, 5, 1}

// This earns the existing ordinary route in the registered script. It does not
// synthesize a prior music activation or pretend these events are retail replay.
func cerberusMusicArenaCutoff(t *testing.T) map[string]any {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, cerberusVaeIIIDefinition(), cerberusSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "mesa"})
	trial.send("strike.interaction", map[string]any{"name": "garage"})
	trial.send("strike.scene.ready", map[string]any{"id": "iron-line"})
	trial.send("strike.scene.ready", map[string]any{"id": "trenchworks"})
	trial.clear("guard-1")
	trial.killFixed(80, "guard-2")
	trial.killFixed(80, "guard-3")
	trial.killFixed(80, "goliath")
	trial.send("strike.scene.ready", map[string]any{"id": "land-tank"})
	state := trial.runtime.Snapshot().State
	if state["phase"] != "clear-arena" || state["goliathDead"] != true {
		t.Fatal("ordinary source contracts did not earn pre-Valus admission", state)
	}
	return state
}

func newCerberusMusicServingTrial(t *testing.T) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "cerberus-vae-iii", Selection: installedStrikeActivities[302].Selection,
		Scenes: map[int]int32{1: 184}, CutoffState: cerberusMusicArenaCutoff(t),
		CutoffEvidence: []string{"Explicit reconstructed cutoff earned through the real registered garage/guards/Goliath route; no prior music authority injected"},
	})
	serial := 100
	dispatch := func(kind string, values map[string]any) {
		t.Helper()
		serial++
		data := map[string]any{}
		for key, value := range values {
			data[key] = value
		}
		state := trial.activity.game.Snapshot().State
		for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			if _, exists := data[key]; !exists {
				data[key] = state[field]
			}
		}
		data["sequence"] = serial
		trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", serial), Type: kind, Data: data})
	}
	return trial, dispatch
}

func assertCerberusMusicSnapshot(t *testing.T, trial *retailPresentationTrial, marker uint8, prior *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	var published *SequenceSensorState
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key == cerberusMusicKey {
			state := observation.State
			published = &state
		}
	}
	if published == nil || published.Marker != marker {
		t.Fatal("actual selected refresh omitted expected music authority", published, marker)
	}
	if marker == SequenceStoppedMarker {
		if published.StartTick != -1 {
			t.Fatal("stopped music retained an active clock", published)
		}
	} else if published.StartTick < 0 || !reflect.DeepEqual(published.Arguments, []uint32{4 | 8}) {
		t.Fatal("earned music lost the bounded allowed set", published)
	}
	if prior != nil && !equalRetailPresentationState(*published, *prior, true) {
		t.Fatal("refresh changed retained music arguments/activation", *prior, *published)
	}
	return *published
}

func TestCerberusMusicRequiresEarnedArenaAndRetainsServingAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		for _, values := range []map[string]any{
			{"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{1}},
			{"name": "sq_repair_resident_anchor1", "epoch": -1, "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}},
			{"name": "sq_repair_resident_anchor1", "scene": "trenchworks", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}},
			{"name": "sq_repair_resident_anchor1", "observationEpoch": 99, "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}},
			{"name": "sq_repair_resident_anchor1", "generation": 3, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}},
		} {
			mark := trial.Mark()
			dispatch("strike.squad", values)
			trial.AssertNone(t, mark, cerberusMusicKey)
			assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		}
		clear := map[string]any{"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}}
		dispatch("strike.squad", clear)
		started := assertCerberusMusicSnapshot(t, trial, 0, nil)
		dispatch("strike.squad", clear)
		assertCerberusMusicSnapshot(t, trial, 0, &started)
		dispatch("strike.observation.restarted", nil)
		assertCerberusMusicSnapshot(t, trial, 0, &started)
		snapshot := trial.activity.game.Snapshot()
		definition := game.CerberusVaeIIIDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		dispatch("strike.observation.restarted", nil)
		assertCerberusMusicSnapshot(t, trial, 0, &started)
	})
}

func TestCerberusMusicWipeRetryAndDepartureOwnStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		clear := map[string]any{"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}}
		dispatch("strike.squad", clear)
		first := assertCerberusMusicSnapshot(t, trial, 0, nil)
		dispatch("combat.report", map[string]any{"kind": "death", "solo": false})
		assertCerberusMusicSnapshot(t, trial, 0, &first)
		dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		state := trial.activity.game.Snapshot().State
		dispatch("strike.checkpoint.retry", map[string]any{"scene": "land-tank", "epoch": state["sceneEpoch"].(float64) + 1})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		dispatch("strike.observation.restarted", nil)
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		dispatch("strike.squad", clear)
		assertCerberusMusicSnapshot(t, trial, 0, nil)
		// A route callback follows actual scene construction. Initialize
		// its authored door before the unchanged Iron Line gameplay effect.
		session := trial.sessions[1]
		wire := session.restorationWire()
		wire.current = &bubbleReference{Ordinal: 72, Index: 72, Kind: 1}
		session.selectedCore.PhaseScenes.observeCurrent(*wire.current)
		if _, err := session.selectedCore.buildDestinationSensorSnapshot(72, true, true); err != nil {
			t.Fatal(err)
		}
		dispatch("strike.scene.ready", map[string]any{"id": "iron-line"})
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		dispatch("strike.observation.restarted", nil)
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
	})
}

func TestCerberusMusicTerminalPublishesNativeRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		dispatch("strike.squad", map[string]any{"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		assertCerberusMusicSnapshot(t, trial, 0, nil)
		dispatch("strike.actor", map[string]any{"name": "valus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15, "retired": false})
		dispatch("strike.actor.killed", map[string]any{"name": "valus", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
		assertCerberusMusicSnapshot(t, trial, 0, nil)
		// The music contract ends before unrelated account reward services.
		// Run the registered terminal event, then publish its actual music
		// command through the production effects and selected writer.
		before := trial.activity.game.Snapshot()
		if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: "terminal-music", Type: "strike.actor", Data: map[string]any{
			"name": "valus", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false,
			"scene": before.State["scene"], "epoch": before.State["sceneEpoch"], "observationEpoch": before.State["observationEpoch"], "sequence": 1000,
		}}); err != nil {
			t.Fatal(err)
		}
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("terminal input did not complete the actual mission")
		}
		after := trial.activity.game.Snapshot()
		published := false
		for _, command := range after.Pending[len(before.Pending):] {
			if command.Type != "encounter.activate" || command.Objective != "music/stop" {
				continue
			}
			commands, err := cerberusEffects(command, after.State)
			if err != nil {
				t.Fatal(err)
			}
			if err := trial.activity.projectStoryCommands(t.Context(), "terminal-music/"+command.ID, commands); err != nil {
				t.Fatal(err)
			}
			published = true
		}
		if !published {
			t.Fatal("proven terminal did not produce an actual music release command")
		}
		stopped := assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, nil)
		if !reflect.DeepEqual(stopped.Arguments, []uint32{4 | 8}) {
			t.Fatal("native release discarded retained selection arguments", stopped)
		}
		assertCerberusMusicSnapshot(t, trial, SequenceStoppedMarker, &stopped)
	})
}

func TestCerberusMusicPrimaryReplacementRetainsEarnedSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, dispatch := newCerberusMusicServingTrial(t)
		dispatch("strike.squad", map[string]any{"name": "sq_repair_resident_anchor1", "generation": 4, "authorityGeneration": 4, "quota": []int{2}, "consumedByTemplate": []int{2}})
		before := assertCerberusMusicSnapshot(t, trial, 0, nil)
		old := trial.sessions[1]
		population := map[StorySensorKey]initialSensorRecord{}
		for key, state := range old.selectedCore.MissionAuthority {
			if key.Variant != 1 && key.Variant != 2 {
				continue
			}
			record, err := state.record(false)
			if err != nil {
				t.Fatal(err)
			}
			population[key] = record
		}
		if len(population) == 0 {
			t.Fatal("replacement fixture did not publish population authority")
		}
		earned := trial.activity.game.Snapshot().State
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", installedStrikeActivities[302].Selection, 5678)
		core := replacement.selectedCore
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 184 {
			t.Fatal("test did not execute same-activity primary replacement")
		}
		defer core.Publication.stop()
		body, err := core.buildDestinationSensorSnapshot(184, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		record, exists := records[cerberusMusicKey]
		if !exists {
			t.Fatal("replacement constructor omitted the retained global music")
		}
		after, err := decodeRetailPresentationSequence(record)
		if err != nil || !equalRetailPresentationState(after, before, true) {
			t.Fatal("primary replacement reset earned music selection or age", before, after, err)
		}
		for key, expected := range population {
			actual, found := records[key]
			want, got := bytes.Clone(expected.Data), bytes.Clone(actual.Data)
			if len(want) > 0 {
				want[0] &^= 0x80 // Constructor Reset is independent of allocation.
			}
			if len(got) > 0 {
				got[0] &^= 0x80
			}
			if !found || actual.Bits != expected.Bits || !bytes.Equal(got, want) {
				t.Fatal("replacement constructor changed living or retired population authority", key)
			}
		}
		state := trial.activity.game.Snapshot().State
		if state["goliathDead"] != true || !reflect.DeepEqual(state["guardsDead"], earned["guardsDead"]) {
			t.Fatal("replacement lost independently earned outdoor progress")
		}
	})
}
