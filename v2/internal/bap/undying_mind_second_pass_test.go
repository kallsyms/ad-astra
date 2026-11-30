package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type undyingSecondPassTrial struct {
	*retailPresentationTrial
	serial int
}

// The cutoff is an explicit registered-script earned-prefix premise. It is not
// a reconstructed retail packet stream. Admission, persistent runtime, effects,
// and successful selected-account writes remain the actual production paths.
func newUndyingSecondPassTrial(t *testing.T) *undyingSecondPassTrial {
	t.Helper()
	prefix := newEarnedCheckpointTrial(t, undyingMindDefinition(), ordinaryUndyingMindPolicy().spec())
	prefix.send("strike.scene.ready", map[string]any{"id": "lower"})
	undyingMusicClearLower(prefix)
	prefix.send("strike.scene.ready", map[string]any{"id": "upper"})
	trial := &undyingSecondPassTrial{retailPresentationTrial: newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "undying-mind", Selection: installedStrikeActivities[303].Selection,
		Scenes: map[int]int32{1: 200}, CutoffState: prefix.runtime.Snapshot().State,
		CutoffEvidence: []string{"Declared earned lower waves and upper resident admission from the registered runtime; native lower/upper acceptance independently retained under captures/rpcs3/analysis/20261009-undying-replay"},
	})}
	trial.activity.startedAt = time.Now()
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
	trial.send(t, "strike.observation.restarted", nil)
	return trial
}

func (trial *undyingSecondPassTrial) send(t *testing.T, kind string, data map[string]any) {
	t.Helper()
	trial.serial++
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[stateKey]
		}
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("second-pass/%d", trial.serial), Type: kind, Data: data})
}

func (trial *undyingSecondPassTrial) proposal(t *testing.T) {
	t.Helper()
	state := trial.activity.game.Snapshot().State
	trial.send(t, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "upper", "phase": state["phase"], "index": 200, "epoch": state["sceneEpoch"]}})
	if trial.activity.game.Snapshot().State["interrupted"] != true {
		t.Fatal("qualified modern proposal was not admitted")
	}
}

func (trial *undyingSecondPassTrial) ascent(t *testing.T, marker uint8) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	var found bool
	var result SequenceSensorState
	for _, row := range trial.Observations()[mark:] {
		if row.Key != (StorySensorKey{0x26b38439, 5, 0}) {
			continue
		}
		found, result = true, row.State
		if row.State.Marker != marker {
			t.Fatal("actual writer changed ascent during cancellable proposal", marker, row.State)
		}
	}
	if !found {
		t.Fatal("refresh omitted watched ascent controller")
	}
	return result
}

func TestUndyingMindSecondPassModernProposalCancellationKeepsWriterAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newUndyingSecondPassTrial(t)
		before := trial.ascent(t, 0)
		if before.StartTick < 0 {
			t.Fatal("earned ascent has no active clock")
		}
		time.Sleep(time.Second)
		for repeat := 0; repeat < 2; repeat++ {
			trial.proposal(t)
			// Re-evaluating another legitimate objective must not turn a
			// classified pending proposal into an interruption stop.
			projected, err := ordinaryUndyingMindPolicy().effects(game.Command{Type: "objective.activate", Objective: "upper"}, trial.activity.game.Snapshot().State)
			if err != nil {
				t.Fatal(err)
			}
			if err := trial.activity.projectStoryCommands(trial.ctx, fmt.Sprintf("pending-objective/%d", repeat), projected); err != nil {
				t.Fatal(err)
			}
			if got := trial.ascent(t, 0); !reflect.DeepEqual(got, before) {
				t.Fatal("modern pending proposal changed active age", before, got)
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
			if trial.activity.game.Snapshot().State["interrupted"] != true {
				t.Fatal("stale cancellation accepted")
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			if got := trial.ascent(t, 0); !reflect.DeepEqual(got, before) {
				t.Fatal("modern cancellation restarted retained music", before, got)
			}
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "actual_registered_selected_writer", "observations": trial.Observations(), "limits": "Declared earned prefix and server-qualified checkpoint events; no retail clock registration or audible validation"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_UNDYING_SECOND_PASS_RUNTIME_JSON=%s", body)
	})
}

func TestUndyingMindSecondPassCommittedRetryOrdersStopBeforeFreshStart(t *testing.T) {
	for _, failWrite := range []bool{false, true} {
		t.Run(fmt.Sprint("partial_write=", failWrite), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := newUndyingSecondPassTrial(t)
				before := trial.ascent(t, 0)
				trial.proposal(t)
				trial.ascent(t, 0)
				time.Sleep(time.Second)
				state := trial.activity.game.Snapshot().State
				mark := trial.Mark()
				if failWrite {
					trial.connections[1].fail.Store(true)
				}
				trial.serial++
				event := game.Event{ID: fmt.Sprintf("second-pass/%d", trial.serial), Type: "strike.checkpoint.retry", Data: map[string]any{"scene": "upper", "epoch": state["sceneEpoch"].(float64) + 1}}
				trial.activity.mu.Lock()
				if err := trial.activity.game.Dispatch(trial.ctx, event); err != nil {
					t.Fatal(err)
				}
				err := trial.activity.drain(trial.ctx)
				trial.activity.cancelMissionDeadline()
				trial.activity.mu.Unlock()
				if failWrite {
					if err == nil {
						t.Fatal("failed writer control did not fail")
					}
					trial.connections[1].fail.Store(false)
					trial.activity.mu.Lock()
					err = trial.activity.drain(trial.ctx)
					trial.activity.mu.Unlock()
				}
				if err != nil {
					t.Fatal(err)
				}
				var stopped, started uint32
				for _, row := range trial.Observations()[mark:] {
					if row.Key != (StorySensorKey{0x26b38439, 5, 0}) || row.Refresh {
						continue
					}
					if row.State.Marker == SequenceStoppedMarker {
						stopped = row.Header
					}
					if row.State.Marker == 0 {
						started = row.Header
					}
				}
				after := trial.ascent(t, 0)
				if stopped == 0 || started <= stopped || after.StartTick <= before.StartTick {
					t.Fatal("committed retry lacked ordered stop and fresh age", stopped, started, before, after)
				}
			})
		})
	}
}

