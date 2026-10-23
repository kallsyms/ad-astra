package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These source-qualified schema probes are generated offline inputs, not a
// retail206 capture. The registered script, admission, projector and successful
// selected writer are real. Historical ordinary native acceptance stays separate.
func siegeAVTrial(t *testing.T, scene int32, state map[string]any) *retailPresentationTrial {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	body, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	terminal, err := DecodeCombatIncident(incident)
	if err != nil {
		t.Fatal(err)
	}
	if state == nil {
		state = map[string]any{}
	}
	state["ready"] = true
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "siege-warmind", Selection: siegeOfTheWarmindSelection,
		Scenes: map[int]int32{1: scene}, OwnerCharacterKey: terminal.Context.Header.Subject.Key,
		CutoffState: state, CutoffEvidence: []string{"Declared ordinary scene admission; no encounter clear, actor terminal or presentation is seeded"},
	})
	siegeAVPlayer(t, trial)
	trial.activity.startedAt = trial.origin
	primary, main := trial.sessions[1], trial.main
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	core := primary.selectedCore
	main.resourceActivity.admit(primary.resourceJoinGeneration, core.Join.ServiceToken, core.Join.Identity.ConnectionIdentity)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, core.Join.ServiceToken)
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	publishInitialMissionLevelForTest(t, main, account, character)
	main.lifetime, main.outbound = trial.ctx, make(chan outboundBatch, 8)
	main.crypto, main.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	ctx, cancel := context.WithCancel(trial.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-main.outbound:
				err := main.writeMessages(batch.messages)
				if batch.done != nil {
					batch.done <- err
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return trial
}

func siegeAVInput(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	if request.Kind == SAKind06 {
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			return err
		}
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.input(trial.ctx, session, request)
}

func siegeAVPlayer(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	session := trial.sessions[1]
	key := session.selectedCore.primaryPlayerSensorKey()
	request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, key,
		session.restorationWire().current.Index/8, session.selectedCore.Senses[key].Sequence+1, true, true)
	writeMSBUintBits(request.Body, 0, 10, uint64(session.restorationWire().sensorEpoch)<<1)
	if err := siegeAVInput(t, trial, request); err != nil {
		t.Fatal("canonical current-player admission", err)
	}
}

func siegeAVSend(t *testing.T, trial *retailPresentationTrial, kind string, data map[string]any) {
	t.Helper()
	if data == nil {
		data = map[string]any{}
	}
	state := trial.activity.game.Snapshot().State
	data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
	trial.Dispatch(t, game.Event{ID: fmt.Sprintf("siege-av/%d/%s", trial.activity.game.Snapshot().Revision, kind), Type: kind, Data: data})
}

func siegeAVRequest(t *testing.T, session *Session, key StorySensorKey, fields bapwire.SchemaFields) SelectedAccountRequest {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(uint64(session.restorationWire().sensorEpoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[key.Variant]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(max(uint32(100), session.selectedCore.Senses[key].Sequence+1)), 32)
	writer.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
}

func siegeAVClear(t *testing.T, trial *retailPresentationTrial, encounter, name string) {
	t.Helper()
	key, err := (storySensorCommand{Registry: siegeOfTheWarmindEncounters[encounter].Registry, Name: name, Family: 1}).sensorKey("siege-warmind")
	if err != nil {
		t.Fatal(err)
	}
	session := trial.sessions[1]
	demand, ok := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(SquadSensorState)
	if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil {
		t.Fatal("missing published finite demand", key)
	}
	for _, consume := range []bool{false, true} {
		entries := map[int]bapwire.SchemaFields{}
		for index, count := range *demand.DesiredMemberCounts {
			if !consume {
				count = 0
			}
			entries[index] = bapwire.SchemaFields{0: {Scalar: uint64(uint32(int32(count)) ^ 0x80000000)}}
		}
		fields := bapwire.SchemaFields{0: {Scalar: uint64(*demand.Generation)},
			10: {Fields: bapwire.SchemaFields{0: {Scalar: uint64(len(entries))},
				1: {Array: &bapwire.SchemaArray{Count: len(entries), Entries: entries}}}}}
		if err := siegeAVInput(t, trial, siegeAVRequest(t, session, key, fields)); err != nil {
			t.Fatal("canonical published-cohort feedback", name, err)
		}
	}
}

func siegeAVClearStage(t *testing.T, trial *retailPresentationTrial, id string) {
	t.Helper()
	for _, group := range siegeOfTheWarmindEncounters[id].Groups {
		siegeAVClear(t, trial, id, group.Name)
	}
}

func siegeAVTrigger(t *testing.T, trial *retailPresentationTrial, index int, serial uint32) error {
	t.Helper()
	siegeAVPlayer(t, trial)
	session := trial.sessions[1]
	body := triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey, StorySensorKey{siegeWarmindMission, 29, index})
	body = authoredTriggerNewSerial(t, body, serial)
	return siegeAVInput(t, trial, NewSelectedAccountRequest(session.serviceToken, SAIncident, body, 0))
}

