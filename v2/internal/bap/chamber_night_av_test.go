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
type chamberNightAVTrial struct {
	*retailPresentationTrial
	serial int
}

func newChamberNightAVTrial(t *testing.T, owners ...uint64) *chamberNightAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &chamberNightAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "chamber-night", Selection: chamberNightSelection, OwnerCharacterKey: owner, Scenes: map[int]int32{1: 8, 2: 16}, Startup: true,
	})}
	trial.activity.startedAt = time.Now()
	// Full completion needs the normal persisted launch identity, which the
	// bounded presentation fixture ordinarily omits.
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = chamberNightSelection.ActivityHash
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

func (trial *chamberNightAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("chamber-av/%d", trial.serial), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(trial.ctx); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *chamberNightAVTrial) enter(t *testing.T, name string, index int32) {
	t.Helper()
	trial.serial++
	session := trial.sessions[1]
	session.mu.Lock()
	core := session.selectedCore
	session.restorationWire().current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	core.PhaseScenes.observeCurrent(*session.restorationWire().current)
	_, err := core.buildDestinationSensorSnapshot(index, true, true)
	playerKey := core.primaryPlayerSensorKey()
	session.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	request := startupPlayerSensorRequest(t, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0), playerKey, index>>3, uint32(10001+trial.serial), true, true)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	trial.activity.mu.Lock()
	err = trial.activity.input(trial.ctx, session, request)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if trial.activity.game.Snapshot().State["scene"] != name && trial.activity.game.Snapshot().State["completed"] != true {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func (trial *chamberNightAVTrial) clear(t *testing.T, name string, counts []int) {
	t.Helper()
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "quota": counts, "consumedByTemplate": counts})
}

func (trial *chamberNightAVTrial) destroy(t *testing.T, name string) {
	t.Helper()
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 1, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1, "bodyVitality": 0, "retired": true})
}

func (trial *chamberNightAVTrial) native(t *testing.T, request SelectedAccountRequest) {
	t.Helper()
	s := trial.sessions[1]
	if err := s.handleSelectedAccount(trial.ctx, Plaintext{Payload: request.Marshal()}); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal("native movie input", err)
	}
	if err := s.flushSelectedAccountPublication(trial.ctx, s.selectedCore); err != nil && !errors.Is(err, errStoryStreamPending) {
		t.Fatal(err)
	}
}

