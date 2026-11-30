package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Founts already has an owned-death interruption and retry branch in the
// production script. Its missing registration stranded that existing recovery
// path before the first Rune checkpoint. This does not infer a Darkness Zone
// boundary from checkpoint eligibility.
func TestSunlessCellFountsCheckpointColdResetAndEarnedExit(t *testing.T) {
	t.Parallel()
	for _, swordQuest := range []bool{false, true} {
		for _, completed := range []bool{false, true} {
			t.Run(fmt.Sprintf("sword=%t/completed=%t", swordQuest, completed), func(t *testing.T) {
				activity := sunlessCellDefinition()
				if swordQuest {
					activity = sunlessCellSwordQuestDefinition()
				}
				spec := sunlessCellVariantSpec(swordQuest)
				trial := newEarnedCheckpointTrial(t, activity, spec)
				trial.send("strike.scene.ready", map[string]any{"id": "founts"})
				trial.clear("sq_wizard1")
				if completed {
					trial.clear("sq_wizard2", "sq_anchor_wizard")
				}
				state := trial.runtime.Snapshot().State
				if state["fountsComplete"] != completed {
					t.Fatal("opening gate did not require all three Wizard cohorts", state)
				}
				definition, err := checkpointDefinitionFor(activity, "founts", state["phase"].(string))
				if err != nil || definition.Scene.Index != 0 || definition.Scene.Registry != sunlessFounts {
					t.Fatal("owned Founts has no local checkpoint", definition.Scene, err)
				}
				body, err := activity.Checkpoints.Generate("founts")
				if err != nil {
					t.Fatal(err)
				}
				for _, resume := range []bool{false, true} {
					generated, err := definition.lifecycle(body, resume)
					if err != nil {
						t.Fatal(err)
					}
					parsed, err := parseSensorInitializationRecords(generated)
					if err != nil {
						t.Fatal(err)
					}
					found := false
					for _, record := range parsed.Records {
						if record.Key != (StorySensorKey{definition.Admission.Registry, 16, definition.Admission.Lifetime}) {
							continue
						}
						found = true
						life, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil || life.PhaseIndex != 0 || life.MapBubble != 0 ||
							life.PhaseHash != authoredPhaseHash("pandora_block_goto_phase") ||
							life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
							t.Fatal("Founts reset borrowed a later phase or spawn override", life, err)
						}
					}
					if !found {
						t.Fatal("Founts cold lifecycle omitted its installed lifetime")
					}
				}
				if completed {
					assertSunlessEarnedTravelProjection(t, state, "asylum", 1, 0)
				}
				oldEpoch := state["sceneEpoch"]
				trial.death()
				core, _ := trial.resetRetry(0) // Also rejects stale, foreign and skipped-epoch retries.
				state = trial.runtime.Snapshot().State
				door := earnedCheckpointSensor(t, "sunless-cell", sunlessFountDoors, "tower_door_device", 22)
				target := core.MissionAuthority[door].(DeviceControllerState).Channels[deviceControllerMotionChannel].Target
				if completed {
					assertSunlessEarnedTravelProjection(t, state, "asylum", 1, 0)
					want := sunlessCellLifetime(1)
					want.MapBubble = 0
					key := earnedCheckpointSensor(t, activity.Catalog, strikeCommonRegistry, "lifetime", 16)
					if !reflect.DeepEqual(core.MissionAuthority[key], want) {
						t.Fatal("Founts retry lost earned current-map restriction", core.MissionAuthority[key], want)
					}
					if state["phase"] != "approach" || state["fountsComplete"] != true || target != 1 {
						t.Fatal("earned Founts exit was not restored", state, target)
					}
					trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
					trial.death()
					if _, err := checkpointDefinitionFor(activity, "asylum", trial.runtime.Snapshot().State["phase"].(string)); err != nil {
						t.Fatal("next scene did not acquire its own checkpoint", err)
					}
					return
				}
				if state["phase"] != "founts" || state["fountsComplete"] != false || target != 0 {
					t.Fatal("unfinished Founts kept its old clear or opened exit", state, target)
				}
				trial.send("strike.squad", map[string]any{"name": "sq_wizard1", "epoch": oldEpoch,
					"generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
				trial.clear("sq_wizard2", "sq_anchor_wizard")
				if trial.runtime.Snapshot().State["fountsComplete"] != false {
					t.Fatal("old-life Wizard clear completed the fresh attempt")
				}
				trial.clear("sq_wizard1")
				if trial.runtime.Snapshot().State["fountsComplete"] != true {
					t.Fatal("fresh Wizard clears could not complete the restored attempt")
				}
			})
		}
	}
}

// Reach the checkpoint through the production rune/wave state machine, then
// exercise its actual lookup, scene generator, lifecycle and authority reset.
// Trial6 died while Current136 still owned the completed travel interval.
func TestSunlessCellAsylumCheckpointRestoresEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprintf("completed=%t", completed), func(t *testing.T) {
			activity := sunlessCellDefinition()
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SunlessCellDefinition(), nil)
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
				for event, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
					if _, present := data[event]; !present {
						data[event] = state[field]
					}
				}
				data["sequence"] = serial
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			clear := func(names ...string) {
				t.Helper()
				for _, name := range names {
					send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
						"quota": []int{1}, "consumedByTemplate": []int{1}})
				}
			}
			rune := func(name string) {
				send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
					"authorityInteractionRevision": 1, "authorityInteractionActive": false,
					"interactionRevision": 1, "interactionActive": true})
			}
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "founts"})
			clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
			send("strike.scene.ready", map[string]any{"id": "asylum"})
			rune("rune_left")
			if completed {
				rune("rune_right")
				clear("sq_terrace_left", "sq_terrace_right")
				clear("sq_suppress_left", "sq_suppress_right")
				clear("sq_stormers_weak", "sq_stormers_strong")
				clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
			}
			before := runtime.Snapshot().State
			if completed {
				assertSunlessEarnedTravelProjection(t, before, "crypts", 4, 17)
			}
			kind := sunlessTravelNativeDeath(t)
			send("combat.report", map[string]any{"kind": kind, "solo": true})
			state := runtime.Snapshot().State
			definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || definition.Scene.Index != 136 {
				t.Fatalf("actual Asylum phase rejected its checkpoint: %+v, %v", state, err)
			}
			body, err := activity.Checkpoints.Generate("asylum")
			if err != nil {
				t.Fatal(err)
			}
			for _, resume := range []bool{false, true} {
				if _, err := definition.lifecycle(body, resume); err != nil {
					t.Fatal(err)
				}
			}
			core := &selectedAccountCore{Catalog: activity.Catalog, Role: SelectedAccountPrimaryStream}
			if err := activity.Checkpoints.Reset(core, "asylum"); err != nil {
				t.Fatal(err)
			}
			// The fresh constructor closes this exact exported exit controller.
			door := StorySensorKey{sunlessAsylum, 22, 83}
			if core.MissionAuthority[door].(DeviceControllerState).Channels[deviceControllerMotionChannel].Target != 0 {
				t.Fatal("fresh checkpoint constructor opened the exit")
			}
			pending := len(runtime.Snapshot().Pending)
			epoch := state["sceneEpoch"].(float64)
			// Match the shared handshake: scene and next epoch, no observation epoch.
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "owned-retry", Type: definition.RetryType,
				Data: map[string]any{"scene": "asylum", "epoch": epoch + 1}}); err != nil {
				t.Fatal(err)
			}
			state = runtime.Snapshot().State
			if state["interrupted"] != false || state["sceneEpoch"] != epoch+1 || state["fountsComplete"] != true ||
				state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("retry lost earned opening, death statistics or lifetime identity", state)
			}
			var restored []string
			for _, command := range runtime.Snapshot().Pending[pending:] {
				restored = append(restored, command.Objective)
				commands, err := sunlessCellEffects(command, state)
				if err != nil {
					t.Fatal(err)
				}
				for _, sensor := range commands {
					key, err := sensor.sensorKey(activity.Catalog)
					if err != nil {
						t.Fatal(err)
					}
					if sensor.DeviceTargets != nil {
						sensor.State, err = core.deviceTargetState(key, sensor.DeviceTargets)
						if err != nil {
							t.Fatal(err)
						}
					}
					if _, _, err := core.applyMissionSensorCommand(key, sensor.State, sensor.Restart, uint32(serial)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if !completed {
				if state["phase"] != "runes" || state["wave"] != float64(0) || len(state["runes"].(map[string]any)) != 0 ||
					!slices.Contains(restored, "runes_arm") || slices.Contains(restored, "after_door") {
					t.Fatal("incomplete Asylum retained old rune credit", state, restored)
				}
				return
			}
			if state["phase"] != "travel" || state["asylumComplete"] != true || state["wave"] != before["wave"] ||
				state["runes"].(map[string]any)["rune_left"] != true || state["runes"].(map[string]any)["rune_right"] != true {
				t.Fatal("completed checkpoint replayed earned defense", state)
			}
			if !slices.Equal(restored, []string{"music/stop", "crypts", "runes_complete", "asylum_open", "after_door", "asylum_guards"}) {
				t.Fatal("completed retry omitted travel restoration or restarted defense", restored)
			}
			assertSunlessEarnedTravelProjection(t, state, "crypts", 4, 17)
			want := sunlessCellLifetime(4)
			want.MapBubble = 17
			key := earnedCheckpointSensor(t, activity.Catalog, strikeCommonRegistry, "lifetime", 16)
			if !reflect.DeepEqual(core.MissionAuthority[key], want) {
				t.Fatal("Asylum retry lost earned current-map restriction")
			}
			if core.MissionAuthority[door].(DeviceControllerState).Channels[deviceControllerMotionChannel].Target != 1 {
				t.Fatal("earned exit remained closed after reset and retry projection")
			}
			for index := range 2 {
				// Independent Rune object indices in sunless-bindings.json.
				key := StorySensorKey{sunlessMission, 4, 6 + index}
				if core.MissionAuthority[key].(ObjectInitialState).Enabled {
					t.Fatal("completed rune was armed again")
				}
			}
			for _, group := range sunlessCellEncounters["after_door"].Groups {
				key, err := primarySensorCommand(sunlessAsylum, group.Name, 1, nil).sensorKey(activity.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				quota := core.MissionAuthority[key].(SquadSensorState).DesiredMemberCounts
				if quota == nil || !slices.Equal(*quota, group.Counts) {
					t.Fatal("optional corridor population was not restored", group.Name)
				}
			}
			send("strike.scene.ready", map[string]any{"id": "crypts"})
			send("combat.report", map[string]any{"kind": "death", "solo": true})
			state = runtime.Snapshot().State
			next, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || next.Scene.Index != 24 {
				t.Fatal("actual Crypts admission did not take checkpoint ownership", err)
			}
			send("strike.checkpoint.retry", map[string]any{"scene": "asylum", "epoch": state["sceneEpoch"].(float64) + 1})
			if runtime.Snapshot().State["scene"] != "crypts" || runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("old Asylum retry rewound the owned Crypts encounter")
			}
		})
	}
}