func siegeAVActor(t *testing.T, trial *retailPresentationTrial, index int, body uint64, retired bool) {
	t.Helper()
	key := StorySensorKey{siegeWarmindBoss, 2, index}
	session := trial.sessions[1]
	actor := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore, key).(ActorSensorState)
	if actor.Generation == nil || !actor.Enabled {
		t.Fatal("actor not actually published", key)
	}
	fields := bapwire.SchemaFields{0: {Scalar: uint64(*actor.Generation)}, 8: {Scalar: body}, 9: {Scalar: 15}, 10: {Scalar: 0}}
	if retired {
		fields[10] = bapwire.SchemaValue{Scalar: 1}
	}
	if err := siegeAVInput(t, trial, siegeAVRequest(t, session, key, fields)); err != nil {
		t.Fatal("canonical actor current-life feedback", key, err)
	}
}

func siegeAVTerminal(t *testing.T, trial *retailPresentationTrial) {
	t.Helper()
	fixture := loadDarkbladeTerminalFixture(t)
	body, err := hex.DecodeString(fixture.Frames[5].RequestBodyHex)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeStoryIncident(body)
	if err != nil {
		t.Fatal(err)
	}
	report, err := DecodeCombatIncident(incident)
	if err != nil || report.Victim.Identity.CombatantNameHash == nil || report.Victim.Unknown10 == nil {
		t.Fatal("independent native ordinary kill layout", err)
	}
	for _, word := range [][2]uint32{{*report.Victim.Identity.CombatantNameHash, 0xcf6ffc25}, {*report.Victim.Unknown10, 0xa1bf7f39}} {
		count := 0
		for bit := 0; bit+32 <= len(incident.Payload)*8; bit++ {
			if readMSBUintBits(incident.Payload, bit, 32) == uint64(word[0]) {
				writeMSBUintBits(incident.Payload, bit, 32, uint64(word[1]))
				count++
			}
		}
		if count != 1 {
			t.Fatal("source terminal identity is not unique", count)
		}
	}
	writeMSBUintBits(incident.Payload, 0, 32, 30000)
	body, err = incident.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := siegeAVInput(t, trial, NewSelectedAccountRequest(trial.sessions[1].serviceToken, SAIncident, body, 0)); err != nil {
		t.Fatal("rebound native terminal ingress", err)
	}
}

