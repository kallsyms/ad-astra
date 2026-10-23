package bap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func devilsLairCageRetirementTrial(t *testing.T) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	retail := loadRetailPresentationSegment(t, "devils-lair-brackets.json", "devils-lair-refinery")
	player := devilsLairRetailInput(t, retail, "s0:c1:f8382:i4291:o536277")
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "devils-lair", Selection: devilsLairActivity, Scenes: map[int]int32{1: 152},
		CutoffState: map[string]any{"ready": true, "scene": "refinery", "sceneEpoch": 1,
			"phase": "reach_blast", "interrupted": false},
		CutoffEvidence: []string{"July27 8391 publishes the final mesh objective completion; 8393 still enables cage generation1", player.ID},
		OriginUS:       player.TimestampUS,
	})
	session := trial.sessions[1]
	session.mu.Lock()
	// The generic bounded harness declares Current by index. Preserve the
	// independent original Refinery identity for this input's stricter guard.
	session.restorationWire().current.Hash = 0x3b7ef6f6
	session.restorationWire().handoff, session.restorationWire().purgeReceived = true, true
	for _, index := range []int{11, 12} {
		session.selectedCore.MissionAuthority[StorySensorKey{0x4c63792c, 4, index}] = ObjectInitialState{Generation: 1, Enabled: true}
	}
	session.mu.Unlock()
	trial.PriorSequence(t, 1, devilsLairRetailAnchor(t, retail, "s0:c1:f5181:i519:o140986:r0"))
	trial.PriorSequence(t, 1, devilsLairRetailAnchor(t, retail, "s0:c1:f6187:i662:o165233:r0"))
	trial.Input(t, 1, player)
	return trial, retail
}