func sunlessTravelNativeDeath(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Events []struct {
			Frame struct {
				Payload string `json:"payload_hex"`
			} `json:"frame"`
		} `json:"events"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Events) == 0 {
		t.Fatal("missing native travel death", err)
	}
	wire, err := hex.DecodeString(fixture.Events[0].Frame.Payload)
	if err != nil || len(wire) <= 21 {
		t.Fatal("invalid native travel death", err)
	}
	incident, err := DecodeStoryIncident(wire[21:])
	if err != nil {
		t.Fatal(err)
	}
	kind, _, _ := classifyMissionCombat(incident)
	if kind != "death" {
		t.Fatalf("native travel report classified as %q", kind)
	}
	return kind
}

// Compare the actual state-derived adapter with its full authored baseline.
// Only MapBubble changes; phase/hash, spawn preference/override and every F32
// row (including the old-scene exit waypoint) remain byte-for-byte equivalent.
func assertSunlessEarnedTravelProjection(t *testing.T, snapshot map[string]any, objective string, phase, currentMap int32) {
	t.Helper()
	commands, err := sunlessCellEffects(game.Command{Type: "objective.activate", Objective: objective}, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := sunlessCellObjective(objective)
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != len(baseline) {
		t.Fatal("earned travel changed objective rows")
	}
	found := false
	for index, command := range commands {
		if life, ok := command.State.(ActivityLifetimeState); ok {
			want := sunlessCellLifetime(phase)
			want.MapBubble = currentMap
			if !reflect.DeepEqual(life, want) {
				t.Fatal("earned travel changed authored fields or selected future restriction map", life, want)
			}
			found = true
		} else if !reflect.DeepEqual(command, baseline[index]) {
			t.Fatal("restriction map change altered authored objective", command, baseline[index])
		}
	}
	_, restricted := sunlessCellRespawnRestrictionPolicy().Evaluate(missionRespawnRestrictionContext{State: snapshot, SceneIndex: currentMap * 8})
	if !found || !restricted {
		t.Fatal("earned Sunless travel lacks current restriction")
	}
}
