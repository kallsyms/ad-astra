package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var firewallAVMusic = StorySensorKey{firstFirewallAudio, 5, 0}

func TestFirstFirewallAVSourceChoiceTableAndNativeVolumes(t *testing.T) {
	raw, err := os.ReadFile("testdata/first-firewall-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Sources []struct {
			Tag, SHA256 string
			RawHex      string `json:"raw_hex"`
		}
		Choices []struct {
			Offset int
			Value  uint32
			Family uint8
			Index  uint16
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	var config []byte
	for _, source := range fixture.Sources {
		body, err := hex.DecodeString(source.RawHex)
		sum := sha256.Sum256(body)
		if err != nil || hex.EncodeToString(sum[:]) != source.SHA256 {
			t.Fatal("independent source hash changed", source.Tag, err)
		}
		if source.Tag == "80cc1a4a" {
			config = body
		}
	}
	if len(fixture.Choices) != 5 || len(config) < 620 {
		t.Fatal("incomplete installed spatial argument table")
	}
	for _, choice := range fixture.Choices {
		row := config[choice.Offset:]
		if binary.BigEndian.Uint32(row) != choice.Value || binary.BigEndian.Uint32(row[4:]) != firstFirewallAudio ||
			row[8] != choice.Family || binary.BigEndian.Uint16(row[10:]) != choice.Index {
			t.Fatal("spatial predicate label differs from raw source", choice)
		}
	}
	commands, err := firstFirewallEffects(game.Command{Type: "encounter.activate", Objective: "music/rasputin"}, nil)
	if err != nil || len(commands) != 1 {
		t.Fatal(err)
	}
	key, err := commands[0].sensorKey("first-firewall")
	sequence, ok := commands[0].State.(SequenceSensorState)
	if err != nil || key != firewallAVMusic || !ok || !reflect.DeepEqual(sequence.Arguments, []uint32{31}) {
		t.Fatal("production command lost source identity/complete allowed mask", key, commands, err)
	}
}

// The registered script, source adapters, projector and selected writer run
// normally. Cohort proofs in the driver are declared decoder-boundary inputs;
// they do not claim a retail First Firewall C06/C12 capture.
type firewallAVTrial struct {
	t        *testing.T
	serving  *retailPresentationTrial
	serial   int
	commands []game.Command
}

func newFirewallAVTrial(t *testing.T) *firewallAVTrial {
	t.Helper()
	serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "first-firewall", Selection: firstFirewallSelection, Scenes: map[int]int32{1: 144}})
	if serving.activity.game.Snapshot().ActivityHash != firstFirewallSelection.ActivityHash {
		t.Fatal("registered runtime lost its selected activity hash")
	}
	trial := &firewallAVTrial{t: t, serving: serving}
	trial.scene("bunker", 144)
	trial.send("activity.ready", nil)
	return trial
}

func (trial *firewallAVTrial) drain() {
	trial.t.Helper()
	activity := trial.serving.activity
	state := activity.game.Snapshot().State
	if err := activity.game.Drain(trial.serving.ctx, func(command game.Command) error {
		trial.commands = append(trial.commands, command)
		if command.Type == "activity.complete" || command.Type == "activity.results" || command.Type == "activity.stats" {
			return nil // Investment transactions have independent unchanged regressions.
		}
		return activity.policy.Mission.Project(trial.serving.ctx, activity, command, state)
	}); err != nil {
		trial.t.Fatal("real First Firewall projection", err)
	}
}