func TestUndyingMindSecondPassLegacyInterruptionStillStopsAndResumes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newUndyingSecondPassTrial(t)
		before := trial.ascent(t, 0)
		trial.send(t, "combat.report", map[string]any{"kind": "death", "solo": true})
		trial.ascent(t, SequenceStoppedMarker)
		time.Sleep(time.Second)
		trial.send(t, "player.respawned", nil)
		if after := trial.ascent(t, 0); after.StartTick <= before.StartTick {
			t.Fatal("legacy accepted interruption lost fresh resume", before, after)
		}
	})
}

func TestUndyingMindSecondPassPendingProposalVMReopenAndActualResumeKeepAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newUndyingSecondPassTrial(t)
		before := trial.ascent(t, 0)
		for replacement := 0; replacement < 2; replacement++ {
			trial.proposal(t)
			if got := trial.ascent(t, 0); !reflect.DeepEqual(before, got) {
				t.Fatal("proposal changed clock before reopen")
			}
			definition, ok := trial.activity.policy.gameDefinition()
			if !ok {
				t.Fatal("registered definition missing")
			}
			definition.ActivityHash = trial.activity.selection.ActivityHash
			reopened, err := game.OpenDefinition(trial.ctx, trial.activity.id, trial.activity.owner, definition, trial.main.server.Store)
			if err != nil {
				t.Fatal(err)
			}
			trial.activity.game = reopened
			if reopened.Snapshot().State["checkpointTarget"] == nil {
				t.Fatal("reopen dropped classified pending proposal")
			}
			trial.activity.mu.Lock()
			err = trial.activity.activityAdapter().Resume(trial.ctx, trial.activity, fmt.Sprintf("pending-resume/%d", replacement))
			if err == nil {
				err = trial.activity.drain(trial.ctx)
			}
			trial.activity.cancelMissionDeadline()
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			// Check real retained publication before any admission/clock helper.
			published := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], trial.sessions[1].selectedCore, StorySensorKey{0x26b38439, 5, 0})
			if !reflect.DeepEqual(published, before) {
				t.Fatal("actual Resume changed pending music age", before, published)
			}
			if got := trial.ascent(t, 0); !reflect.DeepEqual(before, got) {
				t.Fatal("serialized refresh lost pending/reopened age", before, got)
			}
			trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
			if got := trial.ascent(t, 0); !reflect.DeepEqual(before, got) {
				t.Fatal("post-Resume cancellation restarted music", before, got)
			}
		}
	})
}

func TestUndyingMindSecondPassPendingProposalPreservesQueuedProjection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newUndyingSecondPassTrial(t)
		before := trial.ascent(t, 0)
		groups := []string{"sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper"}
		for _, name := range groups[:len(groups)-1] {
			trial.send(t, "strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 4, "authorityGeneration": 4,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
		// These are declared, qualified decoder-boundary inputs. The final
		// resident clear queues Cyclops activation followed by its objective;
		// each real projection also derives the retained ascent selection.
		queue := func(kind string, data map[string]any) {
			t.Helper()
			state := trial.activity.game.Snapshot().State
			for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
				if _, supplied := data[key]; !supplied {
					data[key] = state[field]
				}
			}
			trial.serial++
			trial.activity.mu.Lock()
			err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("second-pass/%d", trial.serial), Type: kind, Data: data})
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
		}
		queue("strike.squad", map[string]any{"name": groups[len(groups)-1], "sequence": 1, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
		if trial.activity.game.Snapshot().State["phase"] != "cyclops" {
			t.Fatal("final qualified resident clear did not earn Cyclops")
		}
		trial.connections[1].fail.Store(true)
		trial.activity.mu.Lock()
		err := trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		trial.connections[1].fail.Store(false)
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("control did not fail at the selected writer", err)
		}
		pending := trial.activity.game.Snapshot().Pending
		if len(pending) < 2 {
			t.Fatal("fixture lacks an earlier failed command and a later projection", pending)
		}
		laterObjective := false
		for _, command := range pending[1:] {
			laterObjective = laterObjective || command.Type == "objective.activate" && command.Objective == "cyclops"
		}
		if !laterObjective {
			t.Fatal("fixture lacks failed activation followed by unprepared objective/music projection", pending)
		}
		state := trial.activity.game.Snapshot().State
		queue("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "upper", "phase": state["phase"], "index": 200, "epoch": state["sceneEpoch"]}})
		if trial.activity.game.Snapshot().State["checkpointTarget"] == nil {
			t.Fatal("pending writer prevented classified checkpoint proposal")
		}
		trial.activity.mu.Lock()
		err = trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal("successful queued-output drain", err)
		}
		if got := trial.ascent(t, 0); !reflect.DeepEqual(got, before) {
			t.Fatal("queued projection changed pending music age", before, got)
		}
		trial.send(t, "player.respawned", map[string]any{"checkpointCancelled": true})
		if got := trial.ascent(t, 0); !reflect.DeepEqual(got, before) {
			t.Fatal("cancellation after queued projection restarted music", before, got)
		}
		t.Logf("actual queued objective retained tick=%d through failed activation writer, pending proposal and cancellation", before.StartTick)
	})
}
