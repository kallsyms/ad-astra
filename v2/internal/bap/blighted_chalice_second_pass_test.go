package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func chaliceSecondPassOpening(t *testing.T) *chaliceMusicTrial {
	t.Helper()
	trial := newChaliceMusicTrial(t)
	trial.send(t, "activity.ready", nil)
	trial.scene(t, 112, "pits")
	trial.refreshMusic(t, 2)
	return trial
}

// These are declared server-qualified decoder-boundary inputs, not original
// retail checkpoint packets. Delivery uses the persistent registered runtime.
func chaliceSecondPassQueue(t *testing.T, trial *chaliceMusicTrial, kind string, data map[string]any) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[field]
		}
	}
	trial.serial++
	if _, supplied := data["sequence"]; !supplied {
		data["sequence"] = trial.serial
	}
	trial.activity.mu.Lock()
	err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("music/%d", trial.serial), Type: kind, Data: data})
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func chaliceSecondPassProposalData(trial *chaliceMusicTrial) map[string]any {
	state := trial.activity.game.Snapshot().State
	return map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
			"index": trial.sessions[1].restorationWire().current.Index, "epoch": state["sceneEpoch"]}}
}

func chaliceSecondPassDrain(t *testing.T, trial *chaliceMusicTrial) error {
	t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.drain(trial.ctx)
}

func chaliceSecondPassNoClose(t *testing.T, trial *chaliceMusicTrial, mark int) {
	t.Helper()
	for _, row := range trial.MusicObservations()[mark:] {
		if row.Key == chaliceMusicKey && slices.Equal(row.State.Arguments, []uint32{0}) {
			t.Fatal("cancellable proposal released actual F11 handle", row)
		}
	}
}

func TestBlightedChaliceSecondPassModernProposalRetainsHandleAcrossReopenAndResume(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := chaliceSecondPassOpening(t)
		mark := trial.MusicMark()
		for cycle := 0; cycle < 2; cycle++ {
			trial.send(t, "combat.report", chaliceSecondPassProposalData(trial))
			if trial.activity.game.Snapshot().State["checkpointTarget"] == nil {
				t.Fatal("modern proposal was not classified")
			}
			trial.refreshMusic(t, 2)
			trial.reopen(t)
			trial.activity.mu.Lock()
			err := trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("second-pass-resume/%d", cycle))
			if err == nil {
				err = trial.activity.drain(trial.ctx)
			}
			trial.activity.cancelMissionDeadline()
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			trial.refreshMusic(t, 2)
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
			trial.refreshMusic(t, 2)
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			trial.refreshMusic(t, 2)
		}
		chaliceSecondPassNoClose(t, trial, mark)
		body, err := json.Marshal(map[string]any{"runtime_kind": "actual_registered_selected_writer", "music_observations": trial.MusicObservations(), "sequence_observations": trial.Observations(), "limits": "Declared qualified checkpoint inputs; complete F11 vectors have no sequence age or native handle ID; no audible validation"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("CHALICE_SECOND_PASS_WRITER %s", body)
	})
}

func TestBlightedChaliceSecondPassCancellationBeforeOutboxDrainDoesNotClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := chaliceSecondPassOpening(t)
		mark := trial.MusicMark()
		chaliceSecondPassQueue(t, trial, "combat.report", chaliceSecondPassProposalData(trial))
		chaliceSecondPassQueue(t, trial, "strike.observation.restarted", map[string]any{})
		chaliceSecondPassQueue(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
		if err := chaliceSecondPassDrain(t, trial); err != nil {
			t.Fatal(err)
		}
		trial.refreshMusic(t, 2)
		chaliceSecondPassNoClose(t, trial, mark)
	})
}