func (trial *chamberNightAVTrial) gateMovie(t *testing.T) {
	t.Helper()
	s := trial.sessions[1]
	join := NewSelectedAccountRequest(s.serviceToken, SAKind06, nil, 0)
	state := trial.activity.cinematic
	if state == nil || state.playing || trial.activity.game.Snapshot().State["movieRetired"] == true {
		t.Fatal("Gate movie bypassed its own admission", state)
	}
	admit := func(target WorldLoadReference) {
		trial.native(t, movieCurrentRequest(join, target.Index, target.Hash))
		trial.native(t, startupPlayerRequest(t, join, target.Index>>3, 1, true, true))
		trial.native(t, startupLoadRequest(join, 3, target))
		trial.native(t, startupLoadRequest(join, 0, target))
		trial.activity.mu.Lock()
		err := trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil && !errors.Is(err, errStoryStreamPending) {
			t.Fatal(err)
		}
	}
	admit(state.definition.Scene)
	if !state.playing || state.movie.Revision != cinematicStartRevision {
		t.Fatal("movie never activated", state)
	}
	trial.native(t, cinematicRequest(t, join, IncidentCinematicRetired, 31, state.owner, state.key))
	if state.completed {
		t.Fatal("movie retirement skipped playable return admission")
	}
	admit(*state.definition.Return)
	trial.native(t, NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
	if !state.completed || trial.activity.game.Snapshot().State["movieRetired"] != true {
		t.Fatal("qualified movie return did not reach Grave", state, trial.activity.game.Snapshot().State)
	}
}

func (trial *chamberNightAVTrial) publish(t *testing.T, index int32) {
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

func (trial *chamberNightAVTrial) start(t *testing.T) {
	t.Helper()
	s := trial.sessions[1]
	join := NewSelectedAccountRequest(s.serviceToken, SAKind06, nil, 0)
	trial.native(t, NewSelectedAccountRequest(s.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	trial.native(t, movieCurrentRequest(join, 8, EmptyDefinitionHash))
	key := s.selectedCore.primaryPlayerSensorKey()
	trial.native(t, startupPlayerSensorRequest(t, join, key, 1, 1, true, false))
	trial.native(t, startupPlayerSensorRequest(t, join, key, 1, 2, true, true))
	if !s.selectedCore.Story.Started {
		t.Fatal("actual fresh native start did not reach Playing")
	}
	// Virtual time covers the independently captured25tick presentation window.
	// Gameplay is already live; this is not an encounter delay or source-video fit.
	time.Sleep(3 * time.Second)
}

func TestChamberNightAVRuntimeLedger(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newChamberNightAVTrial(t)
		var steps []map[string]any
		record := func(id string, index int32) {
			t.Helper()
			mark := trial.PopulationMark()
			trial.publish(t, index)
			var populations []map[string]any
			for _, row := range trial.PopulationObservations()[mark:] {
				if row.Key.Key != chamberNightRitual && row.Key.Key != chamberNightGrave && row.Key.Key != chamberNightTemple {
					continue
				}
				populations = append(populations, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", row.Key.Key, row.Key.Variant, row.Key.Index), "bits": row.Record.Bits, "body": fmt.Sprintf("%x", row.Record.Data)})
			}
			state := trial.activity.game.Snapshot().State
			steps = append(steps, map[string]any{"id": id, "step_index": trial.serial, "phase": state["phase"], "wave": state["wave"], "populations": populations})
		}
		trial.start(t)
		trial.enter(t, "hellmouth", 16)
		record("before-first-scan", 16)
		trial.send(t, "strike.interaction", map[string]any{"name": "crack-a"})
		record("first-scan", 16)
		trial.send(t, "strike.interaction", map[string]any{"name": "crack-b"})
		record("both-scans", 16)
		trial.enter(t, "temple", 24)
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-signal"})
		record("before-gate-film", 24)
		trial.send(t, "strike.trigger", map[string]any{"name": "gate-approach"})
		trial.gateMovie(t)
		trial.send(t, "strike.trigger", map[string]any{"name": "temple-seeder"})
		record("earned-temple-descent", 24)
		trial.enter(t, "grave", 88)
		trial.send(t, "strike.trigger", map[string]any{"name": "grave-entry"})
		record("grave-approach", 88)
		trial.send(t, "strike.trigger", map[string]any{"name": "ritual-approach"})
		record("witches", 88)
		for _, name := range []string{"witch-a", "witch-b", "witch-c"} {
			trial.destroy(t, name)
		}
		record("wave-one", 88)
		for _, group := range []struct {
			name   string
			counts []int
		}{
			{"sq_thrall", []int{3}}, {"sq_knights_a", []int{1, 1, 1, 1}}, {"sq_troopers_a", []int{2}},
		} {
			trial.clear(t, group.name, group.counts)
		}
		record("wave-two", 88)
		for _, group := range []struct {
			name   string
			counts []int
		}{
			{"sq_thrall_exploders_b1", []int{1, 1}}, {"sq_knights_b", []int{1, 1}}, {"sq_troopers_b", []int{2}},
		} {
			trial.clear(t, group.name, group.counts)
		}
		record("telthor", 88)
		trial.send(t, "strike.quest.kill", map[string]any{"name": "telthor", "combatantHash": uint32(0x1ba8ebe4), "authorityGeneration": 1})
		trial.clear(t, "telthor", []int{1})
		trial.clear(t, "sq_thrall_miniboss", []int{1, 1, 1})
		trial.clear(t, "sq_troopers_c", []int{2})
		record("shard-eligible", 88)
		trial.send(t, "strike.interaction", map[string]any{"name": "shard"})
		record("completed", 88)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("registered full flow did not complete")
		}
		var emissions []map[string]any
		for _, row := range trial.Observations() {
			if row.Key.Key != chamberNightHelper {
				continue
			}
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", row.Key.Key, row.Key.Index), "marker": row.State.Marker, "arguments": row.State.Arguments, "start_tick": row.State.StartTick, "refresh": row.Refresh, "clock_kind": "unregistered_contract_clock"})
		}
		data, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_projector_selected_writer", "steps": steps, "presentation_emissions": emissions, "limits": []string{"Fresh actual native startup and owned middle film; typed decoder-boundary scan/combat premises", "Native controller/video clocks unregistered; no timing or audible acceptance"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
	})
}
