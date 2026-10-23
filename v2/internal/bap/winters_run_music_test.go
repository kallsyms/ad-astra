package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var wintersMusicIntroKey = StorySensorKey{0x989f44bc, 5, 0}
var wintersMusicDockKey = StorySensorKey{0x989f44bc, 5, 1}
var wintersMusicArenaKey = StorySensorKey{0x989f44bc, 5, 2}

// Only the transport fixture is reused from the retail harness. All events in
// this trial are explicitly synthetic admitted contracts, not captured inputs.
type wintersMusicTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newWintersMusicTrial(t *testing.T) *wintersMusicTrial {
	return newWintersMusicTrialAt(t, "dock", 48)
}

func newWintersMusicTrialAt(t *testing.T, scene string, index int32) *wintersMusicTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "winters-run", Selection: installedStrikeActivities[307].Selection,
		Scenes: map[int]int32{1: index},
	})
	wire := trial.sessions[1].restorationWire()
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	// Player-admission helper uses its own 500-tick fixture; retain this
	// transport fixture's already committed world range instead of rewinding.
	wire.restoreSensorClock(clock)
	result := &wintersMusicTrial{t: t, trial: trial}
	result.stopped(wintersMusicIntroKey, wintersMusicDockKey, wintersMusicArenaKey)
	result.send("activity.ready", nil)
	result.stopped(wintersMusicIntroKey)
	result.scene(scene, index)
	return result
}

func TestWintersRunMusicIntroUsesFreshAdmissionOnce(t *testing.T) {
	trial := newWintersMusicTrialAt(t, "headlands", 160)
	started := trial.state(wintersMusicIntroKey)
	if started.Marker != 0 || started.StartTick < 0 || len(started.Arguments) != 0 {
		t.Fatal("first playable admission did not start the finite native intro", started)
	}
	trial.send("activity.ready", nil)
	trial.scene("headlands", 160)
	trial.send("strike.observation.restarted", nil)
	snapshot := trial.trial.activity.game.Snapshot()
	definition := game.WintersRunDefinition()
	definition.ActivityHash = trial.trial.activity.selection.ActivityHash
	reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.trial.activity.game = reopened
	trial.scene("ember_caves", 72)
	trial.scene("headlands", 160)
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicIntroKey); !reflect.DeepEqual(got, started) {
		t.Fatal("duplicate admission/VM reopen/reentry replayed opening music", started, got)
	}
	old := trial.trial.sessions[1]
	old.closed.Store(true)
	replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", installedStrikeActivities[307].Selection, 5678)
	core := replacement.selectedCore
	defer core.Publication.stop()
	if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != 160 {
		t.Fatal("intro test did not exercise supported primary replacement", core.ResumedScene)
	}
	body, err := core.buildDestinationSensorSnapshot(160, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	retained, err := decodeRetailPresentationSequence(records[wintersMusicIntroKey])
	if err != nil || !reflect.DeepEqual(retained, started) {
		t.Fatal("replacement constructor restarted the finite intro", started, retained, err)
	}
}

func (trial *wintersMusicTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, present := data[key]; !present {
			data[key] = state[field]
		}
	}
	if _, present := data["sequence"]; !present {
		data["sequence"] = trial.serial
	}
	activity := trial.trial.activity
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("music-contract/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	snapshot := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.trial.ctx, func(command game.Command) error {
		// Award services are outside this music transport fixture. The script
		// still reaches completion/results; serving reward transactions have
		// their existing separate tests. Every objective/encounter uses the
		// actual registered adapter, selected outbox and writer below.
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Mission.Project(trial.trial.ctx, activity, command, snapshot)
	}); err != nil {
		trial.t.Fatal("actual registered adapter/selected writer", err)
	}
}

func (trial *wintersMusicTrial) scene(name string, index int32) {
	trial.t.Helper()
	session := trial.trial.sessions[1]
	// The fixture declares admission, not a physical route or a replayed handoff.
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

func (trial *wintersMusicTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *wintersMusicTrial) state(key StorySensorKey) SequenceSensorState {
	trial.t.Helper()
	state, found := trial.trial.sessions[1].selectedCore.MissionAuthority[key].(SequenceSensorState)
	if !found {
		trial.t.Fatal("music controller missing from actual primary constructor", key)
	}
	return state
}

func (trial *wintersMusicTrial) stopped(keys ...StorySensorKey) {
	trial.t.Helper()
	trial.trial.Refresh(trial.t, 1)
	for _, key := range keys {
		if state := trial.state(key); state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			trial.t.Fatal("forced actual refresh played unearned or departed music", key, state)
		}
	}
}

