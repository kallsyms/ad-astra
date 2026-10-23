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

func TestWintersRunAudioRefreshPreservesRetainedMusicAuthority(t *testing.T) {
	scene, err := destinationPackageScene("winters-run", 48)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "winters-run", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[307].Selection}
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	// A retained music authority is a restoration fixture, not a newly inferred
	// producer or a claim that argument2 was heard at this synthetic cutoff.
	keys := []StorySensorKey{{0x989f44bc, 5, 1}, {0x989f44bc, 5, 2}}
	earned := SequenceSensorState{StartTick: 123, Marker: 0, Arguments: []uint32{2}, Source: nullSensorReference()}
	for _, key := range keys {
		core.MissionAuthority[key] = earned
	}
	for _, index := range []int32{8, 176, 48} {
		scene, err := destinationPackageScene("winters-run", index)
		if err != nil {
			t.Fatal(err)
		}
		if err := core.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		for _, key := range keys {
			if got := core.MissionAuthority[key]; !reflect.DeepEqual(got, earned) {
				t.Fatalf("scene%d reset retained music choice/activation: %#v", index, got)
			}
		}
	}
}

func TestWintersRunAudioSummonUsesOwnedEnabledIncidentAndProductionWriter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	trial := newEarnedCheckpointTrial(t, wintersRunDefinition(), wintersRunSpec())
	runtime := trial.runtime
	trial.send("strike.scene.ready", map[string]any{"id": "dock"})
	trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
	trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
	trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
	trial.send("strike.scene.ready", map[string]any{"id": "arena"})
	trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
	trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
	// Explicit earned-cutoff inputs; the actual incident adapter and writer
	// supply the new presentation boundary after the installed release gate.
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	policy := wintersRunDefinition()
	scene, err := destinationPackageScene("winters-run", 176)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[307].Selection,
		Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout,
		Join:               SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 42}},
		PlayerCharacterKey: 42, ClientSceneInitialized: true}
	if _, err := core.buildDestinationSensorSnapshot(176, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published = true
	activity := &activityInstance{kind: policy.Kind, policy: &policy, game: runtime, selection: core.Selection}
	session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity, restorationSocket: 1,
		serviceToken: [8]byte{7: 9}, outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Ordinal: 0, Index: 176, Hash: EmptyDefinitionHash}
	activity.sockets[0], activity.streams[0] = session, session.towerBubble
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	admitStrikePresentationSceneForTest(t, session)
	scenes, err := wintersRunSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	// Independent installed arena source identity: pt_summon_boss is F29:55.
	// It supplies prison release occupancy, not a newly invented dialogue trigger.
	triggerKey := StorySensorKey{0xb51c3dae, 29, 55}
	voiceKey := StorySensorKey{0x989f44bc, 5, 15}
	binding, present := scenes[176].bindings[triggerKey]
	if !present || binding.ID != "summon" {
		t.Fatal("authored prison release trigger is not routed to summon", binding)
	}
	trigger, ok := core.MissionAuthority[triggerKey].(TriggerInitialState)
	if !ok || !trigger.Enabled {
		t.Fatal("cold arena did not initialize the exact authored trigger", trigger)
	}
	before := core.MissionAuthority[voiceKey].(SequenceSensorState)
	if before.Marker != SequenceStoppedMarker {
		t.Fatal("scene arrival started summon warning without its incident", before)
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
func TestWintersRunAudioFullRuntime(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), "winters-run-audio", "guardian", game.WintersRunDefinition(), nil)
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
			projected, err := wintersRunEffects(command, after.State)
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
				key, err := cue.sensorKey("winters-run")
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
	for _, name := range []string{"headlands", "ember_caves", "lair_approach", "winters_lair", "dock"} {
		scene(name)
	}
	send("premature-deploy", "strike.interaction", map[string]any{"name": "ghost_terminal"})
	for _, name := range []string{"sq_fallen01", "sq_fallen02", "sq_vex01", "sq_vex02"} {
		clear("dock:" + name)
	}
	send("deploy", "strike.interaction", map[string]any{"name": "ghost_terminal"})
	send("duplicate-deploy", "strike.interaction", map[string]any{"name": "ghost_terminal"})
	for _, names := range [][]string{
		{"sq_wave01_minotaur", "sq_wave01_goblins01", "sq_wave01_goblins02"},
		{"sq_wave02_goblins01", "sq_wave02_goblins02", "sq_wave02_hobgoblins", "sq_wave02_snipers"},
		{"sq_wave03_hydra", "sq_wave03_harpies01", "sq_wave03_harpies02"},
	} {
		for _, name := range names {
			clear("dock:" + name)
		}
	}
	scene("ash_coves")
	scene("arena")
	for _, name := range []string{"sq_vex", "sq_vex_snipers", "sq_fallen_init", "sq_ledge01", "sq_ledge02", "sq_ledge03", "sq_lower01"} {
		clear("arena:" + name)
	}
	send("owned-summon", "strike.trigger", map[string]any{"name": "summon"})
	send("duplicate-summon", "strike.trigger", map[string]any{"name": "summon"})
	for i, vitality := range []int{15, 10, 5} {
		send(fmt.Sprintf("aksor-health-%d", vitality), "strike.actor", map[string]any{"name": "aksor", "sequence": i + 1,
			"generation": 1, "authorityGeneration": 1, "bodyVitality": vitality})
	}
	send("boss-terminal", "strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 1, "killed": true})
	send("duplicate-terminal", "strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 1, "killed": true})
	send("results", "mission.countdown.elapsed", nil)
	if state := runtime.Snapshot().State; state["completed"] != true || state["phase"] != "postgame" {
		t.Fatal("contract traversal did not reach completed Results", state)
	}
	var controllers []string
	for _, emission := range emissions {
		if emission["controller_key"] == "989f44bc:5:0" || emission["controller_key"] == "989f44bc:5:1" || emission["controller_key"] == "989f44bc:5:2" {
			continue // Music retains state and has its own start/stop controls.
		}
		controllers = append(controllers, emission["controller_key"].(string))
		if emission["marker"] != uint8(0) {
			t.Fatal("earned narration did not start at its initial marker", emission)
		}
	}
	want := []string{"989f44bc:5:5", "989f44bc:5:9", "989f44bc:5:10", "989f44bc:5:11", "989f44bc:5:12", "989f44bc:5:14", "989f44bc:5:15", "989f44bc:5:17"}
	if !reflect.DeepEqual(controllers, want) {
		t.Fatalf("earned narration changed or replayed: got %v, want %v", controllers, want)
	}
	data, err := json.Marshal(map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
		"activity": "winters-run", "presentation_emissions": emissions, "steps": steps,
		"limits": []string{"Registered JavaScript and production Winter's Run projection; synthetic admitted event premises, no retail clock registration, selected-account writer, physics or audible acceptance."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("WINTERS_RUN_AUDIO_RUNTIME %s", data)
}
