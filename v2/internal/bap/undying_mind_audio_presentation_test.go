package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestUndyingMindAudioRefreshRetainsEarnedMusicAndKeepsEndingStopped(t *testing.T) {
	scene, err := destinationPackageScene("undying-mind", 104)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "undying-mind", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[303].Selection}
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	// These are explicit retained-authority fixtures. They do not infer a new
	// producer, a heard mask at this cutoff, or the missing native State.
	earned := map[StorySensorKey]SequenceSensorState{
		{0x26b38439, 5, 0}: {StartTick: 123, Marker: 0, Source: nullSensorReference()},
		{0x26b38439, 5, 2}: {StartTick: 456, Marker: 0, Arguments: []uint32{2}, Source: nullSensorReference()},
	}
	for key, state := range earned {
		core.MissionAuthority[key] = state
	}
	for _, index := range []int32{200, 88, 104} {
		scene, err := destinationPackageScene("undying-mind", index)
		if err != nil {
			t.Fatal(err)
		}
		if err := core.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		for key, state := range earned {
			if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, state) {
				t.Fatalf("scene%d reset earned music activation/selection: %#v", index, got)
			}
		}
		ending, ok := core.MissionAuthority[StorySensorKey{0x26b38439, 5, 13}].(SequenceSensorState)
		if !ok || ending.Marker != SequenceStoppedMarker {
			t.Fatal("forced scene refresh started unearned ending narration", ending)
		}
	}
}

// This exercises the registered mission and its production effect projector.
// Events are declared contract premises, not reconstructed retail packets or
// native physics. Synthetic step time must not be compared with video time.
func TestUndyingMindAudioFullRuntime(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), "undying-mind-audio", "guardian", game.UndyingMindDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var emissions []map[string]any
	var steps []map[string]any
	serial := 0
	send := func(label, kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		before := runtime.Snapshot()
		for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			if _, supplied := data[key]; !supplied {
				data[key] = before.State[stateKey]
			}
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(label, err)
		}
		after := runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "event": kind, "phase": after.State["phase"], "scene": after.State["scene"]})
		for _, command := range after.Pending[len(before.Pending):] {
			if command.Type != "objective.activate" && command.Type != "encounter.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			projected, err := ordinaryUndyingMindPolicy().effects(command, after.State)
			if err != nil {
				t.Fatal(label, command, err)
			}
			for _, cue := range projected {
				if cue.Family != 5 {
					continue
				}
				state, ok := cue.State.(SequenceSensorState)
				if !ok {
					t.Fatalf("%s: F5 projection has %T", label, cue.State)
				}
				key, err := cue.sensorKey("undying-mind")
				if err != nil {
					t.Fatal(label, err)
				}
				emissions = append(emissions, map[string]any{
					"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index), "controller_name": cue.Name,
					"marker": state.Marker, "arguments": state.Arguments, "context_source": state.Source,
					"scene": after.State["scene"], "source": label, "step_index": serial,
					"time_us": serial * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time",
				})
			}
		}
	}
	scene := func(name string) { send("enter-"+name, "strike.scene.ready", map[string]any{"id": name}) }
	clear := func(name string) {
		send("clear-"+name, "strike.squad", map[string]any{"name": name, "sequence": 1,
			"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("created", "activity.created", nil)
	send("ready", "activity.ready", nil)
	scene("lower")
	scene("route-12")
	scene("lower")
	send("premature-boss-trigger", "strike.trigger", map[string]any{"name": "boss-start"})
	for _, groups := range [][]string{
		{"sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left"},
		{"wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]"},
		{"wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]"},
		{"wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]"},
	} {
		for _, name := range groups {
			clear(name)
		}
	}
	scene("upper")
	for _, name := range []string{"sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper"} {
		clear(name)
	}
	send("cyclops-live", "strike.actor", map[string]any{"name": "cyclops", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 15, "retired": false})
	send("cyclops-terminal", "strike.actor.killed", map[string]any{"name": "cyclops", "killed": true,
		"authorityGeneration": 1, "requiresDeathWitness": true})
	send("cyclops-zero", "strike.actor", map[string]any{"name": "cyclops", "sequence": 2,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": false})
	scene("boss-room")
	send("owned-boss-trigger", "strike.trigger", map[string]any{"name": "boss-start"})
	for _, name := range []string{"sq_entry_probe", "sq_entry_anchor", "sq_entry_upper"} {
		clear(name)
	}
	for i, vitality := range []int{15, 10, 5, 0} {
		send(fmt.Sprintf("mind-health-%d", vitality), "strike.actor", map[string]any{"name": "undying-mind", "sequence": i + 1,
			"generation": 1, "authorityGeneration": 1, "bodyVitality": vitality, "retired": false})
	}
	if runtime.Snapshot().State["completed"] == true {
		t.Fatal("zero getter without owned terminal issued completion narration")
	}
	send("mind-terminal", "strike.actor.killed", map[string]any{"name": "undying-mind", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true})
	send("duplicate-terminal", "strike.actor.killed", map[string]any{"name": "undying-mind", "authorityGeneration": 1,
		"killed": true, "requiresDeathWitness": true})
	send("results", "mission.countdown.elapsed", nil)
	if state := runtime.Snapshot().State; state["completed"] != true || state["phase"] != "postgame" {
		t.Fatal("contract traversal did not reach completed Results", state)
	}
	var controllers []string
	for _, emission := range emissions {
		// Music is retained state and can include stopped refreshes. Keep the
		// original once-only narration assertion scoped to its two producers.
		key := emission["controller_key"].(string)
		if key != "26b38439:5:3" && key != "26b38439:5:13" {
			continue
		}
		controllers = append(controllers, emission["controller_key"].(string))
		if emission["marker"] != uint8(0) {
			t.Fatal("earned narration did not start at its initial marker", emission)
		}
	}
	want := []string{"26b38439:5:3", "26b38439:5:13"}
	if !reflect.DeepEqual(controllers, want) {
		t.Fatalf("earned narration changed or replayed: got %v, want %v", controllers, want)
	}
	data, err := json.Marshal(map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
		"activity": "undying-mind", "presentation_emissions": emissions, "steps": steps,
		"limits": []string{"Registered JavaScript and production Undying Mind projection; synthetic admitted event premises, no retail clock registration, selected-account writer, physics or audible acceptance."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("UNDYING_MIND_AUDIO_RUNTIME %s", data)
}
