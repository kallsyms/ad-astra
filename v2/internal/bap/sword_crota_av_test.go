package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The complete registered policy, projection and selected writer run below.
// Gameplay events are admitted decoder-boundary premises, not retail packets
// or a claim that the client traversed the physical room.
type swordCrotaAVTrial struct {
	*retailPresentationTrial
	serial           int
	publishedCohorts map[string][2]uint64
}

func newSwordCrotaAVTrial(t *testing.T, owners ...uint64) *swordCrotaAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &swordCrotaAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "sword-crota", OwnerCharacterKey: owner, Selection: swordCrotaSelection, Scenes: map[int]int32{1: 16, 2: 16},
	})}
	trial.activity.selection = swordCrotaSelection
	trial.activity.startedAt = time.Now()
	// Full completion needs the normal persisted launch identity, which the
	// bounded presentation fixture ordinarily omits.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = swordCrotaSelection.ActivityHash
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = snapshot.ActivityHash
	launch, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.DefinitionHash = launch.Snapshot().DefinitionHash
	snapshot.Revision++
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, encoded, []byte(`{"type":"test.normal-director-launch"}`)); err != nil {
		t.Fatal(err)
	}
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	primary := trial.sessions[1]
	trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	account, character, err := trial.main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, trial.main, account, character)
	trial.main.outbound = make(chan outboundBatch, 8)
	trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(t.Context())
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

func (trial *swordCrotaAVTrial) send(t *testing.T, kind string, values map[string]any) {
	t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.activity.game.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[stateKey]
		}
	}
	if _, exists := data["sequence"]; !exists {
		data["sequence"] = trial.serial
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("sword-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *swordCrotaAVTrial) enter(t *testing.T, name string, index int32) {
	t.Helper()
	session := trial.sessions[1]
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	if _, err := core.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), core.primaryPlayerSensorKey(), index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err := trial.activity.input(trial.ctx, session, request)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *swordCrotaAVTrial) clear(t *testing.T, name string, counts []int) {
	t.Helper()
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
}

