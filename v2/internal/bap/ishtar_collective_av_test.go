package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var ishtarDefenseMusicKey = StorySensorKey{0x7e8804eb, 5, 19}

func ishtarAVCampus(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, ishtarCollectiveDefinition(), ishtarCollectiveSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "cliffs"})
	trial.clear("cyclops")
	trial.send("strike.pickup", map[string]any{"name": "core_pickup", "trusted": true,
		"target": ishtarCorePickupToken, "mapBubble": 10, "serial": 1})
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	return trial
}

// Registered script and production effects, with admitted contract inputs.
// These step clocks are deliberately unrelated to either source recording.
func TestIshtarCollectiveAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, ishtarCollectiveDefinition(), ishtarCollectiveSpec())
	var emissions, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "wave": snapshot.State["wave"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, command := range commands {
				if command.Family != 5 {
					continue
				}
				key, err := command.sensorKey("ishtar-collective")
				if err != nil {
					t.Fatal(err)
				}
				state := command.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"controller_name": command.Name, "marker": state.Marker, "arguments": state.Arguments,
					"scene": snapshot.State["scene"], "source": label, "step_index": trial.serial,
					"time_us": trial.serial * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, data map[string]any) { trial.send(kind, data); record(label) }
	clear := func(label string, names ...string) { trial.clear(names...); record(label) }
	record("ready")
	send("cliffs", "strike.scene.ready", map[string]any{"id": "cliffs"})
	send("premature-return", "strike.trigger", map[string]any{"name": "return_ghost"})
	send("approach", "strike.trigger", map[string]any{"name": "mind-core-approach"})
	clear("cyclops", "cyclops")
	send("core", "strike.pickup", map[string]any{"name": "core_pickup", "trusted": true,
		"target": ishtarCorePickupToken, "mapBubble": 10, "serial": 1})
	send("ruins", "strike.scene.ready", map[string]any{"id": "ruins"})
	send("campus", "strike.scene.ready", map[string]any{"id": "campus"})
	clear("site-partial", "sq_fallen01", "sq_fallen02")
	send("premature-analysis", "strike.interaction", map[string]any{"name": "analyze"})
	clear("site-complete", "sq_fallen06")
	send("analysis", "strike.interaction", map[string]any{"name": "analyze"})
	send("duplicate-analysis", "strike.interaction", map[string]any{"name": "analyze"})
	clear("wave-one", "sq_wave1_v1", "sq_wave1_v3")
	clear("wave-two", "sq_wave2_v3", "sq_wave2_v6")
	clear("final-partial", "sq_wave3_v1")
	send("early-return", "strike.trigger", map[string]any{"name": "return_ghost"})
	clear("final-complete", "sq_wave3_v3")
	if trial.runtime.Snapshot().State["phase"] != "return_ghost" {
		t.Fatal("final cohort did not earn the independently captured return volume")
	}
	send("return", "strike.trigger", map[string]any{"name": "return_ghost"})
	send("duplicate-return", "strike.trigger", map[string]any{"name": "return_ghost"})
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("registered ordinary flow did not reach Results")
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver",
		"presentation_emissions": emissions, "steps": steps,
		"limits": []string{"Production script/effects; admitted events are not native gameplay", "Synthetic clocks are not registered to video", "Playback and original callback remain separate"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

func newIshtarAVServing(t *testing.T) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	return newIshtarAVServingAtSite(t, true)
}

func newIshtarAVServingAtSite(t *testing.T, cleared bool) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	earned := ishtarAVCampus(t)
	if cleared {
		earned.clear("sq_fallen01", "sq_fallen02", "sq_fallen06")
	}
	return newIshtarAVServingAt(t, earned.runtime.Snapshot().State)
}

func newIshtarAVServingAt(t *testing.T, cutoff map[string]any) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	return newIshtarAVServingWithScenes(t, cutoff, map[int]int32{1: 168})
}