func (trial *firewallAVTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	activity := trial.serving.activity
	state := activity.game.Snapshot().State
	for _, key := range []string{"scene", "epoch", "observationEpoch"} {
		field := key
		if key == "epoch" {
			field = "sceneEpoch"
		}
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	if err := activity.game.Dispatch(trial.serving.ctx, game.Event{ID: fmt.Sprintf("firewall-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	trial.drain()
}

func (trial *firewallAVTrial) scene(id string, index int32) {
	trial.t.Helper()
	session := trial.serving.sessions[1]
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		trial.t.Fatal(err)
	}
	clock := session.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(trial.t, session)
	session.restorationWire().restoreSensorClock(clock)
	trial.send("strike.scene.ready", map[string]any{"id": id})
}

func (trial *firewallAVTrial) trigger(name string) {
	trial.t.Helper()
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	session := trial.serving.sessions[1]
	for key, binding := range scenes[session.restorationWire().current.Index].bindings {
		if binding.ID != name {
			continue
		}
		request := gateLordOptionalTriggerRequest(trial.t, session, key, uint32(trial.serial+100))
		activity := trial.serving.activity
		activity.mu.Lock()
		err := activity.input(trial.serving.ctx, session, request)
		activity.mu.Unlock()
		if err != nil {
			trial.t.Fatal("actual source F29 ingress", err)
		}
		return
	}
	trial.t.Fatal("source trigger not found", name)
}

func (trial *firewallAVTrial) defend() {
	trial.t.Helper()
	trial.trigger("bunker")
	trial.scene("vault", 136)
	trial.trigger("console")
	if trial.serving.activity.game.Snapshot().State["phase"] != "waves" {
		trial.t.Fatal("earned source triggers did not begin the puzzle")
	}
}

func (trial *firewallAVTrial) cohort(wave, kind int) {
	trial.t.Helper()
	group := game.FirstFirewallWaveCohorts()[wave][kind]
	actors := map[string]any{}
	serials := make([]int, len(group.Actors))
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	var generation uint32
	for index, name := range group.Actors {
		var actor ActorSensorState
		for key, binding := range scenes[136].bindings {
			if binding.ID == name {
				actor = trial.serving.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
			}
		}
		if !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 || generation != 0 && generation != *actor.Generation {
			trial.t.Fatal("declared cohort proof lacks one current published actor generation", name, actor, generation)
		}
		generation = *actor.Generation
		actors[name] = map[string]any{"generation": generation, "liveSequence": 1, "retiredZeroSequence": 2}
		serials[index] = 1 + wave*16 + kind*8 + index
	}
	trial.send("strike.actor.cohort.dead", map[string]any{"id": group.ID, "trusted": true, "authorityGeneration": generation,
		"actors": actors, "terminalSerials": serials})
}

func (trial *firewallAVTrial) boss() {
	trial.t.Helper()
	trial.defend()
	for wave := range game.FirstFirewallWaveCohorts() {
		trial.cohort(wave, 0)
		trial.cohort(wave, 1)
	}
	if trial.serving.activity.game.Snapshot().State["phase"] != "boss" {
		trial.t.Fatal("four exact finite formations did not release Kandorak")
	}
}

func (trial *firewallAVTrial) killBoss() {
	trial.t.Helper()
	scenes, err := firstFirewallSpec().resolve()
	if err != nil {
		trial.t.Fatal(err)
	}
	session := trial.serving.sessions[1]
	for key, binding := range scenes[136].bindings {
		if binding.ID != "kandorak" {
			continue
		}
		authority := session.selectedCore.MissionAuthority[key].(ActorSensorState)
		for sequence, vitality := range []uint64{14, 0} {
			kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: key, Sequence: uint32(sequence + 1),
				NativeFields: map[int]uint64{0: uint64(*authority.Generation), 8: vitality, 9: 0, 10: 0}}, authority)
			if !accepted || kind != "actor" {
				trial.t.Fatal("source-bound actor getter rejected", kind)
			}
			data["name"] = "kandorak"
			trial.send("strike.actor", data)
			if sequence == 0 {
				trial.send("strike.actor.killed", map[string]any{"name": "kandorak", "authorityGeneration": *authority.Generation,
					"killed": true, "requiresDeathWitness": true, "currentLifetimeSequence": 1, "terminalSerial": 1000})
			}
		}
		return
	}
	trial.t.Fatal("source Kandorak missing")
}

func (trial *firewallAVTrial) sequence(key StorySensorKey, marker uint8, arguments []uint32) retailPresentationObservation {
	trial.t.Helper()
	mark := trial.serving.Mark()
	trial.serving.Refresh(trial.t, 1)
	for _, row := range trial.serving.Observations()[mark:] {
		if row.Key == key && row.State.Marker == marker && (arguments == nil || reflect.DeepEqual(row.State.Arguments, arguments)) {
			return row
		}
	}
	trial.t.Fatal("selected writer omitted expected Firewall sequence", key, marker, arguments)
	return retailPresentationObservation{}
}

func TestFirstFirewallAVMusicRetainsCompleteSpatialMaskAndReplacementAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFirewallAVTrial(t)
		trial.sequence(firewallAVMusic, SequenceStoppedMarker, nil)
		trial.trigger("bunker")
		before := trial.sequence(firewallAVMusic, 0, []uint32{31})
		time.Sleep(time.Second)
		trial.scene("vault", 136)
		trial.trigger("console")
		trial.cohort(0, 0)
		trial.cohort(0, 1)
		trial.send("strike.observation.restarted", nil)
		trial.scene("vault", 136)
		after := trial.sequence(firewallAVMusic, 0, []uint32{31})
		assertRetailPresentationRetainedAge(t, before, after)
		old := trial.serving.sessions[1]
		state := old.selectedCore.MissionAuthority[firewallAVMusic].(SequenceSensorState)
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.serving.main, t.Name()+"/replacement", firstFirewallSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission {
			t.Fatal("did not exercise same-activity new-core replacement")
		}
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(136, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[firewallAVMusic])
		if err != nil || !equalRetailPresentationState(state, retained, true) {
			t.Fatal("replacement constructor lost complete mask/age", state, retained, err)
		}
	})
}

