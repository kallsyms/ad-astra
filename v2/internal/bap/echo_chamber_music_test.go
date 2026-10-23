package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var echoMusicKey = StorySensorKey{0xde6a20d5, 11, 11}

func TestEchoMusicChoicesMatchIndependentBankLayers(t *testing.T) {
	raw, err := os.ReadFile("testdata/strike-audio/echo-chamber-music.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controller struct {
			Key     string `json:"controller"`
			Choices []struct {
				Mask  uint32 `json:"allowed_mask_bit"`
				Paths []struct {
					Media []struct{ Reference string }
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &source); err != nil || source.Controller.Key != "de6a20d5:11:11" {
		t.Fatal("independent raw-bank music source is incomplete", err)
	}
	for _, test := range []struct {
		name     string
		media    []string
		snapshot map[string]any
	}{
		{"finite-intro", []string{"81421809.wav"}, map[string]any{"scene": "waking_ruins", "musicIntroStarted": true}},
		{"north-low-layer", []string{"25224602.wav"}, map[string]any{"scene": "steps", "northernGate": true}},
		{"boss-two-layers", []string{"25224602.wav", "67120015.wav"}, map[string]any{"scene": "tracker", "phase": "boss", "bossAdmitted": true}},
		{"finite-ending", []string{"17361571.wav", "25224602.wav", "526304.wav", "67120015.wav"}, map[string]any{"scene": "tracker", "completed": true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var matching []uint32
			for _, choice := range source.Controller.Choices {
				set := map[string]bool{}
				for _, path := range choice.Paths {
					for _, media := range path.Media {
						set[media.Reference] = true
					}
				}
				var names []string
				for name := range set {
					names = append(names, name)
				}
				slices.Sort(names)
				if slices.Equal(names, test.media) {
					matching = append(matching, choice.Mask)
				}
			}
			if len(matching) != 1 {
				t.Fatal("chosen musical content does not identify one authored row", matching)
			}
			commands, err := echoChamberMusicCommands(test.snapshot)
			if err != nil || len(commands) != 1 {
				t.Fatal(commands, err)
			}
			if actual := commands[0].State.(MusicSensorState).Arguments; !slices.Equal(actual, matching) {
				t.Fatal("policy selected a different source branch/layer", actual, matching)
			}
		})
	}
}

// Reuse the transport fixture only. These are synthetic admitted contracts,
// including native-authorized deposits, not a retail packet/physics replay.
type echoMusicTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newEchoMusicTrial(t *testing.T) *echoMusicTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "echo-chamber", Selection: installedStrikeActivities[294].Selection,
		Scenes: map[int]int32{1: 224},
	})
	clock := trial.sessions[1].restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	trial.sessions[1].restorationWire().restoreSensorClock(clock)
	result := &echoMusicTrial{t: t, trial: trial}
	result.expect(0)
	result.send("activity.ready", nil)
	result.expect(0)
	result.scene("waking_ruins", 224)
	return result
}

func (trial *echoMusicTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[field]
		}
	}
	if _, supplied := data["sequence"]; !supplied {
		data["sequence"] = trial.serial
	}
	activity := trial.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("echo-music/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		// Reward transactions have separate tests. Every objective/encounter
		// below uses the actual registered adapter and selected writer.
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Mission.Project(trial.trial.ctx, activity, command, snapshot)
	}); err != nil {
		trial.t.Fatal("registered music projection", err)
	}
}

func (trial *echoMusicTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	session.mu.Lock()
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		session.mu.Unlock()
		trial.t.Fatal(err)
	}
	session.mu.Unlock()
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": name})
}

func (trial *echoMusicTrial) expect(mask uint32) {
	trial.t.Helper()
	mark := trial.trial.MusicMark()
	trial.trial.Refresh(trial.t, 1)
	actual := trial.trial.sessions[1].selectedCore.MissionAuthority[echoMusicKey]
	if !reflect.DeepEqual(actual, MusicSensorState{Arguments: []uint32{mask}}) {
		trial.t.Fatal("actual music authority differs from the earned phase", mask, actual)
	}
	for _, row := range trial.trial.MusicObservations()[mark:] {
		if row.Key == echoMusicKey && reflect.DeepEqual(row.State.Arguments, []uint32{mask}) {
			return
		}
	}
	trial.t.Fatal("forced actual selected refresh omitted the complete music vector", mask)
}

