package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func ishtarSecondWriterEvidence(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	blob, err := json.Marshal(trial.Observations())
	if err != nil {
		t.Error(err)
		return
	}
	t.Logf("D1_ISHTAR_SECOND_PASS_WRITER_JSON=%s", blob)
}

// The checkpoint target is the existing decoder's qualified current-life
// proposal. These tests exercise its registered script and selected writer;
// they do not identify an original retail death packet or audible transition.
func ishtarSecondProposal(trial *retailPresentationTrial) map[string]any {
	state := trial.activity.game.Snapshot().State
	return map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "campus", "phase": state["phase"],
			"index": 168, "epoch": state["sceneEpoch"]}}
}

func TestIshtarCollectiveSecondPassPendingWipeKeepsDefenseOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		defer ishtarSecondWriterEvidence(t, trial)
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "campus", "phase": "defense", "index": 168, "epoch": -1}})
		ishtarAVMusic(t, trial, 0, &started)
		send("combat.report", ishtarSecondProposal(trial))
		if trial.activity.game.Snapshot().State["checkpointTarget"] == nil {
			t.Fatal("fixture did not establish a cancellable checkpoint proposal")
		}
		ishtarAVMusic(t, trial, 0, &started)
		state := trial.activity.game.Snapshot()
		definition := game.IshtarCollectiveDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(trial.ctx, state.ID, state.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		trial.activity.mu.Lock()
		err = trial.activity.policy.Mission.Resume(trial.ctx, trial.activity, "pending-ishtar-defense")
		if err == nil {
			err = trial.activity.drain(trial.ctx)
		}
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal("registered Resume during proposal", err)
		}
		ishtarAVMusic(t, trial, 0, &started)
		send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
		ishtarAVMusic(t, trial, 0, &started)
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		ishtarAVMusic(t, trial, 0, &started)
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		ishtarAVMusic(t, trial, 0, &started)
		t.Logf("pending/reopened/Resume/cancelled defense retained marker=%d tick=%d arguments=%v", started.Marker, started.StartTick, started.Arguments)
	})
}

func TestIshtarCollectiveSecondPassFailedEarlierWriterKeepsLaterDefenseIntent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		defer ishtarSecondWriterEvidence(t, trial)
		activity := trial.activity
		state := activity.game.Snapshot().State
		if err := activity.game.Dispatch(trial.ctx, game.Event{ID: "second-pass/analysis", Type: "strike.interaction", Data: map[string]any{
			"name": "analyze", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal(err)
		}
		pending := activity.game.Snapshot().Pending
		laterMusic := false
		for _, command := range pending[1:] {
			laterMusic = laterMusic || command.Type == "encounter.activate" && command.Objective == "music/defense"
		}
		if !laterMusic {
			t.Fatal("fixture lacks a later unprepared defense intent", pending)
		}
		mark := trial.Mark()
		trial.connections[1].fail.Store(true)
		activity.mu.Lock()
		err := activity.drain(trial.ctx)
		activity.mu.Unlock()
		trial.connections[1].fail.Store(false)
		if !errors.Is(err, io.ErrClosedPipe) || trial.Mark() != mark {
			t.Fatal("earlier selected write did not fail without publication", err)
		}
		if err := activity.game.Dispatch(trial.ctx, game.Event{ID: "second-pass/pending-wipe", Type: "combat.report", Data: ishtarSecondProposal(trial)}); err != nil {
			t.Fatal(err)
		}
		activity.mu.Lock()
		err = activity.drain(trial.ctx)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("retry of failed earlier writer and later defense command", err)
		}
		started := ishtarAVMusic(t, trial, 0, nil)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == ishtarDefenseMusicKey && row.State.Marker == SequenceStoppedMarker {
				t.Fatal("pending proposal appended an unintended native release after the earned defense intent", row)
			}
		}
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		ishtarAVMusic(t, trial, 0, &started)
		t.Logf("failed earlier writer and later unprepared intent published marker=%d tick=%d arguments=%v", started.Marker, started.StartTick, started.Arguments)
	})
}

func TestIshtarCollectiveSecondPassCommittedRetryReplacesDefenseOccurrence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		defer ishtarSecondWriterEvidence(t, trial)
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		send("combat.report", ishtarSecondProposal(trial))
		ishtarAVMusic(t, trial, 0, &started)
		mark := trial.Mark()
		state := trial.activity.game.Snapshot().State
		send("strike.checkpoint.retry", map[string]any{"scene": "campus", "epoch": state["sceneEpoch"].(float64) + 1})
		restarted := ishtarAVMusic(t, trial, 0, nil)
		stopped := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key != ishtarDefenseMusicKey || row.Refresh {
				continue
			}
			if row.State.Marker == SequenceStoppedMarker {
				stopped = true
			} else if !stopped {
				t.Fatal("committed retry started a replacement before releasing the old occurrence", row)
			}
		}
		if !stopped || restarted.StartTick <= started.StartTick {
			t.Fatal("committed retry did not release and replace defense playback", started, restarted)
		}
		trial.AssertNone(t, mark, StorySensorKey{0x7e8804eb, 5, 11})
		t.Logf("committed retry released tick=%d then started tick=%d with arguments=%v", started.StartTick, restarted.StartTick, restarted.Arguments)
	})
}

func TestIshtarCollectiveSecondPassLegacyRespawnRestartsReleasedDefense(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, send := newIshtarAVServing(t)
		defer ishtarSecondWriterEvidence(t, trial)
		send("strike.interaction", map[string]any{"name": "analyze"})
		started := ishtarAVMusic(t, trial, 0, nil)
		send("combat.report", map[string]any{"kind": "death", "solo": true})
		ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		send("player.respawned", map[string]any{"epoch": -1})
		ishtarAVMusic(t, trial, SequenceStoppedMarker, nil)
		send("player.respawned", nil)
		restarted := ishtarAVMusic(t, trial, 0, nil)
		if restarted.StartTick <= started.StartTick {
			t.Fatal("accepted legacy respawn did not replace the released occurrence", started, restarted)
		}
		send("player.respawned", nil)
		ishtarAVMusic(t, trial, 0, &restarted)
		t.Logf("legacy interruption released tick=%d; accepted respawn started tick=%d", started.StartTick, restarted.StartTick)
	})
}

func TestIshtarCollectiveSecondPassOriginalAnalysisPublicationScope(t *testing.T) {
	segment := loadRetailPresentationSegment(t, "ishtar-brackets.json", "ishtar-analysis-repeats")
	for _, anchor := range segment.Anchors {
		var found bool
		for _, output := range segment.OriginalOutputs {
			if output.ID != anchor.OutputID {
				continue
			}
			stream, err := parseSensorInitializationRecords(retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID))
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if record.Key.Key != 0x7e8804eb || record.Key.Variant != 5 || record.Bits <= 2 {
					continue
				}
				state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("original %s narrative=%s marker=%d tick=%d args=%v", output.ID, fmt.Sprint(record.Key), state.Marker, state.StartTick, state.Arguments)
				if record.Key.Index == 11 && state.Marker == 0 {
					found = true
				}
				if record.Key.Index == 12 && state.Marker != SequenceStoppedMarker {
					t.Fatal("original scan publication also starts the independently owned warning; review its boundary", output.ID)
				}
			}
		}
		if !found {
			t.Fatal("original analysis lost its independent complete S05 witness", anchor.ID)
		}
	}
}
