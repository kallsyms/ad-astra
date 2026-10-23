package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type scourgeAVTrial struct {
	*retailPresentationTrial
	serial uint32
}

func newScourgeAVTrial(t *testing.T, cutoff map[string]any, current int32, sensorEpoch ...byte) *scourgeAVTrial {
	t.Helper()
	options := retailPresentationOptions{
		Kind: "scourge-of-winter", Selection: scourgeOfWinterSelection, Scenes: map[int]int32{1: current},
		CutoffState: cutoff, OwnerCharacterKey: 0x2000000011f35ec8,
		CutoffEvidence: []string{"Registered earned policy; declared decoder-boundary stimuli are not original Scourge capture packets"},
	}
	if len(sensorEpoch) > 1 {
		t.Fatal("one captured primary stream epoch is required")
	}
	if len(sensorEpoch) == 1 {
		options.SensorEpochs = map[int]byte{1: sensorEpoch[0]}
		options.CutoffEvidence = append(options.CutoffEvidence, "Declared original native getter prefix; packet bytes remain unchanged")
	}
	trial := &scourgeAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, options), serial: 1000}
	trial.activity.startedAt = time.Now()
	primary := trial.sessions[1]
	clock := primary.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	primary.restorationWire().restoreSensorClock(clock)
	// Normal selected-service and successful world-rank publication premises.
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-trial.main.outbound:
				err := trial.main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return trial
}

func (trial *scourgeAVTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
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
	data["sequence"] = trial.serial
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("scourge-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *scourgeAVTrial) enter(t *testing.T, id string, current int32) {
	t.Helper()
	primary := trial.sessions[1]
	wire := primary.restorationWire()
	wire.current = &bubbleReference{Index: current, Ordinal: current, Kind: 1}
	primary.selectedCore.PhaseScenes.observeCurrent(*wire.current)
	if _, err := primary.selectedCore.buildDestinationSensorSnapshot(current, true, true); err != nil {
		t.Fatal(err)
	}
	clock := wire.sensorClock()
	admitStrikePresentationSceneForTest(t, primary)
	wire.restoreSensorClock(clock)
	trial.send(t, "strike.scene.ready", map[string]any{"id": id})
}

func (trial *scourgeAVTrial) input(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(err)
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("actual registered native-input adapter", err)
	}
}

// Source-identity relocation through the real incident codec. The native layout
// comes from an independent captured trigger; these are not original188 bytes.
func (trial *scourgeAVTrial) trigger(t *testing.T, registry uint32, index int16) {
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
	trial.serial++
	trigger.Header.Serial = trial.serial
	trigger.Sensor = SensorReference{registry, 29, index}
	var writer SchemaBitWriter
	for _, encode := range []func(*SchemaBitWriter) error{trigger.Header.write, trigger.Player.write, trigger.Sensor.write} {
		if err := encode(&writer); err != nil {
			t.Fatal(err)
		}
	}
	writer.WriteUint(uint64(trigger.Unknown48), 32)
	incident.Payload = writer.Bytes()
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, raw, 0))
}

func scourgeAVKey(t *testing.T, registry uint32, family int, name string) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Role: 1, Registry: registry, Family: family, Name: name}).sensorKey("scourge-of-winter")
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (trial *scourgeAVTrial) music(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{scourgeNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("actual selected writer omitted music authority", index)
	return SequenceSensorState{}
}

func (trial *scourgeAVTrial) active(t *testing.T, mark, index int) {
	t.Helper()
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{scourgeNarrative, 5, index}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			return
		}
	}
	t.Fatal("no successful live writer activation", index)
}

func (trial *scourgeAVTrial) quota(t *testing.T, registry uint32, name string, consumed []int) {
	t.Helper()
	key := scourgeAVKey(t, registry, 1, name)
	value, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
	if !ok || value.Generation == nil || *value.Generation == 0 || value.DesiredMemberCounts == nil {
		t.Fatal("quota lacks current actual allocation", name, value)
	}
	quota := make([]int, len(*value.DesiredMemberCounts))
	positive := false
	for index, count := range *value.DesiredMemberCounts {
		quota[index] = int(count)
		positive = positive || count > 0
	}
	if !positive {
		return
	}
	if consumed == nil {
		consumed = quota
	}
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": *value.Generation,
		"authorityGeneration": *value.Generation, "quota": quota, "consumedByTemplate": consumed})
}