func TestFirstFirewallAVWipeCancellationLegacyResumeAndCommittedRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFirewallAVTrial(t)
		trial.defend()
		before := trial.sequence(firewallAVMusic, 0, []uint32{31})
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		cancelled := trial.sequence(firewallAVMusic, 0, []uint32{31})
		assertRetailPresentationRetainedAge(t, before, cancelled)
		time.Sleep(time.Second)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
		trial.sequence(firewallAVMusic, SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		trial.sequence(firewallAVMusic, SequenceStoppedMarker, nil)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		resumed := trial.sequence(firewallAVMusic, 0, []uint32{31})
		if resumed.State.StartTick <= before.State.StartTick {
			t.Fatal("accepted legacy stop did not restore with fresh age")
		}
		time.Sleep(time.Second)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		mark := trial.serving.Mark()
		state := trial.serving.activity.game.Snapshot().State
		trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		retried := trial.sequence(firewallAVMusic, 0, []uint32{31})
		var markers []uint8
		var headers []uint32
		for _, row := range trial.serving.Observations()[mark:] {
			if row.Key == firewallAVMusic && !row.Refresh {
				markers = append(markers, row.State.Marker)
				headers = append(headers, row.Header)
			}
		}
		if retried.State.StartTick <= resumed.State.StartTick || !reflect.DeepEqual(markers, []uint8{255, 0}) || headers[1] <= headers[0] {
			t.Fatal("committed retry did not apply stop before fresh start", markers, headers)
		}
		trial.scene("route-0", 0)
		trial.sequence(firewallAVMusic, SequenceStoppedMarker, nil)
		mark = trial.serving.Mark()
		trial.send("player.respawned", nil)
		trial.serving.AssertNone(t, mark, firewallAVMusic)
	})
}

func TestFirstFirewallAVOnlyQualifiedTerminalPublishesPowerSoundAndEnding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFirewallAVTrial(t)
		trial.boss()
		light := StorySensorKey{firstFirewallAudio, 5, 2}
		outro := StorySensorKey{firstFirewallAudio, 5, 1}
		trial.sequence(light, SequenceStoppedMarker, nil)
		trial.sequence(outro, SequenceStoppedMarker, nil)
		trial.killBoss()
		trial.sequence(firewallAVMusic, SequenceStoppedMarker, nil)
		before := trial.sequence(light, 0, nil)
		trial.sequence(outro, 0, nil)
		trial.send("strike.observation.restarted", nil)
		trial.send("mission.countdown.elapsed", nil)
		after := trial.sequence(light, 0, nil)
		assertRetailPresentationRetainedAge(t, before, after)
		if trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("presentation gated Results")
		}
	})
}

