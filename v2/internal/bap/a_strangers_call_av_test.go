package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The immutable intake and candidate consume the same admitted contract events.
// Their synthetic step clock has no registration to either retail recording.
func TestAStrangersCallAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, aStrangersCallDefinitionFor(181, 10), aStrangersCallSpec())
	var emissions, populations, movies, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "wave": snapshot.State["wave"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type == "cinematic.activate" {
				movies = append(movies, map[string]any{"source": label, "movie": command.Objective, "step_index": trial.serial})
			}
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, command := range commands {
				if command.Family == 1 {
					state := command.State.(SquadSensorState)
					populations = append(populations, map[string]any{"name": command.Name, "source": label, "step_index": trial.serial,
						"counts": state.DesiredMemberCounts, "generation": state.Generation})
				}
				if command.Family != 5 {
					continue
				}
				key, err := command.sensorKey("a-strangers-call")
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
	send("coast", "strike.scene.ready", map[string]any{"id": "coast"})
	send("premature-conflux", "strike.interaction", map[string]any{"name": "conflux"})
	send("first-console", "strike.interaction", map[string]any{"name": "sensor_1"})
	send("sensor-approach", "strike.trigger", map[string]any{"name": "sensor-approach"})
	send("second-console", "strike.interaction", map[string]any{"name": "sensor_2"})
	send("music-approach", "strike.trigger", map[string]any{"name": "music-approach"})
	send("academy", "strike.scene.ready", map[string]any{"id": "academy"})
	send("academy-tunnel", "strike.trigger", map[string]any{"name": "academy-tunnel"})
	// Kept in both inputs to let the historical intake reach its misplaced gate.
	// The candidate must not demand or require either group before the scan.
	clear("historical-entry-reports", "sq_center01", "sq_mid_goblins")
	send("conflux", "strike.interaction", map[string]any{"name": "conflux"})
	send("duplicate-conflux", "strike.interaction", map[string]any{"name": "conflux"})
	clear("wave-one", "sq_def_center01")
	clear("wave-two-partial", "sq_def_center02")
	clear("wave-two-complete", "sq_mid_snipers")
	clear("final-wave", "sq_def_anchor01")
	if trial.runtime.Snapshot().State["phase"] != "outro" || trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("final quota bypassed native movie retirement")
	}
	send("outro-retired", "stranger.outro.retired", nil)
	send("duplicate-retirement", "stranger.outro.retired", nil)
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("registered ordinary flow did not reach Results")
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"population_demands": populations, "movie_requests": movies, "steps": steps,
		"limits": []string{"Production registered script/effects; admitted events are not native gameplay", "Synthetic clocks are not registered to video", "Movie retirement, rewards and audible acceptance remain distinct"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

var strangerAVMusic = StorySensorKey{strangerNarrative, 5, 1}

func strangerAVEarnedConflux(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, aStrangersCallDefinitionFor(181, 10), aStrangersCallSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "coast"})
	trial.send("strike.interaction", map[string]any{"name": "sensor_1"})
	trial.send("strike.interaction", map[string]any{"name": "sensor_2"})
	trial.send("strike.scene.ready", map[string]any{"id": "academy"})
	if trial.runtime.Snapshot().State["phase"] != "conflux" {
		t.Fatal("zero actor/quota reports did not admit the earned first scan")
	}
	return trial
}

func newStrangerAVServing(t *testing.T, cutoff map[string]any, scenes map[int]int32) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "a-strangers-call", Selection: DirectorSelection{0xcaa57e48, directorActivityTypeStory},
		Scenes: scenes, CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned progression where supplied; no playing sequence authority injected"},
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
			if _, exists := data[key]; !exists {
				data[key] = state[field]
			}
		}
		data["sequence"] = serial
		trial.Dispatch(t, game.Event{ID: fmt.Sprintf("stranger-av/%d", serial), Type: kind, Data: data})
	}
	return trial, send
}