func (trial *wintersMusicTrial) defense() {
	trial.t.Helper()
	trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
}

func (trial *wintersMusicTrial) finishDock() {
	trial.t.Helper()
	trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
	trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
	trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
}

func (trial *wintersMusicTrial) releaseObjective() {
	trial.t.Helper()
	trial.defense()
	trial.finishDock()
	trial.scene("arena", 176)
	trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
	trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
}

func wintersMusicAssertOrderedStart(t *testing.T, trial *retailPresentationTrial, mark int, stop, start StorySensorKey, mask uint32) {
	t.Helper()
	observations := trial.Observations()[mark:]
	for index, observation := range observations {
		if observation.Key != start || observation.State.Marker != 0 {
			continue
		}
		if index == 0 || observations[index-1].Key != stop || observations[index-1].State.Marker != SequenceStoppedMarker {
			t.Fatal("selected writer published Play before the other controller's State-reset stop", observations)
		}
		if !reflect.DeepEqual(observation.State.Arguments, []uint32{mask}) || observation.State.StartTick < 0 {
			t.Fatal("actual publication lost source-backed allowed choices or start clock", observation)
		}
		return
	}
	t.Fatal("actual selected writer never published the expected music start", start, observations)
}

func TestWintersRunMusicRequiresGhostAndFinalDefenseClear(t *testing.T) {
	trial := newWintersMusicTrial(t)
	trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01")
	trial.stopped(wintersMusicDockKey)
	trial.send("strike.squad", map[string]any{"name": "dock:sq_vex02", "epoch": -1, "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.stopped(wintersMusicDockKey)
	trial.clear("dock:sq_vex02")
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal", "observationEpoch": -1})
	trial.stopped(wintersMusicDockKey)
	mark := trial.trial.Mark()
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	wintersMusicAssertOrderedStart(t, trial.trial, mark, wintersMusicArenaKey, wintersMusicDockKey, 10)
	trial.stopped(wintersMusicIntroKey)
	started := trial.state(wintersMusicDockKey)
	if commands := wintersRunMusicCommands(nil); len(commands) != 0 {
		t.Fatal("missing scene observation was treated as a committed departure", commands)
	}
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicDockKey); !reflect.DeepEqual(got, started) {
		t.Fatal("forced constructor lost active music without a departure", started, got)
	}
	// A prior source-valid narrower allowed set is a restoration control,
	// not a claim that the retail server previously sent bit2 alone.
	narrower := started
	narrower.Arguments = []uint32{2}
	trial.trial.sessions[1].selectedCore.MissionAuthority[wintersMusicDockKey] = narrower
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	trial.send("strike.observation.restarted", nil)
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicDockKey); !reflect.DeepEqual(got, started) {
		t.Fatal("duplicate/reconnect reset earned music age", started, got)
	}
	trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
	trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
	trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01")
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicDockKey); !reflect.DeepEqual(got, started) {
		t.Fatal("withheld last cohort ended defense music", started, got)
	}
	trial.clear("dock:sq_wave03_harpies02")
	trial.stopped(wintersMusicDockKey)
	if state := trial.state(wintersMusicDockKey); !reflect.DeepEqual(state.Arguments, []uint32{10}) {
		t.Fatal("native stop replaced allowed choices with an invented ending mask", state)
	}
	trial.scene("ash_coves", 8)
	trial.scene("dock", 48)
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
	if state := trial.trial.activity.game.Snapshot().State; state["dockComplete"] != true || state["phase"] != "travel" {
		t.Fatal("music policy changed earned door restoration", state)
	}
}

func TestWintersRunMusicDepartureRequiresANewEarnedArena(t *testing.T) {
	trial := newWintersMusicTrial(t)
	trial.releaseObjective()
	if state := trial.state(wintersMusicArenaKey); state.Marker != 0 {
		t.Fatal("positive release-objective producer was not exercised", state)
	}
	trial.scene("ash_coves", 8)
	trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
	trial.scene("arena", 176)
	trial.send("strike.trigger", map[string]any{"name": "summon"})
	trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
	trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
	trial.stopped(wintersMusicArenaKey)
	trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
	if state := trial.state(wintersMusicArenaKey); state.Marker != 0 || !reflect.DeepEqual(state.Arguments, []uint32{6}) {
		t.Fatal("new earned release objective did not restore its own music", state)
	}
}