// The full main path uses explicit admitted contract events. It executes the
// registered JavaScript and the same production late/effect projectors as the
// adapter. It is not a packet replay, physical gameplay, or audible synthesis.
func TestDevilsLairAudioFullScriptProjection(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), "lair-audio-full", "guardian", game.DevilsLairDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var emissions, steps, commands []map[string]any
	serial := 0
	send := func(label, kind string, data map[string]any) {
		t.Helper()
		serial++
		before := runtime.Snapshot()
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(label, err)
		}
		after := runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": after.State["phase"], "scene": after.State["scene"], "stage": after.State["stage"]})
		for _, command := range after.Pending[len(before.Pending):] {
			commands = append(commands, map[string]any{"step": label, "type": command.Type, "objective": command.Objective})
			if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
				continue // Award/Results transactions have their own serving tests.
			}
			effect := command.Type + "/" + command.Objective
			projected, handled, err := devilsLairLateCommands(effect)
			if err == nil && !handled {
				projected, err = devilsLairEffectCommands(effect)
			}
			if err != nil {
				t.Fatal(label, effect, err)
			}
			for _, cue := range projected {
				if cue.Family != 5 {
					continue
				}
				key, err := cue.sensorKey("devils-lair")
				if err != nil {
					t.Fatal(err)
				}
				state := cue.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"controller_name": cue.Name, "marker": state.Marker, "arguments": state.Arguments,
					"scene": after.State["scene"], "source": label, "context_source": state.Source,
					"time_us": serial * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("main path phase=%v; want%s", got, want)
		}
	}
	sequences := map[string]int{}
	squad := func(scene string, epoch int, name string, state int) {
		sequences[name]++
		count := 1
		if state == 2 {
			count = 0
		}
		send(name+fmt.Sprint(state), "strike.squad.state", map[string]any{"scene": scene, "epoch": epoch,
			"name": name, "sequence": sequences[name], "state": state, "memberCount": count})
	}
	clear := func(scene string, epoch int, names ...string) {
		for _, name := range names {
			squad(scene, epoch, name, 4)
			squad(scene, epoch, name, 2)
		}
	}
	send("created", "activity.created", nil)
	send("ready", "activity.ready", nil)
	phase("reach_refinery")
	send("refinery-arrival", "strike.route.arrived", map[string]any{"id": "refinery", "epoch": 1})
	send("early-cage-report", "strike.refinery.cage.retired", map[string]any{"epoch": 1, "name": "orb", "generation": 1, "sequence": 1})
	send("owned-console-completed", "strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
	send("duplicate-console-completed", "strike.interaction.completed", map[string]any{"id": "barrier", "epoch": 1})
	send("unearned-mesh-report", "strike.refinery.mesh.retired", map[string]any{"epoch": 1, "wave": 1, "name": "laser", "generation": 4, "sequence": 99})
	// Existing conservative stage policy: these admitted terminals exercise the
	// actual production flow, not a claim that package names recover retail gates.
	for index, groups := range [][]string{
		{"sq_objective_fallen01a", "sq_objective_fallen01b"}, {"sq_objective_fallen01c"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"},
		{"sq_objective_fallen02b", "sq_objective_fallen02c"}, {"sq_objective_fallen02d", "sq_objective_fallen02e"},
		{"sq_objective_hive01", "sq_objective_hive02", "sq_objective_fallen03a", "sq_objective_fallen03b"},
		{"sq_objective_hive03", "sq_objective_hive04"}, {"sq_objective_fallen01d", "sq_objective_fallen01e"},
		{"sq_objective_fallen02d", "sq_objective_fallen02e"}, {"sq_objective_fallen03c"},
	} {
		clear("refinery", 1, groups...)
		if index == 2 || index == 4 {
			wave := 1
			names := []string{"laser", "behavior1", "behavior2"}
			if index == 4 {
				wave = 2
				names = append(names, "behavior3")
			}
			send("old-epoch-mesh-report", "strike.refinery.mesh.retired", map[string]any{"epoch": 0, "wave": wave, "name": "laser", "generation": 4, "sequence": 99})
			for _, name := range names {
				send(fmt.Sprintf("mesh%d-%s-retired", wave, name), "strike.refinery.mesh.retired",
					map[string]any{"epoch": 1, "wave": wave, "name": name, "generation": 2, "sequence": 1})
			}
		}
	}
	phase("reach_blast")
	send("obsolete-wave-mesh-report", "strike.refinery.mesh.retired", map[string]any{"epoch": 1, "wave": 1, "name": "laser", "generation": 5, "sequence": 100})
	alarmStops := func() int {
		count := 0
		for _, emission := range emissions {
			if emission["controller_name"] == "m02_alarm" && emission["marker"] == SequenceStoppedMarker {
				count++
			}
		}
		return count
	}
	if alarmStops() != 0 {
		t.Fatal("wave completion stopped the alarm before published-retirement feedback")
	}
	var musicArguments []uint32
	for _, emission := range emissions {
		if emission["controller_name"] == "cue1" {
			if emission["marker"] == SequenceStoppedMarker {
				t.Fatal("travel objective stopped music before the captured alarm stop")
			}
			musicArguments = append(musicArguments, emission["arguments"].([]uint32)...)
		}
	}
	if !slices.Equal(musicArguments, []uint32{1, 2, 4}) {
		t.Fatal("full main path omitted the retained wave selections", musicArguments)
	}
	send("wrong-epoch-cage", "strike.refinery.cage.retired", map[string]any{"epoch": 0, "name": "cylinder", "generation": 2, "sequence": 4})
	send("orb-retired", "strike.refinery.cage.retired", map[string]any{"epoch": 1, "name": "orb", "generation": 2, "sequence": 3})
	if alarmStops() != 0 {
		t.Fatal("one cage report or an earlier lifetime satisfied the pair")
	}
	send("cylinder-retired", "strike.refinery.cage.retired", map[string]any{"epoch": 1, "name": "cylinder", "generation": 2, "sequence": 4})
	send("duplicate-cage-report", "strike.refinery.cage.retired", map[string]any{"epoch": 1, "name": "cylinder", "generation": 2, "sequence": 5})
	if alarmStops() != 1 {
		t.Fatal("current pair must stop the spatial alarm once")
	}
	if len(emissions) < 2 || emissions[len(emissions)-2]["controller_name"] != "m02_alarm" || emissions[len(emissions)-1]["controller_name"] != "cue1" {
		t.Fatal("earned cleanup must stop the spatial alarm before Refinery music")
	}
	send("blast-arrival", "strike.route.arrived", map[string]any{"id": "blast", "epoch": 2})
	for _, step := range []struct {
		name  string
		value int
	}{{"skiff_passenger", 1}, {"walker_dropship", 2}, {"walker_dropship", 3}, {"skiff_passenger", 2}, {"walker_dropship", 5}, {"walker_dropship", 6}, {"walker_tank", 9}} {
		sequences[step.name]++
		send("walker-"+step.name+fmt.Sprint(step.value), "strike.walker.report", map[string]any{"scene": "blast", "epoch": 2,
			"name": step.name, "value": step.value, "sequence": sequences[step.name]})
	}
	clear("blast", 2, "sq_tank")
	phase("reach_lair")
	send("lair-arrival", "strike.route.arrived", map[string]any{"id": "lair", "epoch": 3})
	clear("lair", 3, "sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04")
	phase("sepiks")
	squad("lair", 3, "sq_bossbattle_boss01", 4)
	for index, health := range []int{10, 6} {
		send("sepiks-health", "strike.sepiks.vitality", map[string]any{"scene": "lair", "epoch": 3, "sequence": index + 1, "raw": health})
		clear("lair", 3, "sq_bossbattle_reinf01", "sq_bossbattle_reinf02")
	}
	squad("lair", 3, "sq_bossbattle_boss01", 2)
	phase("mission_complete")
	squad("lair", 3, "sq_bossbattle_boss01", 2)
	send("results-deadline", "mission.countdown.elapsed", nil)
	phase("postgame")
	completions := 0
	for _, command := range commands {
		if command["type"] == "activity.complete" {
			completions++
		}
	}
	if completions != 1 {
		t.Fatal("main path completion is not once-only", completions)
	}
	if path := os.Getenv("D1_DEVILS_LAIR_AUDIO_RUNTIME"); path != "" {
		encoded, err := json.MarshalIndent(map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
			"presentation_emissions": emissions, "steps": steps, "commands": commands,
			"limits": []string{"Synthetic admitted main-path events outside the separate retail input tests", "Production script and typed effects, without physical gameplay or audible synthesis", "Driver step time has no registration to recording or packet time", "Award/Results transactions remain covered by existing serving tests"}}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(encoded, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func devilsLairPublishCageRetirement(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	// This is the original8397 authority boundary, not a forced completion
	// observation. Send the production typed object requests through its actual
	// selected writer; later C06 must acknowledge the whole-written lifetime.
	projected, err := devilsLairEffectCommands("objective.complete/devils_lair_refinery_wave_3")
	if err != nil {
		t.Fatal(err)
	}
	var commands []storySensorCommand
	for _, command := range projected {
		object, isObject := command.State.(ObjectInitialState)
		if isObject && !object.Enabled && (command.Name == "o_ghost_scan_cage_orb" || command.Name == "o_ghost_scan_cage_cyln") {
			commands = append(commands, command)
		}
	}
	if len(commands) != 2 {
		t.Fatal("production final mesh effect lacks its two cage retirement requests")
	}
	if err := trial.activity.projectStoryCommands(trial.ctx, "test.original-cage-retirement/8397", projected); err != nil {
		t.Fatal(err)
	}
	// A repeated durable command receipt must not allocate another lifetime.
	if err := trial.activity.projectStoryCommands(trial.ctx, "test.original-cage-retirement/8397", projected); err != nil {
		t.Fatal(err)
	}
	// Exercise the entire ordinary selected-writer order, including the travel
	// objective that previously stopped cue1 before cage retirement completed.
	travel, err := devilsLairEffectCommands("objective.activate/devils_lair_reach_blast")
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.projectStoryCommands(trial.ctx, "test.original-reach-blast/8412", travel); err != nil {
		t.Fatal(err)
	}
	fixture, err := devilsLairProjectionCache()
	if err != nil {
		t.Fatal(err)
	}
	native, err := readInitialSensorRecords(fixture.rows[storyProjectionRow{1, 8397, 147}].Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{11, 12} {
		key := StorySensorKey{0x4c63792c, 4, index}
		if generation := trial.activity.publishedObjectGeneration(trial.sessions[1], key); generation != 2 {
			t.Fatalf("published cage%d generation=%d; original8397 requests generation2", index, generation)
		}
		session := trial.sessions[1]
		session.mu.Lock()
		object, published := trial.activity.publishedObjectState(session, session.selectedCore, key)
		session.mu.Unlock()
		record, err := object.record(false)
		// Original8397 resets the schema; current loaded-object updates retain
		// their existing nonreset policy. Compare every authority bit after
		// explicitly normalizing that one framing bit. This is not whole-packet
		// parity or a new native validation of the shared reset policy.
		nativeAuthority := bytes.Clone(native[key].Data)
		if len(nativeAuthority) == 0 || nativeAuthority[0]&0x80 == 0 {
			t.Fatal("original8397 no longer establishes the documented schema reset")
		}
		nativeAuthority[0] &^= 0x80
		if err != nil || !published || record.Bits != native[key].Bits || !bytes.Equal(record.Data, nativeAuthority) {
			t.Fatalf("generated cage%d retirement differs from independent original8397: published=%t got=%d:%x native=%d:%x error=%v", index, published, record.Bits, record.Data, native[key].Bits, native[key].Data, err)
		}
	}
}

func TestDevilsLairAudioAlarmStopUsesOriginalRetirementAcknowledgements(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, retail := devilsLairCageRetirementTrial(t)
		stop := devilsLairRetailAnchor(t, retail, "s0:c1:f8400:i943:o205966:r1")
		musicStop := devilsLairRetailAnchor(t, retail, "s0:c1:f8412:i946:o206914:r1")
		key := stop.Resource.key(t)
		mark := trial.Mark()
		for _, id := range []string{"s0:c1:f8395:i4297:o536736", "s0:c1:f8395:i4298:o536958"} {
			trial.Input(t, 1, devilsLairRetailInput(t, retail, id))
		}
		trial.AssertNone(t, mark, key)
		devilsLairPublishCageRetirement(t, trial)
		trial.AssertNone(t, mark, key)
		ack := devilsLairRetailInput(t, retail, "s0:c1:f8399:i4299:o537036")
		trial.Input(t, 1, ack)
		trial.Assert(t, mark, []StorySensorKey{key, musicStop.Resource.key(t)}, stop, musicStop)
		if trial.activity.game.Snapshot().State["phase"] != "reach_blast" {
			t.Fatal("optional alarm retirement changed gameplay progression")
		}
		mark = trial.Mark()
		trial.Input(t, 1, ack)
		trial.AssertNone(t, mark, key)
		snapshot := trial.activity.game.Snapshot()
		definition := game.DevilsLairDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		trial.Dispatch(t, game.Event{ID: "test/reopened-retirement", Type: "strike.refinery.cage.retired",
			Data: map[string]any{"epoch": 1, "name": "cylinder", "generation": 2, "sequence": 99}})
		trial.AssertNone(t, mark, key)
		devilsLairAssertRetainedRefresh(t, trial, stop, musicStop)
	})
}

func TestDevilsLairAudioAlarmStopRejectsOldLoadAndIncompleteAcknowledgements(t *testing.T) {
	for _, negative := range []string{"old-load", "old-generation", "wrong-source", "one-cage"} {
		t.Run(negative, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, retail := devilsLairCageRetirementTrial(t)
				devilsLairPublishCageRetirement(t, trial)
				ack := devilsLairRetailInput(t, retail, "s0:c1:f8399:i4299:o537036")
				stop := devilsLairRetailAnchor(t, retail, "s0:c1:f8400:i943:o205966:r1")
				mark := trial.Mark()
				session := trial.sessions[1]
				if negative == "old-load" {
					session.mu.Lock()
					session.restorationWire().sensorEpoch = 1
					session.selectedCore.Load.Epoch = 1
					session.mu.Unlock()
					// The original bytes remain epoch0; the committed sequence
					// gate, plus the adapter's explicit epoch check, must reject.
					trial.Input(t, 1, ack)
				} else {
					_, request := trial.request(t, 1, ack)
					sense, err := DecodeStorySense(request.Body)
					if err != nil || len(sense.Records) != 2 {
						t.Fatal("original8399 is not the two complete cage reports", err)
					}
					bindings, err := devilsBindings()
					if err != nil {
						t.Fatal(err)
					}
					if negative == "one-cage" {
						// An explicit decoder-boundary control with only the first
						// original report is not another captured packet.
						r := sense.Records[0]
						event, accepted := trial.activity.devilsCageRetirementEvent(session, bindings["refinery"], 1, "orb", r)
						if !accepted {
							t.Fatal("published current orb acknowledgement rejected")
						}
						trial.Dispatch(t, event)
					} else {
						for index, r := range sense.Records {
							name := []string{"orb", "cylinder"}[index]
							if negative == "old-generation" {
								r.State = 1 // Explicit counterfactual, not changed original evidence.
							} else {
								session.restorationSocket = 2
							}
							if event, accepted := trial.activity.devilsCageRetirementEvent(session, bindings["refinery"], 1, name, r); accepted {
								t.Fatal("unqualified retirement accepted", negative, fmt.Sprint(event))
							}
						}
						// Restore this test-owned role for ordinary teardown.
						session.restorationSocket = 1
					}
				}
				trial.AssertNone(t, mark, stop.Resource.key(t))
			})
		})
	}
}

