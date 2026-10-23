package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These are labelled canonical-schema inputs, not altered captured packets.
// Independent bank metadata establishes the output controller/action path.
func devilsLairMusicSquad(t *testing.T, trial *retailPresentationTrial, key StorySensorKey, sequence uint32, state, count uint64) {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	w.WriteBit(true)
	w.WriteUint(uint64(key.Key), 32)
	w.WriteUint(uint64(key.Variant+1), 7)
	w.WriteUint(uint64(key.Index+32768), 16)
	w.WriteBit(true)
	fields := bapwire.SchemaFields{3: {Scalar: count}, 7: {Scalar: state}}
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&w); err != nil {
		t.Fatal(err)
	}
	w.WriteUint(uint64(sequence), 32)
	w.WriteBit(false)
	session := trial.sessions[1]
	req := NewSelectedAccountRequest(session.serviceToken, SAKind06, w.Bytes(), 0)
	if _, err := session.destinationCoreSensorFeedback(req); err != nil {
		t.Fatal("canonical music witness rejected by actual ingress", err)
	}
	if err := trial.activity.devilsObjectiveInput(trial.ctx, session, req); err != nil {
		t.Fatal(err)
	}
}

func devilsLairMusicTrial(t *testing.T, scene, phase string, index int32, priorMusic ...string) *retailPresentationTrial {
	t.Helper()
	state := map[string]any{"ready": true, "scene": scene, "sceneEpoch": 3, "phase": phase, "interrupted": false, "squads": map[string]any{}}
	if len(priorMusic) > 0 {
		state["combatMusic"] = priorMusic[0]
	}
	return newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "devils-lair", Selection: devilsLairActivity, Scenes: map[int]int32{1: index},
		CutoffState:    state,
		CutoffEvidence: []string{"Music-only contract cutoff: real registered script, canonical sensed fields and actual selected writer; not an original packet replay"},
	})
}

func devilsLairMusicObservations(trial *retailPresentationTrial, mark int, key StorySensorKey) []retailPresentationObservation {
	var out []retailPresentationObservation
	for _, o := range trial.Observations()[mark:] {
		if o.Key == key && !o.Refresh {
			out = append(out, o)
		}
	}
	return out
}

func devilsLairAssertMusicMarker(t *testing.T, trial *retailPresentationTrial, mark int, key StorySensorKey, marker uint8) retailPresentationObservation {
	t.Helper()
	out := devilsLairMusicObservations(trial, mark, key)
	if len(out) != 1 || out[0].State.Marker != marker || !reflect.DeepEqual(out[0].State.Arguments, []uint32{1}) || out[0].State.Source != nullSensorReference() {
		t.Fatal("earned music policy did not produce its source-qualified controller state", key, out)
	}
	return out[0]
}

func TestDevilsLairMusicWalkerRequiresLiveEncounterAndRetiresOnClear(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := devilsLairMusicTrial(t, "blast", "walker", 16)
		key := StorySensorKey{0xc65adeef, 5, 1}
		tank := StorySensorKey{0x634863c2, 1, 0}
		// Resolve the independently installed authored squad instead of assuming its index.
		bindings, err := devilsBindings()
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for k, name := range bindings["blast"].squads {
			if name == "sq_tank" {
				tank = k
				found = true
			}
		}
		if !found {
			t.Fatal("installed Walker squad missing")
		}
		mark := trial.Mark()
		devilsLairMusicSquad(t, trial, tank, 1, 2, 0)
		trial.AssertNone(t, mark, key)
		devilsLairMusicSquad(t, trial, tank, 2, 4, 1)
		start := devilsLairAssertMusicMarker(t, trial, mark, key, 0)
		mark = trial.Mark()
		devilsLairMusicSquad(t, trial, tank, 2, 4, 1)
		devilsLairMusicSquad(t, trial, tank, 1, 4, 1)
		trial.AssertNone(t, mark, key)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found = false
		for _, o := range trial.Observations()[mark:] {
			if o.Refresh && o.Key == key {
				assertRetailPresentationRetainedAge(t, start, o)
				if !reflect.DeepEqual(start.State, o.State) {
					t.Fatal("refresh changed Walker music State")
				}
				found = true
			}
		}
		if !found {
			t.Fatal("refresh omitted active State controller")
		}
		mark = trial.Mark()
		devilsLairMusicSquad(t, trial, tank, 3, 2, 0)
		devilsLairAssertMusicMarker(t, trial, mark, key, SequenceStoppedMarker)
		if trial.activity.game.Snapshot().State["phase"] != "reach_lair" {
			t.Fatal("optional music changed Walker completion")
		}
	})
}