func TestFirstFirewallAVObserverRestartsOnlyIncompleteFormationProof(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFirewallAVTrial(t)
		trial.defend()
		trial.cohort(0, 0)
		groups := game.FirstFirewallWaveCohorts()[0]
		partial := groups[1].Actors[0]
		scenes, err := firstFirewallSpec().resolve()
		if err != nil {
			t.Fatal(err)
		}
		var active, cleared StorySensorKey
		for key, binding := range scenes[136].bindings {
			if binding.ID == partial {
				active = key
			} else if binding.ID == groups[0].Actors[0] {
				cleared = key
			}
		}
		core := trial.serving.sessions[1].selectedCore
		before := core.MissionAuthority[active].(ActorSensorState)
		for sequence, vitality := range []uint64{14, 0} {
			retired := uint64(sequence)
			kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: active, Sequence: uint32(sequence + 1),
				NativeFields: map[int]uint64{0: uint64(*before.Generation), 8: vitality, 9: 0, 10: retired}}, before)
			if !accepted || kind != "actor" {
				t.Fatal("partial formation getter lacks current published lifetime")
			}
			data["name"] = partial
			trial.send("strike.actor", data)
		}
		trial.send("strike.observation.restarted", nil)
		trial.scene("vault", 136)
		after := core.MissionAuthority[active].(ActorSensorState)
		state := trial.serving.activity.game.Snapshot().State
		if !after.Enabled || *after.Generation <= *before.Generation || core.MissionAuthority[cleared].(ActorSensorState).Enabled ||
			state["clearedCohorts"].(map[string]any)[groups[0].ID] != true || state["wave"] != float64(0) {
			t.Fatal("observer retained invalid partial terminal proof or replayed an earned whole cohort", before, after, state)
		}
		trial.cohort(0, 1)
		for wave := 1; wave < 4; wave++ {
			trial.cohort(wave, 0)
			trial.cohort(wave, 1)
		}
		trial.killBoss()
		trial.send("mission.countdown.elapsed", nil)
		if trial.serving.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("fresh incomplete formation could not finish after observer recovery")
		}
	})
}

func TestFirstFirewallAVLegacyCompletedSnapshotCannotInventEnding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		original := newFirewallAVTrial(t)
		legacy := original.serving.activity.game.Snapshot().State
		legacy["completed"], legacy["phase"], legacy["scene"] = true, "mission_complete", "vault"
		delete(legacy, "musicActive")
		serving := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "first-firewall", Selection: firstFirewallSelection,
			Scenes: map[int]int32{1: 136}, CutoffState: legacy, CutoffEvidence: []string{"Legacy completed state with no earned presentation ownership or retained audio authority."}})
		trial := &firewallAVTrial{t: t, serving: serving}
		trial.send("strike.observation.restarted", nil)
		trial.scene("vault", 136)
		trial.send("mission.countdown.elapsed", nil)
		for _, key := range []StorySensorKey{firewallAVMusic, {firstFirewallAudio, 5, 1}, {firstFirewallAudio, 5, 2}} {
			trial.sequence(key, SequenceStoppedMarker, nil)
		}
	})
}

func TestFirstFirewallAVRuntimeDriver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newFirewallAVTrial(t)
		var emissions, steps []map[string]any
		previous := 0
		record := func(id string) {
			state := trial.serving.activity.game.Snapshot().State
			steps = append(steps, map[string]any{"id": id, "phase": state["phase"], "wave": state["wave"]})
			rows := trial.serving.Observations()
			for _, row := range rows[previous:] {
				if row.Refresh {
					continue
				}
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index),
					"marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "header": row.Header,
					"source": id, "scene": state["scene"], "time_us": len(steps) * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
			previous = len(rows)
		}
		record("bunker-admission")
		trial.trigger("bunker")
		record("earned-bunker-entry")
		trial.scene("vault", 136)
		record("vault-admission")
		trial.trigger("console")
		record("earned-console")
		for wave := range game.FirstFirewallWaveCohorts() {
			trial.cohort(wave, 0)
			trial.cohort(wave, 1)
			record(fmt.Sprintf("qualified-formation-%d", wave+1))
		}
		trial.killBoss()
		record("qualified-kandorak-terminal")
		trial.send("mission.countdown.elapsed", nil)
		record("results")
		counts := map[string]int{}
		for _, command := range trial.commands {
			counts[command.Type]++
		}
		if trial.serving.activity.game.Snapshot().State["phase"] != "postgame" || counts["activity.complete"] != 1 || counts["activity.results"] != 1 {
			t.Fatal("ordinary registered route did not reach Results exactly once", counts)
		}
		raw, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "steps": steps,
			"gameplay_checks": map[string]bool{"results": true, "completion_once": true, "results_once": true},
			"limits":          []string{"Actual registered script, source trigger adapters, projector and selected writer. Cohort and boss terminals are declared admitted decoder-boundary contracts.", "Synthetic clocks are not registered to video; no audible playback or quest transaction score."}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_AUDIO_RUNTIME_JSON=%s", raw)
	})
}