func devilsLairAssertRetainedRefresh(t *testing.T, trial *retailPresentationTrial, anchors ...retailPresentationAnchor) {
	t.Helper()
	previous := map[StorySensorKey]retailPresentationObservation{}
	for _, observation := range trial.Observations() {
		for _, anchor := range anchors {
			if observation.Key == anchor.Resource.key(t) {
				previous[observation.Key] = observation
			}
		}
	}
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, anchor := range anchors {
		key, found := anchor.Resource.key(t), false
		for _, observation := range trial.Observations()[mark:] {
			if !observation.Refresh || observation.Key != key {
				continue
			}
			before, exists := previous[key]
			if !exists || !equalRetailPresentationState(observation.State, before.State, true) || !equalRetailPresentationState(observation.State, anchor.Authority.state(t), false) {
				t.Fatal("refresh changed or lost retained controller authority", anchor.ID, observation)
			}
			if observation.State.Marker != SequenceStoppedMarker {
				assertRetailPresentationRetainedAge(t, before, observation)
			}
			found = true
		}
		if !found {
			t.Fatal("refresh omitted retained controller", anchor.ID)
		}
	}
}

func devilsLairMeshRetirementTrial(t *testing.T, wave int) (*retailPresentationTrial, retailPresentationSegment, retailPresentationObservation, retailPresentationAnchor, retailPresentationInput) {
	t.Helper()
	retail := loadRetailPresentationSegment(t, "devils-lair-brackets.json", "devils-lair-refinery")
	playerID, priorID, updateID, ackID := "s0:c1:f5168:i1534:o223920", "s0:c1:f4142:i367:o117119:r2", "s0:c1:f5187:i520:o141076:r0", "s0:c1:f5178:i1535:o224028"
	if wave == 2 {
		playerID, priorID, updateID, ackID = "s0:c1:f6172:i2315:o313160", "s0:c1:f5187:i520:o141076:r0", "s0:c1:f6187:i662:o165233:r0", "s0:c1:f6182:i2317:o313318"
	}
	player := devilsLairRetailInput(t, retail, playerID)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "devils-lair", Selection: devilsLairActivity, Scenes: map[int]int32{1: 152, 2: 152},
		CutoffState:    map[string]any{"ready": true, "scene": "refinery", "sceneEpoch": 1, "phase": fmt.Sprintf("refinery_wave_%d", wave+1), "interrupted": false},
		CutoffEvidence: []string{"Native5176/6180 earned mesh retirement precedes matching5178/6182 reports; later exact music producer and delay unresolved", player.ID},
		OriginUS:       player.TimestampUS,
	})
	session := trial.sessions[1]
	session.mu.Lock()
	session.restorationWire().current.Hash = 0x3b7ef6f6
	session.restorationWire().handoff, session.restorationWire().purgeReceived = true, true
	session.mu.Unlock()
	prior := trial.PriorSequence(t, 1, devilsLairRetailAnchor(t, retail, priorID))
	trial.Input(t, 1, player)
	return trial, retail, prior, devilsLairRetailAnchor(t, retail, updateID), devilsLairRetailInput(t, retail, ackID)
}

