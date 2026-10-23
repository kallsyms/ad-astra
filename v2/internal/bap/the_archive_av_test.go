package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These admitted quota vectors describe the finite intake reconstruction. They
// do not establish a retail census. The same inputs drive before/after/controls.
var archiveAVQuotas = []map[string][]int{
	{"sq_downstairs_shanks": {1}, "sq_downstairs01": {1, 1}, "sq_downstairs02": {1, 1}, "sq_back_mc": {1}, "sq_anchor_vault01": {0, 1}, "sq_anchor_vault02": {1}, "sq_upper_sniper": {1}},
	{"sq_wave0_f1": {1}, "sq_wave0_f2": {1}, "sq_wave1_f1": {1}, "sq_wave1_f2": {1}, "sq_wave1_f3": {1}, "sq_wave1_f4": {1}},
	{"sq_wave2_f1": {1, 1}, "sq_wave2_f2": {1}, "sq_wave2_f3": {1, 1}, "sq_wave2_f4": {1, 1}, "sq_int1_f1": {1}, "sq_int1_f2": {1}, "sq_int1_f3": {1}, "sq_int1_f4": {1}, "sq_int1_f5": {1}},
	{"sq_wave3_f1": {1}, "sq_wave3_f2": {1}, "sq_wave3_f3": {1}, "sq_wave3_f4": {1}, "sq_wave3_f5": {1}, "sq_int2_f1": {1}, "sq_int2_f2": {1}, "sq_int2_f3": {1}, "sq_int2_f4": {1}, "sq_int2_f6": {1}},
	{"sq_wave4_f1": {0, 1, 1}, "sq_wave4_f2": {1, 1}, "sq_wave4_f3": {1}, "sq_wave4_f4": {1, 1}, "sq_wave4_f5": {1}, "sq_wave4_f6": {1}},
}

func archiveAVClearCohort(trial *earnedCheckpointTrial, index int) {
	names := make([]string, 0, len(archiveAVQuotas[index]))
	for name := range archiveAVQuotas[index] {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		quota := archiveAVQuotas[index][name]
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": quota, "consumedByTemplate": quota})
	}
}

func TestTheArchiveAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, theArchiveDefinition(), theArchiveSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "wave": snapshot.State["defenseWave"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, row := range commands {
				if row.Family == 1 {
					state := row.State.(SquadSensorState)
					populations = append(populations, map[string]any{"name": row.Name, "source": label,
						"step_index": trial.serial, "counts": state.DesiredMemberCounts, "restart": row.Restart,
						"resume_allocation": row.ResumeAllocation})
				}
				if row.Family != 5 {
					continue
				}
				key, err := row.sensorKey("the-archive")
				if err != nil {
					t.Fatal(err)
				}
				state := row.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"controller_name": row.Name, "marker": state.Marker, "arguments": state.Arguments,
					"scene": snapshot.State["scene"], "source": label, "step_index": trial.serial,
					"time_us": trial.serial * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, values map[string]any) { trial.send(kind, values); record(label) }
	clear := func(label string, index int) { archiveAVClearCohort(trial, index); record(label) }
	kill := func(label, name string, current int32) { trial.killFixed(current, name); record(label) }
	record("ready")
	for _, scene := range []string{"route-3", "route-20", "route-8", "route-15", "hall"} {
		send(scene, "strike.scene.ready", map[string]any{"id": scene})
	}
	send("premature-access", "strike.interaction", map[string]any{"name": "access"})
	clear("hall-dynamic-clear", 0)
	kill("hall-fixed-clear", "hall-captain", 0)
	send("archive-approach", "strike.trigger", map[string]any{"name": "archive-approach"})
	send("access", "strike.interaction", map[string]any{"name": "access"})
	send("vault-threshold", "strike.trigger", map[string]any{"name": "vault-threshold"})
	send("vault", "strike.scene.ready", map[string]any{"id": "vault"})
	send("vault-greeting", "strike.trigger", map[string]any{"name": "vault-greeting"})
	send("premature-extract", "strike.interaction", map[string]any{"name": "extract"})
	send("deploy", "strike.interaction", map[string]any{"name": "core"})
	clear("first-defense-clear", 1)
	send("first-repair-live-servitor", "strike.squad", map[string]any{"name": "sq_int1_f1", "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{0}})
	send("first-repair", "strike.interaction", map[string]any{"name": "repair-1"})
	clear("second-defense-clear", 2)
	send("second-repair-live-servitor", "strike.squad", map[string]any{"name": "sq_int2_f1", "generation": 4,
		"authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{0}})
	send("second-repair", "strike.interaction", map[string]any{"name": "repair-2"})
	clear("third-defense-dynamic-clear", 3)
	kill("third-defense-first-actor", "vault-vandal-1", 208)
	kill("final-cohort-admission", "vault-vandal-2", 208)
	clear("final-dynamic-clear", 4)
	kill("final-fixed-clear", "vault-servitor", 208)
	if trial.runtime.Snapshot().State["phase"] != "extract" || trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("final quota bypassed owned extraction")
	}
	send("extract", "strike.interaction", map[string]any{"name": "extract"})
	send("duplicate-extract", "strike.interaction", map[string]any{"name": "extract"})
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("registered flow did not reach Results")
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"population_demands": populations, "steps": steps,
		"limits": []string{"Registered mission and production effects, admitted contract events are not native gameplay",
			"Synthetic step clocks are not video clocks", "Reward delivery and native audible acceptance remain separate"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

func newArchiveAVServing(t *testing.T, cutoff map[string]any, current int32) (*retailPresentationTrial, func(string, map[string]any)) {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "the-archive", Selection: theArchiveSelection, Scenes: map[int]int32{1: current},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned progression; decoder-boundary policy stimuli are not original Archive captures"},
	})
	trial.activity.startedAt = time.Now()
	wire := trial.sessions[1].restorationWire()
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	wire.restoreSensorClock(clock)
	primary := trial.sessions[1]
	// Complete the admitted resource handshake before testing owned completion.
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	writerContext, cancelWriter := context.WithCancel(trial.ctx)
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case <-writerContext.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancelWriter(); <-writerDone })
	serial := 1000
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
		trial.Dispatch(t, game.Event{ID: fmt.Sprintf("archive-av/%d", serial), Type: kind, Data: data})
	}
	return trial, send
}

func archiveAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("the-archive")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func archiveAVWriterState(t *testing.T, trial *retailPresentationTrial, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{0xa7fdba00, 5, index}) {
			return row.State
		}
	}
	t.Fatal("selected writer omitted sequence", index)
	return SequenceSensorState{}
}

func archiveAVActive(t *testing.T, trial *retailPresentationTrial, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{0xa7fdba00, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("selected writer omitted earned voice", index)
}

func archiveAVEnter(t *testing.T, trial *retailPresentationTrial, send func(string, map[string]any), id string, current int32) {
	t.Helper()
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

func archiveAVQuota(t *testing.T, trial *retailPresentationTrial, send func(string, map[string]any), name string, consumed []int) {
	t.Helper()
	registry := theArchiveVault
	if trial.activity.game.Snapshot().State["scene"] == "hall" {
		registry = theArchiveHall
	}
	key := archiveAVKey(t, registry, 1, name)
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil {
		t.Fatal("quota stimulus lacks actual published allocation", name, state)
	}
	quota := make([]int, len(*state.DesiredMemberCounts))
	positive := false
	for index, count := range *state.DesiredMemberCounts {
		quota[index] = int(count)
		positive = positive || count > 0
	}
	if !positive {
		return // A retained terminal is not another fabricated death.
	}
	if consumed == nil {
		consumed = quota
	}
	send("strike.squad", map[string]any{"name": name, "generation": *state.Generation,
		"authorityGeneration": *state.Generation, "quota": quota, "consumedByTemplate": consumed})
}

func archiveAVServingClear(t *testing.T, trial *retailPresentationTrial, send func(string, map[string]any), index int, except string) {
	t.Helper()
	names := make([]string, 0, len(archiveAVQuotas[index]))
	for name := range archiveAVQuotas[index] {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if name != except {
			archiveAVQuota(t, trial, send, name, nil)
		}
	}
}

func archiveAVServingKill(t *testing.T, trial *retailPresentationTrial, send func(string, map[string]any), id string) {
	t.Helper()
	var actor theArchiveFixedActor
	for _, candidate := range theArchiveFixedActors {
		if candidate.ID == id {
			actor = candidate
		}
	}
	key := archiveAVKey(t, actor.Registry, 2, actor.Name)
	state, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !state.Enabled || state.Generation == nil || *state.Generation == 0 {
		t.Fatal("fixed death stimulus lacks published live allocation", id, state)
	}
	data := map[string]any{"name": id, "generation": *state.Generation, "authorityGeneration": *state.Generation,
		"bodyVitality": 14, "retired": false}
	send("strike.actor", data)
	send("strike.actor.killed", map[string]any{"name": id, "authorityGeneration": *state.Generation,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	data["bodyVitality"], data["retired"] = 0, true
	send("strike.actor", data)
}

func archiveAVEarnedCore(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := archiveAVEarnedAccess(t)
	trial.send("strike.interaction", map[string]any{"name": "access"})
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	return trial
}

func archiveAVEarnedAccess(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, theArchiveDefinition(), theArchiveSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hall"})
	archiveAVClearCohort(trial, 0)
	trial.killFixed(0, "hall-captain")
	return trial
}

func TestTheArchiveAVRepairAdmissionRetainsAttackersAndPartialQuotaAcrossRestore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := archiveAVEarnedCore(t)
		cutoff := earned.runtime.Snapshot().State
		cutoff["scene"] = ""
		trial, send := newArchiveAVServing(t, cutoff, 208)
		send("strike.scene.ready", map[string]any{"id": "vault"})
		send("strike.interaction", map[string]any{"name": "core"})
		started := archiveAVWriterState(t, trial, 25)
		if started.Marker != 0 || !reflect.DeepEqual(started.Arguments, []uint32{2}) {
			t.Fatal("earned deployment omitted the own-bank low branch", started)
		}
		archiveAVServingClear(t, trial, send, 1, "")
		if trial.activity.game.Snapshot().State["phase"] != "repair-1" {
			t.Fatal("first finite cohort did not expose repair")
		}
		liveKey := archiveAVKey(t, theArchiveVault, 1, "sq_int1_f2")
		before, present := trial.sessions[1].selectedCore.MissionAuthority[liveKey].(SquadSensorState)
		if !present || before.Generation == nil || *before.Generation == 0 || before.DesiredMemberCounts == nil || len(*before.DesiredMemberCounts) != 1 || (*before.DesiredMemberCounts)[0] != 1 {
			t.Fatal("repair waits until afterward to admit its attacker", before)
		}
		archiveAVQuota(t, trial, send, "sq_int1_f1", nil)
		deadKey := archiveAVKey(t, theArchiveVault, 1, "sq_int1_f1")
		dead := trial.sessions[1].selectedCore.MissionAuthority[deadKey].(SquadSensorState)
		send("strike.interaction", map[string]any{"name": "repair-1", "epoch": -1})
		if trial.activity.game.Snapshot().State["phase"] != "repair-1" {
			t.Fatal("stale repair advanced its cohort")
		}
		send("strike.interaction", map[string]any{"name": "repair-1"})
		after := trial.sessions[1].selectedCore.MissionAuthority[liveKey].(SquadSensorState)
		if !reflect.DeepEqual(before.Generation, after.Generation) || !reflect.DeepEqual(before.SpawnSeed, after.SpawnSeed) {
			t.Fatal("repair restarted its surviving attacker", before, after)
		}
		retired := trial.sessions[1].selectedCore.MissionAuthority[deadKey].(SquadSensorState)
		if !reflect.DeepEqual(dead.Generation, retired.Generation) || !reflect.DeepEqual(*retired.DesiredMemberCounts, []int16{0}) {
			t.Fatal("repair recreated an already earned terminal", dead, retired)
		}
		partialName := "sq_wave2_f1"
		archiveAVQuota(t, trial, send, partialName, []int{1, 0})
		archiveAVServingClear(t, trial, send, 2, partialName)
		if trial.activity.game.Snapshot().State["phase"] != "defend" {
			t.Fatal("repair or other quotas fabricated the partially killed group")
		}
		partialKey := archiveAVKey(t, theArchiveVault, 1, partialName)
		partial := trial.sessions[1].selectedCore.MissionAuthority[partialKey].(SquadSensorState)
		send("strike.observation.restarted", nil)
		if music := archiveAVWriterState(t, trial, 25); !equalRetailPresentationState(started, music, true) {
			t.Fatal("transient unknown scene stopped the music", music)
		}
		send("strike.scene.ready", map[string]any{"id": "vault"})
		resumed := trial.sessions[1].selectedCore.MissionAuthority[partialKey].(SquadSensorState)
		if !reflect.DeepEqual(partial.Generation, resumed.Generation) || !reflect.DeepEqual(partial.SpawnSeed, resumed.SpawnSeed) {
			t.Fatal("observer restoration respawned surviving members", partial, resumed)
		}
		archiveAVQuota(t, trial, send, partialName, []int{1, 0})
		if trial.activity.game.Snapshot().State["phase"] != "defend" {
			t.Fatal("partial fresh getter fabricated the remaining death")
		}
		mark := trial.Mark()
		send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 700, "character": "guardian"})
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		if music := archiveAVWriterState(t, trial, 25); !equalRetailPresentationState(started, music, true) {
			t.Fatal("cancellable wipe restarted music age", music)
		}
		send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 701, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		restarted := trial.sessions[1].selectedCore.MissionAuthority[partialKey].(SquadSensorState)
		if *restarted.Generation <= *partial.Generation || reflect.DeepEqual(partial.SpawnSeed, restarted.SpawnSeed) {
			t.Fatal("committed retry retained the previous live attempt", partial, restarted)
		}
		retryMusic := archiveAVWriterState(t, trial, 25)
		if retryMusic.Marker != 0 || retryMusic.StartTick <= started.StartTick {
			t.Fatal("committed retry did not release/start a fresh music age", retryMusic)
		}
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 15})
		archiveAVQuota(t, trial, send, partialName, nil)
		if trial.activity.game.Snapshot().State["phase"] != "repair-2" {
			t.Fatal("fresh remaining quota failed to preserve earlier earned groups")
		}
		archiveAVServingKill(t, trial, send, "vault-vandal-1")
		liveActor := archiveAVKey(t, theArchiveVault, 2, "sq_int2_f5__vandal2")
		actorBefore := trial.sessions[1].selectedCore.MissionAuthority[liveActor].(ActorSensorState)
		send("strike.interaction", map[string]any{"name": "repair-2"})
		actorAfter := trial.sessions[1].selectedCore.MissionAuthority[liveActor].(ActorSensorState)
		deadActor := archiveAVKey(t, theArchiveVault, 2, "sq_int2_f5__vandal1")
		if !actorAfter.Enabled || !reflect.DeepEqual(actorBefore.Generation, actorAfter.Generation) ||
			trial.sessions[1].selectedCore.MissionAuthority[deadActor].(ActorSensorState).Enabled {
			t.Fatal("second repair recreated the dead fixed actor or restarted its survivor")
		}
		archiveAVServingClear(t, trial, send, 3, "")
		if trial.activity.game.Snapshot().State["defenseWave"] != float64(3) {
			t.Fatal("quota replaced the remaining fixed actor")
		}
		archiveAVServingKill(t, trial, send, "vault-vandal-2")
		final := archiveAVWriterState(t, trial, 25)
		if final.Marker != 0 || !reflect.DeepEqual(final.Arguments, []uint32{4}) || final.StartTick != retryMusic.StartTick {
			t.Fatal("earned final cohort did not select its own source range", final)
		}
		archiveAVServingClear(t, trial, send, 4, "")
		if trial.activity.game.Snapshot().State["defenseComplete"] == true {
			t.Fatal("final dynamic quotas substituted for fixed servitor")
		}
		mark = trial.Mark()
		archiveAVServingKill(t, trial, send, "vault-servitor")
		archiveAVActive(t, trial, mark, 20)
		if stopped := archiveAVWriterState(t, trial, 25); stopped.Marker != SequenceStoppedMarker || stopped.StartTick != -1 {
			t.Fatal("earned final clear did not release the native tail", stopped)
		}
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("presentation bypassed actual extraction")
		}
		mark = trial.Mark()
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "vault"})
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 20})
		send("strike.interaction", map[string]any{"name": "extract"})
		archiveAVActive(t, trial, mark, 21)
		send("mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("actual registered completion failed after earned extraction")
		}
	})
}

