package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Decoder-boundary checkpoint events are explicit premises. The registered307
// script, persistent VM, projector, admitted selected writer and refresh are real.
func wintersSecondPassProposal(trial *wintersMusicTrial) {
	trial.t.Helper()
	state := trial.trial.activity.game.Snapshot().State
	trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
			"index": trial.trial.sessions[1].restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
}

func TestWintersRunSecondPassModernProposalAndCancellationRetainPublishedMusic(t *testing.T) {
	for _, stage := range []string{"intro", "dock", "arena"} {
		t.Run(stage, func(t *testing.T) {
			var trial *wintersMusicTrial
			key := wintersMusicIntroKey
			if stage == "intro" {
				trial = newWintersMusicTrialAt(t, "headlands", 160)
				trial.scene("winters_lair", 184)
			} else {
				trial = newWintersMusicTrial(t)
				key = wintersMusicDockKey
				if stage == "arena" {
					trial.releaseObjective()
					key = wintersMusicArenaKey
				} else {
					trial.defense()
				}
			}
			before := trial.state(key)
			if before.Marker != 0 || before.StartTick <= 0 {
				t.Fatal("control did not establish a playing occurrence", before)
			}
			assertRetained := func(label string) {
				t.Helper()
				trial.trial.Refresh(t, 1)
				if got := trial.state(key); !reflect.DeepEqual(got, before) {
					t.Fatal(label, "changed the published occurrence", before, got)
				}
			}
			trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": "foreign", "phase": "foreign", "index": -1, "epoch": -1}})
			assertRetained("rejected target")
			for range 2 {
				wintersSecondPassProposal(trial)
				if trial.trial.activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("proposal did not establish the pending checkpoint hold")
				}
				assertRetained("pending proposal")
				activity := trial.trial.activity
				saved := activity.game.Snapshot()
				definition := game.WintersRunDefinition()
				definition.ActivityHash = activity.selection.ActivityHash
				reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, definition, trial.trial.main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				activity.game = reopened
				if activity.game.Snapshot().State["interrupted"] != true {
					t.Fatal("VM reopening did not preserve the pending proposal")
				}
				assertRetained("pending VM reopen")
				activity.mu.Lock()
				err = activity.policy.Mission.Resume(trial.trial.ctx, activity, fmt.Sprintf("pending-%s-%d", stage, trial.serial))
				if err == nil {
					err = activity.drain(trial.trial.ctx)
				}
				activity.mu.Unlock()
				if err != nil {
					t.Fatal("registered Resume during proposal", err)
				}
				assertRetained("registered pending Resume")
				trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
				assertRetained("stale cancellation")
				trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
				assertRetained("accepted cancellation")
				trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
				assertRetained("duplicate cancellation")
			}
			t.Logf("%s cancellation retained marker=%d start_tick=%d arguments=%v", stage, before.Marker, before.StartTick, before.Arguments)
		})
	}
}

func TestWintersRunSecondPassCommittedRetryRetiresFiniteIntroThroughFrozenWriter(t *testing.T) {
	trial := newWintersMusicTrialAt(t, "headlands", 160)
	trial.scene("winters_lair", 184)
	before := trial.state(wintersMusicIntroKey)
	wintersSecondPassProposal(trial)
	activity, session := trial.trial.activity, trial.trial.sessions[1]
	trial.trial.Refresh(t, 1)
	if got := trial.state(wintersMusicIntroKey); !reflect.DeepEqual(got, before) {
		t.Fatal("proposal prematurely retired finite intro", before, got)
	}
	state := activity.game.Snapshot().State
	trial.serial++
	if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("music-contract/%d", trial.serial), Type: "strike.checkpoint.retry", Data: map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"].(float64) + 1,
	}}); err != nil {
		t.Fatal(err)
	}
	published := activity.publishedStrikeCaptureAuthority(session, session.selectedCore, wintersMusicIntroKey)
	mark := trial.trial.Mark()
	trial.trial.connections[1].fail.Store(true)
	activity.mu.Lock()
	err := activity.drain(trial.trial.ctx)
	activity.mu.Unlock()
	trial.trial.connections[1].fail.Store(false)
	if !errors.Is(err, io.ErrClosedPipe) || trial.trial.Mark() != mark ||
		!reflect.DeepEqual(published, activity.publishedStrikeCaptureAuthority(session, session.selectedCore, wintersMusicIntroKey)) {
		t.Fatal("failed whole write advanced finite intro publication", err)
	}
	activity.mu.Lock()
	err = activity.drain(trial.trial.ctx)
	activity.mu.Unlock()
	if err != nil {
		t.Fatal("frozen retry", err)
	}
	trial.stopped(wintersMusicIntroKey, wintersMusicDockKey, wintersMusicArenaKey)
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	trial.send("strike.observation.restarted", nil)
	trial.scene("headlands", 160)
	trial.scene("winters_lair", 184)
	trial.stopped(wintersMusicIntroKey)
	t.Logf("finite intro stopped only after committed retry; failed transport retained prior publication; successful frozen output and later reentry remain stopped")
}