func strangerAVWriterState(t *testing.T, trial *retailPresentationTrial, key StorySensorKey) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == key {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted authority", key)
	return SequenceSensorState{}
}

func strangerAVActive(t *testing.T, trial *retailPresentationTrial, mark int, key StorySensorKey) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if row.Key == key && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("selected writer omitted earned presentation", key)
}

func strangerAVClear(send func(string, map[string]any), name string, changes map[string]any) {
	data := map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}}
	for key, value := range changes {
		data[key] = value
	}
	send("strike.squad", data)
}

func TestAStrangersCallAVEmptyAcademyAdmitsScanAndWriterRequiresEarnedWaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := strangerAVEarnedConflux(t)
		trial, send := newStrangerAVServing(t, earned.runtime.Snapshot().State, map[int]int32{1: 64})
		for key := range trial.sessions[1].selectedCore.MissionAuthority {
			if key.Key == strangerAcademy && key.Variant == 1 {
				t.Fatal("pre-scan room admitted a combat cohort", key)
			}
		}
		if state := strangerAVWriterState(t, trial, strangerAVMusic); state.Marker != SequenceStoppedMarker {
			t.Fatal("cold cutoff invented combat music", state)
		}
		for _, changes := range []map[string]any{{"epoch": -1}, {"observationEpoch": -1}, {"scene": "coast"}} {
			changes["name"] = "conflux"
			send("strike.interaction", changes)
			if trial.activity.game.Snapshot().State["phase"] != "conflux" {
				t.Fatal("unearned scan started Vex", changes)
			}
		}
		mark := trial.Mark()
		send("strike.interaction", map[string]any{"name": "conflux"})
		strangerAVActive(t, trial, mark, StorySensorKey{strangerNarrative, 5, 18})
		started := strangerAVWriterState(t, trial, strangerAVMusic)
		if started.Marker != 0 || started.StartTick < 0 || !reflect.DeepEqual(started.Arguments, []uint32{4}) {
			t.Fatal("earned scan did not start source combat branch", started)
		}
		mark = trial.Mark()
		send("strike.interaction", map[string]any{"name": "conflux"})
		trial.AssertNone(t, mark, StorySensorKey{strangerNarrative, 5, 18})
		strangerAVClear(send, "sq_def_center01", nil)
		strangerAVClear(send, "sq_def_center02", nil)
		for _, change := range []map[string]any{{"epoch": -1}, {"generation": 3}, {"quota": []int{2}}} {
			strangerAVClear(send, "sq_mid_snipers", change)
			if trial.activity.game.Snapshot().State["wave"] != float64(2) {
				t.Fatal("partial/stale cohort selected final music", change)
			}
		}
		strangerAVClear(send, "sq_mid_snipers", nil)
		final := strangerAVWriterState(t, trial, strangerAVMusic)
		if final.Marker != 0 || final.StartTick != started.StartTick || !reflect.DeepEqual(final.Arguments, []uint32{8}) {
			t.Fatal("earned final wave lost music age or selected another branch", started, final)
		}
		strangerAVClear(send, "sq_def_anchor01", map[string]any{"quota": []int{2}})
		if trial.activity.game.Snapshot().State["phase"] != "defense" {
			t.Fatal("incomplete final quota requested the movie")
		}
		// The actual movie projector requests its own native scene admission.
		// Permit only that expected pending boundary after the release writes;
		// no invented movie Ready/Started or retirement is injected here.
		mark = trial.Mark()
		state := trial.activity.game.Snapshot().State
		if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "stranger-av/final-native-boundary", Type: "strike.squad", Data: map[string]any{
			"name": "sq_def_anchor01", "scene": "academy", "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
			"sequence": 999, "generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1},
		}}); err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.drain(trial.ctx); err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
		var stopped SequenceSensorState
		for _, row := range trial.Observations()[mark:] {
			if row.Key == strangerAVMusic {
				stopped = row.State
			}
		}
		if stopped.Marker != SequenceStoppedMarker || stopped.StartTick != -1 || !reflect.DeepEqual(stopped.Arguments, []uint32{8}) || trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("release skipped native tail or movie-retirement boundary", stopped)
		}
	})
}

