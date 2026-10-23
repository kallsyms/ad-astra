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

func TestShadowThiefAudioSourceAndColdTriggers(t *testing.T) {
	data, err := os.ReadFile("testdata/strike-audio/shadow-thief.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Triggers []struct {
			ID, Registry, Name string
			Family, Index      int
			ConfigSHA256       string `json:"config_sha256"`
			VolumeFamily       int    `json:"volume_family"`
			SourceSceneIndex   int32  `json:"source_scene_index"`
		}
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Triggers) != 2 {
		t.Fatal("independent installed trigger source cohort is incomplete")
	}
	scenes, err := shadowThiefSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, trigger := range source.Triggers {
		policy := shadowThiefDefinition()
		scene, err := destinationPackageScene(policy.Catalog, trigger.SourceSceneIndex)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[305].Selection,
			Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout}
		if _, err := core.buildDestinationSensorSnapshot(trigger.SourceSceneIndex, true, true); err != nil {
			t.Fatal("actual cold constructor", err)
		}
		registry, err := strconv.ParseUint(trigger.Registry, 16, 32)
		if err != nil || trigger.Family != 29 || trigger.VolumeFamily != 58 || len(trigger.ConfigSHA256) != 64 {
			t.Fatal("invalid independent authored trigger source", trigger)
		}
		key := StorySensorKey{uint32(registry), 29, trigger.Index}
		binding := scenes[trigger.SourceSceneIndex].bindings[key]
		if binding.ID != trigger.ID || binding.Name != trigger.Name {
			t.Fatal("production binding differs from installed source", trigger, binding)
		}
		state, present := core.MissionAuthority[key].(TriggerInitialState)
		if !present || !state.Enabled {
			t.Fatal("cold construction omitted the owned narrative trigger", trigger, state)
		}
	}
}

func shadowAudioProjectorContext(t *testing.T, index int32) (*Session, *activityInstance) {
	t.Helper()
	policy := shadowThiefDefinition()
	scene, err := destinationPackageScene(policy.Catalog, index)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: policy.Catalog, Selection: installedStrikeActivities[305].Selection,
		Role: SelectedAccountPrimaryStream, Definition: policy.Global, Admission: &layout,
		Join:               SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{CharacterKey: 42}},
		PlayerCharacterKey: 42, ClientSceneInitialized: true}
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published = true
	activity := &activityInstance{kind: policy.Kind, policy: &policy}
	session := &Session{selectedCore: core, activity: activity, restorationSocket: 1,
		serviceToken: [8]byte{7: 9}, outbound: make(chan outboundBatch, 8),
		conn: &storyPartialWriteConn{}, cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	session.towerBubble.current = &bubbleReference{Index: index, Hash: EmptyDefinitionHash}
	activity.sockets[0], activity.streams[0] = session, session.towerBubble
	admitStrikePresentationSceneForTest(t, session)
	return session, activity
}

func TestShadowThiefAudioActualProjectorNeedsOwnedVolumeAndRetainsAge(t *testing.T) {
	for _, trial := range []struct {
		name, scene, trigger, objective string
		index                           int32
		sequence                        int
	}{
		{"lift-field", "launch-tubes", "narrative-lift-exit", "approach", 24, 7},
		{"challenge", "warrens", "narrative-upper-lift", "board", 64, 8},
	} {
		t.Run(trial.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			session, activity := shadowAudioProjectorContext(t, trial.index)
			runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", game.ShadowThiefDefinition(), nil)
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
					return shadowThiefSpec().adapter().Project(ctx, activity, command, snapshot)
				}); err != nil {
					t.Fatal("registered runtime, actual projector and selected writer", err)
				}
			}
			send("activity.created", nil)
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": trial.scene})
			if trial.scene == "warrens" {
				for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
					send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
						"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
				}
				for sequence, vitality := range []int{14, 6} {
					send("strike.actor", map[string]any{"name": "warrens-taniks", "sequence": sequence + 1,
						"generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
				}
			}
			// Force a real refresh: no emitted commands alone would not exercise
			// the selected projector's stopped-state boundary.
			if err := shadowThiefSpec().adapter().Project(ctx, activity,
				game.Command{Type: "objective.activate", Objective: trial.objective}, runtime.Snapshot().State); err != nil {
				t.Fatal("actual objective refresh", err)
			}
			key := StorySensorKey{shadowMission, 5, trial.sequence}
			if state := session.selectedCore.MissionAuthority[key].(SequenceSensorState); state.Marker != 255 {
				t.Fatal("scene or earned retreat started narration before the source volume", state)
			}
			send("strike.trigger", map[string]any{"name": trial.trigger})
			before := session.selectedCore.MissionAuthority[key].(SequenceSensorState)
			if before.Marker != 0 || before.StartTick < 0 {
				t.Fatal("qualified source volume did not publish installed sequence", before)
			}
			send("strike.trigger", map[string]any{"name": trial.trigger})
			send("strike.observation.restarted", nil)
			if after := session.selectedCore.MissionAuthority[key].(SequenceSensorState); !reflect.DeepEqual(after, before) {
				t.Fatal("duplicate or observer replacement reset retained narrative age", before, after)
			}
		})
	}
}

