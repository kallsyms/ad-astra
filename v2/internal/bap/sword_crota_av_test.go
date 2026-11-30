package bap

import (
	"context"
	"encoding/json"
	"fmt"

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