func TestSiegeAVFullRegisteredFlowActualWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true})
		for _, id := range []string{"hall", "control"} {
			siegeAVClearStage(t, trial, id)
		}
		if err := siegeAVTrigger(t, trial, 13, 20000); err != nil {
			t.Fatal(err)
		}
		siegeAVActor(t, trial, 17, 15, false)
		siegeAVActor(t, trial, 17, 10, false)
		for _, id := range []string{"intro", "wave-1", "wave-2", "wave-3"} {
			siegeAVClearStage(t, trial, id)
		}
		if trial.activity.game.Snapshot().State["phase"] != "boss" {
			t.Fatal("finite current-life wave pipeline did not reach Might", trial.activity.game.Snapshot().State)
		}
		siegeAVActor(t, trial, 21, 0, true)
		if trial.activity.game.Snapshot().State["completed"] == true {
			t.Fatal("zero getter fabricated an independent Might terminal")
		}
		siegeAVActor(t, trial, 21, 15, false)
		siegeAVTerminal(t, trial)
		siegeAVActor(t, trial, 21, 0, true)
		if trial.activity.game.Snapshot().State["completed"] != true {
			t.Fatal("qualified unique Might terminal did not complete", trial.activity.game.Snapshot().State)
		}
		written := map[int]bool{}
		for _, row := range trial.Observations() {
			if row.Key.Key == 0xef78ad7a && row.Key.Variant == 5 && row.State.Marker == 0 {
				written[row.Key.Index] = true
			}
		}
		for _, index := range []int{1, 2, 10, 11, 12, 13, 14} {
			if !written[index] {
				t.Fatal("full earned writer flow omitted an independently sourced controller", index)
			}
		}
		blob, err := json.Marshal(map[string]any{"runtime_kind": "registered_script_adapters_actual_selected_writer",
			"observations": trial.Observations(), "population_observations": trial.PopulationObservations(),
			"state":  trial.activity.game.Snapshot().State,
			"limits": []string{"Generated native-schema probes, not an original206 capture", "Bunker approach covered independently; no native audible acceptance or timing parity"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("SIEGE_AV_RUNTIME %s", blob)
	})
}

func TestSiegeAVObserverRetainsPublishedLivingCohort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true})
		key := StorySensorKey{siegeWarmindHall, 1, 2}
		core := trial.sessions[1].selectedCore
		before := core.MissionAuthority[key]
		siegeAVClear(t, trial, "hall", siegeOfTheWarmindEncounters["hall"].Groups[1].Name)
		trial.activity.mu.Lock()
		err := trial.activity.resumeMissionScene(trial.ctx, game.Event{ID: "siege-observer-restart", Type: "strike.observation.restarted"})
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		siegeAVPlayer(t, trial)
		if trial.activity.game.Snapshot().State["scene"] != "vault" {
			t.Fatal("fresh observer did not restore the real current scene")
		}
		after := core.MissionAuthority[key]
		if !reflect.DeepEqual(before, after) {
			t.Fatal("ordinary observer replacement recreated a surviving cohort", before, after)
		}
		retired := core.MissionAuthority[StorySensorKey{siegeWarmindHall, 1, 3}].(SquadSensorState)
		if retired.DesiredMemberCounts == nil || !slices.Equal(*retired.DesiredMemberCounts, []int16{0}) {
			t.Fatal("observer refilled a cleared finite cohort", retired)
		}
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
	})
}

func TestSiegeAVObserverDistinguishesLiveAndUnavailableUniqueMight(t *testing.T) {
	for _, retired := range []bool{false, true} {
		t.Run(fmt.Sprintf("retired=%v", retired), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true, "hallCleared": true,
					"controlCleared": true, "consoleActivated": true, "introCleared": true, "wavesCleared": 3})
				key, parent := StorySensorKey{siegeWarmindBoss, 2, 21}, StorySensorKey{siegeWarmindBoss, 1, 20}
				core := trial.sessions[1].selectedCore
				before := core.MissionAuthority[key].(ActorSensorState)
				beforeParent := core.MissionAuthority[parent]
				siegeAVActor(t, trial, 21, 15, false)
				if retired {
					siegeAVActor(t, trial, 21, 0, true)
				}
				trial.activity.mu.Lock()
				err := trial.activity.resumeMissionScene(trial.ctx, game.Event{ID: "siege-actor-observer", Type: "strike.observation.restarted"})
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal(err)
				}
				siegeAVPlayer(t, trial)
				after := core.MissionAuthority[key].(ActorSensorState)
				if !after.Enabled || retired && *after.Generation <= *before.Generation ||
					!retired && *after.Generation != *before.Generation || !reflect.DeepEqual(beforeParent, core.MissionAuthority[parent]) {
					t.Fatal("observer lost the current-life retired distinction", before, after)
				}
				if trial.activity.game.Snapshot().State["completed"] == true {
					t.Fatal("unpaired old retirement fabricated victory")
				}
				mark := trial.PopulationMark()
				trial.Refresh(t, 1)
				seen := false
				for _, row := range trial.PopulationObservations()[mark:] {
					if row.Key == key {
						wire, err := readDevilsLairActorAuthority(row.Record)
						if err != nil || wire.Field0 == nil || *wire.Field0 != *after.Generation {
							t.Fatal("actual writer omitted current owned generation", wire, err)
						}
						seen = true
					}
				}
				if !seen {
					t.Fatal("refresh control never observed the unique actor")
				}
			})
		})
	}
}