func TestTheArchiveAVFreshLandingRetainsIntroAcrossTravelAndRejectsLegacyReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newArchiveAVServing(t, nil, 24)
		mark := trial.Mark()
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "route-3"})
		archiveAVActive(t, trial, mark, 0)
		intro := archiveAVWriterState(t, trial, 22)
		if intro.Marker != 0 || intro.StartTick < 0 {
			t.Fatal("fresh playable arrival omitted its finite intro", intro)
		}
		mark = trial.Mark()
		send("strike.observation.restarted", nil)
		send("strike.scene.ready", map[string]any{"id": "route-3"})
		archiveAVEnter(t, trial, send, "route-20", 160)
		if retained := archiveAVWriterState(t, trial, 22); !equalRetailPresentationState(intro, retained, true) {
			t.Fatal("coast travel or observation restart interrupted the finite intro", retained)
		}
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 0})
		archiveAVEnter(t, trial, send, "hall", 0)
		archiveAVActive(t, trial, mark, 2)
		hall := archiveAVWriterState(t, trial, 24)
		if hall.Marker != 0 || !reflect.DeepEqual(hall.Arguments, []uint32{2}) || archiveAVWriterState(t, trial, 22).Marker != SequenceStoppedMarker {
			t.Fatal("Hall admission did not transfer music ownership", hall)
		}
		mark = trial.Mark()
		archiveAVEnter(t, trial, send, "route-3", 24)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 0})
		if state := archiveAVWriterState(t, trial, 22); state.Marker != SequenceStoppedMarker {
			t.Fatal("committed return manufactured another finite intro", state)
		}
	})
	for _, current := range []int32{24, 0, 208} {
		t.Run(fmt.Sprintf("legacy/%d", current), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := archiveAVEarnedCore(t)
				cutoff := earned.runtime.Snapshot().State
				for key := range cutoff {
					if strings.HasPrefix(key, "music") || strings.HasPrefix(key, "presentation") {
						cutoff[key] = nil // The harness overlays onto activity.created.
					}
				}
				cutoff["scene"] = ""
				id := "route-3"
				if current == 0 {
					id = "hall"
				} else if current == 208 {
					id = "vault"
					cutoff["defenseComplete"], cutoff["phase"] = true, "extract"
				}
				trial, send := newArchiveAVServing(t, cutoff, current)
				mark := trial.Mark()
				send("strike.scene.ready", map[string]any{"id": id})
				trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 0}, StorySensorKey{0xa7fdba00, 5, 2}, StorySensorKey{0xa7fdba00, 5, 20})
				for _, index := range []int{22, 23} {
					if state := archiveAVWriterState(t, trial, index); state.Marker != SequenceStoppedMarker {
						t.Fatal("historical progress manufactured finite music", current, index, state)
					}
				}
			})
		})
	}
}

