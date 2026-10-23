package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var shadowMusicKey = StorySensorKey{shadowMission, 5, 1}

// Inputs here are labelled translations at the existing decoder boundary, not
// original packet replays. The trial runs the registered305 script, projector,
// typed authority and selected writer. Bank/volume joins are independent evidence
// under progress_logs/2026-10-22-music-trigger-pass/shadow-thief/.
func shadowMusicSend(t *testing.T, trial *retailPresentationTrial, kind string, data map[string]any) {
	t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	for key, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, exists := data[key]; !exists {
			data[key] = state[field]
		}
	}
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("music/%d", trial.activity.game.Snapshot().Revision), Type: kind, Data: data})
}

func shadowMusicTrial(t *testing.T, scene, phase string, index int32, earned bool) *retailPresentationTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "shadow-thief", Selection: installedStrikeActivities[305].Selection, Scenes: map[int]int32{1: index},
		CutoffState: map[string]any{"scene": scene, "phase": phase, "sceneEpoch": 3,
			"boardingEarned": earned, "eyeComplete": earned, "walkerComplete": earned},
		CutoffEvidence: []string{"Declared prior gameplay cutoff; no music authority or cue under test is seeded."},
	})
	// The shared bounded-cutoff harness predates explicit launch hashes. Bind
	// ordinary305 exactly as production selectMissionInstance does, so the
	// unchanged reward path cannot borrow a legacy mission-by-kind policy.
	trial.activity.selection = installedStrikeActivities[305].Selection
	snapshot := trial.activity.game.Snapshot()
	prior := snapshot.Revision
	snapshot.ActivityHash = trial.activity.selection.ActivityHash
	definition := game.ShadowThiefDefinition()
	definition.ActivityHash = snapshot.ActivityHash
	launch, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, nil)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.DefinitionHash = launch.Snapshot().DefinitionHash
	snapshot.Revision++
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.main.server.Store.CommitGameState(t.Context(), snapshot.ID, prior, body, []byte(`{"type":"test.music-launch-binding"}`)); err != nil {
		t.Fatal(err)
	}
	trial.activity.game, err = game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
	if err != nil {
		t.Fatal(err)
	}
	admitStrikePresentationSceneForTest(t, trial.sessions[1])
	trial.sessions[1].restorationWire().restoreSensorClock(sensorClockState{Sequence: 10000, Frame: 10000, At: time.Now()})
	return trial
}