func siegeAVMusic(t *testing.T, trial *retailPresentationTrial, mask uint32) retailPresentationObservation {
	t.Helper()
	for _, row := range slices.Backward(trial.Observations()) {
		if row.Key != (StorySensorKey{0xef78ad7a, 5, 1}) {
			continue
		}
		if row.State.Marker != 0 || !slices.Equal(row.State.Arguments, []uint32{mask}) {
			t.Fatal("actual writer has another retained score selection", row, mask)
		}
		return row
	}
	t.Fatal("actual writer never published the earned score")
	return retailPresentationObservation{}
}

func TestSiegeAVConsoleMusicRetainsAgeAndFrozenFailedWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true})
		before := siegeAVMusic(t, trial, 7)
		for _, stage := range []string{"hall", "control"} {
			siegeAVClearStage(t, trial, stage)
		}
		time.Sleep(time.Second)
		mark := trial.Mark()
		trial.connections[1].fail.Store(true)
		if err := siegeAVTrigger(t, trial, 13, 21000); err == nil {
			t.Fatal("writer control did not withhold the actual argument update")
		}
		trial.AssertNone(t, mark, StorySensorKey{0xef78ad7a, 5, 1})
		session := trial.sessions[1]
		published := trial.activity.publishedStrikeCaptureAuthority(session, session.selectedCore,
			StorySensorKey{0xef78ad7a, 5, 1}).(SequenceSensorState)
		if !slices.Equal(published.Arguments, []uint32{7}) || len(trial.activity.storyPending) == 0 {
			t.Fatal("unwritten31 replaced the published7 baseline", published)
		}
		trial.connections[1].fail.Store(false)
		trial.activity.mu.Lock()
		err := trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		after := siegeAVMusic(t, trial, 31)
		assertRetailPresentationRetainedAge(t, before, after)
		mark = trial.Mark()
		if err := siegeAVTrigger(t, trial, 13, 21000); err != nil {
			t.Fatal(err)
		}
		trial.AssertNone(t, mark, StorySensorKey{0xef78ad7a, 5, 1}, StorySensorKey{0xef78ad7a, 5, 12})
		trial.Refresh(t, 1)
		assertRetailPresentationRetainedAge(t, after, siegeAVMusic(t, trial, 31))
	})
}

func TestSiegeAVPendingCancelRetainsMusicAndAcceptedRespawnRestores(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 136, map[string]any{"bunkerOpened": true})
		before := siegeAVMusic(t, trial, 7)
		state := trial.activity.game.Snapshot().State
		mark := trial.Mark()
		siegeAVSend(t, trial, "combat.report", map[string]any{"kind": "death", "solo": true,
			"checkpointWipe": true, "checkpointTarget": map[string]any{
				"scene": "vault", "index": 136, "phase": state["phase"], "epoch": state["sceneEpoch"],
			}})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("control did not qualify the cancellable checkpoint")
		}
		siegeAVSend(t, trial, "player.respawned", map[string]any{"checkpointCancelled": true})
		trial.AssertNone(t, mark, StorySensorKey{0xef78ad7a, 5, 1})
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		assertRetailPresentationRetainedAge(t, before, siegeAVMusic(t, trial, 7))
		mark = trial.Mark()
		siegeAVSend(t, trial, "combat.report", map[string]any{"kind": "death", "solo": true})
		stopped := false
		for _, row := range trial.Observations()[mark:] {
			stopped = stopped || row.Key == (StorySensorKey{0xef78ad7a, 5, 1}) && row.State.Marker == SequenceStoppedMarker
		}
		if !stopped {
			t.Fatal("accepted legacy interruption omitted score release")
		}
		time.Sleep(time.Second)
		siegeAVSend(t, trial, "player.respawned", nil)
		after := siegeAVMusic(t, trial, 7)
		if after.State.StartTick <= before.State.StartTick || after.Header < uint32(after.State.StartTick) {
			t.Fatal("accepted resume lost its fresh clock/score", before, after)
		}
	})
}