// This changes the captured trigger's source key through the real codec. It is
// a labelled Archive policy stimulus, not an original Archive incident capture.
func archiveAVTriggerBody(t *testing.T, index int16) []byte {
	t.Helper()
	_, body, _ := loadAuthoredTriggerReportFixture(t)
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	trigger, err := DecodeTriggerIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	trigger.Sensor = SensorReference{0xa7fdba00, 29, index}
	var writer SchemaBitWriter
	for _, write := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := write(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	result, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestTheArchiveAVPrivateSourceTriggersUseActualAdapterAndWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newArchiveAVServing(t, nil, 0)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "hall"})
		scenes, err := theArchiveSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		input := func(index int16) {
			t.Helper()
			trial.activity.mu.Lock()
			defer trial.activity.mu.Unlock()
			if err := trial.activity.authoredStrikeInput(trial.ctx, trial.sessions[1], SelectedAccountRequest{Kind: SAIncident, Body: archiveAVTriggerBody(t, index)}, scenes); err != nil {
				t.Fatal(err)
			}
		}
		for _, current := range []int32{0, 208} {
			for key, binding := range scenes[current].bindings {
				if key.Key == 0xa7fdba00 && key.Variant == 29 && binding.ReportRole != 0 {
					t.Fatal("private trigger borrowed a public reporter", binding)
				}
			}
		}
		mark := trial.Mark()
		input(34)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 4})
		archiveAVServingClear(t, trial, send, 0, "")
		archiveAVServingKill(t, trial, send, "hall-captain")
		input(33)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 4})
		input(34)
		archiveAVActive(t, trial, mark, 4)
		mark = trial.Mark()
		input(34)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 4})
		input(35)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 7})
		send("strike.interaction", map[string]any{"name": "access"})
		input(36)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 8})
		input(35)
		archiveAVActive(t, trial, mark, 7)
		archiveAVEnter(t, trial, send, "vault", 208)
		input(36)
		archiveAVActive(t, trial, mark, 8)
		mark = trial.Mark()
		input(35)
		input(36)
		trial.AssertNone(t, mark, StorySensorKey{0xa7fdba00, 5, 7}, StorySensorKey{0xa7fdba00, 5, 8})
		if state := archiveAVWriterState(t, trial, 24); state.Marker != SequenceStoppedMarker {
			t.Fatal("Vault admission retained Hall as a second music owner", state)
		}
		if state := archiveAVWriterState(t, trial, 25); state.Marker != SequenceStoppedMarker {
			t.Fatal("threshold speech bypassed actual core deployment", state)
		}
	})
}

