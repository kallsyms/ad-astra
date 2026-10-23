package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSummoningPitsAudioSourceAndColdTriggers(t *testing.T) {
	data, err := os.ReadFile("testdata/strike-audio/summoning-pits.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Triggers []struct {
			ID, Registry, Name string
			Family, Index      int
			ConfigSHA256       string `json:"config_sha256"`
			VolumeFamily       int    `json:"volume_family"`
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 4 {
		t.Fatal("independent trigger/volume source cohort is incomplete")
	}
	scenes, err := summoningPitsSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int32{16, 96, 40, 112} {
		policy := summoningPitsDefinition()
		scene, err := destinationPackageScene(policy.Catalog, index)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[304].Selection,
			Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout}
		if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
			t.Fatal("actual cold constructor", err)
		}
		for _, trigger := range source.Triggers {
			registry, err := strconv.ParseUint(trigger.Registry, 16, 32)
			if err != nil || trigger.Family != 29 || trigger.VolumeFamily != 58 || len(trigger.ConfigSHA256) != 64 {
				t.Fatal("invalid independent authored trigger source", trigger)
			}
			key := StorySensorKey{uint32(registry), 29, trigger.Index}
			binding := scenes[index].bindings[key]
			if binding.ID != trigger.ID || binding.Name != trigger.Name || binding.sourceRole() != 1 {
				t.Fatal("production binding differs from installed source", index, trigger, binding)
			}
			state, present := core.MissionAuthority[key].(TriggerInitialState)
			if !present || !state.Enabled {
				t.Fatal("cold construction omitted an owned narrative volume", index, trigger, state)
			}
		}
	}
}

func pitsAudioProjectorContext(t *testing.T) (*Session, *activityInstance) {
	t.Helper()
	policy := summoningPitsDefinition()
	scene, err := destinationPackageScene(policy.Catalog, 16)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[304].Selection,
		Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout,
		Join:               SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 42}},
		PlayerCharacterKey: 42, ClientSceneInitialized: true}
	if _, err := core.buildDestinationSensorSnapshot(16, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published = true
	activity := &activityInstance{kind: policy.Kind, policy: &policy}
	session := &Session{selectedCore: core, activity: activity, restorationSocket: 1,
		serviceToken: [8]byte{7: 9}, outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: 16, Hash: EmptyDefinitionHash}
	activity.sockets[0], activity.streams[0] = session, session.towerBubble
	admitStrikePresentationSceneForTest(t, session)
	return session, activity
}