func (trial *scourgeAVTrial) clear(t *testing.T, index int, except string) {
	t.Helper()
	registry := scourgeDock
	if index == 2 {
		registry = scourgeKetch
	}
	names := make([]string, 0, len(scourgeAVQuotas[index]))
	for name := range scourgeAVQuotas[index] {
		if name != except {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		trial.quota(t, registry, name, nil)
	}
}

func (trial *scourgeAVTrial) kill(t *testing.T, id string) {
	t.Helper()
	var source scourgeFixedActor
	for _, candidate := range scourgeActors {
		if candidate.ID == id {
			source = candidate
		}
	}
	key := scourgeAVKey(t, source.Registry, 2, source.Name)
	actor, ok := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
	if !ok || !actor.Enabled || actor.Generation == nil {
		t.Fatal("fixed terminal lacks current actual allocation", id, actor)
	}
	data := map[string]any{"name": id, "generation": *actor.Generation, "authorityGeneration": *actor.Generation,
		"bodyVitality": 12, "retired": false}
	trial.send(t, "strike.actor", data)
	trial.send(t, "strike.actor.killed", map[string]any{"name": id, "authorityGeneration": *actor.Generation,
		"killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	data["bodyVitality"], data["retired"] = 0, true
	trial.send(t, "strike.actor", data)
}

func scourgeAVEarnedKetch(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, scourgeOfWinterDefinition(), scourgeOfWinterSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "lair"})
	for _, name := range []string{"guard-rifle", "guard-blade-1", "guard-blade-2"} {
		trial.killFixed(184, name)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "cinders"})
	trial.send("strike.trigger", map[string]any{"name": "dock"})
	scourgeAVClear(trial, 0)
	scourgeAVClear(trial, 1)
	trial.send("strike.scene.ready", map[string]any{"id": "ketch"})
	trial.send("strike.trigger", map[string]any{"name": "ketch-entry"})
	return trial
}

