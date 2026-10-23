package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestNexusAudioRefreshPreservesRetainedMusicAuthority(t *testing.T) {
	scene, err := destinationPackageScene("nexus", nexusEngineeringScene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "nexus", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[306].Selection}
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	// A retained music authority is a restoration fixture, not a newly inferred
	// producer or a claim that argument2 was heard at this synthetic cutoff.
	key := StorySensorKey{0xa8608b10, 5, 1}
	earned := SequenceSensorState{StartTick: 123, Marker: 0, Arguments: []uint32{2}, Source: nullSensorReference()}
	core.MissionAuthority[key] = earned
	for _, index := range []int32{40, nexusRuinsScene, nexusEngineeringScene} {
		scene, err := destinationPackageScene("nexus", index)
		if err != nil {
			t.Fatal(err)
		}
		if err := core.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, earned) {
			t.Fatalf("scene%d reset retained music choice/activation: %#v", index, got)
		}
	}
}

func TestNexusAudioOverlookUsesOwnedEnabledIncidentAndProductionWriter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", game.NexusDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	// This is an explicit earned-cutoff fixture. The new event is then decoded
	// through the actual incident adapter and published by the selected writer.
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	for i := 1; i <= 3; i++ {
		send("strike.squad", map[string]any{"name": fmt.Sprintf("servitor_%d", i), "sequence": 1,
			"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.scene.ready", map[string]any{"id": "dig_site"})
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session, activity := newNexusCohortSession(t)
	activity.game = runtime
	activity.selection = session.selectedCore.Selection
	session.selectedCoreOwned = true
	core := session.selectedCore
	scene, err := destinationPackageScene("nexus", nexusRuinsScene)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core.Admission = &layout
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	session.restorationWire().current = &bubbleReference{Ordinal: 0, Index: nexusRuinsScene, Hash: EmptyDefinitionHash}
	admitStrikePresentationSceneForTest(t, session)
	scenes, err := nexusSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	// Independent installed source identity: config80fec464 is the F29 peer of
	// controller11 in the md_s1_m3_d010_trigger authored path.
	triggerKey := StorySensorKey{0xa8608b10, 29, 12}
	voiceKey := StorySensorKey{0xa8608b10, 5, 11}
	binding, present := scenes[nexusRuinsScene].bindings[triggerKey]
	if !present || binding.ID != "overlook" {
		t.Fatal("paired authored trigger is not routed to the overlook event", binding)
	}
	trigger, ok := core.MissionAuthority[triggerKey].(TriggerInitialState)
	if !ok || !trigger.Enabled {
		t.Fatal("cold arena did not initialize the exact authored trigger", trigger)
	}
	before := core.MissionAuthority[voiceKey].(SequenceSensorState)
	if before.Marker != SequenceStoppedMarker {
		t.Fatal("scene arrival started overlook speech without its incident", before)
	}
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	defer func() { cancel(); <-writerDone }()
	input := func(owner uint64) {
		t.Helper()
		request := SelectedAccountRequest{Kind: SAIncident, ServiceToken: session.serviceToken,
			Body: triggerIncidentBody(t, owner, triggerKey)}
		if err := activity.authoredStrikeInput(ctx, session, request, scenes); err != nil {
			t.Fatal(err)
		}
	}
	input(43)
	trigger.Enabled = false
	core.MissionAuthority[triggerKey] = trigger
	input(42)
	if got := core.MissionAuthority[voiceKey].(SequenceSensorState); got.Marker != SequenceStoppedMarker {
		t.Fatal("foreign or disabled incident started speech", got)
	}
	trigger.Enabled = true
	core.MissionAuthority[triggerKey] = trigger
	input(42)
	started := core.MissionAuthority[voiceKey].(SequenceSensorState)
	if started.Marker != 0 || started.StartTick <= 0 || started.Source != nullSensorReference() || len(started.Arguments) != 0 {
		t.Fatal("owned incident did not publish the source-qualified sequence", started)
	}
	input(42)
	if got := core.MissionAuthority[voiceKey].(SequenceSensorState); got.StartTick != started.StartTick || got.Marker != started.Marker {
		t.Fatal("duplicate producer occurrence restarted the delivered sequence", got)
	}
}

// This exercises the registered mission and its production effect projector.
// Events are declared contract premises, not reconstructed retail packets or
// native physics. Synthetic step time must not be compared with video time.
func TestNexusAudioFullRuntime(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), "nexus-audio", "guardian", game.NexusDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var emissions []map[string]any
	var populations []map[string]any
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
			projected, err := nexusEffects(command, after.State)
			if err != nil {
				t.Fatal(label, command, err)
			}
			for _, cue := range projected {
				if cue.Family == 1 || cue.Family == 2 {
					key, err := cue.sensorKey("nexus")
					if err != nil {
						t.Fatal(label, err)
					}
					populations = append(populations, map[string]any{
						"controller_key":  fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
						"controller_name": cue.Name, "state": cue.State, "restart": cue.Restart,
						"scene": after.State["scene"], "source": label, "effect": command.Objective,
					})
				}
				if cue.Family != 5 {
					continue
				}
				state, ok := cue.State.(SequenceSensorState)
				if !ok {
					t.Fatalf("%s: F5 projection has %T", label, cue.State)
				}
				key, err := cue.sensorKey("nexus")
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
	send("ready", "activity.ready", nil)
	scene("commons")
	send("premature-overlook", "strike.trigger", map[string]any{"name": "overlook"})
	scene("engineering")
	for i := 1; i <= 3; i++ {
		clear(fmt.Sprintf("servitor_%d", i))
	}
	scene("dig_site")
	scene("ruins")
	send("owned-overlook", "strike.trigger", map[string]any{"name": "overlook"})
	send("duplicate-overlook", "strike.trigger", map[string]any{"name": "overlook"})
	for i := 1; i <= 6; i++ {
		clear(fmt.Sprintf("guard_%d", i))
	}
	send("boss-alive", "strike.actor", map[string]any{"name": "sekrion", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 15})
	send("boss-first-health-gate", "strike.actor", map[string]any{"name": "sekrion", "sequence": 2,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 10})
	send("boss-second-health-gate", "strike.actor", map[string]any{"name": "sekrion", "sequence": 3,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 5})
	send("boss-terminal", "strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 1, "killed": true})
	send("results", "mission.countdown.elapsed", nil)
	if state := runtime.Snapshot().State; state["completed"] != true || state["phase"] != "postgame" {
		t.Fatal("contract traversal did not reach completed Results", state)
	}
	var controllers []string
	var music []map[string]any
	for _, emission := range emissions {
		// Narration remains once-only; music has separate retained-state checks.
		if emission["controller_key"] == "a8608b10:5:1" {
			music = append(music, emission)
			continue
		}
		controllers = append(controllers, emission["controller_key"].(string))
		if emission["marker"] != uint8(0) {
			t.Fatal("earned narration did not start at its initial marker", emission)
		}
	}
	want := []string{"a8608b10:5:6", "a8608b10:5:7", "a8608b10:5:8", "a8608b10:5:9", "a8608b10:5:11", "a8608b10:5:2", "a8608b10:5:4"}
	if !reflect.DeepEqual(controllers, want) {
		t.Fatalf("earned narration changed or replayed: got %v, want %v", controllers, want)
	}
	if len(music) != 3 || music[0]["source"] != "clear-guard_6" ||
		music[1]["source"] != "boss-second-health-gate" || music[2]["source"] != "boss-terminal" ||
		music[0]["marker"] != uint8(0) || music[1]["marker"] != uint8(0) ||
		music[2]["marker"] != SequenceStoppedMarker ||
		!reflect.DeepEqual(music[0]["arguments"], []uint32{2}) ||
		!reflect.DeepEqual(music[1]["arguments"], []uint32{4}) {
		t.Fatal("full runtime music did not follow earned boss, late support, terminal ordering", music)
	}
	data, err := json.Marshal(map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
		"activity": "nexus", "presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Registered JavaScript and production Nexus projection; synthetic admitted event premises, no retail clock registration, selected-account writer, physics or audible acceptance."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NEXUS_AUDIO_RUNTIME %s", data)
}