func TestSummoningPitsAudioActualProjectorNeedsVolumeAndRetainsAge(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	session, activity := pitsAudioProjectorContext(t)
	runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", game.SummoningPitsDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = runtime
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
		snapshot := runtime.Snapshot().State
		if err := runtime.Drain(ctx, func(command game.Command) error {
			return summoningPitsSpec().adapter().Project(ctx, activity, command, snapshot)
		}); err != nil {
			t.Fatal("registered runtime and actual selected writer", err)
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	// Force a real projector refresh; a silent script event alone is not proof
	// that the admitted selected writer tested the no-premature-cue boundary.
	if err := summoningPitsSpec().adapter().Project(ctx, activity,
		game.Command{Type: "objective.activate", Objective: "reach-gate"}, runtime.Snapshot().State); err != nil {
		t.Fatal("actual objective refresh", err)
	}
	for _, index := range []int{4, 5, 6, 12} {
		if state := session.selectedCore.MissionAuthority[StorySensorKey{summoningPitsDialogue, 5, index}].(SequenceSensorState); state.Marker != 255 {
			t.Fatal("admitted refresh started narration before its source volume", index, state)
		}
	}
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	key := StorySensorKey{summoningPitsDialogue, 5, 4}
	before := session.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if before.Marker != 0 || before.StartTick < 0 {
		t.Fatal("actual source volume did not publish installed landing sequence", before)
	}
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	send("strike.observation.restarted", nil)
	if after := session.selectedCore.MissionAuthority[key].(SequenceSensorState); !reflect.DeepEqual(after, before) {
		t.Fatal("duplicate/reconnect changed retained narrative age", before, after)
	}
}

// A complete declared ordinary path through the registered JS and production
// effect projection. Its event clocks are synthetic steps, not video timing.
func TestSummoningPitsAudioFullRuntimeFeedback(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SummoningPitsDefinition(), nil)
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
		data["scene"], data["epoch"], data["observationEpoch"] = before.State["scene"], before.State["sceneEpoch"], before.State["observationEpoch"]
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(label, err)
		}
		after := runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": after.State["phase"], "scene": after.State["scene"]})
		for _, command := range after.Pending[len(before.Pending):] {
			if command.Type != "objective.activate" && command.Type != "encounter.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			projected, err := summoningPitsEffects(command, after.State)
			if err != nil {
				t.Fatal(label, command, err)
			}
			for _, cue := range projected {
				if cue.Family != 5 {
					continue
				}
				key, err := cue.sensorKey("summoning-pits")
				if err != nil {
					t.Fatal(err)
				}
				state := cue.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"controller_name": cue.Name, "marker": state.Marker, "arguments": state.Arguments,
					"scene": after.State["scene"], "source": label, "time_us": serial * 1000000,
					"clock_kind": "synthetic_contract_step_not_retail_time"})
			}
		}
	}
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	send("created", "activity.created", nil)
	send("ready", "activity.ready", nil)
	send("enter-hellmouth", "strike.scene.ready", map[string]any{"id": "route-2"})
	trigger("landing-volume", "narrative-landing")
	trigger("descent-volume", "narrative-descent")
	trigger("closer-before-gate", "narrative-closer")
	send("enter-gatehouse", "strike.scene.ready", map[string]any{"id": "gatehouse"})
	trigger("gate-volume", "narrative-gate")
	send("ghost-owned", "strike.interaction", map[string]any{"name": "gate-ghost"})
	for _, name := range []string{"sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"} {
		send("quota/"+name, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 3,
			"authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	trigger("lower-hall-volume", "narrative-closer")
	trigger("lower-hall-duplicate", "narrative-closer")
	send("enter-wormway", "strike.scene.ready", map[string]any{"id": "route-5"})
	send("enter-pits", "strike.scene.ready", map[string]any{"id": "pits"})
	send("phogoth-first-damage", "strike.actor", map[string]any{"name": "phogoth", "sequence": 1,
		"generation": 3, "authorityGeneration": 3, "bodyVitality": 14, "retired": false})
	send("phogoth-owned-terminal", "strike.actor.killed", map[string]any{"name": "phogoth", "authorityGeneration": 3, "killed": true})
	send("results-deadline", "mission.countdown.elapsed", nil)
	if runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("audio repair changed the registered ordinary completion flow", runtime.Snapshot().State)
	}
	counts := map[string]int{}
	var music []map[string]any
	for _, emission := range emissions {
		counts[emission["controller_key"].(string)]++
		if emission["controller_key"] == "62b032e4:5:0" || emission["controller_key"] == "62b032e4:5:1" {
			music = append(music, emission)
		}
	}
	if len(music) != 4 || music[0]["source"] != "ghost-owned" ||
		music[1]["source"] != "quota/sq_wave_boss" || music[2]["source"] != "phogoth-first-damage" ||
		music[3]["source"] != "phogoth-owned-terminal" ||
		music[0]["controller_key"] != "62b032e4:5:0" || music[1]["controller_key"] != "62b032e4:5:0" ||
		music[2]["controller_key"] != "62b032e4:5:1" || music[3]["controller_key"] != "62b032e4:5:1" ||
		music[0]["marker"] != uint8(0) || music[2]["marker"] != uint8(0) ||
		music[1]["marker"] != SequenceStoppedMarker || music[3]["marker"] != SequenceStoppedMarker ||
		!reflect.DeepEqual(music[0]["arguments"], []uint32{2}) ||
		!reflect.DeepEqual(music[2]["arguments"], []uint32{2}) {
		t.Fatal("music did not follow earned defense/release and terminal ordering", music)
	}
	var checks []map[string]any
	for _, index := range []int{4, 5, 6, 7, 9, 10, 11, 12, 13, 15} {
		checks = append(checks, map[string]any{"id": fmt.Sprintf("declared-cue/%d", index),
			"passed": counts[fmt.Sprintf("62b032e4:5:%d", index)] == 1,
			"basis":  "Installed source controller on the declared ordinary traversal, not audible playback."})
	}
	result := map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
		"presentation_emissions": emissions, "steps": steps, "checks": checks,
		"limits": []string{"Declared synthetic admitted events and effect projection; no retail timing or client physics.", "Selected writer is separately tested for the changed landing producer.", "No complete audible acceptance or original retail capture replay."}}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_PITS_AUDIO_RUNTIME_JSON %s", data)
	for _, check := range checks {
		if check["passed"] != true {
			t.Fatal("installed ordinary cue missing or duplicated", check, counts)
		}
	}
}