func shadowMusicObserve(t *testing.T, trial *retailPresentationTrial, name string, sequence, vitality int) {
	t.Helper()
	shadowMusicSend(t, trial, "strike.actor", map[string]any{"name": name, "sequence": sequence,
		"generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
}

func shadowMusicClear(t *testing.T, trial *retailPresentationTrial, name string) {
	t.Helper()
	shadowMusicSend(t, trial, "strike.squad", map[string]any{"name": name, "sequence": 1,
		"generation": 7, "authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
}

func shadowMusicTerminal(t *testing.T, trial *retailPresentationTrial, name string) {
	t.Helper()
	shadowMusicSend(t, trial, "strike.actor.killed", map[string]any{"name": name,
		"authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	shadowMusicObserve(t, trial, name, 1, 0)
}

func shadowMusicAssert(t *testing.T, trial *retailPresentationTrial, mark int, marker uint8, mask uint32) retailPresentationObservation {
	t.Helper()
	var got []retailPresentationObservation
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key == shadowMusicKey && !observation.Refresh {
			got = append(got, observation)
		}
	}
	if len(got) != 1 || got[0].State.Marker != marker || !reflect.DeepEqual(got[0].State.Arguments, []uint32{mask}) || got[0].State.Source != nullSensorReference() {
		t.Fatal("missing or incorrect earned music transition", got, marker, mask)
	}
	return got[0]
}

func shadowMusicEnter(t *testing.T, trial *retailPresentationTrial, scene string, index int32) {
	t.Helper()
	session := trial.sessions[1]
	wire := session.restorationWire()
	wire.current = &bubbleReference{Index: index, Ordinal: index, Kind: 1}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(index, true, true); err != nil {
		t.Fatal(err)
	}
	header := wire.sensorSequence
	admitStrikePresentationSceneForTest(t, session)
	wire.restoreSensorClock(sensorClockState{Sequence: header, Frame: header, At: time.Now()})
	shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": scene})
}

func TestShadowThiefMusicEarnedStagesRetainAgeAndReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowMusicTrial(t, "launch-tubes", "approach", 64, false)
		mark := trial.Mark()
		shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": "warrens"})
		initial := shadowMusicAssert(t, trial, mark, 0, 3)
		mark = trial.Mark()
		for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left"} {
			shadowMusicClear(t, trial, name)
		}
		shadowMusicObserve(t, trial, "warrens-taniks", 1, 14)
		trial.AssertNone(t, mark, shadowMusicKey) // Boss allocation cannot replace its earned cohort.
		time.Sleep(time.Second)
		shadowMusicClear(t, trial, "sq_vandal_sword_right")
		heavy := shadowMusicAssert(t, trial, mark, 0, 5)
		assertRetailPresentationRetainedAge(t, initial, heavy)
		mark = trial.Mark()
		shadowMusicClear(t, trial, "sq_vandal_sword_right")
		shadowMusicObserve(t, trial, "warrens-taniks", 1, 14)
		shadowMusicObserve(t, trial, "warrens-taniks", 2, 6)
		trial.AssertNone(t, mark, shadowMusicKey) // Retreat retains native route fallback, no restart.
		if trial.activity.game.Snapshot().State["phase"] != "board" {
			t.Fatal("music changed boarding progression")
		}
		time.Sleep(time.Second)
		shadowMusicEnter(t, trial, "ketch", 56)
		ketch := shadowMusicAssert(t, trial, mark, 0, 40)
		assertRetailPresentationRetainedAge(t, initial, ketch)
		mark = trial.Mark()
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		shadowMusicTerminal(t, trial, "final-taniks")
		trial.AssertNone(t, mark, shadowMusicKey)
		shadowMusicObserve(t, trial, "eye-taniks", 1, 14)
		shadowMusicObserve(t, trial, "eye-taniks", 2, 6)
		for _, name := range []string{"sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"} {
			shadowMusicClear(t, trial, name)
		}
		shadowMusicTerminal(t, trial, "walker")
		shadowMusicTerminal(t, trial, "chase-taniks")
		trial.AssertNone(t, mark, shadowMusicKey) // Final-room witness remains separately required.
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room", "epoch": 1})
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, shadowMusicKey)
		time.Sleep(time.Second)
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		final := shadowMusicAssert(t, trial, mark, 0, 1032)
		assertRetailPresentationRetainedAge(t, initial, final)
		mark = trial.Mark()
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		shadowMusicSend(t, trial, "strike.observation.restarted", nil)
		trial.AssertNone(t, mark, shadowMusicKey)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found := false
		for _, o := range trial.Observations()[mark:] {
			if o.Refresh && o.Key == shadowMusicKey {
				assertRetailPresentationRetainedAge(t, initial, o)
				if !reflect.DeepEqual(o.State, final.State) {
					t.Fatal("refresh changed retained final music", o, final)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("refresh omitted active music")
		}
		snapshot := trial.activity.game.Snapshot()
		definition := game.ShadowThiefDefinition()
		definition.ActivityHash = snapshot.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		trial.sessions[1].closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", installedStrikeActivities[305].Selection, 5678)
		defer replacement.selectedCore.Publication.stop()
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(56, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[shadowMusicKey])
		if err != nil || !reflect.DeepEqual(retained, final.State) {
			t.Fatal("new primary core lost or restarted earned music", retained, final.State, err)
		}
	})
}

func TestShadowThiefMusicDepartureAndCheckpointLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowMusicTrial(t, "warrens", "board", 56, true)
		mark := trial.Mark()
		shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": "ketch"})
		shadowMusicAssert(t, trial, mark, 0, 40)
		mark = trial.Mark()
		shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		shadowMusicSend(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, shadowMusicKey) // Proposed/cancelled wipe retains existing authority.
		time.Sleep(time.Second)
		beforeRetry := trial.sessions[1].selectedCore.MissionAuthority[shadowMusicKey].(SequenceSensorState)
		shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
		epoch := trial.activity.game.Snapshot().State["sceneEpoch"].(float64)
		shadowMusicSend(t, trial, "strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
		var retried []retailPresentationObservation
		for _, o := range trial.Observations()[mark:] {
			if o.Key == shadowMusicKey && !o.Refresh {
				retried = append(retried, o)
			}
		}
		if len(retried) != 2 || retried[0].State.Marker != SequenceStoppedMarker || retried[1].State.Marker != 0 ||
			retried[0].Header >= retried[1].Header || retried[1].State.StartTick <= beforeRetry.StartTick {
			t.Fatal("committed retry did not retire then restart at separate application boundaries", retried, beforeRetry)
		}
		mark = trial.Mark()
		shadowMusicSend(t, trial, "combat.report", map[string]any{"kind": "death", "solo": true})
		shadowMusicAssert(t, trial, mark, SequenceStoppedMarker, 40)
		mark = trial.Mark()
		shadowMusicTerminal(t, trial, "chase-taniks")
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, shadowMusicKey)
		time.Sleep(time.Second)
		shadowMusicSend(t, trial, "player.respawned", nil)
		shadowMusicAssert(t, trial, mark, 0, 40)
		mark = trial.Mark()
		shadowMusicEnter(t, trial, "launch-tubes", 24)
		shadowMusicAssert(t, trial, mark, SequenceStoppedMarker, 40)
		mark = trial.Mark()
		shadowMusicSend(t, trial, "strike.actor", map[string]any{"name": "chase-taniks", "scene": "ketch", "epoch": 4,
			"sequence": 2, "generation": 7, "authorityGeneration": 7, "bodyVitality": 0})
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		shadowMusicSend(t, trial, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, shadowMusicKey, StorySensorKey{shadowMission, 5, 0})
	})
}