func TestScourgeOfWinterAVFullWriterFlowUsesSpatialMusicAndFixedTerminals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newScourgeAVTrial(t, nil, 24)
		trial.send(t, "activity.ready", nil)
		mark := trial.Mark()
		trial.send(t, "strike.scene.ready", map[string]any{"id": "headlands"})
		trial.active(t, mark, 4)
		intro := trial.music(t, 0)
		trial.enter(t, "ember-caves", 72)
		if state := trial.music(t, 0); !equalRetailPresentationState(intro, state, true) {
			t.Fatal("travel restarted the finite intro", intro, state)
		}
		trial.trigger(t, scourgeNarrative, 18)
		trial.active(t, mark, 5)
		trial.trigger(t, scourgeNarrative, 17)
		trial.active(t, mark, 6)
		trial.enter(t, "lair", 184)
		trial.trigger(t, scourgeNarrative, 19)
		trial.active(t, mark, 7)
		trial.trigger(t, scourgeLair, 22)
		trial.trigger(t, scourgeNarrative, 25)
		if state := trial.music(t, 1); state.Marker != SequenceStoppedMarker {
			t.Fatal("pre-Guard input started dock music", state)
		}
		trial.kill(t, "guard-rifle")
		trial.kill(t, "guard-blade-1")
		trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 8})
		trial.kill(t, "guard-blade-2")
		trial.active(t, mark, 8)
		if trial.activity.game.Snapshot().State["phase"] != "find-draksis" {
			t.Fatal("optional support became a Guard-clear speech/progression gate")
		}
		trial.trigger(t, scourgeNarrative, 25)
		dock := trial.music(t, 1)
		if dock.Marker != 0 || !reflect.DeepEqual(dock.Arguments, []uint32{2}) {
			t.Fatal("source dock-start did not select its declared choice", dock)
		}
		trial.enter(t, "cinders", 48)
		trial.trigger(t, scourgeMission, 21)
		objectiveKey := scourgeAVKey(t, scourgeMission, 32, "phase_ketch_infiltrate.pf_infiltrate_ketch._player_objective")
		objective, ok := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, objectiveKey).(PlayerObjectiveState)
		if !ok || objective.Phase != 3 || objective.Waypoints == nil || objective.Waypoints[0].Target.Index != 30 ||
			trial.activity.game.Snapshot().State["phase"] != "find-draksis" {
			t.Fatal("earned dock input omitted the early ship objective or bypassed its separate quota gate", objective)
		}
		trial.trigger(t, scourgeNarrative, 26)
		if state := trial.music(t, 1); !reflect.DeepEqual(state.Arguments, []uint32{4}) || state.StartTick != dock.StartTick {
			t.Fatal("lower dock source restarted the music age", state)
		}
		trial.trigger(t, scourgeNarrative, 27)
		if state := trial.music(t, 1); !reflect.DeepEqual(state.Arguments, []uint32{8}) || state.StartTick != dock.StartTick {
			t.Fatal("ramp source lost its declared mask/retained age", state)
		}
		trial.clear(t, 0, "")
		trial.clear(t, 1, "")
		trial.enter(t, "ketch", 88)
		if state := trial.music(t, 1); state.Marker != SequenceStoppedMarker {
			t.Fatal("Ketch admission left the dock owner active", state)
		}
		trial.trigger(t, scourgeNarrative, 29)
		if state := trial.music(t, 2); state.Marker != SequenceStoppedMarker {
			t.Fatal("music bypassed the existing Ketch-entry gate", state)
		}
		trial.trigger(t, scourgeMission, 22)
		trial.active(t, mark, 11)
		trial.trigger(t, scourgeNarrative, 28)
		ketch := trial.music(t, 2)
		if ketch.Marker != 0 || !reflect.DeepEqual(ketch.Arguments, []uint32{1}) {
			t.Fatal("Ketch start did not retain its authored silent choice", ketch)
		}
		trial.trigger(t, scourgeNarrative, 29)
		trial.clear(t, 2, "")
		trial.trigger(t, scourgeNarrative, 30)
		if state := trial.music(t, 2); !reflect.DeepEqual(state.Arguments, []uint32{4}) || state.StartTick != ketch.StartTick {
			t.Fatal("upper stair lost source predicate/retained age", state)
		}
		trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 14})
		trial.trigger(t, scourgeMission, 23)
		trial.active(t, mark, 14)
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("throne entry replaced Draksis's current-life terminal")
		}
		mark = trial.Mark()
		trial.send(t, "strike.actor", map[string]any{"name": "draksis", "generation": 999, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
		trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 16})
		trial.kill(t, "draksis")
		trial.active(t, mark, 16)
		if state := trial.music(t, 2); state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("qualified death failed to release the native ending", state)
		}
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("actual registered death/completion drain failed")
		}
		mark = trial.Mark()
		trial.send(t, "strike.observation.restarted", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "ketch"})
		trial.trigger(t, scourgeMission, 23)
		trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 14}, StorySensorKey{scourgeNarrative, 5, 16})
		trial.send(t, "mission.countdown.elapsed", nil)
		if trial.activity.game.Snapshot().State["phase"] != "postgame" {
			t.Fatal("actual registered Results/reward projection failed")
		}
	})
}