func devilsLairMeshRetirementCommands(t *testing.T, trial *retailPresentationTrial, wave int) ([]storySensorCommand, map[StorySensorKey]initialSensorRecord) {
	t.Helper()
	fixture, err := devilsLairProjectionCache()
	if err != nil {
		t.Fatal(err)
	}
	row := storyProjectionRow{1, 5176, 135}
	if wave == 2 {
		row = storyProjectionRow{1, 6180, 180}
	}
	native, err := readInitialSensorRecords(fixture.rows[row].Body)
	if err != nil {
		t.Fatal(err)
	}
	projected, err := devilsLairEffectCommands(fmt.Sprintf("objective.complete/devils_lair_refinery_wave_%d", wave))
	if err != nil {
		t.Fatal(err)
	}
	var commands []storySensorCommand
	session := trial.sessions[1]
	for _, command := range projected {
		object, isObject := command.State.(ObjectInitialState)
		if !isObject || object.Enabled {
			continue
		}
		key, err := command.sensorKey("devils-lair")
		if err != nil {
			t.Fatal(err)
		}
		record, exists := native[key]
		if !exists || record.Bits != 93 {
			t.Fatal("retirement request has no independent original authority", key)
		}
		generation := int32(uint32(readMSBUintBits(record.Data, 2, 32)) ^ 0x80000000)
		if generation <= 1 {
			t.Fatal("retirement lacks a preceding enabled lifetime", key, generation)
		}
		// Capture-pinned prior lifetime at this bounded cutoff, never an output
		// expectation derived from the command being tested.
		session.mu.Lock()
		session.selectedCore.MissionAuthority[key] = ObjectInitialState{Generation: generation - 1, Enabled: true}
		session.mu.Unlock()
		commands = append(commands, command)
	}
	if len(commands) != len(native) {
		t.Fatal("production omitted original mesh retirement requests", len(commands), len(native))
	}
	return commands, native
}

