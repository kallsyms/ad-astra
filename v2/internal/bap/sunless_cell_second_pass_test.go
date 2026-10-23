package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Checkpoint input is an explicit admitted decoder-boundary premise. The
// registered script, persisted VM, projection and selected writer are real.
func sunlessSecondPassTrial(t *testing.T, stage string) (*sunlessMusicTrial, uint32) {
	t.Helper()
	if stage == "arrival" {
		earned := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
		trial := newSunlessMusicTrialAt(t, earned.runtime.Snapshot().State, 152)
		trial.scene("mausoleum", 152)
		trial.scene("founts", 0)
		return trial, 1
	}
	if stage == "approach" || stage == "boss" {
		trial := newSunlessMusicTrial(t, true)
		if stage == "boss" {
			trial.send("strike.trigger", map[string]any{"name": "descended"})
			return trial, 128
		}
		return trial, 4
	}
	trial := newSunlessMusicTrial(t, false)
	trial.rune("rune_left")
	trial.rune("rune_right")
	if stage == "final-defense" {
		trial.clear("sq_terrace_left", "sq_terrace_right")
		trial.clear("sq_suppress_left", "sq_suppress_right")
		trial.clear("sq_stormers_weak", "sq_stormers_strong")
		return trial, 16
	}
	return trial, 4
}

func sunlessSecondPassProposal(trial *sunlessMusicTrial) {
	trial.t.Helper()
	state := trial.trial.activity.game.Snapshot().State
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
			"index": trial.trial.sessions[1].restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
}

func sunlessSecondPassRetained(trial *sunlessMusicTrial, mark int, mask uint32) {
	trial.t.Helper()
	trial.state(mask)
	for _, observation := range trial.trial.MusicObservations()[mark:] {
		if observation.Key == sunlessMusicKey && !slices.Equal(observation.State.Arguments, []uint32{mask}) {
			trial.t.Fatal("intermediate F11 vector would release or change the retained handle", mask, observation)
		}
	}
}

func TestSunlessCellSecondPassProposalCancellationRetainsF11Selection(t *testing.T) {
	for _, stage := range []string{"arrival", "defense", "final-defense", "approach", "boss"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, mask := sunlessSecondPassTrial(t, stage)
				trial.state(mask)
				mark := trial.trial.MusicMark()
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
					"checkpointTarget": map[string]any{"scene": "foreign", "phase": "foreign", "index": -1, "epoch": -1}})
				for range 2 {
					sunlessSecondPassProposal(trial)
					if trial.trial.activity.game.Snapshot().State["checkpointTarget"] == nil {
						t.Fatal("proposal did not establish a classified pending target")
					}
					sunlessSecondPassRetained(trial, mark, mask)
					activity := trial.trial.activity
					snapshot := activity.game.Snapshot()
					definition := game.SunlessCellDefinition()
					definition.ActivityHash = activity.selection.ActivityHash
					reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.trial.main.server.Store)
					if err != nil {
						t.Fatal(err)
					}
					activity.game = reopened
					if reopened.Snapshot().State["interrupted"] != true {
						t.Fatal("persistent reopen lost the pending proposal")
					}
					sunlessSecondPassRetained(trial, mark, mask)
					activity.mu.Lock()
					err = activity.policy.Mission.Resume(trial.trial.ctx, activity, fmt.Sprintf("sunless-pending/%s/%d", stage, trial.serial))
					if err == nil {
						err = activity.drain(trial.trial.ctx)
					}
					activity.mu.Unlock()
					if err != nil {
						t.Fatal("registered Resume during proposal", err)
					}
					sunlessSecondPassRetained(trial, mark, mask)
					trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
					sunlessSecondPassRetained(trial, mark, mask)
					trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
					trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
					sunlessSecondPassRetained(trial, mark, mask)
				}
				t.Logf("%s retained complete F11 [%d] through two proposals, VM reopens, Resume and cancellations; F11 has no activation clock", stage, mask)
			})
		})
	}
}