func TestScourgeOfWinterAVRestoreRetainsPartialPopulationAndMusicRetrySeparatesAttempts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := scourgeAVEarnedKetch(t)
		cutoff := earned.runtime.Snapshot().State
		cutoff["scene"] = ""
		trial := newScourgeAVTrial(t, cutoff, 88)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "ketch"})
		trial.trigger(t, scourgeNarrative, 29)
		music := trial.music(t, 2)
		trial.quota(t, scourgeKetch, "sq_equipment01", []int{1, 0})
		trial.clear(t, 2, "sq_equipment01")
		key := scourgeAVKey(t, scourgeKetch, 1, "sq_equipment01")
		before := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		trial.send(t, "strike.observation.restarted", nil)
		if state := trial.music(t, 2); !equalRetailPresentationState(music, state, true) {
			t.Fatal("temporary unknown scene stopped earned music", state)
		}
		trial.send(t, "strike.scene.ready", map[string]any{"id": "ketch"})
		after := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if !reflect.DeepEqual(before.Generation, after.Generation) || !reflect.DeepEqual(before.SpawnSeed, after.SpawnSeed) {
			t.Fatal("observation restore restarted surviving interior actors", before, after)
		}
		trial.quota(t, scourgeKetch, "sq_equipment01", []int{1, 0})
		trial.trigger(t, scourgeMission, 23)
		if trial.activity.game.Snapshot().State["phase"] != "assault-throne" {
			t.Fatal("partial resumed quota fabricated the remaining death")
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 700, "character": "guardian"})
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if state := trial.music(t, 2); !equalRetailPresentationState(music, state, true) {
			t.Fatal("cancellable wipe restarted music", state)
		}
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "serial": 701, "character": "guardian"})
		state := trial.activity.game.Snapshot().State
		trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		retry := trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		if *retry.Generation <= *before.Generation || reflect.DeepEqual(retry.SpawnSeed, before.SpawnSeed) {
			t.Fatal("accepted retry retained the previous live attempt", before, retry)
		}
		if state := trial.music(t, 2); state.Marker != 0 || state.StartTick <= music.StartTick {
			t.Fatal("accepted retry failed release/new playback age", state)
		}
		trial.quota(t, scourgeKetch, "sq_equipment01", nil)
		if trial.activity.game.Snapshot().State["phase"] != "kill-draksis" {
			t.Fatal("fresh remaining quota lost earned prior groups/throne input")
		}
		trial.sessions[1].closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", scourgeOfWinterSelection, 5678)
		defer replacement.selectedCore.Publication.stop()
		prior := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{scourgeNarrative, 5, 2}].(SequenceSensorState)
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(88, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[StorySensorKey{scourgeNarrative, 5, 2}])
		if err != nil || !equalRetailPresentationState(prior, retained, true) {
			t.Fatal("primary replacement lost complete music vector/age", retained, err)
		}
	})
}

// The independent ordinary terminal layout is relocated only by the decoded
// victim identity, map and serial. It is representative native input, not a
// claim that this packet was captured in activity188.
func scourgeAVNativeTerminal(t *testing.T, source []byte, actor scourgeFixedActor, serial uint32) SelectedAccountRequest {
	t.Helper()
	incident, err := DecodeStoryIncident(source)
	if err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(incident.Payload)
	readCombatContext(reader)
	readCombatActor(reader)
	reader.u(3)
	if !reader.bit() {
		t.Fatal("independent victim has no combatant identity")
	}
	combatantOffset := reader.Position
	reader.u(32)
	reader.u(3)
	reader.u(2)
	reader.u(6)
	reader.u(2)
	if reader.bit() {
		reader.u(32)
	}
	if !reader.bit() {
		t.Fatal("independent victim has no member identity")
	}
	memberOffset := reader.Position
	reader.u(32)
	if reader.err != nil {
		t.Fatal(reader.err)
	}
	writeMSBUintBits(incident.Payload, combatantOffset, 32, uint64(actor.Combatant))
	writeMSBUintBits(incident.Payload, memberOffset, 32, uint64(actor.Member))
	report, err := DecodeCombatIncident(incident)
	if err != nil || !authoredStrikeOrdinaryActorKillReport(incident, report) ||
		*report.Victim.Identity.CombatantNameHash != actor.Combatant || *report.Victim.Unknown10 != actor.Member {
		t.Fatal("source identity failed complete native decoding", err)
	}
	raw, err := incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return risingTideEncodeTerminalContext(t, raw, actor.Map, serial)
}

