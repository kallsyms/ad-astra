package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The registered policy/projector/selected writer runs throughout. Typed combat
// events are explicit decoder-boundary premises, not retail packet claims.
type shrineOryxAVTrial struct {
	*retailPresentationTrial
	serial int
}

func newShrineOryxAVTrial(t *testing.T, owners ...uint64) *shrineOryxAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &shrineOryxAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shrine-oryx", Selection: shrineOryxSelection, OwnerCharacterKey: owner, Scenes: map[int]int32{1: 8, 2: 16}, Startup: true,
	})}
	trial.activity.startedAt = time.Now()
	// Full completion needs the normal persisted launch identity, which the
	// bounded presentation fixture ordinarily omits.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = shrineOryxSelection.ActivityHash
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

func (trial *shrineOryxAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("shrine-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *shrineOryxAVTrial) enter(t *testing.T, name string, index int32) {
	t.Helper()
	trial.serial++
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
	if trial.activity.game.Snapshot().State["scene"] != name && trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *shrineOryxAVTrial) clear(t *testing.T, name string, counts []int) {
	t.Helper()
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
}

func (trial *shrineOryxAVTrial) destroy(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func (trial *shrineOryxAVTrial) native(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	s := trial.sessions[1]
	if err := s.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal("native movie input", err)
	}
	if err := s.flushSelectedAccountPublication(trial.ctx, s.selectedCore); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *shrineOryxAVTrial) publish(t *testing.T) {
	t.Helper()
	s := trial.sessions[1]
	rows, err := s.destinationCoreSensorSnapshot(NewSelectedAccountRequest(s.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	messages := selectedAccountResponseBatch(rows)
	if err := s.writeMessages(messages); err != nil {
		t.Fatal(err)
	}
	if err := trial.record(1, messages); err != nil {
		t.Fatal(err)
	}
}

func (trial *shrineOryxAVTrial) start(t *testing.T) {
	t.Helper()
	s := trial.sessions[1]
	join := NewSelectedAccountRequest(s.serviceToken, SAKind06, nil, 0)
	trial.native(t, NewSelectedAccountRequest(s.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.native(t, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	key := s.selectedCore.primaryPlayerSensorKey()
	trial.native(t, startupPlayerSensorRequest(t, join, key, 1, 1, true, false))
	trial.native(t, startupPlayerSensorRequest(t, join, key, 1, 2, true, true))
	if !s.selectedCore.Story.Started {
		t.Fatal("fresh native startup did not reach Playing")
	}
}

func TestShrineOryxAVRuntimeLedger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newShrineOryxAVTrial(t)
		var steps []map[string]any
		record := func(id string) {
			t.Helper()
			trial.publish(t)
			state := trial.activity.game.Snapshot().State
			steps = append(steps, map[string]any{"id": id, "step_index": len(steps), "phase": state["phase"]})
		}
		trigger := func(name string) { trial.send(t, "strike.trigger", map[string]any{"name": name}) }
		trial.start(t)
		time.Sleep(3 * time.Second)
		record("landing")
		trial.enter(t, "hellmouth", 16)
		record("hellmouth")
		trial.enter(t, "gatehouse", 96)
		trigger("gate-entry")
		record("gate-entry")
		trigger("gate-ledge")
		record("gate-ledge")
		trigger("gate-temple")
		record("gate-temple")
		trigger("gate-hall")
		record("gate-hall")
		trial.destroy(t, "frigoris")
		record("frigoris")
		trial.enter(t, "route-14", 112)
		record("tunnels")
		trial.enter(t, "wisdom", 104)
		trigger("wisdom-fallen")
		record("wisdom-fallen")
		trigger("wisdom-neck")
		record("wisdom-neck")
		trigger("wisdom-reactor")
		record("wisdom-reactor")
		trial.enter(t, "shrine", 72)
		trigger("reactor-entry")
		record("reactor-entry")
		trigger("reactor-storage")
		record("reactor-storage")
		trigger("reactor-foyer")
		record("reactor-foyer")
		trigger("shrine-approach")
		record("chamber")
		trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
		trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
		record("ghost-eligible")
		trial.send(t, "strike.interaction", map[string]any{"name": "ghost"})
		record("ghost")
		for _, health := range []int{14, 10, 6} {
			trial.send(t, "strike.actor", map[string]any{"name": "sardok", "generation": 1, "authorityGeneration": 1, "bodyVitality": health, "retired": false})
			record(fmt.Sprintf("sardok-health-%d", health))
		}
		requests := shrineOryxRecordedCoreRequests(t, trial.sessions[1])
		trial.native(t, requests["birth"])
		trial.destroy(t, "sardok")
		record("sardok-defeated")
		trial.native(t, requests["terminal"])
		trial.native(t, requests["removal"])
		record("completed")
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("registered core terminal did not complete", trial.activity.game.Snapshot().State)
		}
		var emissions []map[string]any
		for _, row := range trial.Observations() {
			if row.Key.Key != 0x917e8c7e {
				continue
			}
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "refresh": row.Refresh, "clock_kind": "unregistered_contract_clock"})
		}
		data, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_projector_selected_writer", "steps": steps, "presentation_emissions": emissions, "limits": []string{"Actual fresh native startup and captured core terminal/removal; typed decoder-boundary travel/combat/interaction premises", "Video and runtime clocks unregistered; no native audible acceptance"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
	})
}