func TestSunlessCellSecondPassCommittedRetryReleasesF11ThroughFrozenWriter(t *testing.T) {
	for _, stage := range []string{"arrival", "defense", "boss"} {
		t.Run(stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial, mask := sunlessSecondPassTrial(t, stage)
				trial.state(mask)
				sunlessSecondPassProposal(trial)
				sunlessSecondPassRetained(trial, trial.trial.MusicMark(), mask)
				activity, session := trial.trial.activity, trial.trial.sessions[1]
				state := activity.game.Snapshot().State
				trial.serial++
				if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("sunless-retry/%d", trial.serial), Type: "strike.checkpoint.retry", Data: map[string]any{
					"scene": state["scene"], "epoch": state["sceneEpoch"].(float64) + 1,
				}}); err != nil {
					t.Fatal(err)
				}
				published := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, sunlessMusicKey)
				mark := trial.trial.MusicMark()
				trial.trial.connections[1].fail.Store(true)
				activity.mu.Lock()
				err := activity.drain(trial.trial.ctx)
				activity.mu.Unlock()
				trial.trial.connections[1].fail.Store(false)
				if !errors.Is(err, io.ErrClosedPipe) || trial.trial.MusicMark() != mark ||
					!reflect.DeepEqual(published, activity.publishedStrikeCaptureAuthority(session, session.selectedCore, sunlessMusicKey)) {
					t.Fatal("failed selected write advanced music publication", err)
				}
				activity.mu.Lock()
				err = activity.drain(trial.trial.ctx)
				activity.mu.Unlock()
				if err != nil {
					t.Fatal("frozen retry", err)
				}
				var vectors [][]uint32
				for _, observation := range trial.trial.MusicObservations()[mark:] {
					if observation.Key == sunlessMusicKey {
						vectors = append(vectors, observation.State.Arguments)
					}
				}
				if len(vectors) == 0 || !slices.Equal(vectors[0], []uint32{0}) {
					t.Fatal("committed retry did not explicitly release the prior F11 handle before reconstruction", vectors)
				}
				after := uint32(0)
				if stage == "boss" {
					after = 4
				}
				trial.state(after)
				trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
				trial.send("strike.observation.restarted", nil)
				trial.state(after)
				if stage == "arrival" {
					trial.scene("mausoleum", 152)
					trial.scene("founts", 0)
					trial.state(0)
				}
				t.Logf("%s committed retry vectors=%v; failed writer kept frozen authority; finite arrival remains retired", stage, vectors)
			})
		})
	}
}

func TestSunlessCellSecondPassQueuedSelectionKeepsEarnedDescentDuringProposal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, mask := sunlessSecondPassTrial(t, "approach")
		trial.state(mask)
		activity := trial.trial.activity
		dispatch := func(kind string, data map[string]any) {
			t.Helper()
			state := activity.game.Snapshot().State
			data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
			trial.serial++
			data["sequence"] = trial.serial
			if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("sunless-queued/%d", trial.serial), Type: kind, Data: data}); err != nil {
				t.Fatal(err)
			}
		}
		dispatch("strike.trigger", map[string]any{"name": "descended"})
		trial.trial.connections[1].fail.Store(true)
		activity.mu.Lock()
		err := activity.drain(trial.trial.ctx)
		activity.mu.Unlock()
		trial.trial.connections[1].fail.Store(false)
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("earlier selected output did not fail", err)
		}
		pending := activity.game.Snapshot().Pending
		later := false
		for _, command := range pending[1:] {
			later = later || command.Type == "encounter.activate" && command.Objective == "music/boss"
		}
		if !later {
			t.Fatal("fixture lacks a later unprepared earned music selection", pending)
		}
		state := activity.game.Snapshot().State
		dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
				"index": trial.trial.sessions[1].restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
		if activity.game.Snapshot().State["checkpointTarget"] == nil {
			t.Fatal("pending output prevented classification of the proposal")
		}
		mark := trial.trial.MusicMark()
		activity.mu.Lock()
		err = activity.drain(trial.trial.ctx)
		activity.mu.Unlock()
		if err != nil {
			t.Fatal("frozen earlier output and later id-specific projection", err)
		}
		sunlessSecondPassRetained(trial, mark, 128)
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		sunlessSecondPassRetained(trial, mark, 128)
	})
}