func newIshtarAVServingWithScenes(t *testing.T, cutoff map[string]any, scenes map[int]int32) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "ishtar-collective", Selection: ishtarCollectiveSelection,
		Scenes: scenes, CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Owned registered progression where supplied; no active music or VO authority injected"},
	})
	wire := trial.sessions[1].restorationWire()
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	wire.restoreSensorClock(clock)
	serial := 100
	send := func(kind string, values map[string]any) {
		t.Helper()
		serial++
		data := map[string]any{}
		for key, value := range values {
			data[key] = value
		}
		state := trial.activity.game.Snapshot().State
		for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			if _, present := data[key]; !present {
				data[key] = state[field]
			}
		}
		data["sequence"] = serial
		trial.Dispatch(t, game.Event{ID: fmt.Sprintf("ishtar-av/%d", serial), Type: kind, Data: data})
	}
	return trial, send
}

func TestIshtarCollectiveAVArrivalApproachAndEarnedTravelReachSelectedWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServingWithScenes(t, nil, map[int]int32{1: 80, 2: 80})
		keys := []StorySensorKey{{0x7e8804eb, 5, 0}, {0x7e8804eb, 5, 1}, {0x7e8804eb, 5, 7}, {0x7e8804eb, 5, 8}}
		active := func(mark int, key StorySensorKey) {
			t.Helper()
			for _, row := range trial.Observations()[mark:] {
				if row.Key == key && row.State.Marker == 0 && row.State.StartTick >= 0 {
					return
				}
			}
			t.Fatal("actual selected writer omitted the owned arrival/travel cue", key)
		}
		mark := trial.Mark()
		send("strike.trigger", map[string]any{"name": "mind-core-approach"})
		trial.AssertNone(t, mark, keys...)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "cliffs"})
		active(mark, keys[0])
		mark = trial.Mark()
		send("strike.scene.ready", map[string]any{"id": "cliffs"})
		trial.AssertNone(t, mark, keys[0])

		// Reuse the captured native incident shape with the independently
		// installed Ishtar key. This is a decoder-boundary policy test, not
		// a claim that the borrowed packet was captured in this mission.
		_, body, _ := loadAuthoredTriggerReportFixture(t)
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		trigger, err := DecodeTriggerIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		trigger.Sensor = SensorReference{0x7e8804eb, 29, 21}
		scenes, err := ishtarCollectiveSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		binding := scenes[80].bindings[StorySensorKey{0x7e8804eb, 29, 21}]
		if binding.ID != "mind-core-approach" || binding.sourceRole() != 1 || binding.ReportRole != 2 {
			t.Fatal("approach lost its source/controller/reporter ownership", binding)
		}
		report := func(value TriggerIncident) {
			t.Helper()
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			if err := trial.activity.authoredStrikeWorldTriggerInput(trial.ctx, trial.sessions[2], scenes[80], binding, value, trial.activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
		}
		wrong := trigger
		wrong.Sensor.Index++
		report(wrong)
		trial.AssertNone(t, mark, keys[1])
		disabled := storySensorCommand{Role: 1, Registry: 0x7e8804eb, Name: "pt_vn02_010_s022",
			Family: 29, State: TriggerInitialState{Enabled: false}}
		if err := trial.activity.projectStoryCommands(trial.ctx, "disabled-approach-control", []storySensorCommand{disabled}); err != nil {
			t.Fatal(err)
		}
		report(trigger)
		trial.AssertNone(t, mark, keys[1])
		send("strike.observation.restarted", nil)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "cliffs"})
		report(trigger)
		active(mark, keys[1])
		mark = trial.Mark()
		report(trigger)
		trial.AssertNone(t, mark, keys[0], keys[1])
		send("strike.squad", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
		send("strike.pickup", map[string]any{"name": "core_pickup", "trusted": true,
			"target": ishtarCorePickupToken, "mapBubble": 10, "serial": 1})
		enter := func(name string, current int32) {
			t.Helper()
			session := trial.sessions[1]
			wire := session.restorationWire()
			wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
			session.selectedCore.PhaseScenes.observeCurrent(*wire.current)
			if _, err := session.selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
				t.Fatal(err)
			}
			clock := wire.sensorClock()
			admitStrikePresentationSceneForTest(t, session)
			wire.restoreSensorClock(clock)
			send("strike.scene.ready", map[string]any{"id": name})
		}
		mark = trial.Mark()
		enter("ruins", 224)
		active(mark, keys[2])
		mark = trial.Mark()
		enter("campus", 168)
		active(mark, keys[3])
		mark = trial.Mark()
		send("strike.observation.restarted", nil)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "campus"})
		trial.AssertNone(t, mark, keys...)
	})
}

