package bap

import (
	"context"
	"encoding/json"
	"fmt"

	"testing"

	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The complete registered policy, projection and selected writer run below.
// Gameplay events are admitted decoder-boundary premises, not retail packets
// or a claim that the client traversed the physical room.
type worldsGraveAVTrial struct {
	*retailPresentationTrial
	serial int
}

func newWorldsGraveAVTrial(t *testing.T, owners ...uint64) *worldsGraveAVTrial {
	t.Helper()
	var owner uint64
	if len(owners) != 0 {
		owner = owners[0]
	}
	trial := &worldsGraveAVTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "worlds-grave", OwnerCharacterKey: owner, Selection: worldsGraveSelection, Scenes: map[int]int32{1: 8, 2: 8},
	})}
	trial.activity.startedAt = time.Now()

	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = worldsGraveSelection.ActivityHash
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

func (trial *worldsGraveAVTrial) send(t *testing.T, kind string, values map[string]any) {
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
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("grave-av/%d", trial.serial), Type: kind, Data: data})
}

func (trial *worldsGraveAVTrial) enter(t *testing.T, name string, index int32) {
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
	if trial.activity.game.Snapshot().State["scene"] != name {
		t.Fatal("fresh Started did not admit source scene", name, trial.activity.game.Snapshot().State)
	}
}

func worldsGraveAVConsole(t *testing.T, owners ...uint64) *worldsGraveAVTrial {
	t.Helper()
	trial := newWorldsGraveAVTrial(t, owners...)
	trial.send(t, "activity.ready", nil)
	trial.enter(t, "route-1", 8)
	trial.enter(t, "circle", 40)
	trial.destroyCurrent(t, "kranox")
	trial.send(t, "strike.pickup", map[string]any{"name": "key", "trusted": true, "target": worldsGraveKeyToken, "mapBubble": 5, "serial": 17})
	trial.enter(t, "grave", 88)
	return trial
}

func (trial *worldsGraveAVTrial) actor(t *testing.T, name string) ActorSensorState {
	t.Helper()
	for _, actor := range worldsGraveFixedActors {
		if actor.ID != name {
			continue
		}
		scene, err := destinationPackageScene("worlds-grave", actor.Map*8)
		if err != nil {
			t.Fatal(err)
		}
		sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", actor.Registry), actor.Name, 2)
		if err != nil {
			t.Fatal(err)
		}
		state, ok := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{actor.Registry, 2, sensor.Index}].(ActorSensorState)
		if !ok || state.Generation == nil || *state.Generation == 0 {
			t.Fatal("fixed actor lacks a published allocation", name, state)
		}
		return state
	}
	t.Fatal("unknown fixed actor", name)
	return ActorSensorState{}
}

func (trial *worldsGraveAVTrial) destroyCurrent(t *testing.T, name string) {
	t.Helper()
	state := trial.actor(t, name)
	if !state.Enabled {
		t.Fatal("cannot destroy an unearned actor", name)
	}
	generation := *state.Generation
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 14, "retired": false})
	trial.send(t, "strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send(t, "strike.actor", map[string]any{"name": name, "generation": generation, "authorityGeneration": generation, "bodyVitality": 0, "retired": true})
}

func (trial *worldsGraveAVTrial) clearPublished(t *testing.T, name string) {
	t.Helper()
	scene, err := destinationPackageScene("worlds-grave", 88)
	if err != nil {
		t.Fatal(err)
	}
	sensor, err := scene.sensorNamed("7da1d578", name, 1)
	if err != nil {
		t.Fatal(err)
	}
	state := trial.sessions[1].selectedCore.MissionAuthority[StorySensorKey{worldsGraveRoom, 1, sensor.Index}].(SquadSensorState)
	if state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil {
		t.Fatal("missing allocated source cohort", name, state)
	}
	counts := make([]int, len(*state.DesiredMemberCounts))
	for i, count := range *state.DesiredMemberCounts {
		counts[i] = int(count)
	}
	trial.send(t, "strike.squad", map[string]any{"name": name, "generation": *state.Generation, "authorityGeneration": *state.Generation, "quota": counts, "consumedByTemplate": counts})
}