func devilsLairPublishMeshRetirement(t *testing.T, trial *retailPresentationTrial, wave int) {
	t.Helper()
	commands, native := devilsLairMeshRetirementCommands(t, trial, wave)
	session := trial.sessions[1]
	receipt := fmt.Sprintf("test.original-mesh-retirement/wave%d", wave)
	for range 2 {
		if err := trial.activity.projectStoryCommands(trial.ctx, receipt, commands); err != nil {
			t.Fatal(err)
		}
	}
	for _, command := range commands {
		key, err := command.sensorKey("devils-lair")
		if err != nil {
			t.Fatal(err)
		}
		session.mu.Lock()
		object, published := trial.activity.publishedObjectState(session, session.selectedCore, key)
		session.mu.Unlock()
		record, err := object.record(false)
		original := bytes.Clone(native[key].Data)
		original[0] &^= 0x80 // Existing shared loaded-object Reset difference only.
		if err != nil || !published || record.Bits != native[key].Bits || !bytes.Equal(record.Data, original) {
			t.Fatal("typed retirement authority differs after explicit Reset normalization", key, record, native[key], err)
		}
	}
}

func TestDevilsLairAudioMeshAcknowledgementsUpdateRetainedMusic(t *testing.T) {
	for _, wave := range []int{1, 2} {
		t.Run(fmt.Sprint(wave), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, retail, prior, update, ack := devilsLairMeshRetirementTrial(t, wave)
				voice := devilsLairRetailAnchor(t, retail, "s0:c1:f5187:i520:o141076:r1")
				scope := []StorySensorKey{update.Resource.key(t), voice.Resource.key(t)}
				expected := []retailPresentationAnchor{update}
				mark := trial.Mark()
				devilsLairPublishMeshRetirement(t, trial, wave)
				trial.AssertNone(t, mark, scope...)
				// An unchanged original primary object packet is outside the
				// other role's authored scope, and the source adapter also ignores
				// it. Keep that decoder rejection visible instead of skipping it.
				other, request := trial.request(t, 2, ack)
				if _, err := other.destinationCoreSensorFeedback(request); err == nil {
					t.Fatal("foreign role unexpectedly admitted primary object reports")
				}
				if err := trial.activity.devilsObjectiveInput(trial.ctx, other, request); err != nil {
					t.Fatal(err)
				}
				trial.AssertNone(t, mark, scope...)
				trial.Input(t, 1, ack)
				trial.Assert(t, mark, scope, expected...)
				for _, observation := range trial.Observations()[mark:] {
					if observation.Key == prior.Key {
						assertRetailPresentationRetainedAge(t, prior, observation)
					}
				}
				mark = trial.Mark()
				trial.Input(t, 1, ack)
				trial.AssertNone(t, mark, scope...)
				snapshot := trial.activity.game.Snapshot()
				definition := game.DevilsLairDefinition()
				definition.ActivityHash = trial.activity.selection.ActivityHash
				reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				trial.activity.game = reopened
				trial.Dispatch(t, game.Event{ID: "test/reopened-mesh", Type: "strike.refinery.mesh.retired", Data: map[string]any{"epoch": 1, "wave": wave, "name": "laser", "generation": 4, "sequence": 99}})
				trial.AssertNone(t, mark, scope...)
				devilsLairAssertRetainedRefresh(t, trial, expected...)
				devilsLairAssertReplacementMusic(t, trial, expected...)
			})
		})
	}
}