func TestBlightedChaliceSecondPassCommittedRetryClosesBeforeReselect(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprint("partial_write=", partial), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := chaliceSecondPassOpening(t)
				trial.send(t, "combat.report", chaliceSecondPassProposalData(trial))
				trial.refreshMusic(t, 2)
				mark := trial.MusicMark()
				state := trial.activity.game.Snapshot().State
				chaliceSecondPassQueue(t, trial, "strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
				trial.connections[1].fail.Store(partial)
				err := chaliceSecondPassDrain(t, trial)
				trial.connections[1].fail.Store(false)
				if partial {
					if !errors.Is(err, io.ErrClosedPipe) {
						t.Fatal("control did not fail at selected writer", err)
					}
					err = chaliceSecondPassDrain(t, trial)
				}
				if err != nil {
					t.Fatal(err)
				}
				var stopped, restarted uint32
				for _, row := range trial.MusicObservations()[mark:] {
					if row.Key != chaliceMusicKey || row.Refresh {
						continue
					}
					if slices.Equal(row.State.Arguments, []uint32{0}) {
						stopped = row.Header
					}
					if slices.Equal(row.State.Arguments, []uint32{2}) {
						restarted = row.Header
					}
				}
				if stopped == 0 || restarted <= stopped {
					t.Fatal("committed retry lacked actual F11 close before reselect", stopped, restarted)
				}
				trial.refreshMusic(t, 2)
			})
		})
	}
}

func TestBlightedChaliceSecondPassLegacyAcceptedInterruptionStillCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := chaliceSecondPassOpening(t)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.refreshMusic(t, 0)
		trial.send(t, "player.respawned", nil)
		trial.refreshMusic(t, 2)
	})
}

func TestBlightedChaliceSecondPassPendingProposalRetainsEarlierUnpreparedChoice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := chaliceSecondPassOpening(t)
		trial.clear(t, "opening-taken-left", "opening-taken-right")
		for wave := 1; wave <= 3; wave++ {
			groups := []string{fmt.Sprintf("hive-thrall-%d", wave), fmt.Sprintf("hive-floor-%d", wave)}
			if wave > 1 {
				groups = append(groups, fmt.Sprintf("hive-upper-%d", wave))
			}
			trial.clear(t, groups...)
			trial.send(t, "strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", wave),
				"generation": 7, "authorityGeneration": 7, "authorityInteractionRevision": 4,
				"authorityInteractionActive": false, "interactionRevision": 4, "interactionActive": true})
		}
		trial.scene(t, 40, "wormway")
		trial.scene(t, 104, "wisdom")
		trial.scene(t, 72, "shrine")
		trial.blight(t, true)
		trial.clear(t, "shrine-worshipers")
		trial.actor(t, 1, 15)
		trial.refreshMusic(t, 8)
		// A qualified health gate queues a phase command before its separate
		// F11 intent. Fail the earlier actual write before classifying a wipe.
		chaliceSecondPassQueue(t, trial, "strike.actor", map[string]any{"name": "malok", "sequence": 2,
			"generation": 7, "authorityGeneration": 7, "bodyVitality": 3, "retired": false})
		trial.connections[1].fail.Store(true)
		err := chaliceSecondPassDrain(t, trial)
		trial.connections[1].fail.Store(false)
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("queued phase control did not fail at selected writer", err)
		}
		pending := trial.activity.game.Snapshot().Pending
		laterMusic := false
		if len(pending) < 2 {
			t.Fatal("fixture lacks failed phase command and later unprepared music", pending)
		}
		for _, command := range pending[1:] {
			laterMusic = laterMusic || command.Type == "encounter.activate" && command.Objective == "chalice-music-16"
		}
		if !laterMusic {
			t.Fatal("fixture lacks later unprepared final-phase music", pending)
		}
		chaliceSecondPassQueue(t, trial, "combat.report", chaliceSecondPassProposalData(trial))
		if err := chaliceSecondPassDrain(t, trial); err != nil {
			t.Fatal(err)
		}
		trial.refreshMusic(t, 8)
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.refreshMusic(t, 16)
	})
}