func TestDevilsLairMusicSepiksWaitsForDefendersAndFreshFightWitness(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := devilsLairMusicTrial(t, "lair", "sepiks_guards", 168)
		key := StorySensorKey{0xc65adeef, 5, 2}
		bindings, err := devilsBindings()
		if err != nil {
			t.Fatal(err)
		}
		boss := StorySensorKey{}
		for k, name := range bindings["lair"].squads {
			if name == "sq_bossbattle_boss01" {
				boss = k
			}
		}
		if boss.Key == 0 {
			t.Fatal("installed Sepiks squad missing")
		}
		mark := trial.Mark()
		devilsLairMusicSquad(t, trial, boss, 1, 4, 1)
		trial.AssertNone(t, mark, key) // Allocated/immune boss is not the earned fight.
		serial := 0
		for _, name := range []string{"sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04"} {
			for sequence, state := range []int{4, 2} {
				serial++
				count := 1
				if state == 2 {
					count = 0
				}
				trial.Dispatch(t, game.Event{ID: fmt.Sprint("guard", serial), Type: "strike.squad.state", Data: map[string]any{"scene": "lair", "epoch": 3, "name": name, "sequence": sequence + 1, "state": state, "memberCount": count}})
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "sepiks" {
			t.Fatal("defenders did not earn boss activation")
		}
		trial.AssertNone(t, mark, key)
		devilsLairMusicSquad(t, trial, boss, 1, 4, 1)
		trial.AssertNone(t, mark, key) // Old intro report cannot satisfy the new phase.
		devilsLairMusicSquad(t, trial, boss, 2, 4, 1)
		devilsLairAssertMusicMarker(t, trial, mark, key, 0)
		mark = trial.Mark()
		trial.Dispatch(t, game.Event{ID: "music/wipe", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true}})
		devilsLairAssertMusicMarker(t, trial, mark, key, SequenceStoppedMarker)
		mark = trial.Mark()
		devilsLairMusicSquad(t, trial, boss, 3, 4, 1)
		trial.AssertNone(t, mark, key)
		trial.Dispatch(t, game.Event{ID: "music/respawn", Type: "player.respawned", Data: map[string]any{"scene": "lair", "epoch": 3}})
		trial.AssertNone(t, mark, key)
		time.Sleep(time.Second)
		devilsLairMusicSquad(t, trial, boss, 4, 4, 1)
		restarted := devilsLairAssertMusicMarker(t, trial, mark, key, 0)
		snapshot := trial.activity.game.Snapshot()
		definition := game.DevilsLairDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		old := trial.sessions[1]
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", devilsLairActivity, 5678)
		defer replacement.selectedCore.Publication.stop()
		body, err := replacement.selectedCore.buildDestinationSensorSnapshot(168, true, true)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		retained, err := decodeRetailPresentationSequence(records[key])
		if err != nil || !reflect.DeepEqual(retained, restarted.State) {
			t.Fatal("replacement constructor lost earned music", retained, restarted.State, err)
		}
	})
}

func TestDevilsLairMusicStateHandoffStopsOldControllerFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := devilsLairMusicTrial(t, "lair", "sepiks", 168, "walker")
		oldKey, newKey := StorySensorKey{0xc65adeef, 5, 1}, StorySensorKey{0xc65adeef, 5, 2}
		trial.sessions[1].selectedCore.MissionAuthority[oldKey] = SequenceSensorState{StartTick: 9900, Marker: 0, Arguments: []uint32{1}, Source: nullSensorReference()}
		bindings, err := devilsBindings()
		if err != nil {
			t.Fatal(err)
		}
		mark := trial.Mark()
		for key, name := range bindings["lair"].squads {
			if name == "sq_bossbattle_boss01" {
				devilsLairMusicSquad(t, trial, key, 1, 4, 1)
			}
		}
		var order []StorySensorKey
		for _, o := range trial.Observations()[mark:] {
			if o.Key == oldKey || o.Key == newKey {
				order = append(order, o.Key)
			}
		}
		if !reflect.DeepEqual(order, []StorySensorKey{oldKey, newKey}) {
			t.Fatal("old State reset could clobber the new music activity State", order)
		}
		stopped := devilsLairAssertMusicMarker(t, trial, mark, oldKey, SequenceStoppedMarker)
		started := devilsLairAssertMusicMarker(t, trial, mark, newKey, 0)
		// The script emits separate durable stop/start effects. Their actual
		// selected-writer publications must remain distinct application stages,
		// not merely differently ordered resources in one sensor snapshot.
		if stopped.Header >= started.Header {
			t.Fatal("shared-State reset and new Play collapsed into one application stage", stopped, started)
		}
	})
}

func TestDevilsLairMusicBossTerminalStopsWithoutChangingCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := devilsLairMusicTrial(t, "lair", "sepiks", 168)
		trial.activity.selection = devilsLairActivity
		trial.activity.startedAt = time.Now().Add(-time.Minute) // Explicit already-playing cutoff, not a music timer.
		account, character, err := trial.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		publishInitialMissionLevelForTest(t, trial.main, account, character)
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
		// This cutoff includes the owned service/player admission required by
		// the unchanged completion projector; ordinary music cases do not need
		// to fabricate reward or resource readiness.
		prepareMissionResourcesForTest(t, trial.main, trial.sessions[1], "devils-lair")
		admitStrikePresentationSceneForTest(t, trial.sessions[1])
		// Keep this harness's existing10000-tick world clock; the general
		// presentation-admission helper otherwise starts a500-tick fixture.
		trial.sessions[1].restorationWire().restoreSensorClock(sensorClockState{Sequence: 10000, Frame: 10000, At: time.Now()})
		music := StorySensorKey{0xc65adeef, 5, 2}
		bindings, err := devilsBindings()
		if err != nil {
			t.Fatal(err)
		}
		boss := StorySensorKey{}
		for key, name := range bindings["lair"].squads {
			if name == "sq_bossbattle_boss01" {
				boss = key
			}
		}
		devilsLairMusicSquad(t, trial, boss, 1, 4, 1)
		mark := trial.Mark()
		devilsLairMusicSquad(t, trial, boss, 2, 2, 0)
		devilsLairAssertMusicMarker(t, trial, mark, music, SequenceStoppedMarker)
		if trial.activity.game.Snapshot().State["phase"] != "mission_complete" {
			t.Fatal("music changed the normal boss completion")
		}
		mark = trial.Mark()
		devilsLairMusicSquad(t, trial, boss, 2, 2, 0)
		trial.AssertNone(t, mark, music)
	})
}