// A declared ordinary traversal through registered JS and production effect
// projection. These step clocks are not registered to the walkthrough clock.
func TestShadowThiefAudioFullRuntimeFeedback(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var emissions, steps []map[string]any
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
			projected, err := shadowThiefEffects(command, after.State)
			if err != nil {
				t.Fatal(label, command, err)
			}
			for _, cue := range projected {
				if cue.Family != 5 {
					continue
				}
				key, err := cue.sensorKey("shadow-thief")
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
	clear := func(name string) {
		send("quota/"+name, "strike.squad", map[string]any{"name": name, "sequence": 1,
			"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	observe := func(name string, sequence, vitality int) {
		send(fmt.Sprintf("getter/%s/%d", name, sequence), "strike.actor", map[string]any{"name": name,
			"sequence": sequence, "generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
	}
	kill := func(name string) {
		send("terminal/"+name, "strike.actor.killed", map[string]any{"name": name,
			"authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	}
	send("created", "activity.created", nil)
	send("ready", "activity.ready", nil)
	send("enter-launch-tubes", "strike.scene.ready", map[string]any{"id": "launch-tubes"})
	send("source-launch-exit", "strike.trigger", map[string]any{"name": "narrative-lift-exit"})
	send("enter-warrens", "strike.scene.ready", map[string]any{"id": "warrens"})
	send("upper-before-earned", "strike.trigger", map[string]any{"name": "narrative-upper-lift"})
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
		clear(name)
	}
	observe("warrens-taniks", 1, 14)
	observe("warrens-taniks", 2, 6)
	send("source-earned-upper-lift", "strike.trigger", map[string]any{"name": "narrative-upper-lift"})
	send("upper-duplicate", "strike.trigger", map[string]any{"name": "narrative-upper-lift"})
	send("enter-ketch", "strike.scene.ready", map[string]any{"id": "ketch"})
	observe("eye-taniks", 1, 14)
	observe("eye-taniks", 2, 6)
	for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
		clear(name)
	}
	kill("walker")
	observe("walker", 1, 0)
	kill("chase-taniks")
	observe("chase-taniks", 1, 0)
	send("source-final-room", "strike.trigger", map[string]any{"name": "final-room"})
	kill("final-taniks")
	observe("final-taniks", 1, 0)
	send("results-deadline", "mission.countdown.elapsed", nil)
	counts := map[string]int{}
	for _, emission := range emissions {
		counts[emission["controller_key"].(string)]++
	}
	checks := []map[string]any{{"id": "registered-ordinary-completion", "passed": runtime.Snapshot().State["phase"] == "postgame"}}
	for _, index := range []int{4, 7, 8, 9, 14} {
		checks = append(checks, map[string]any{"id": fmt.Sprintf("declared-cue/%d", index),
			"passed": counts[fmt.Sprintf("c33d6bb8:5:%d", index)] == 1,
			"basis":  "Installed controller on the declared traversal, not an audible playback assertion."})
	}
	result := map[string]any{"format_version": 1, "runtime_kind": "offline_contract_driver",
		"presentation_emissions": emissions, "steps": steps, "checks": checks,
		"limits": []string{"Synthetic admitted events; no retail timing, client physics or complete original-input replay.",
			"Changed cues separately exercise actual selected writer/projector and forced negative refresh.",
			"Narrative association to installed volumes is reconstructed, not a recovered native trigger edge."}}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_SHADOW_AUDIO_RUNTIME_JSON %s", data)
	for _, check := range checks {
		if check["passed"] != true {
			t.Fatal("declared ordinary runtime check failed", check, counts)
		}
	}
}
