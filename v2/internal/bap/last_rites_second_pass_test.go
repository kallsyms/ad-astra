package bap

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func lastRitesSecondPassCloakStarts(t *testing.T, trial *lastRitesAVServing) map[int32]SequenceSensorState {
	t.Helper()
	starts := make(map[int32]SequenceSensorState)
	for _, row := range trial.recorder.Observations() {
		if row.Key == (StorySensorKey{lastRitesAudio, 5, 3}) && row.State.Marker != 255 {
			starts[row.State.StartTick] = row.State
		}
	}
	return starts
}

// These are explicit committed-checkpoint boundary premises. The shared native
// reload protocol owns that event only after its successful publications and
// fresh Ready/Started barrier; this test does not manufacture a reload packet.
// Initial admission, observations, projection and encrypted writer are actual.
func lastRitesSecondPassBoundary(t *testing.T, trial *lastRitesAVServing, kind string, data map[string]any) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	if data == nil {
		data = make(map[string]any)
	}
	for key, value := range map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]} {
		if _, present := data[key]; !present {
			data[key] = value
		}
	}
	trial.serial++
	if err := trial.activity.game.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("second-pass/%d/%s", trial.serial, kind), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
	if err := trial.activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func lastRitesSecondPassRetry(t *testing.T, trial *lastRitesAVServing) {
	t.Helper()
	lastRitesSecondPassBoundary(t, trial, "combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	state := trial.activity.game.Snapshot().State
	lastRitesSecondPassBoundary(t, trial, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
}

func TestLastRitesSecondPassCloakReplaysOnlyCommittedEarlyRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newLastRitesAVServing(t)
		trial.current(32, 4)
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 3, true, false))
		if len(lastRitesSecondPassCloakStarts(t, trial)) != 0 {
			t.Fatal("Ready-only admission acquired cloak speech")
		}
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 4, true, true))
		before := lastRitesSecondPassCloakStarts(t, trial)
		if len(before) != 1 {
			t.Fatal("first admitted Lens omitted its source cloak speech", before)
		}
		lastRitesSecondPassBoundary(t, trial, "combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
		lastRitesSecondPassBoundary(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
		if !reflect.DeepEqual(before, lastRitesSecondPassCloakStarts(t, trial)) {
			t.Fatal("cancelled wipe replayed cloak speech")
		}
		if err := trial.activity.activityAdapter().Resume(t.Context(), trial.activity, "second-pass-observer"); err != nil {
			t.Fatal(err)
		}
		trial.advance(startupPlayerSensorRequest(t, trial.join, trial.core.primaryPlayerSensorKey(), 4, 5, true, true))
		if !reflect.DeepEqual(before, lastRitesSecondPassCloakStarts(t, trial)) {
			t.Fatal("ordinary observation replacement replayed cloak speech")
		}
		// The 2.5s source cue has finished well before the reviewed fall/reentry.
		// Virtual time distinguishes emitted starts; no production AV timer exists.
		time.Sleep(3 * time.Second)
		mark := len(trial.recorder.Observations())
		lastRitesSecondPassRetry(t, trial)
		after := lastRitesSecondPassCloakStarts(t, trial)
		if len(after) != 2 {
			t.Fatal("committed early Lens retry omitted fresh cloak speech", after)
		}
		var markers []int
		for _, row := range trial.recorder.Observations()[mark:] {
			if row.Key == (StorySensorKey{lastRitesAudio, 5, 3}) && !row.Refresh {
				markers = append(markers, int(row.State.Marker))
			}
		}
		if !reflect.DeepEqual(markers, []int{255, 0}) {
			t.Fatal("cloak replay omitted its separately written stop-before-start", markers)
		}
		state := trial.activity.game.Snapshot().State
		if state["phase"] != "key" || state["huskDelivered"] == true || state["coffinScanned"] == true || state["completed"] == true {
			t.Fatal("cloak replay changed progression", state)
		}
		lastRitesSecondPassBoundary(t, trial, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
		if !reflect.DeepEqual(after, lastRitesSecondPassCloakStarts(t, trial)) {
			t.Fatal("duplicate retry replayed cloak speech")
		}
		for _, row := range trial.recorder.Observations() {
			if row.Key.Key == lastRitesAudio && row.Key.Variant == 5 && (row.Key.Index == 4 || row.Key.Index == 5) && row.State.Marker != 255 {
				t.Fatal("cloak retry invented a following independent dialogue producer", row)
			}
		}
		proof, err := json.Marshal(map[string]any{"before": before, "after": after, "markers": markers, "phase": state["phase"], "retry_input": "explicit committed-checkpoint boundary premise"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_LAST_RITES_CLOAK_JSON=%s", proof)
	})
}

func TestLastRitesSecondPassLegacyKeyCheckpointDoesNotInventCloak(t *testing.T) {
	for _, missing := range []string{"presentation/cloaking", "avInitialized"} {
		t.Run(missing, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newLastRitesAVServing(t)
				trial.lens(t)
				// A retained journal can predate this cue. Reopen the real saved
				// definition with that explicit historical-state premise.
				snapshot := trial.activity.game.Snapshot()
				prior := snapshot.Revision
				if missing == "avInitialized" {
					delete(snapshot.State, missing)
				} else {
					delete(snapshot.State["presentationCues"].(map[string]any), missing)
				}
				snapshot.Revision++
				body, err := json.Marshal(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				if err := trial.main.server.Store.CommitGameState(t.Context(), trial.activity.id, prior, body, []byte(`{"type":"test.legacy-cloak-state"}`)); err != nil {
					t.Fatal(err)
				}
				definition, _ := trial.activity.policy.gameDefinition()
				definition.ActivityHash = lastRitesSelection.ActivityHash
				trial.activity.game, err = game.OpenDefinition(t.Context(), trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				before := lastRitesSecondPassCloakStarts(t, trial)
				time.Sleep(3 * time.Second)
				lastRitesSecondPassRetry(t, trial)
				if !reflect.DeepEqual(before, lastRitesSecondPassCloakStarts(t, trial)) {
					t.Fatal("old key checkpoint acquired historical cloak speech", missing)
				}
			})
		})
	}
}

func TestLastRitesSecondPassLaterCheckpointDoesNotAcquireCloak(t *testing.T) {
	for _, phase := range []string{"funeral", "survive"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newLastRitesAVServing(t)
				trial.funeral(t)
				if phase == "survive" {
					revision := trial.core.MissionAuthority[StorySensorKey{lastRitesMission, 63, 35}].(GhostLinkState).RestartRevision
					trial.advance(trial.scan(false, 1.05, revision))
				}
				before := lastRitesSecondPassCloakStarts(t, trial)
				time.Sleep(3 * time.Second)
				lastRitesSecondPassRetry(t, trial)
				if !reflect.DeepEqual(before, lastRitesSecondPassCloakStarts(t, trial)) || trial.activity.game.Snapshot().State["phase"] != phase {
					t.Fatal("later checkpoint acquired early cloak speech or changed phase")
				}
			})
		})
	}
}