func TestDevilsLairAudioMeshMusicRetriesFrozenWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, retail, _, music, ack := devilsLairMeshRetirementTrial(t, 1)
		voice := devilsLairRetailAnchor(t, retail, "s0:c1:f5187:i520:o141076:r1")
		scope := []StorySensorKey{music.Resource.key(t), voice.Resource.key(t)}
		devilsLairPublishMeshRetirement(t, trial, 1)
		mark := trial.Mark()
		trial.connections[1].fail.Store(true)
		session, request := trial.request(t, 1, ack)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.devilsObjectiveInput(trial.ctx, session, request); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("mesh music did not reach the failing selected writer", err)
		}
		trial.AssertNone(t, mark, scope...)
		prepared, ok := session.selectedCore.MissionAuthority[music.Resource.key(t)].(SequenceSensorState)
		if !ok || prepared.Marker != 0 || len(trial.activity.storyPending) == 0 {
			t.Fatal("failed whole write lost its prepared music and outbox", prepared)
		}
		trial.connections[1].fail.Store(false)
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.Assert(t, mark, scope, music)
		for _, observation := range trial.Observations()[mark:] {
			if observation.Key == music.Resource.key(t) && !equalRetailPresentationState(observation.State, prepared, true) {
				t.Fatal("frozen retry resampled mesh music", prepared, observation)
			}
		}
		if path := os.Getenv("D1_DEVILS_LAIR_MESH_WRITER"); path != "" {
			encoded, err := json.MarshalIndent(trial.Observations(), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(encoded, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
		mark = trial.Mark()
		trial.Input(t, 1, ack)
		trial.AssertNone(t, mark, scope...)
	})
}