func TestTheArchiveAVReplacementRetainsSteadyMusicAndColdNeverInventsPlayback(t *testing.T) {
	for _, current := range []int32{24, 0, 208} {
		scene, err := destinationPackageScene("the-archive", current)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "the-archive", Selection: theArchiveSelection, Role: SelectedAccountPrimaryStream}
		if err := theArchiveDefinition().Mission.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{22, 23, 24, 25} {
			state, ok := core.MissionAuthority[StorySensorKey{0xa7fdba00, 5, index}].(SequenceSensorState)
			if !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
				t.Fatal("cold constructor invented intro, combat or ending", current, index, state)
			}
		}
	}
	synctest.Test(t, func(t *testing.T) {
		earned := archiveAVEarnedCore(t)
		cutoff := earned.runtime.Snapshot().State
		trial, send := newArchiveAVServing(t, cutoff, 208)
		send("strike.interaction", map[string]any{"name": "core"})
		started := archiveAVWriterState(t, trial, 25)
		trial.sessions[1].closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", theArchiveSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(208, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		state, err := decodeRetailPresentationSequence(records[StorySensorKey{0xa7fdba00, 5, 25}])
		if err != nil || !equalRetailPresentationState(started, state, true) {
			t.Fatal("replacement constructor lost retained source arguments/age", state, err)
		}
	})
}