func TestIshtarCollectiveAVLegacyTravelStaysSilent(t *testing.T) {
	for _, current := range []int32{80, 224, 168} {
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := ishtarAVCampus(t)
				cutoff := earned.runtime.Snapshot().State
				cutoff["scene"] = ""
				cutoff["phase"] = "campus"
				cutoff["presentationArrivalPending"] = false
				cutoff["presentationTravelPending"] = false
				cutoff["presentationCues"] = map[string]any{}
				trial, send := newIshtarAVServingWithScenes(t, cutoff, map[int]int32{1: current})
				mark := trial.Mark()
				send("strike.observation.restarted", nil)
				send("activity.ready", nil)
				name := map[int32]string{80: "cliffs", 224: "ruins", 168: "campus"}[current]
				send("strike.scene.ready", map[string]any{"id": name})
				trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 0}, StorySensorKey{0x7e8804eb, 5, 7}, StorySensorKey{0x7e8804eb, 5, 8})
			})
		})
	}
}

func TestIshtarCollectiveAVTravelCannotBorrowAnUnrecoveredCore(t *testing.T) {
	for _, current := range []int32{224, 168} {
		t.Run(fmt.Sprint(current), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := newEarnedCheckpointTrial(t, ishtarCollectiveDefinition(), ishtarCollectiveSpec())
				cutoff := earned.runtime.Snapshot().State
				// A stale presentation flag alone is not earned gameplay.
				cutoff["presentationTravelPending"] = true
				trial, send := newIshtarAVServingWithScenes(t, cutoff, map[int]int32{1: current})
				mark := trial.Mark()
				name := map[int32]string{224: "ruins", 168: "campus"}[current]
				send("strike.scene.ready", map[string]any{"id": name})
				trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 7}, StorySensorKey{0x7e8804eb, 5, 8})
				if trial.activity.game.Snapshot().State["phase"] != "cyclops" {
					t.Fatal("presentation travel changed the unchanged core gate")
				}
			})
		})
	}
}

func TestIshtarCollectiveAVApproachUsesInstalledVolumeAndSeparateReporter(t *testing.T) {
	var fixture struct {
		Approach struct {
			Controller struct {
				Key, Name      string
				Variant, Index int
				ConfigTag      string   `json:"config_tag"`
				Sources        []string `json:"source_resources"`
			} `json:"controller"`
			SHA256 string `json:"config_sha256"`
		} `json:"approach_trigger"`
	}
	blob, err := os.ReadFile("testdata/ishtar-collective-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	c := fixture.Approach.Controller
	if c.Key != "7e8804eb" || c.Variant != 29 || c.Index != 21 || c.Name != "pt_vn02_010_s022" ||
		c.ConfigTag != "80fe1260" || len(fixture.Approach.SHA256) != 64 || !reflect.DeepEqual(c.Sources, []string{"7e8804eb:58:31"}) {
		t.Fatal("approach borrowed a different volume or source configuration", fixture.Approach)
	}
	scenes, err := ishtarCollectiveSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[80].bindings[StorySensorKey{0x7e8804eb, 29, 21}]
	if binding.Name != c.Name || binding.sourceRole() != 1 || binding.ReportRole != 2 || scenes[224].ID != "ruins" {
		t.Fatal("source approach/travel ownership changed", binding)
	}
}

func TestIshtarCollectiveAVLegacyWaveRestoreCannotInventSpeech(t *testing.T) {
	for _, wave := range []int{2, 3} {
		t.Run(fmt.Sprint(wave), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := ishtarAVCampus(t)
				earned.clear("sq_fallen01", "sq_fallen02", "sq_fallen06")
				earned.send("strike.interaction", map[string]any{"name": "analyze"})
				earned.clear("sq_wave1_v1", "sq_wave1_v3")
				if wave == 3 {
					earned.clear("sq_wave2_v3", "sq_wave2_v6")
				}
				cutoff := earned.runtime.Snapshot().State
				cues := cutoff["presentationCues"].(map[string]any)
				delete(cues, "presentation/seq_vn02_020_s060")
				delete(cues, "presentation/seq_vn02_020_s065")
				delete(cutoff, "musicMode")
				trial, send := newIshtarAVServingAt(t, cutoff)
				mark := trial.Mark()
				send("strike.observation.restarted", nil)
				send("activity.ready", nil)
				send("strike.scene.ready", map[string]any{"id": "campus"})
				ishtarAVMusic(t, trial, 0, nil)
				trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 13}, StorySensorKey{0x7e8804eb, 5, 14})
			})
		})
	}
}