func TestDevilsLairAudioMeshRetirementSurvivesUnrelatedPendingOutput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, retail, _, music, ack := devilsLairMeshRetirementTrial(t, 1)
		voice := devilsLairRetailAnchor(t, retail, "s0:c1:f5187:i520:o141076:r1")
		scope := []StorySensorKey{music.Resource.key(t), voice.Resource.key(t)}
		devilsLairPublishMeshRetirement(t, trial, 1)
		command := primarySequenceCommand(0xc65adeef, "music_intro01", SequenceStoppedMarker, 0)
		command.Role = 1
		commands := []storySensorCommand{command}
		trial.connections[1].fail.Store(true)
		if err := trial.activity.projectStoryCommands(trial.ctx, "test/unrelated-output", commands); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("unrelated output did not fail at the selected writer", err)
		}
		mark := trial.Mark()
		session, request := trial.request(t, 1, ack)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		inputErr := trial.activity.devilsObjectiveInput(trial.ctx, session, request)
		retirements, _ := trial.activity.game.Snapshot().State["refineryMeshRetirements"].(map[string]any)
		cohort, _ := retirements["wave1"].(map[string]any)
		if cohort["applied"] != true {
			t.Fatal("published mesh proof was discarded behind unrelated output")
		}
		if !errors.Is(inputErr, errStoryStreamPending) {
			t.Fatal("input did not retain unrelated frozen output", inputErr)
		}
		trial.AssertNone(t, mark, scope...)
		trial.connections[1].fail.Store(false)
		if err := trial.activity.projectStoryCommands(trial.ctx, "test/unrelated-output", commands); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil {
			t.Fatal(err)
		}
		trial.Assert(t, mark, scope, music)
	})
}

func TestDevilsLairAudioMeshAckDoesNotCoarmUnsequencedDialogue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, retail, _, music, ack := devilsLairMeshRetirementTrial(t, 1)
		voice := devilsLairRetailAnchor(t, retail, "s0:c1:f5187:i520:o141076:r1")
		preceding := devilsLairRetailAnchor(t, retail, "s0:c1:f5174:i517:o140698:r1")
		// Install the independent prior object lifetimes, then run the real
		// complete-wave producer, including xx60 and the retirement requests.
		devilsLairMeshRetirementCommands(t, trial, 1)
		mark := trial.Mark()
		if err := trial.activity.projectDevilsLairState(trial.ctx, game.Command{
			ID: "test/minimal-wave-complete", Type: "objective.complete", Objective: "devils_lair_refinery_wave_1",
		}, trial.activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
		// A valid receiver may acknowledge immediately. Do not inject the
		// original capture's extra delay or a synthetic driver's step spacing.
		session, request := trial.request(t, 1, ack)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.devilsObjectiveInput(trial.ctx, session, request); err != nil {
			t.Fatal(err)
		}
		if path := os.Getenv("D1_DEVILS_LAIR_MINIMAL_ACK_WRITER"); path != "" {
			encoded, err := json.MarshalIndent(trial.Observations(), "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, append(encoded, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
		trial.Assert(t, mark, []StorySensorKey{preceding.Resource.key(t), music.Resource.key(t)}, preceding, music)
		trial.AssertNone(t, mark, voice.Resource.key(t))
	})
}

func TestDevilsLairAudioMeshRetirementKeepsCurrentPlayerAndPublicationGuards(t *testing.T) {
	for _, negative := range []string{"foreign-selection", "load-epoch", "unstarted", "stale-player", "pending-scene", "unpublished-core", "prepared-only"} {
		t.Run(negative, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, retail, _, music, ack := devilsLairMeshRetirementTrial(t, 1)
				voice := devilsLairRetailAnchor(t, retail, "s0:c1:f5187:i520:o141076:r1")
				if negative == "prepared-only" {
					commands, _ := devilsLairMeshRetirementCommands(t, trial, 1)
					trial.connections[1].fail.Store(true)
					if err := trial.activity.projectStoryCommands(trial.ctx, "test/unwritten-mesh", commands); !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal("prepared-only control did not reach its failing writer", err)
					}
				} else {
					devilsLairPublishMeshRetirement(t, trial, 1)
				}
				session, request := trial.request(t, 1, ack)
				session.mu.Lock()
				core, wire := session.selectedCore, session.restorationWire()
				switch negative {
				case "foreign-selection":
					core.Selection.ActivityHash ^= 1
				case "load-epoch":
					core.Load.Epoch++
				case "unstarted":
					core.Story.Started = false
				case "stale-player":
					core.respawnRestrictionFloor = core.Senses[core.primaryPlayerSensorKey()].Sequence
					core.respawnRestrictionReady = nil
				case "pending-scene":
					wire.pendingScene = []byte{1}
				case "unpublished-core":
					core.Published = false
				}
				session.mu.Unlock()
				mark := trial.Mark()
				if _, err := session.destinationCoreSensorFeedback(request); err != nil {
					if negative != "unpublished-core" || err.Error() != "destination observation before publication" {
						t.Fatal(err)
					}
					trial.AssertNone(t, mark, music.Resource.key(t), voice.Resource.key(t))
					return // The actual collector rejected the unpublished source.
				}
				if err := trial.activity.devilsObjectiveInput(trial.ctx, session, request); err != nil {
					t.Fatal(err)
				}
				trial.AssertNone(t, mark, music.Resource.key(t), voice.Resource.key(t))
				retirements, _ := trial.activity.game.Snapshot().State["refineryMeshRetirements"].(map[string]any)
				if len(retirements) != 0 {
					t.Fatal("unqualified input earned mesh proof", retirements)
				}
			})
		})
	}
}