func (trial *swordCrotaAVTrial) destroy(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func (trial *swordCrotaAVTrial) claim(t *testing.T) {
	t.Helper()
	trial.send(t, "strike.object", map[string]any{"name": "sword", "generation": 1, "authorityGeneration": 1, "hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true, "parentCharacterKey": fmt.Sprintf("%016x", trial.sessions[1].selectedCore.Join.Identity.CharacterKey), "parentPlayerSensor": map[string]any{"registry": uint32(0x4786c0e0), "family": 12, "index": 5}})
}

func (trial *swordCrotaAVTrial) publication(t *testing.T) (map[string]bool, map[string][]int16) {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch(rows)
	if err := session.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	if err := trial.record(1, messages); err != nil {
		t.Fatal(err)
	}
	actors, groups := map[string]bool{}, map[string][]int16{}
	trial.publishedCohorts = map[string][2]uint64{}
	scene, err := destinationPackageScene("sword-crota", 96)
	if err != nil {
		t.Fatal(err)
	}
	actorNames := map[int]string{}
	for _, actor := range swordCrotaFixedActors {
		binding, err := scene.sensorNamed("502ef696", actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		actorNames[binding.Index] = actor.ID
	}
	for _, message := range messages {
		row, err := ParseSelectedAccountResponse(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != swordCrotaRoom || record.Bits <= 2 {
				continue
			}
			if record.Key.Variant == 2 && actorNames[record.Key.Index] != "" {
				r := newBubbleReader(record.Data)
				r.bit()
				if !r.bit() {
					t.Fatal("missing published actor authority")
				}
				// Read the independently recovered80800868 authority prefix:
				// optional31-bit generation, biased2/3-bit enums, Enabled.
				// The existing actor fixture reader validates the whole body.
				if _, err := readDevilsLairActorAuthority(record.initialSensorRecord); err != nil {
					t.Fatal(err)
				}
				if r.bit() {
					r.u(31)
				}
				r.u(2)
				r.u(3)
				actors[actorNames[record.Key.Index]] = r.bit()
			}
			if record.Key.Variant == 1 {
				r := newBubbleReader(record.Data)
				r.bit()
				if !r.bit() {
					continue
				}
				fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
				if err != nil {
					t.Fatal("independent squad schema scan", err)
				}
				if !fields[3].Present {
					continue
				}
				for _, sensor := range scene.Sensors {
					if sensor.Key == "502ef696" && sensor.Variant == 1 && sensor.Index == record.Key.Index {
						groups[sensor.Name] = feedbackSquadCounts(t, record.initialSensorRecord)
						if fields[5].Present && fields[6].Present {
							trial.publishedCohorts[sensor.Name] = [2]uint64{fields[5].Value, fields[6].Value}
						}
						break
					}
				}
			}
		}
	}
	return actors, groups
}

func TestSwordCrotaAVRuntimeLedger(t *testing.T) {
	trial := newSwordCrotaAVTrial(t)
	var steps []map[string]any
	record := func(label string) {
		t.Helper()
		actors, groups := trial.publication(t)
		state := trial.activity.game.Snapshot().State
		steps = append(steps, map[string]any{"id": label, "phase": state["phase"], "actors": actors, "groups": groups, "step_index": trial.serial})
	}
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "hellmouth", 16)
	trial.send(t, "strike.trigger", map[string]any{"name": "henge"})
	trial.send(t, "strike.quest.kill", map[string]any{"name": "banuk", "combatantHash": swordCrotaBanuk, "authorityGeneration": 1})
	trial.clear(t, "banuk", []int{2, 1})
	trial.enter(t, "gatehouse", 96)
	trial.send(t, "strike.trigger", map[string]any{"name": "overlook-exit"})
	record("gatehouse-entry")
	trial.destroy(t, "overlook-knight")
	trial.destroy(t, "wizard")
	trial.clear(t, "sq_chainroom_melee1", []int{1, 1})
	trial.clear(t, "sq_chainroom_support1", []int{1})
	// The intake had the wave0 groups here. Keep those attempted observations
	// in the common driver so the before/after ledger shows the changed gate.
	trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
	trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
	record("sword-available")
	trial.claim(t)
	record("sword-held")
	trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
	trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
	record("practice-complete")
	for _, prince := range []string{"prince-1", "prince-2", "prince-3"} {
		trial.destroy(t, prince)
		record(prince + "-terminal")
	}
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("three earned actual terminal witnesses did not complete", trial.activity.game.Snapshot().State)
	}
	var emissions []map[string]any
	for _, row := range trial.Observations() {
		if row.Key.Key != swordCrotaHelper {
			continue
		}
		emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "refresh": row.Refresh, "clock_kind": "unregistered_contract_clock"})
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_projector_selected_writer", "steps": steps, "presentation_emissions": emissions, "limits": []string{"Admitted decoder-boundary gameplay premises; no native movement or audible acceptance", "Contract steps have no video clock registration"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}

func swordCrotaAVIntro(t *testing.T, owners ...uint64) *swordCrotaAVTrial {
	t.Helper()
	trial := newSwordCrotaAVTrial(t, owners...)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "hellmouth", 16)
	trial.send(t, "strike.quest.kill", map[string]any{"name": "banuk", "combatantHash": swordCrotaBanuk, "authorityGeneration": 1})
	trial.clear(t, "banuk", []int{2, 1})
	trial.enter(t, "gatehouse", 96)
	trial.destroy(t, "overlook-knight")
	trial.destroy(t, "wizard")
	trial.clear(t, "sq_chainroom_melee1", []int{1, 1})
	trial.clear(t, "sq_chainroom_support1", []int{1})
	if trial.activity.game.Snapshot().State["phase"] != "claim-sword" {
		t.Fatal("current pre-sword cohorts did not earn relic")
	}
	return trial
}

func (trial *swordCrotaAVTrial) music(t *testing.T, marker uint8, mask uint32, previous *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.publication(t)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{swordCrotaHelper, 5, 1}) {
			continue
		}
		state := row.State
		if state.Marker != marker || marker == 0 && (!reflect.DeepEqual(state.Arguments, []uint32{mask}) || state.StartTick < 0) || marker == SequenceStoppedMarker && state.StartTick != -1 {
			t.Fatal("wrong actual climax authority", row)
		}
		if previous != nil && state.StartTick != previous.StartTick {
			t.Fatal("argument-only/retained publication changed active age", previous, state)
		}
		return state
	}
	t.Fatal("forced actual writer omitted climax controller")
	return SequenceSensorState{}
}