func TestIshtarCollectiveAVSiteVoiceUsesCompleteOwnedCohort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServingAtSite(t, false)
		key := StorySensorKey{0x7e8804eb, 5, 10}
		mark := trial.Mark()
		clear := func(name string, extra map[string]any) {
			data := map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
				"quota": []int{1}, "consumedByTemplate": []int{1}}
			for key, value := range extra {
				data[key] = value
			}
			send("strike.squad", data)
		}
		clear("sq_fallen01", nil)
		clear("sq_fallen02", nil)
		clear("sq_fallen06", map[string]any{"epoch": -1})
		clear("sq_fallen06", map[string]any{"quota": []int{2}})
		trial.AssertNone(t, mark, key)
		clear("sq_fallen06", nil)
		found := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == key && row.State.Marker == 0 && row.State.StartTick >= 0 {
				found = true
			}
		}
		if !found {
			t.Fatal("selected writer omitted the earned site-clear voice")
		}
		ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		mark = trial.Mark()
		clear("sq_fallen06", nil)
		send("strike.observation.restarted", nil)
		trial.AssertNone(t, mark, key)
	})
}

func ishtarAVMusic(t *testing.T, trial *retailPresentationTrial, marker uint8, previous *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	var actual *SequenceSensorState
	for _, row := range trial.Observations()[mark:] {
		if row.Key == ishtarDefenseMusicKey {
			state := row.State
			actual = &state
		}
	}
	if actual == nil || actual.Marker != marker || marker == SequenceStoppedMarker && actual.StartTick != -1 {
		t.Fatal("actual selected writer omitted music authority", marker, actual)
	}
	if marker == 0 && (actual.StartTick < 0 || !reflect.DeepEqual(actual.Arguments, []uint32{12})) {
		t.Fatal("defense did not publish exact source-supported allowed set", actual)
	}
	if previous != nil && !equalRetailPresentationState(*previous, *actual, true) {
		t.Fatal("refresh/replacement changed retained music age or arguments", previous, actual)
	}
	return *actual
}

func TestIshtarCollectiveAVSelectedWriterRequiresEarnedDefenseAndFinalQuota(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		for _, changes := range []map[string]any{{"epoch": -1}, {"scene": "cliffs"}, {"observationEpoch": 99}, {"name": "return_ghost"}} {
			data := map[string]any{"name": "analyze"}
			for key, value := range changes {
				data[key] = value
			}
			send("strike.interaction", data)
			ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		}
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		send("strike.interaction", map[string]any{"name": "analyze"})
		ishtarAVMusic(t, trial, 0, &started)
		clear := func(name string, extra map[string]any) {
			data := map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
				"quota": []int{1}, "consumedByTemplate": []int{1}}
			for key, value := range extra {
				data[key] = value
			}
			send("strike.squad", data)
		}
		voice := map[int]int{}
		for _, name := range []string{"sq_wave1_v1", "sq_wave1_v3", "sq_wave2_v3", "sq_wave2_v6", "sq_wave3_v1"} {
			clear(name, nil)
			ishtarAVMusic(t, trial, 0, &started)
		}
		for _, changes := range []map[string]any{{"epoch": -1}, {"generation": 3}, {"quota": []int{2}}, {"scene": "cliffs"}} {
			clear("sq_wave3_v3", changes)
			ishtarAVMusic(t, trial, 0, &started)
		}
		send("strike.trigger", map[string]any{"name": "return_ghost"})
		ishtarAVMusic(t, trial, 0, &started)
		clear("sq_wave3_v3", nil)
		stopped := ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		if !reflect.DeepEqual(stopped.Arguments, []uint32{12}) || trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("release lost selection or skipped the return-Ghost gate", stopped)
		}
		for _, row := range trial.Observations() {
			if row.Key.Key == 0x7e8804eb && row.State.Marker == 0 && (row.Key.Index == 11 || row.Key.Index == 13 || row.Key.Index == 14) {
				voice[row.Key.Index]++
			}
		}
		for _, index := range []int{11, 13, 14} {
			if voice[index] == 0 {
				t.Fatal("actual writer omitted earned analysis/wave voice", index)
			}
		}
		send("strike.observation.restarted", nil)
		ishtarAVMusic(t, trial, SequenceStoppedMarker, &stopped)
	})
}