func (trial *echoMusicTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *echoMusicTrial) deposit(name string) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "authorityInteractionRevision": 3, "authorityInteractionActive": false,
		"interactionRevision": 3, "interactionActive": true, "atUnixMilli": 1700000000000})
}

func (trial *echoMusicTrial) north() {
	trial.t.Helper()
	trial.scene("campus", 168)
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	for gate := range 3 {
		trial.deposit(fmt.Sprintf("southern_deposit_%d", gate))
	}
	trial.scene("steps", 104)
}

func (trial *echoMusicTrial) boss() {
	trial.t.Helper()
	trial.north()
	trial.deposit("north_deposit")
	trial.scene("tracker", 200)
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	trial.deposit("initial_deposit")
}

func TestEchoMusicRequiresEarnedDoorAndDepositThenKeepsNativeEnding(t *testing.T) {
	trial := newEchoMusicTrial(t)
	trial.expect(1)
	trial.deposit("north_deposit")
	trial.expect(1)
	trial.scene("campus", 168)
	trial.deposit("southern_deposit_0")
	trial.clear("sq_charge_guard[0]")
	trial.expect(1)
	trial.clear("sq_charge_guard[1]")
	trial.deposit("southern_deposit_0")
	trial.deposit("southern_deposit_1")
	trial.scene("steps", 104)
	trial.deposit("north_deposit")
	trial.expect(1)
	trial.scene("campus", 168)
	trial.deposit("southern_deposit_2")
	trial.scene("steps", 104)
	trial.send("strike.object", map[string]any{"name": "north_deposit", "epoch": -1,
		"generation": 4, "authorityGeneration": 4, "hasLiveEntity": true,
		"authorityInteractionRevision": 3, "interactionRevision": 3, "interactionActive": true})
	trial.expect(1)
	mark := trial.trial.MusicMark()
	trial.deposit("north_deposit")
	trial.expect(2)
	trial.scene("tracker", 200)
	trial.deposit("initial_deposit")
	trial.clear("sq_initial_harpies[0]")
	trial.expect(2)
	trial.send("strike.squad", map[string]any{"name": "sq_initial_harpies[1]", "generation": 3,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.expect(2)
	trial.clear("sq_initial_harpies[1]")
	trial.expect(2)
	trial.send("strike.object", map[string]any{"name": "initial_deposit", "observationEpoch": -1,
		"generation": 4, "authorityGeneration": 4, "hasLiveEntity": true,
		"authorityInteractionRevision": 3, "interactionRevision": 3, "interactionActive": true})
	trial.expect(2)
	trial.deposit("initial_deposit")
	trial.expect(4)
	trial.deposit("initial_deposit")
	trial.deposit("boss_deposit_0")
	trial.expect(4)
	trial.send("strike.actor", map[string]any{"name": "restorative_mind", "generation": 4,
		"authorityGeneration": 4, "bodyVitality": 1, "retired": false, "requiresDeathWitness": true})
	trial.expect(4)
	trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 4,
		"requiresDeathWitness": true, "killed": true})
	trial.expect(4)
	trial.send("strike.actor", map[string]any{"name": "restorative_mind", "generation": 4,
		"authorityGeneration": 4, "bodyVitality": 0, "retired": false, "requiresDeathWitness": true})
	trial.expect(32)
	trial.send("strike.actor.killed", map[string]any{"name": "restorative_mind", "authorityGeneration": 4, "killed": true})
	trial.send("mission.countdown.elapsed", nil)
	trial.expect(32)
	if state := trial.trial.activity.game.Snapshot().State; state["completed"] != true || state["phase"] != "postgame" {
		t.Fatal("music changed the actual terminal/Results path", state)
	}
	for _, row := range trial.trial.MusicObservations()[mark:] {
		if row.Key == echoMusicKey && reflect.DeepEqual(row.State.Arguments, []uint32{0}) {
			t.Fatal("same-descriptor north/boss/ending transition inserted an unnecessary handle release", row)
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps", "epoch": -1})
	trial.send("strike.scene.ready", map[string]any{"id": "foreign-scene"})
	trial.expect(32)
	trial.scene("steps", 104)
	trial.expect(0)
	var emissions []map[string]any
	for _, row := range trial.trial.MusicObservations() {
		if row.Key == echoMusicKey && !row.Refresh {
			emissions = append(emissions, map[string]any{"controller_key": "de6a20d5:11:11", "arguments": row.State.Arguments,
				"source": "actual_selected_writer", "header_sequence": row.Header})
		}
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"limits": []string{"Actual registered script/adapter/writer with synthetic admitted contracts; no audio-engine or video-clock acceptance.",
			"F11 carries no sequence marker or playback clock; current evaluator retains these vectors without grading native selection."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ECHO_MUSIC_WRITER_JSON %s", data)
}

// Retained targetless journals keep their historical stop/restore behavior.
// Classified current targets are covered by the separate second-pass tests.
func TestEchoMusicReopenWipeCancellationAndReplacementRetainEarnedChoice(t *testing.T) {
	for _, boss := range []bool{false, true} {
		t.Run(fmt.Sprintf("boss=%t", boss), func(t *testing.T) {
			trial := newEchoMusicTrial(t)
			mask, index := uint32(2), int32(104)
			if boss {
				trial.boss()
				mask, index = 4, 200
			} else {
				trial.north()
				trial.deposit("north_deposit")
			}
			trial.expect(mask)
			trial.scene("campus", 168)
			trial.expect(0)
			trial.send("strike.scene.ready", map[string]any{"id": "tracker", "epoch": -1})
			trial.expect(0)
			returnScene := "steps"
			if boss {
				returnScene = "tracker"
			}
			trial.scene(returnScene, index)
			trial.expect(mask)
			snapshot := trial.trial.activity.game.Snapshot()
			definition := game.EchoChamberDefinition()
			definition.ActivityHash = trial.trial.activity.selection.ActivityHash
			reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			trial.trial.activity.game = reopened
			trial.send("strike.observation.restarted", nil)
			trial.expect(mask)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			trial.expect(0)
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "scene": "campus"})
			trial.expect(0)
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			trial.expect(mask)
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			trial.expect(mask)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			trial.expect(0)
			trial.send("player.respawned", map[string]any{"epoch": -1})
			trial.expect(0)
			trial.send("player.respawned", nil)
			trial.expect(mask)
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			trial.expect(0)
			state := trial.trial.activity.game.Snapshot().State
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
			trial.expect(2)
			if boss {
				trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
				trial.expect(2)
				trial.deposit("initial_deposit")
				trial.expect(4)
			}
			old := trial.trial.sessions[1]
			old.closed.Store(true)
			replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", installedStrikeActivities[294].Selection, 5678)
			core := replacement.selectedCore
			defer core.Publication.stop()
			if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != index {
				t.Fatal("test did not use supported new-primary restoration", core.ResumedScene)
			}
			body, err := core.buildDestinationSensorSnapshot(index, true, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			retained, err := readMusicSensorRecord(records[echoMusicKey])
			if err != nil || !reflect.DeepEqual(retained.Arguments, []uint32{mask}) {
				t.Fatal("replacement constructor lost the complete earned vector", mask, retained, err)
			}
		})
	}
}

func TestEchoMusicIntroDoesNotRestartAfterOwnedWipe(t *testing.T) {
	trial := newEchoMusicTrial(t)
	trial.scene("campus", 168)
	trial.expect(1)
	trial.send("activity.ready", nil)
	trial.scene("campus", 168)
	snapshot := trial.trial.activity.game.Snapshot()
	definition := game.EchoChamberDefinition()
	definition.ActivityHash = trial.trial.activity.selection.ActivityHash
	reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.trial.activity.game = reopened
	trial.send("strike.observation.restarted", nil)
	trial.expect(1)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	trial.expect(0)
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	trial.scene("waking_ruins", 224)
	trial.scene("campus", 168)
	trial.expect(0)
	for _, snapshot := range []map[string]any{nil, {"scene": "foreign-scene"}} {
		if commands, err := echoChamberMusicCommands(snapshot); err != nil || len(commands) != 0 {
			t.Fatal("unqualified scene was interpreted as a music stop", commands, err)
		}
	}
}