func TestAStrangersCallAVPendingCancellationRetainsAgeCommittedRetryRestarts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := strangerAVEarnedConflux(t)
		trial, send := newStrangerAVServing(t, earned.runtime.Snapshot().State, map[int]int32{1: 64})
		send("strike.interaction", map[string]any{"name": "conflux"})
		// The observed first-wave checkpoint now requires a new conflux scan.
		// Retain this test's later-wave restart/age invariant after an earned clear.
		strangerAVClear(send, "sq_def_center01", nil)
		started := strangerAVWriterState(t, trial, strangerAVMusic)
		mark := trial.Mark()
		send("combat.report", map[string]any{"kind": "death", "serial": 1, "solo": true, "checkpointWipe": false})
		send("combat.report", map[string]any{"kind": "death", "serial": 2, "checkpointWipe": true})
		pending := strangerAVWriterState(t, trial, strangerAVMusic)
		if !equalRetailPresentationState(started, pending, true) {
			t.Fatal("cancellable checkpoint proposal released playing music", started, pending)
		}
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		cancelled := strangerAVWriterState(t, trial, strangerAVMusic)
		if !equalRetailPresentationState(started, cancelled, true) {
			t.Fatal("same-life cancellation restarted music", started, cancelled)
		}
		send("strike.observation.restarted", nil)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "academy"})
		retained := strangerAVWriterState(t, trial, strangerAVMusic)
		if !equalRetailPresentationState(started, retained, true) {
			t.Fatal("observation restart changed retained age", retained)
		}
		send("combat.report", map[string]any{"kind": "death", "serial": 3, "checkpointWipe": true})
		state := trial.activity.game.Snapshot().State
		send("strike.checkpoint.retry", map[string]any{"scene": "academy", "epoch": state["sceneEpoch"].(float64) + 1})
		restarted := strangerAVWriterState(t, trial, strangerAVMusic)
		if restarted.Marker != 0 || restarted.StartTick <= started.StartTick || !reflect.DeepEqual(restarted.Arguments, []uint32{4}) {
			t.Fatal("committed retry failed to start a fresh music age", started, restarted)
		}
		trial.AssertNone(t, mark, StorySensorKey{strangerNarrative, 5, 18})
	})
}