func TestShadowThiefMusicIntroDoesNotReplayOnReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowMusicTrial(t, "", "approach", 24, false)
		key := StorySensorKey{shadowMission, 5, 0}
		mark := trial.Mark()
		shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": "launch-tubes"})
		var start retailPresentationObservation
		for _, o := range trial.Observations()[mark:] {
			if o.Key == key && !o.Refresh {
				if start.Key.Key != 0 || o.State.Marker != 0 || len(o.State.Arguments) != 0 {
					t.Fatal("fresh introduction has wrong or duplicate authority", o)
				}
				start = o
			}
		}
		if start.Key != key {
			t.Fatal("fresh admitted launch omitted introduction")
		}
		mark = trial.Mark()
		shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": "launch-tubes"})
		shadowMusicSend(t, trial, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, key)
		shadowMusicEnter(t, trial, "warrens", 64)
		stops := 0
		for _, o := range trial.Observations()[mark:] {
			if o.Key == key && !o.Refresh {
				if o.State.Marker != SequenceStoppedMarker {
					t.Fatal("departed introduction restarted", o)
				}
				stops++
			}
		}
		if stops != 1 {
			t.Fatal("introduction did not retire once at departure", stops)
		}
		mark = trial.Mark()
		shadowMusicEnter(t, trial, "launch-tubes", 24)
		shadowMusicSend(t, trial, "strike.observation.restarted", nil)
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, key)
	})
}

func TestShadowThiefMusicTerminalUsesSecondaryWithoutChangingCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := shadowMusicTrial(t, "warrens", "board", 56, true)
		trial.activity.selection = installedStrikeActivities[305].Selection
		trial.activity.startedAt = time.Now().Add(-time.Minute) // Already-playing cutoff, not music timing.
		account, character, err := trial.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		publishInitialMissionLevelForTest(t, trial.main, account, character)
		primary := trial.sessions[1]
		primary.resourceJoinGeneration = trial.main.resourceActivity.Generation
		trial.main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken,
			primary.selectedCore.Join.Identity.ConnectionIdentity)
		trial.main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
		trial.main.outbound = make(chan outboundBatch, 8)
		trial.main.crypto, trial.main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
		ctx, cancel := context.WithCancel(trial.ctx)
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
		shadowMusicSend(t, trial, "strike.scene.ready", map[string]any{"id": "ketch"})
		shadowMusicTerminal(t, trial, "chase-taniks")
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		mark := trial.Mark()
		shadowMusicSend(t, trial, "strike.actor.killed", map[string]any{"name": "final-taniks",
			"authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
		shadowMusicSend(t, trial, "strike.actor", map[string]any{"name": "final-taniks", "sequence": 1,
			"generation": 6, "authorityGeneration": 7, "bodyVitality": 0})
		trial.AssertNone(t, mark, shadowMusicKey)
		shadowMusicObserve(t, trial, "final-taniks", 2, 0)
		shadowMusicAssert(t, trial, mark, SequenceStoppedMarker, 1032)
		if trial.activity.game.Snapshot().State["phase"] != "mission_complete" {
			t.Fatal("optional music changed normal terminal completion")
		}
		mark = trial.Mark()
		shadowMusicObserve(t, trial, "final-taniks", 2, 0)
		shadowMusicSend(t, trial, "strike.trigger", map[string]any{"name": "final-room"})
		trial.Refresh(t, 1)
		trial.AssertNone(t, mark, shadowMusicKey, StorySensorKey{shadowMission, 5, 2})
	})
}