func (trial *swordCrotaAVTrial) stage(t *testing.T, current int) map[string][]int16 {
	t.Helper()
	actors, groups := trial.publication(t)
	if len(actors) != 5 {
		t.Fatal("forced Gatehouse writer omitted fixed actor authorities", actors)
	}
	for i := 1; i <= 3; i++ {
		name := fmt.Sprintf("prince-%d", i)
		if actors[name] != (current == i) {
			t.Fatal("writer enabled an unearned or cleared Prince", current, actors)
		}
	}
	return groups
}

func (trial *swordCrotaAVTrial) destroyCurrent(t *testing.T, name string) {
	t.Helper()
	scene, err := destinationPackageScene("sword-crota", 96)
	if err != nil {
		t.Fatal(err)
	}
	var generation uint32
	for _, actor := range swordCrotaFixedActors {
		if actor.ID != name {
			continue
		}
		sensor, err := scene.sensorNamed("502ef696", actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		state := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{swordCrotaRoom, 2, sensor.Index}].(ActorSensorState)
		if state.Generation == nil {
			t.Fatal("actor lacks its allocated generation")
		}
		generation = *state.Generation
	}
	if generation == 0 {
		t.Fatal("no earned actor generation", name)
	}
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 0, "retired": true})
}

func TestSwordCrotaAVSourceSeparatesPreSwordPracticeAndNumberedPrinceIdentities(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261022-sword-crota-av/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Key             string
			Variant, Index  int
			Name            string
			SquadDefinition string `json:"squad_definition"`
			Members         []publicSquadMember
		}
		Schedule struct {
			Order  []string `json:"prince_order"`
			Guides []string `json:"independent_guides"`
		} `json:"retail_schedule"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Schedule.Guides) != 2 || !reflect.DeepEqual(source.Schedule.Order, []string{"prince-1", "prince-2", "prince-3"}) {
		t.Fatal("missing independent reconstruction contract")
	}
	for _, stage := range swordCrotaSupportStages {
		for _, encounter := range swordCrotaSupports[stage] {
			for _, group := range encounter.Groups {
				found := false
				for _, controller := range source.Controllers {
					if controller.Key != "502ef696" || controller.Variant != 1 || controller.Name != group.Name {
						continue
					}
					found = true
					if len(controller.Members) != len(group.Counts) {
						t.Fatal("demand borrowed another group's categories", stage, group.Name)
					}
				}
				if !found {
					t.Fatal("stage group missing from independently exported normal source", stage, group.Name)
				}
			}
		}
	}
}

func TestSwordCrotaAVWriterPracticeAndCurrentPrinceGates(t *testing.T) {
	trial := swordCrotaAVIntro(t)
	trial.stage(t, 0)
	trial.music(t, SequenceStoppedMarker, 0, nil)
	// Neither future practice quota nor future actor terminal can be banked.
	trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
	trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
	trial.destroy(t, "prince-3")
	trial.claim(t)
	trial.stage(t, 0)
	started := trial.music(t, 0, 2, nil)
	trial.claim(t)
	trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
	trial.send(t, "strike.squad", map[string]any{"name": "sq_chainroom_wave0_support2", "epoch": -1, "generation": 1, "authorityGeneration": 1, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	trial.stage(t, 0)
	trial.music(t, 0, 2, &started)
	trial.send(t, "strike.squad", map[string]any{"name": "sq_chainroom_wave0_support2", "generation": 2, "authorityGeneration": 1, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	trial.stage(t, 0)
	trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
	trial.stage(t, 1)
	trial.music(t, 0, 4, &started)
	trial.destroy(t, "prince-3")
	trial.stage(t, 1)
	// A late/stale current terminal still needs its current observed lifetime.
	trial.send(t, "strike.actor.killed", map[string]any{"name": "prince-1", "epoch": -1, "authorityGeneration": 1, "killed": true})
	trial.stage(t, 1)
	key := StorySensorKey{swordCrotaRoom, 1, 37}
	previous := *trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState).Generation
	trial.destroyCurrent(t, "prince-1")
	groups := trial.stage(t, 2)
	if !reflect.DeepEqual(groups["sq_chainroom_wave1_melee1"], []int16{1, 1}) || *trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState).Generation != previous {
		t.Fatal("next Prince retired/restarted surviving prior adds", groups)
	}
	trial.music(t, 0, 8, &started)
	trial.destroy(t, "prince-1")
	trial.stage(t, 2)
	trial.destroyCurrent(t, "prince-2")
	trial.stage(t, 3)
	trial.music(t, 0, 16, &started)
	cohorts := map[string][2]uint64{}
	for name, identity := range trial.publishedCohorts {
		cohorts[name] = identity
	}
	mark := trial.Mark()
	trial.destroyCurrent(t, "prince-3")
	finalGroups := trial.stage(t, 0)
	for name, identity := range cohorts {
		if trial.publishedCohorts[name] != identity {
			t.Fatal("completion recreated/disposed allocated cohort", name, identity, trial.publishedCohorts[name])
		}
		for _, count := range finalGroups[name] {
			if count != 0 {
				t.Fatal("completion did not stop replenishment", name, finalGroups[name])
			}
		}
	}
	trial.music(t, SequenceStoppedMarker, 0, nil)
	if trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("third earned terminal did not complete while optional adds survive")
	}
	stop, outro := -1, -1
	for i, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{swordCrotaHelper, 5, 1}) && row.State.Marker == 255 && stop < 0 {
			stop = i
		}
		if row.Key == (StorySensorKey{swordCrotaHelper, 5, 2}) && row.State.Marker == 0 && outro < 0 {
			outro = i
		}
	}
	if stop < 0 || outro <= stop {
		t.Fatal("outro preceded old controller's native secondary/reset", stop, outro)
	}
	trial.send(t, "mission.countdown.elapsed", nil)
	if trial.activity.game.Snapshot().State["phase"] != "postgame" {
		t.Fatal("real Results not reached")
	}
}

func TestSwordCrotaAVWriterReconnectCancellationRetryAndDeparture(t *testing.T) {
	trial := swordCrotaAVIntro(t)
	trial.claim(t)
	trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
	trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
	trial.destroyCurrent(t, "prince-1")
	started := trial.music(t, 0, 8, nil)
	priorAddIdentities := map[string][2]uint64{}
	for _, name := range []string{"sq_chainroom_wave1_melee1", "sq_chainroom_wave2_support3"} {
		priorAddIdentities[name] = trial.publishedCohorts[name]
	}
	priorPrinceGeneration := *trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{swordCrotaRoom, 2, 43}].(ActorSensorState).Generation
	mark := trial.Mark()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sword-av-reconnect")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal("real mission resume", err)
	}
	trial.music(t, 0, 8, &started)
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = swordCrotaSelection.ActivityHash
	runtime, err := game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.activity.game = runtime
	trial.enter(t, "gatehouse", 96)
	trial.stage(t, 2)
	for name, identity := range priorAddIdentities {
		if trial.publishedCohorts[name] != identity {
			t.Fatal("real Resume recreated surviving earned adds", name, identity, trial.publishedCohorts[name])
		}
	}
	if *trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{swordCrotaRoom, 2, 43}].(ActorSensorState).Generation != priorPrinceGeneration {
		t.Fatal("real Resume recreated the current Prince")
	}
	trial.music(t, 0, 8, &started)
	for _, row := range trial.Observations()[mark:] {
		if row.Key == (StorySensorKey{swordCrotaHelper, 5, 1}) && row.State.Marker == 255 {
			t.Fatal("transient observation/VM replacement stopped earned music")
		}
	}
	wipe := func() {
		state := trial.activity.game.Snapshot().State
		trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true, "checkpointTarget": map[string]any{"scene": "gatehouse", "phase": state["phase"], "index": 96, "epoch": state["sceneEpoch"]}})
	}
	wipe()
	trial.music(t, 0, 8, &started)
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
	trial.music(t, 0, 8, &started)
	trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
	trial.music(t, 0, 8, &started)
	trial.stage(t, 2)
	trial.enter(t, "route-1", 8)
	trial.music(t, SequenceStoppedMarker, 0, nil)
	trial.serial++ // A distinct native Started report after the return Current.
	trial.enter(t, "gatehouse", 96)
	resumed := trial.music(t, 0, 8, nil)
	if resumed.StartTick <= started.StartTick {
		t.Fatal("committed departure did not release prior occurrence", started, resumed)
	}
	wipe()
	trial.send(t, "strike.checkpoint.retry", map[string]any{"epoch": trial.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
	trial.music(t, SequenceStoppedMarker, 0, nil)
	trial.stage(t, 0)
	state := trial.activity.game.Snapshot().State
	if state["phase"] != "clear-gatehouse" || state["swordClaimed"] != false || state["princeStage"] != float64(0) {
		t.Fatal("committed retry retained later gameplay allocation", state)
	}
}

func swordCrotaAVVoice(t *testing.T, trial *swordCrotaAVTrial, index int, marker uint8, previous *SequenceSensorState) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{swordCrotaHelper, 5, index}) {
			continue
		}
		if row.State.Marker != marker {
			t.Fatal("wrong source voice in actual publication", index, row.State)
		}
		if previous != nil && !equalRetailPresentationState(*previous, row.State, true) {
			t.Fatal("retained voice restarted or changed arguments", index, previous, row.State)
		}
		return row.State
	}
	t.Fatal("actual refresh omitted watched voice", index)
	return SequenceSensorState{}
}

func TestSwordCrotaAVTravelVoiceRequiresFreshLandingAndOwnedTriggers(t *testing.T) {
	trial := newSwordCrotaAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	landing := swordCrotaAVVoice(t, trial, 3, 0, nil)
	swordCrotaAVVoice(t, trial, 5, 255, nil)
	trial.serial++
	trial.enter(t, "hellmouth", 16)
	for _, changes := range []map[string]any{{"epoch": -1}, {"scene": "gatehouse"}, {"observationEpoch": -1}, {"name": "overlook-exit"}} {
		data := map[string]any{"name": "henge"}
		for key, value := range changes {
			data[key] = value
		}
		trial.send(t, "strike.trigger", data)
		swordCrotaAVVoice(t, trial, 5, 255, nil)
	}
	trial.send(t, "strike.trigger", map[string]any{"name": "henge"})
	ritual := swordCrotaAVVoice(t, trial, 5, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "henge"})
	swordCrotaAVVoice(t, trial, 5, 0, &ritual)
	trial.send(t, "strike.quest.kill", map[string]any{"name": "banuk", "combatantHash": swordCrotaBanuk, "authorityGeneration": 1})
	trial.clear(t, "banuk", []int{2, 1})
	trial.enter(t, "gatehouse", 96)
	tracking := swordCrotaAVVoice(t, trial, 7, 0, nil)
	swordCrotaAVVoice(t, trial, 8, 255, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "overlook-exit", "epoch": -1})
	swordCrotaAVVoice(t, trial, 8, 255, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "overlook-exit"})
	close := swordCrotaAVVoice(t, trial, 8, 0, nil)
	trial.send(t, "strike.trigger", map[string]any{"name": "overlook-exit"})
	swordCrotaAVVoice(t, trial, 8, 0, &close)
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "sword-travel-reconnect")
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	trial.enter(t, "gatehouse", 96)
	swordCrotaAVVoice(t, trial, 7, 0, &tracking)
	swordCrotaAVVoice(t, trial, 3, 0, &landing)
}

func TestSwordCrotaAVLateArrivalAndLegacyCompletionDoNotInventFiniteSpeech(t *testing.T) {
	trial := newSwordCrotaAVTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "hellmouth", 16)
	swordCrotaAVVoice(t, trial, 3, 255, nil)
	trial.serial++
	trial.enter(t, "route-1", 8)
	swordCrotaAVVoice(t, trial, 3, 255, nil)
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.State["completed"] = true
	snapshot.State["phase"] = "mission_complete"
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-completed-no-presentation-proof"}`)); err != nil {
		t.Fatal(err)
	}
	definition, _ := trial.activity.policy.gameDefinition()
	definition.ActivityHash = swordCrotaSelection.ActivityHash
	trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	trial.send(t, "strike.observation.restarted", nil)
	trial.Refresh(t, 1)
	for _, index := range []int{2, 3, 14} {
		swordCrotaAVVoice(t, trial, index, 255, nil)
	}
}