func TestAStrangersCallAVFreshLandingAndLegacyDepartureHaveDistinctOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newStrangerAVServing(t, nil, map[int]int32{1: 160, 2: 160})
		mark := trial.Mark()
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "coast"})
		strangerAVActive(t, trial, mark, StorySensorKey{strangerNarrative, 5, 4})
		intro := strangerAVWriterState(t, trial, StorySensorKey{strangerNarrative, 5, 0})
		if intro.Marker != 0 || intro.StartTick < 0 {
			t.Fatal("fresh playable landing omitted intro bed", intro)
		}
		send("strike.observation.restarted", nil)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "coast"})
		retained := strangerAVWriterState(t, trial, StorySensorKey{strangerNarrative, 5, 0})
		if !equalRetailPresentationState(intro, retained, true) {
			t.Fatal("same coast refresh restarted finite intro", retained)
		}
		// Actual source-owned Current changes retire the intro. Returning cannot
		// manufacture another fresh landing, even before the first console.
		enter := func(id string, current int32) {
			wire := trial.sessions[1].restorationWire()
			wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
			trial.sessions[1].selectedCore.PhaseScenes.observeCurrent(*wire.current)
			if _, err := trial.sessions[1].selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
				t.Fatal(err)
			}
			clock := wire.sensorClock()
			admitStrikePresentationSceneForTest(t, trial.sessions[1])
			wire.restoreSensorClock(clock)
			send("strike.scene.ready", map[string]any{"id": id})
		}
		enter("academy", 64)
		enter("coast", 160)
		if state := strangerAVWriterState(t, trial, StorySensorKey{strangerNarrative, 5, 0}); state.Marker != SequenceStoppedMarker {
			t.Fatal("departure/return replayed finite intro", state)
		}
	})
	for _, phase := range []string{"sensor_1", "entry_clear", "conflux", "outro"} {
		t.Run("legacy/"+phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := strangerAVEarnedConflux(t)
				cutoff := earned.runtime.Snapshot().State
				for key := range cutoff {
					if strings.HasPrefix(key, "presentation") || strings.HasPrefix(key, "music") {
						// The serving harness overlays its cutoff onto a fresh
						// created state. Null explicitly removes modern eligibility.
						cutoff[key] = nil
					}
				}
				cutoff["phase"], cutoff["scene"] = phase, ""
				current, scene := int32(64), "academy"
				if phase == "sensor_1" {
					current, scene = 160, "coast"
				}
				scenes := map[int]int32{1: current}
				if current == 160 {
					scenes[2] = 160
				}
				trial, send := newStrangerAVServing(t, cutoff, scenes)
				mark := trial.Mark()
				send("strike.scene.ready", map[string]any{"id": scene})
				send("strike.trigger", map[string]any{"name": "academy-tunnel"})
				trial.AssertNone(t, mark, StorySensorKey{strangerNarrative, 5, 4}, StorySensorKey{strangerNarrative, 5, 10}, StorySensorKey{strangerNarrative, 5, 15})
				for _, index := range []int{0, 1} {
					if state := strangerAVWriterState(t, trial, StorySensorKey{strangerNarrative, 5, index}); state.Marker != SequenceStoppedMarker {
						t.Fatal("legacy state manufactured finite music", phase, state)
					}
				}
			})
		})
	}
}

func TestAStrangersCallAVApproachUsesExactPublicReporterAndPrivateTunnel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newStrangerAVServing(t, nil, map[int]int32{1: 160, 2: 160})
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "coast"})
		_, body, _ := loadAuthoredTriggerReportFixture(t)
		incident, err := DecodeStoryIncident(body)
		if err != nil {
			t.Fatal(err)
		}
		trigger, err := DecodeTriggerIncident(incident)
		if err != nil {
			t.Fatal(err)
		}
		trigger.Sensor = SensorReference{strangerNarrative, 29, 25}
		scenes, err := aStrangersCallSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		binding := scenes[160].bindings[StorySensorKey{strangerNarrative, 29, 25}]
		if binding.ID != "sensor-approach" || binding.sourceRole() != 1 || binding.ReportRole != 2 ||
			scenes[64].bindings[StorySensorKey{strangerNarrative, 29, 26}].ReportRole != 0 {
			t.Fatal("public coast and private Academy trigger ownership conflated")
		}
		report := func(value TriggerIncident) {
			t.Helper()
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			if err := trial.activity.authoredStrikeWorldTriggerInput(trial.ctx, trial.sessions[2], scenes[160], binding, value, trial.activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
		}
		key := StorySensorKey{strangerNarrative, 5, 10}
		mark := trial.Mark()
		report(trigger)
		trial.AssertNone(t, mark, key)
		send("strike.interaction", map[string]any{"name": "sensor_1"})
		wrong := trigger
		wrong.Sensor.Index++
		report(wrong)
		trial.AssertNone(t, mark, key)
		report(trigger)
		strangerAVActive(t, trial, mark, key)
		mark = trial.Mark()
		report(trigger)
		trial.AssertNone(t, mark, key)
		musicTrigger := trigger
		musicTrigger.Sensor.Index = 27
		musicBinding := scenes[160].bindings[StorySensorKey{strangerNarrative, 29, 27}]
		reportMusic := func() {
			t.Helper()
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			if err := trial.activity.authoredStrikeWorldTriggerInput(trial.ctx, trial.sessions[2], scenes[160], musicBinding, musicTrigger, trial.activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
		}
		reportMusic()
		if state := strangerAVWriterState(t, trial, strangerAVMusic); state.Marker != SequenceStoppedMarker {
			t.Fatal("unearned music approach bypassed the second console", state)
		}
		send("strike.interaction", map[string]any{"name": "sensor_2"})
		reportMusic()
		if state := strangerAVWriterState(t, trial, strangerAVMusic); state.Marker != 0 || !reflect.DeepEqual(state.Arguments, []uint32{3}) {
			t.Fatal("enabled source approach omitted exact allowed set", state)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		earned := strangerAVEarnedConflux(t)
		trial, send := newStrangerAVServing(t, earned.runtime.Snapshot().State, map[int]int32{1: 64})
		key := StorySensorKey{strangerNarrative, 5, 15}
		mark := trial.Mark()
		send("strike.trigger", map[string]any{"name": "academy-tunnel", "epoch": -1})
		trial.AssertNone(t, mark, key)
		send("strike.trigger", map[string]any{"name": "academy-tunnel"})
		strangerAVActive(t, trial, mark, key)
		mark = trial.Mark()
		send("strike.trigger", map[string]any{"name": "academy-tunnel"})
		trial.AssertNone(t, mark, key)
	})
}