func TestScourgeOfWinterAVNativeGuardTerminalsRequireAllThreeCurrentLives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := loadDarkbladeTerminalFixture(t)
		raw, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
		if err != nil {
			t.Fatal(err)
		}
		trial := newScourgeAVTrial(t, nil, 184)
		trial.send(t, "activity.ready", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "lair"})
		mark := trial.Mark()
		for index, source := range scourgeActors[:3] {
			key := scourgeAVKey(t, source.Registry, 2, source.Name)
			actor := trial.sessions[1].selectedCore.MissionAuthority[key].(ActorSensorState)
			if !actor.Enabled || actor.Generation == nil {
				t.Fatal("fixed source actor has no current published life", source.ID, actor)
			}
			sense := func(sequence uint32, vitality uint64, retired bool) {
				body := aKellRisingActorSense(t, key, *actor.Generation, sequence, vitality, retired)
				writeMSBUintBits(body, 0, 10, uint64(trial.sessions[1].restorationWire().sensorEpoch)<<1)
				trial.input(t, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAKind06, body, 0))
			}
			sense(100, 14, false)
			if index == 0 {
				unowned := source
				unowned.Member ^= 1
				trial.input(t, scourgeAVNativeTerminal(t, raw, unowned, 500))
				actors := trial.activity.game.Snapshot().State["actors"].(map[string]any)
				if actors[source.ID].(map[string]any)["killReported"] == true {
					t.Fatal("different victim member acquired the fixed Guard's terminal")
				}
			}
			request := scourgeAVNativeTerminal(t, raw, source, uint32(600+index))
			trial.input(t, request)
			trial.input(t, request)
			sense(101, 0, true)
			if index < 2 {
				trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 8})
				if trial.activity.game.Snapshot().State["guardsCleared"] == true {
					t.Fatal("a partial or duplicate native terminal cleared all Guards")
				}
			}
		}
		trial.active(t, mark, 8)
		if trial.activity.game.Snapshot().State["phase"] != "find-draksis" {
			t.Fatal("three independent qualified Guard lives failed to advance")
		}
	})
}

func TestScourgeOfWinterAVNativeTriggerAdmissionRejectsUncommittedAndForeignInputs(t *testing.T) {
	for _, name := range []string{"unpublished", "foreign selection", "pending load", "old player load", "prepared enable"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newScourgeAVTrial(t, nil, 72)
				trial.send(t, "activity.ready", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": "ember-caves"})
				core := trial.sessions[1].selectedCore
				var restore func()
				switch name {
				case "unpublished":
					core.Published = false
					restore = func() { core.Published = true }
				case "foreign selection":
					prior := trial.activity.selection
					trial.activity.selection = DirectorSelection{}
					restore = func() { trial.activity.selection = prior }
				case "pending load":
					prior := core.Load.GoalPhase
					core.Load.GoalPhase = 2
					restore = func() { core.Load.GoalPhase = prior }
				case "old player load":
					playerKey := core.primaryPlayerSensorKey()
					prior := core.Senses[playerKey]
					stale := prior
					stale.LoadEpoch ^= 1
					core.Senses[playerKey] = stale
					restore = func() { core.Senses[playerKey] = prior }
				case "prepared enable":
					commands := []storySensorCommand{primarySensorCommand(scourgeNarrative, "pt_vn06_010_25", 29, TriggerInitialState{})}
					if err := trial.activity.projectStoryCommands(trial.ctx, "published-disable", commands); err != nil {
						t.Fatal(err)
					}
					// Prepare a real immutable enable plan whose selected write
					// fails. Its authority must not replace the written disable.
					commands[0].State = TriggerInitialState{Enabled: true}
					trial.connections[1].fail.Store(true)
					if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err == nil {
						t.Fatal("control did not fail the selected enable write")
					}
					restore = func() {
						trial.connections[1].fail.Store(false)
						if err := trial.activity.projectStoryCommands(trial.ctx, "unwritten-enable", commands); err != nil {
							t.Fatal(err)
						}
					}
				}
				mark := trial.Mark()
				trial.trigger(t, scourgeNarrative, 18)
				trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 5})
				restore()
				trial.trigger(t, scourgeNarrative, 18)
				trial.active(t, mark, 5)
			})
		})
	}
}