func TestWintersRunMusicAllowedSetsComeFromEquivalentAuthoredPlaylists(t *testing.T) {
	data, err := os.ReadFile("testdata/strike-audio/winters-run-music.json")
	if err != nil {
		t.Fatal(err)
	}
	type item struct {
		LoopCount int            `json:"loop_count"`
		Content   map[string]any `json:"content"`
	}
	var source struct {
		Controllers []struct {
			Key     string
			Choices []struct {
				AllowedBit uint32 `json:"allowed_bit"`
				Playlist   []item
			}
			Actions []struct {
				Type   string
				Fields map[string]any
			} `json:"events_and_actions"`
		}
	}
	if err := json.Unmarshal(data, &source); err != nil || len(source.Controllers) != 2 {
		t.Fatal("independent raw-bank source contract is incomplete", err)
	}
	for index, controller := range source.Controllers {
		if controller.Key != fmt.Sprintf("989f44bc:5:%d", index+1) || len(controller.Choices) < 4 {
			t.Fatal("source music controller or choices changed", controller.Key)
		}
		var base []item
		for _, choice := range controller.Choices {
			if choice.AllowedBit == 2 {
				base = choice.Playlist
			}
		}
		if len(base) == 0 {
			t.Fatal("source lacks its base combat playlist")
		}
		var allowed uint32
		for _, choice := range controller.Choices {
			if reflect.DeepEqual(choice.Playlist, base) {
				allowed |= choice.AllowedBit
			}
		}
		scene, phase := "dock", "defense"
		if index == 1 {
			scene, phase = "arena", "summon"
		}
		commands := wintersRunMusicCommands(map[string]any{"scene": scene, "phase": phase})
		playing := commands[len(commands)-1].State.(SequenceSensorState)
		if !reflect.DeepEqual(playing.Arguments, []uint32{allowed}) {
			t.Fatal("production allowed set differs from source-equivalent ordered clips/loops", controller.Key, allowed, playing)
		}
		stop, endSwitch := false, false
		for _, action := range controller.Actions {
			stop = stop || action.Type == "CAkActionStop" && action.Fields["delay_ms"] == float64(20000)
			endSwitch = endSwitch || action.Type == "CAkActionSetSwitch" && action.Fields["ulSwitchStateID"] == "788884573"
		}
		if !stop || !endSwitch {
			t.Fatal("independent source lost its native switch/tail/stop contract", controller.Key)
		}
	}
	for _, node := range []int16{88, 328, 337} {
		definition := activityDefinitions[installedStrikeActivities[node].Selection].Mission.Definition()
		for _, capability := range definition.Commands {
			for _, name := range capability.Names {
				if capability.Type == "encounter.activate" && (name == "music" || name == "music_intro") {
					t.Fatal("ordinary music policy leaked into the separate Taken definition", node)
				}
			}
		}
	}
}