func TestSiegeAVBunkerSpeechAndApproachRemainSeparateOnceOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 144, nil)
		seen := false
		for _, row := range trial.Observations() {
			if row.Key == (StorySensorKey{0xef78ad7a, 5, 8}) && row.State.Marker == 0 {
				t.Fatal("room admission replaced the still-unearned door approach")
			}
			seen = seen || row.Key == (StorySensorKey{0xef78ad7a, 5, 7}) && row.State.Marker == 0
		}
		if !seen {
			t.Fatal("first owned bunker admission omitted its source speech")
		}
		before := siegeAVMusic(t, trial, 7)
		if err := siegeAVTrigger(t, trial, 12, 22000); err != nil {
			t.Fatal(err)
		}
		mark := trial.Mark()
		if err := siegeAVTrigger(t, trial, 12, 22000); err != nil {
			t.Fatal(err)
		}
		trial.AssertNone(t, mark, StorySensorKey{0xef78ad7a, 5, 7}, StorySensorKey{0xef78ad7a, 5, 8})
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		assertRetailPresentationRetainedAge(t, before, siegeAVMusic(t, trial, 7))
	})
}

func TestSiegeAVActualNewPrimaryRetainsScoreClockWithoutNarrativeReplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := siegeAVTrial(t, 144, nil)
		before := siegeAVMusic(t, trial, 7)
		old := trial.sessions[1]
		priorClock := old.restorationWire().sensorClock()
		old.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, "siege-av/new-primary", siegeOfTheWarmindSelection)
		if err := replacement.attachGeneratedMission("siege-warmind"); err != nil {
			t.Fatal(err)
		}
		if replacement.selectedCore == old.selectedCore || !replacement.selectedCore.ResumedMission || trial.activity.sockets[0] != replacement {
			t.Fatal("actual C03 did not replace the primary owner")
		}
		scene, err := destinationPackageScene("siege-warmind", 144)
		if err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.policy.Mission.InitializeScene(replacement.selectedCore, scene); err != nil {
			t.Fatal(err)
		}
		replacement.selectedCore.Published, replacement.selectedCore.ClientSceneInitialized = true, true
		replacement.restorationWire().current = &bubbleReference{Index: 144}
		clock := replacement.restorationWire().sensorClock()
		if clock.Sequence < priorClock.Sequence || clock.Frame < priorClock.Frame {
			t.Fatal("actual C03 lost the retained publication clock", priorClock, clock)
		}
		admitStrikePresentationSceneForTest(t, replacement)
		replacement.restorationWire().restoreSensorClock(clock)
		replacement.conn = &storyPartialWriteConn{}
		replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		replacement.lifetime, replacement.outbound = trial.ctx, make(chan outboundBatch, 8)
		trial.sessions[1] = replacement
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		assertRetailPresentationRetainedAge(t, before, siegeAVMusic(t, trial, 7))
		mark := trial.Mark()
		written, err := runCinematicStoryOperation(t, replacement, func(context.Context) error {
			request := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: replacement.serviceToken},
				replacement.selectedCore.primaryPlayerSensorKey(), 18, replacement.selectedCore.Senses[replacement.selectedCore.primaryPlayerSensorKey()].Sequence+1, true, true)
			writeMSBUintBits(request.Body, 0, 10, uint64(replacement.restorationWire().sensorEpoch)<<1)
			return siegeAVInput(t, trial, request)
		}, false)
		if err != nil {
			t.Fatal("actual replacement scene admission/writer", err)
		}
		for _, batch := range written {
			if err := trial.record(1, batch.messages); err != nil {
				t.Fatal(err)
			}
		}
		trial.AssertNone(t, mark, StorySensorKey{0xef78ad7a, 5, 3}, StorySensorKey{0xef78ad7a, 5, 7})
		assertRetailPresentationRetainedAge(t, before, siegeAVMusic(t, trial, 7))
	})
}
