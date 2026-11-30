package bap

import (
	"context"

	"fmt"

	"sort"

	"testing"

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