func TestAStrangersCallAVColdAuthorityAndSourceQualifiedMusicChoices(t *testing.T) {
	var fixture struct {
		Ordinary int `json:"ordinary_node"`
		Music    struct {
			Controller, Descriptor, Bank string
			BankSHA256                   string   `json:"bank_sha256"`
			AllowedBits                  []uint32 `json:"allowed_bits"`
		} `json:"music"`
		Triggers []struct {
			Key, Name string
			SHA256    string `json:"config_sha256"`
			Raw       string `json:"source_raw_hex"`
		} `json:"triggers"`
	}
	blob, err := os.ReadFile("testdata/a-strangers-call-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Ordinary != 181 || fixture.Music.Controller != "529d4bdc:5:1" || fixture.Music.Descriptor != "80fe122a" ||
		fixture.Music.Bank != "80fe1239" || fixture.Music.BankSHA256 != "bfd97dc52e5b13213ce0a8c9c07b67b7d8cdba6ea66ff468d70621e6c2ccef01" ||
		!reflect.DeepEqual(fixture.Music.AllowedBits, []uint32{1, 2, 4, 8, 16}) {
		t.Fatal("music borrowed another shared Switch owner's choices", fixture.Music)
	}
	want := map[string]string{"529d4bdc:29:25": "529d4bdc3a000021", "529d4bdc:29:26": "529d4bdc3a000024", "529d4bdc:29:27": "529d4bdc3a00001c"}
	for _, trigger := range fixture.Triggers {
		if want[trigger.Key] != trigger.Raw || len(trigger.SHA256) != 64 {
			t.Fatal("approach trigger lost its exact installed volume", trigger)
		}
		delete(want, trigger.Key)
	}
	if len(want) != 0 {
		t.Fatal("missing source trigger qualifiers", want)
	}
	for _, current := range []int32{160, 64} {
		scene, err := destinationPackageScene("a-strangers-call", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "a-strangers-call", Selection: DirectorSelection{0xcaa57e48, directorActivityTypeStory}, Role: SelectedAccountPrimaryStream}
		if err := aStrangersCallDefinitionFor(181, 10).Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{0, 1} {
			state, ok := core.MissionAuthority[StorySensorKey{strangerNarrative, 5, index}].(SequenceSensorState)
			if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
				t.Fatal("cold constructor invented finite intro or ending", current, index, state)
			}
		}
	}
}