func TestWintersRunSecondPassPendingTargetPreservesQueuedMusicThroughActualWriter(t *testing.T) {
	for _, arena := range []bool{false, true} {
		t.Run(fmt.Sprintf("arena=%t", arena), func(t *testing.T) {
			trial := newWintersMusicTrialAt(t, "headlands", 160)
			key := wintersMusicIntroKey
			if arena {
				trial = newWintersMusicTrial(t)
				trial.releaseObjective()
				key = wintersMusicArenaKey
			}
			activity, session := trial.trial.activity, trial.trial.sessions[1]
			before := trial.state(key)
			dispatch := func(kind string, data map[string]any) {
				t.Helper()
				state := activity.game.Snapshot().State
				for name, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
					if _, supplied := data[name]; !supplied {
						data[name] = state[field]
					}
				}
				trial.serial++
				if err := activity.game.Dispatch(trial.trial.ctx, game.Event{ID: fmt.Sprintf("music-contract/%d", trial.serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			if arena {
				// Release changes the objective while retaining the same arena
				// cue; its narration precedes the later music outbox command.
				dispatch("strike.trigger", map[string]any{"name": "summon"})
			} else {
				// Declare the same admitted map transition used by scene(). The
				// first objective write fails before its following music intent.
				clock := session.restorationWire().sensorClock()
				session.mu.Lock()
				session.restorationWire().current = &bubbleReference{Index: 184, Ordinal: 184, Kind: 1}
				session.selectedCore.PhaseScenes.observeCurrent(*session.restorationWire().current)
				_, err := session.selectedCore.buildDestinationSensorSnapshot(184, true, true)
				session.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				admitStrikePresentationSceneForTest(t, session)
				session.restorationWire().restoreSensorClock(clock)
				dispatch("strike.scene.ready", map[string]any{"id": "winters_lair"})
			}
			trial.trial.connections[1].fail.Store(true)
			activity.mu.Lock()
			err := activity.drain(trial.trial.ctx)
			activity.mu.Unlock()
			trial.trial.connections[1].fail.Store(false)
			if !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("control did not fail at the selected writer", err)
			}
			pending := activity.game.Snapshot().Pending
			if len(pending) < 2 {
				t.Fatal("fixture lacks an earlier failed command and a later intent", pending)
			}
			musicAfterFirst := false
			for _, command := range pending[1:] {
				musicAfterFirst = musicAfterFirst || command.Type == "encounter.activate" && command.Objective == "music"
			}
			if !musicAfterFirst {
				t.Fatal("fixture lacks a later unprepared music intent", pending)
			}
			state := activity.game.Snapshot().State
			dispatch("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": state["scene"], "phase": state["phase"],
					"index": session.restorationWire().current.Index, "epoch": state["sceneEpoch"]}})
			if activity.game.Snapshot().State["checkpointTarget"] == nil {
				t.Fatal("checkpoint hold was not classified while output was pending")
			}
			activity.mu.Lock()
			err = activity.drain(trial.trial.ctx)
			activity.mu.Unlock()
			if err != nil {
				t.Fatal("successful pending-output drain", err)
			}
			trial.trial.Refresh(t, 1)
			if got := trial.state(key); !reflect.DeepEqual(got, before) || activity.game.Snapshot().State["interrupted"] != true {
				t.Fatal("later projection reinterpreted a classified pending target as an accepted stop", before, got)
			}
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			trial.trial.Refresh(t, 1)
			if got := trial.state(key); !reflect.DeepEqual(got, before) {
				t.Fatal("cancellation after delayed projection changed playback age", before, got)
			}
			t.Logf("queued music retained marker=%d tick=%d through failed earlier writer, classified proposal and cancellation", before.Marker, before.StartTick)
		})
	}
}