func TestWintersRunMusicStartsAtEarnedReleaseAndEndsAtTerminal(t *testing.T) {
	trial := newWintersMusicTrial(t)
	trial.defense()
	trial.finishDock()
	trial.scene("arena", 176)
	trial.send("strike.trigger", map[string]any{"name": "summon"})
	trial.stopped(wintersMusicArenaKey)
	trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
	trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03")
	trial.stopped(wintersMusicArenaKey)
	// Stale final-cohort feedback cannot earn the new music or boss objective.
	trial.send("strike.squad", map[string]any{"name": "arena:sq_lower01", "epoch": -1, "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.stopped(wintersMusicArenaKey)
	mark := trial.trial.Mark()
	trial.clear("arena:sq_lower01")
	wintersMusicAssertOrderedStart(t, trial.trial, mark, wintersMusicDockKey, wintersMusicArenaKey, 6)
	started := trial.state(wintersMusicArenaKey)
	trial.send("strike.trigger", map[string]any{"name": "summon"})
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicArenaKey); !reflect.DeepEqual(got, started) {
		t.Fatal("release incident restarted the authored lead-in", started, got)
	}
	trial.send("strike.actor", map[string]any{"name": "aksor", "generation": 4, "authorityGeneration": 4,
		"bodyVitality": 1, "retired": false})
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicArenaKey); !reflect.DeepEqual(got, started) {
		t.Fatal("unearned low health substituted for terminal music stop", started, got)
	}
	trial.send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 4,
		"requiresDeathWitness": true, "killed": true})
	trial.send("strike.actor", map[string]any{"name": "aksor", "generation": 4, "authorityGeneration": 4,
		"bodyVitality": 0, "retired": false})
	trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
	trial.send("mission.countdown.elapsed", nil)
	if state := trial.trial.activity.game.Snapshot().State; state["phase"] != "postgame" || state["completed"] != true {
		t.Fatal("music repair changed actual ordinary completion/results", state)
	}
	var emissions []map[string]any
	for _, observation := range trial.trial.Observations() {
		if observation.Refresh || observation.Key != wintersMusicIntroKey && observation.Key != wintersMusicDockKey && observation.Key != wintersMusicArenaKey {
			continue
		}
		emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", observation.Key.Key, observation.Key.Index),
			"marker": observation.State.Marker, "arguments": observation.State.Arguments, "start_tick": observation.State.StartTick,
			"source": "actual_selected_writer", "clock_kind": "offline_contract_not_video"})
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"checks": []map[string]any{{"id": "registered-ordinary-results", "passed": true}},
		"limits": []string{"Actual registered script/adapter/selected writer on synthetic admitted events; no retail video-clock mapping or audible acceptance."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("WINTERS_MUSIC_RUNTIME_JSON %s", data)
}

func TestWintersRunMusicWipeAndSupportedReplacementKeepEarnedPolicy(t *testing.T) {
	for _, arena := range []bool{false, true} {
		t.Run(fmt.Sprintf("arena=%t", arena), func(t *testing.T) {
			trial := newWintersMusicTrial(t)
			key, scene, index := wintersMusicDockKey, "dock", int32(48)
			if arena {
				trial.releaseObjective()
				key, scene, index = wintersMusicArenaKey, "arena", 176
			} else {
				trial.defense()
			}
			before := trial.state(key)
			if before.Marker != 0 {
				t.Fatal("positive music producer was not exercised", before)
			}
			snapshot := trial.trial.activity.game.Snapshot()
			definition := game.WintersRunDefinition()
			definition.ActivityHash = trial.trial.activity.selection.ActivityHash
			reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			trial.trial.activity.game = reopened
			trial.send("strike.observation.restarted", nil)
			trial.trial.Refresh(t, 1)
			if got := trial.state(key); !reflect.DeepEqual(got, before) {
				t.Fatal("VM reopen lost active allowed choices or age", before, got)
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "scene": "ash_coves"})
			trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			resumed := trial.state(key)
			if resumed.Marker != 0 || resumed.StartTick <= before.StartTick || !reflect.DeepEqual(resumed.Arguments, before.Arguments) {
				t.Fatal("matching legacy interruption cancellation failed to restore earned music", before, resumed)
			}
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			trial.trial.Refresh(t, 1)
			if got := trial.state(key); !reflect.DeepEqual(got, resumed) {
				t.Fatal("duplicate cancellation reset the resumed music age", resumed, got)
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
			state := trial.trial.activity.game.Snapshot().State
			trial.send("strike.checkpoint.retry", map[string]any{"scene": scene, "epoch": state["sceneEpoch"].(float64) + 1})
			trial.stopped(wintersMusicDockKey, wintersMusicArenaKey)
			if arena {
				trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
				trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
			} else {
				trial.defense()
			}
			restarted := trial.state(key)
			if restarted.Marker != 0 || restarted.StartTick <= before.StartTick {
				t.Fatal("new earned attempt failed to restart after a real stop", before, restarted)
			}
			old := trial.trial.sessions[1]
			old.closed.Store(true)
			replacement, _ := admitGeneratedMissionForTest(t, trial.trial.main, t.Name()+"/replacement", installedStrikeActivities[307].Selection, 5678)
			core := replacement.selectedCore
			if !core.ResumedMission || core == old.selectedCore || core.ResumedScene != index {
				t.Fatal("test did not exercise the supported primary replacement path", core.ResumedScene)
			}
			defer core.Publication.stop()
			body, err := core.buildDestinationSensorSnapshot(index, true, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			retained, err := decodeRetailPresentationSequence(records[key])
			if err != nil || !reflect.DeepEqual(retained, restarted) {
				t.Fatal("actual replacement constructor lost earned music", restarted, retained, err)
			}
		})
	}
}