func (trial *swordCrotaAVTrial) clearPublished(t *testing.T, name string) {
	t.Helper()
	scene, err := destinationPackageScene("sword-crota", 96)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed("502ef696", name, 1)
	if err != nil {
		t.Fatal(err)
	}
	state := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{swordCrotaRoom, 1, sensor.Index}].(SquadSensorState)
	if state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil {
		t.Fatal("missing allocated source cohort", name, state)
	}
	counts := make([]int, len(*state.DesiredMemberCounts))
	for i, count := range *state.DesiredMemberCounts {
		counts[i] = int(count)
	}
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": *state.Generation, "authorityGeneration": *state.Generation, "quota": counts, "consumedByTemplate": counts})
}

func TestSwordCrotaAVLegacyClaimedStateRebuildsPracticeWithoutInventingDeaths(t *testing.T) {
	for _, earnedFirst := range []bool{false, true} {
		t.Run(fmt.Sprint("earned_first_", earnedFirst), func(t *testing.T) {
			trial := swordCrotaAVIntro(t)
			trial.claim(t)
			trial.clear(t, "sq_chainroom_wave0_melee3", []int{1, 1})
			trial.clear(t, "sq_chainroom_wave0_support2", []int{1, 1})
			if earnedFirst {
				trial.destroyCurrent(t, "prince-1")
			}
			// Downgrade only schema additions in an actually earned snapshot.
			// The old production writer's all-at-once authority is independently
			// pinned by before-full.json; publish that bounded legacy premise.
			for _, name := range []string{"prince-2", "prince-3"} {
				commands, err := swordCrotaFixedCommands(name, trial.activity.game.Snapshot().State, false)
				if err != nil {
					t.Fatal(err)
				}
				if err := trial.activity.projectStoryCommands(trial.ctx, "legacy-concurrent/"+name, commands); err != nil {
					t.Fatal(err)
				}
			}
			snapshot := trial.activity.game.Snapshot()
			prior := snapshot.Revision
			delete(snapshot.State, "practiceCleared")
			delete(snapshot.State, "princeStage")
			delete(snapshot.State, "swordMusicMask")
			snapshot.Revision++
			body, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-claimed-schema-intake-authority"}`)); err != nil {
				t.Fatal(err)
			}
			definition, _ := trial.activity.policy.gameDefinition()
			definition.ActivityHash = swordCrotaSelection.ActivityHash
			trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			trial.activity.mu.Lock()
			err = trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, "legacy-claimed")
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.enter(t, "gatehouse", 96)
			groups := trial.stage(t, 0)
			state := trial.activity.game.Snapshot().State
			if state["phase"] != "practice" || state["princeStage"] != float64(0) || state["practiceCleared"] != false {
				t.Fatal("legacy migration did not rebuild earned relic practice", state)
			}
			if (state["clearedActors"].(map[string]any)["prince-1"] == true) != earnedFirst {
				t.Fatal("migration invented or removed an earned Prince death", state)
			}
			for _, name := range []string{"sq_chainroom_wave0_melee3", "sq_chainroom_wave0_support2"} {
				if !reflect.DeepEqual(groups[name], []int16{1, 1}) || state["clearedGroups"].(map[string]any)[name] == true {
					t.Fatal("pre-pickup legacy quota trapped new practice", name, groups, state)
				}
				trial.clearPublished(t, name)
			}
			want := 1
			if earnedFirst {
				want = 2
			}
			trial.stage(t, want)
			if trial.activity.game.Snapshot().State["completed"] == true {
				t.Fatal("legacy migration invented remaining Prince deaths")
			}
		})
	}
}