func devilsLairAssertReplacementMusic(t *testing.T, trial *retailPresentationTrial, updates ...retailPresentationAnchor) {
	t.Helper()
	for occurrence := range 2 {
		old := trial.sessions[1]
		previous := map[StorySensorKey]SequenceSensorState{}
		for _, update := range updates {
			key := update.Resource.key(t)
			before, exists := old.selectedCore.MissionAuthority[key].(SequenceSensorState)
			if !exists {
				t.Fatal("earned presentation authority missing before replacement", key)
			}
			previous[key] = before
		}
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, fmt.Sprintf("%s/replacement/%d", t.Name(), occurrence), devilsLairActivity, uint64(5678+occurrence))
		core := replacement.selectedCore
		if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 152 {
			t.Fatal("test did not enter the production primary replacement path")
		}
		defer core.Publication.stop()
		// Admission calls resumeGeneratedMission before constructing replacement
		// membership. Its retained authority is then used by the actual snapshot
		// constructor; this does not rerun one-shot script effects or duplicate VO.
		body, err := core.buildDestinationSensorSnapshot(152, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, update := range updates {
			key := update.Resource.key(t)
			record, found := records[key]
			if !found {
				t.Fatal("replacement constructor omitted retained global presentation", key)
			}
			after, err := decodeRetailPresentationSequence(record)
			if err != nil || !equalRetailPresentationState(after, previous[key], true) || !equalRetailPresentationState(after, update.Authority.state(t), false) {
				t.Fatal("new primary constructor lost earned selection or activation age", previous[key], after, err)
			}
		}
		trial.sessions[1] = replacement
	}
}

func TestDevilsLairAudioDepartureCleansUpBeforeLateAcknowledgements(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, retail := devilsLairCageRetirementTrial(t)
		stop := devilsLairRetailAnchor(t, retail, "s0:c1:f8400:i943:o205966:r1")
		musicStop := devilsLairRetailAnchor(t, retail, "s0:c1:f8412:i946:o206914:r1")
		devilsLairPublishCageRetirement(t, trial)
		scope := []StorySensorKey{stop.Resource.key(t), musicStop.Resource.key(t)}
		mark := trial.Mark()
		trial.Dispatch(t, game.Event{ID: "test/committed-blast-arrival", Type: "strike.route.arrived", Data: map[string]any{"id": "blast", "epoch": 2}})
		trial.Assert(t, mark, scope, stop, musicStop)
		if trial.activity.game.Snapshot().State["scene"] != "blast" {
			t.Fatal("optional audio blocked travel")
		}
		mark = trial.Mark()
		trial.Input(t, 1, devilsLairRetailInput(t, retail, "s0:c1:f8399:i4299:o537036"))
		trial.Dispatch(t, game.Event{ID: "test/late-mesh", Type: "strike.refinery.mesh.retired", Data: map[string]any{"epoch": 1, "wave": 2, "name": "laser", "generation": 4, "sequence": 99}})
		trial.AssertNone(t, mark, scope...)
		devilsLairAssertRetainedRefresh(t, trial, stop, musicStop)
	})
}

func TestDevilsLairAudioMeshRejectsUnpublishedAndOldLoadReports(t *testing.T) {
	for _, wave := range []int{1, 2} {
		for _, negative := range []string{"unpublished", "old-load", "partial"} {
			t.Run(fmt.Sprintf("%d/%s", wave, negative), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					trial, _, _, update, ack := devilsLairMeshRetirementTrial(t, wave)
					mark := trial.Mark()
					if negative != "unpublished" {
						devilsLairPublishMeshRetirement(t, trial, wave)
					}
					if negative == "old-load" {
						session := trial.sessions[1]
						session.mu.Lock()
						session.restorationWire().sensorEpoch = 1
						session.selectedCore.Load.Epoch = 1
						session.mu.Unlock()
					}
					if negative == "partial" {
						// This is an explicit contract-boundary control, not altered captured
						// bytes: even an admitted laser retirement cannot satisfy its cohort.
						trial.Dispatch(t, game.Event{ID: "test/partial-retirement", Type: "strike.refinery.mesh.retired",
							Data: map[string]any{"epoch": 1, "wave": wave, "name": "laser", "generation": 4, "sequence": 1}})
					} else {
						trial.Input(t, 1, ack)
					}
					trial.AssertNone(t, mark, update.Resource.key(t))
				})
			})
		}
	}
}