func TestTheArchiveAVIndependentSourceScope(t *testing.T) {
	body, err := os.ReadFile("testdata/the-archive-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Ordinary int    `json:"ordinary_node"`
		Heroic   int    `json:"heroic_node"`
		Scenario string `json:"scenario"`
		Triggers []struct {
			Key    string `json:"key"`
			SHA256 string `json:"sha256"`
			Volume string `json:"volume_key"`
			Raw    string `json:"volume_reference_raw"`
		} `json:"trigger_bindings"`
		Banks map[string]struct {
			SHA256  string `json:"bank_sha256"`
			Choices []struct {
				Controller string `json:"controller"`
				Bit        uint32 `json:"allowed_mask_bit"`
				Evidence   struct {
					Status string `json:"status"`
				} `json:"source_bank_evidence"`
				Paths []struct {
					Node string `json:"audio_node_id"`
				} `json:"paths"`
			} `json:"controller_choice_joins"`
		} `json:"music_banks"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Ordinary != 186 || fixture.Heroic != 187 || fixture.Scenario != "80fe0055" {
		t.Fatal("source fixture mixed activity variants")
	}
	want := map[string]string{"a7fdba00:29:34": "a7fdba003a00002a", "a7fdba00:29:35": "a7fdba003a00002c", "a7fdba00:29:36": "a7fdba003a00002d"}
	for _, trigger := range fixture.Triggers {
		if want[trigger.Key] != trigger.Raw || len(trigger.SHA256) != 64 {
			t.Fatal("source trigger borrowed a different volume", trigger)
		}
		delete(want, trigger.Key)
	}
	if len(want) != 0 {
		t.Fatal("missing independent trigger source", want)
	}
	vault := fixture.Banks["80fe161f"]
	if vault.SHA256 != "5ac2dfc9330654a12f49bcd40dcb79578889725b3dac8700ff1687cfb65cc7ce" ||
		fixture.Banks["80fe161b"].SHA256 != "e401b54aded5bccabc106c0ed2605367318388b419a674bbaf7d66e8287e7ee0" {
		t.Fatal("music bank identity changed")
	}
	wantNodes := map[uint32]string{1: "00000000", 2: "014e2cfe", 4: "1f122bd1", 8: "0b41c9c5", 16: "0b41c9c5"}
	for _, choice := range vault.Choices {
		if choice.Controller != "a7fdba00:5:25" || choice.Evidence.Status != "direct_descriptor_bank" ||
			len(choice.Paths) != 1 || choice.Paths[0].Node != wantNodes[choice.Bit] {
			t.Fatal("Vault choice lost direct source ownership", choice)
		}
		delete(wantNodes, choice.Bit)
	}
	if len(wantNodes) != 0 {
		t.Fatal("missing source music choices", wantNodes)
	}
}