func TestAStrangersCallAVPrimaryReplacementRetainsMusicAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := strangerAVEarnedConflux(t)
		trial, send := newStrangerAVServing(t, earned.runtime.Snapshot().State, map[int]int32{1: 64})
		send("strike.interaction", map[string]any{"name": "conflux"})
		started := strangerAVWriterState(t, trial, strangerAVMusic)
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", DirectorSelection{0xcaa57e48, directorActivityTypeStory}, 5678)
		defer replacement.selectedCore.Publication.stop()
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(64, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		resumed, err := decodeRetailPresentationSequence(records[strangerAVMusic])
		if err != nil || !equalRetailPresentationState(started, resumed, true) {
			t.Fatal("replacement constructor lost retained music", resumed, err)
		}
		state := trial.activity.game.Snapshot().State
		if state["phase"] != "defense" || state["wave"] != float64(1) || state["confluxComplete"] != true {
			t.Fatal("ordinary first-wave replacement was mistaken for a committed wipe", state["phase"], state["wave"])
		}
	})
}

func TestAStrangersCallAVLegacyEntryMigrationRetiresOnlyObsoleteDemand(t *testing.T) {
	earned := strangerAVEarnedConflux(t)
	cutoff := earned.runtime.Snapshot().State
	cutoff["phase"], cutoff["scene"] = "entry_clear", ""
	cutoff["presentationAcademyEligible"] = nil
	synctest.Test(t, func(t *testing.T) {
		trial, send := newStrangerAVServing(t, cutoff, map[int]int32{1: 64})
		core := trial.sessions[1].selectedCore
		// Independent old keys/counts are retained in the immutable intake and
		// installed source contract. No new activation can target these groups.
		for _, index := range []int{5, 8} {
			core.MissionAuthority[StorySensorKey{strangerAcademy, 1, index}] = SquadSensorState{
				Generation: resourcePointer(uint32(9)), SpawnSeed: resourcePointer(uint32(123)), DesiredMemberCounts: resourcePointer([]int16{3}),
			}
		}
		defenseKey := StorySensorKey{strangerAcademy, 1, 9}
		defense := SquadSensorState{Generation: resourcePointer(uint32(12)), SpawnSeed: resourcePointer(uint32(456)), DesiredMemberCounts: resourcePointer([]int16{4})}
		core.MissionAuthority[defenseKey] = defense
		scene, err := destinationPackageScene("a-strangers-call", 64)
		if err != nil {
			t.Fatal(err)
		}
		if err := aStrangersCallDefinitionFor(181, 10).Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{5, 8} {
			state := core.MissionAuthority[StorySensorKey{strangerAcademy, 1, index}].(SquadSensorState)
			if state.Generation == nil || *state.Generation != 9 || state.SpawnSeed == nil || *state.SpawnSeed != 123 ||
				state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{0}) {
				t.Fatal("constructor retained obsolete demand or invented a new allocation", index, state)
			}
		}
		if !reflect.DeepEqual(defense, core.MissionAuthority[defenseKey]) {
			t.Fatal("legacy migration changed actual defense allocation")
		}
		mark := trial.Mark()
		send("strike.scene.ready", map[string]any{"id": "academy"})
		if state := trial.activity.game.Snapshot().State; state["phase"] != "conflux" || state["defenseComplete"] == true || state["completed"] == true {
			t.Fatal("old pre-scan checkpoint did not resume at its unearned scan", state)
		}
		trial.AssertNone(t, mark, StorySensorKey{strangerNarrative, 5, 4}, StorySensorKey{strangerNarrative, 5, 15}, StorySensorKey{strangerNarrative, 5, 18})
		conflux := core.MissionAuthority[StorySensorKey{strangerAcademy, 4, 47}].(ObjectInitialState)
		if !conflux.Enabled || !reflect.DeepEqual(defense, core.MissionAuthority[defenseKey]) {
			t.Fatal("migration withheld scan or retired unrelated defense")
		}
		trial.Refresh(t, 1)
	})
}