func TestIshtarCollectiveAVRestoreRetainsMusicWithoutReplayingVoice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		mark := trial.Mark()
		send("strike.observation.restarted", nil)
		ishtarAVMusic(t, trial, 0, &started)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "campus"})
		ishtarAVMusic(t, trial, 0, &started)
		trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 11}, StorySensorKey{0x7e8804eb, 5, 13}, StorySensorKey{0x7e8804eb, 5, 14})
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", ishtarCollectiveSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(168, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		state, err := decodeRetailPresentationSequence(records[ishtarDefenseMusicKey])
		if err != nil || !equalRetailPresentationState(started, state, true) {
			t.Fatal("primary replacement lost retained music", state, err)
		}
	})
}

func TestIshtarCollectiveAVWipeAndColdConstructorKeepDistinctOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		send("combat.report", map[string]any{"kind": "death", "serial": 1, "checkpointWipe": false, "solo": true})
		ishtarAVMusic(t, trial, 0, &started)
		mark := trial.Mark()
		send("combat.report", map[string]any{"kind": "death", "serial": 2, "checkpointWipe": true})
		ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		state := trial.activity.game.Snapshot().State
		send("strike.checkpoint.retry", map[string]any{"scene": "campus", "epoch": state["sceneEpoch"].(float64) + 1})
		ishtarAVMusic(t, trial, 0, nil)
		trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 11})
	})
	for _, current := range []int32{80, 168} {
		scene, err := destinationPackageScene("ishtar-collective", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "ishtar-collective", Selection: ishtarCollectiveSelection, Role: SelectedAccountPrimaryStream}
		if err := ishtarCollectiveDefinition().Mission.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		state, ok := core.MissionAuthority[ishtarDefenseMusicKey].(SequenceSensorState)
		if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("cold constructor manufactured historical defense/ending", current, state)
		}
	}
}

func TestIshtarCollectiveAVMusicArgumentsUseOwnSourceBank(t *testing.T) {
	var source struct {
		Activity    string `json:"activity"`
		Ordinary    int    `json:"ordinary_node"`
		Controllers []struct {
			Key, Name string
			Sequence  string `json:"sequence_resource"`
		}
		Music struct {
			Controller, Descriptor, Bank string
			BankSHA256                   string `json:"bank_sha256"`
			Primary, Secondary           string
			AllowedBits                  []uint32 `json:"allowed_bits"`
		} `json:"music"`
	}
	blob, err := os.ReadFile("testdata/ishtar-collective-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &source); err != nil || source.Activity != "ishtar-collective" || source.Ordinary != 184 {
		t.Fatal("missing independent ordinary source fixture", err)
	}
	if source.Music.Controller != "7e8804eb:5:19" || source.Music.Descriptor != "80fe13f9" || source.Music.Bank != "81656ce1" ||
		source.Music.BankSHA256 != "6c2d71531f46a6488a4124406e2b87e11e647ee2e1992eb423f3bbd1e2abc602" ||
		source.Music.Primary != "74390912" || source.Music.Secondary != "6b2fdeca" || !reflect.DeepEqual(source.Music.AllowedBits, []uint32{1, 2, 4, 8, 16}) {
		t.Fatal("music borrowed another bank's shared Switch mapping", source.Music)
	}
	for _, kind := range []string{"defense", "stop"} {
		commands, err := ishtarCollectiveEffects(game.Command{Type: "encounter.activate", Objective: "music/" + kind}, nil)
		if err != nil || len(commands) != 1 {
			t.Fatal(kind, err)
		}
		key, err := commands[0].sensorKey("ishtar-collective")
		if err != nil || key != ishtarDefenseMusicKey || commands[0].Restart {
			t.Fatal("music changed source owner or forced a restart", commands[0], err)
		}
	}
}