func TestScourgeOfWinterAVLegacyRestoreDoesNotInventFiniteSpeechOrIntro(t *testing.T) {
	for _, phase := range []string{"guard-clear", "boss-admission", "victory"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				earned := scourgeAVEarnedKetch(t)
				if phase != "guard-clear" {
					scourgeAVClear(earned, 2)
					earned.send("strike.trigger", map[string]any{"name": "throne"})
				}
				if phase == "victory" {
					earned.killFixed(88, "draksis")
				}
				cutoff := earned.runtime.Snapshot().State
				current, scene, occurrence := int32(88), "ketch", int16(29)
				switch phase {
				case "guard-clear":
					// The old save contains historical terminals but has not
					// yet reconciled its phase flag. A fresh callback may repair
					// progression, not claim new ownership of those old deaths.
					current, scene, occurrence = 184, "lair", 19
					cutoff["guardsCleared"], cutoff["boardingCleared"], cutoff["ketchEntered"] = false, false, false
					cutoff["phase"] = "kell-guard"
				case "boss-admission":
					cutoff["interiorCleared"], cutoff["phase"] = false, "assault-throne"
				case "victory":
					cutoff["completed"], cutoff["phase"] = false, "kill-draksis"
				}
				for key := range cutoff {
					if strings.HasPrefix(key, "presentation") || strings.HasPrefix(key, "music") {
						cutoff[key] = nil
					}
				}
				cutoff["scene"] = ""
				trial := newScourgeAVTrial(t, cutoff, current)
				mark := trial.Mark()
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				trial.trigger(t, scourgeNarrative, occurrence)
				trial.send(t, "strike.observation.restarted", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": scene})
				trial.enter(t, "headlands", 24)
				trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 8},
					StorySensorKey{scourgeNarrative, 5, 14}, StorySensorKey{scourgeNarrative, 5, 16})
				for _, row := range trial.Observations()[mark:] {
					if row.Key == (StorySensorKey{scourgeNarrative, 5, 0}) && row.State.Marker == 0 {
						t.Fatal("legacy reconciliation invented a fresh intro", row)
					}
				}
			})
		})
	}
}

func TestScourgeOfWinterAVStoppedIntroDoesNotReturnWithHeadlands(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newScourgeAVTrial(t, nil, 24)
		trial.send(t, "activity.ready", nil)
		trial.send(t, "strike.scene.ready", map[string]any{"id": "headlands"})
		if state := trial.music(t, 0); state.Marker != 0 {
			t.Fatal("fresh arrival omitted intro", state)
		}
		trial.enter(t, "ketch", 88)
		if state := trial.music(t, 0); state.Marker != SequenceStoppedMarker {
			t.Fatal("committed departure did not release intro", state)
		}
		mark := trial.Mark()
		trial.enter(t, "headlands", 24)
		trial.AssertNone(t, mark, StorySensorKey{scourgeNarrative, 5, 0}, StorySensorKey{scourgeNarrative, 5, 4})
		if state := trial.music(t, 0); state.Marker != SequenceStoppedMarker {
			t.Fatal("later travel reintroduced stopped finite intro", state)
		}
	})
}

func TestScourgeOfWinterAVEncounterRetryCannotReplayFiniteArrivalIntro(t *testing.T) {
	for _, mode := range []string{"committed retry", "legacy interruption"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newScourgeAVTrial(t, nil, 24)
				trial.send(t, "activity.ready", nil)
				trial.send(t, "strike.scene.ready", map[string]any{"id": "headlands"})
				trial.enter(t, "lair", 184)
				intro := trial.music(t, 0)
				mark := trial.Mark()
				death := map[string]any{"kind": "death", "solo": true, "serial": 900, "character": "guardian"}
				if mode == "committed retry" {
					death["checkpointWipe"] = true
				}
				trial.send(t, "combat.report", death)
				if mode == "committed retry" {
					if state := trial.music(t, 0); !equalRetailPresentationState(intro, state, true) {
						t.Fatal("uncommitted retry changed the retained intro", state)
					}
					state := trial.activity.game.Snapshot().State
					trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
				} else {
					trial.send(t, "player.respawned", nil)
				}
				if state := trial.music(t, 0); state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
					t.Fatal("encounter retry replayed arrival playlist", state)
				}
				for _, row := range trial.Observations()[mark:] {
					if !row.Refresh && row.Key == (StorySensorKey{scourgeNarrative, 5, 0}) && row.State.Marker == 0 {
						t.Fatal("retry published a second finite intro", row)
					}
				}
			})
		})
	}
}
