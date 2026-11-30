package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var warmindAVMusic = StorySensorKey{0x82945a01, 5, 23}

func warmindAVPlayerBefore(t *testing.T, source retailPresentationSegment, before retailPresentationInput) retailPresentationInput {
	t.Helper()
	var latest retailPresentationInput
	for _, input := range source.OriginalInputs {
		if input.Kind != SAKind06 || input.TimestampUS > before.TimestampUS || input.TimestampUS < latest.TimestampUS {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		update, err := DecodeStorySense(body[4:])
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range update.Records {
			if record.PlayerState != nil {
				latest = input
			}
		}
	}
	if latest.ID == "" {
		t.Fatal("no original preceding player observation", before.ID)
	}
	return latest
}

func warmindAVPrivateTrial(t *testing.T, phase string) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	return warmindAVPrivateTrialBefore(t, phase, 58880)
}

func warmindAVPrivateTrialBefore(t *testing.T, phase string, frame int) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	source := loadRetailPresentationSegment(t, "warmind-av-private-flow.json", "warmind-private-flow")
	var boundary retailPresentationInput
	for _, input := range source.OriginalInputs {
		if input.FrameOrder == frame {
			boundary = input
			break
		}
	}
	if boundary.ID == "" {
		t.Fatal("missing original private cutoff boundary", frame)
	}
	player := warmindAVPlayerBefore(t, source, boundary)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "warmind", Selection: warmindActivity, Scenes: map[int]int32{1: 72},
		OwnerCharacterKey: 0x200000000ef35ec8,
		CutoffState:       map[string]any{"phase": phase, "scene": "terrestrial", "sceneEpoch": 1, "observationEpoch": 0},
		CutoffEvidence:    []string{player.ID, "Explicit earned private Terrestrial admission; initial source58400 music23 is stopped, not the later active state under test"},
		OriginUS:          player.TimestampUS,
	})
	trial.Observe(t, 1, player)
	for _, anchor := range earthMoonRetailAnchors(t, source, 58400, 0x82945a01) {
		if anchor.Resource.key(t) == warmindAVMusic {
			trial.PriorSequence(t, 1, anchor)
		}
	}
	return trial, source
}

func warmindAVInput(t *testing.T, trial *retailPresentationTrial, source retailPresentationSegment, input retailPresentationInput) {
	t.Helper()
	trial.Observe(t, 1, warmindAVPlayerBefore(t, source, input))
	trial.Input(t, 1, input)
}

func TestWarmindAVUpperGuardEntryArmsEmptyMusicBeforeTerminal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := warmindAVPrivateTrial(t, "infiltrate_skywatch")
		mark := trial.Mark()
		warmindAVInput(t, trial, source, earthMoonRetailInput(t, source, 58880, SAIncident))
		trial.AssertNone(t, mark, warmindAVMusic)
		guard := earthMoonRetailInput(t, source, 58882, SAIncident)
		warmindAVInput(t, trial, source, guard)
		var expected retailPresentationAnchor
		for _, anchor := range earthMoonRetailAnchors(t, source, 59104, 0x82945a01) {
			if anchor.Resource.key(t) == warmindAVMusic {
				expected = anchor
			}
		}
		if expected.ID == "" || !slices.Equal(expected.Authority.Arguments, []uint32{1}) {
			t.Fatal("original before-terminal mask1 disappeared")
		}
		// Source-owned upper guard entry is an inferred earlier producer. Do
		// not assert equality with original59104 activation time or audible onset.
		trial.Assert(t, mark, []StorySensorKey{warmindAVMusic}, expected)
		var armed retailPresentationObservation
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic && row.State.Marker == 0 {
				armed = row
			}
		}
		mark = trial.Mark()
		warmindAVInput(t, trial, source, guard)
		trial.AssertNone(t, mark, warmindAVMusic)
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic && row.Refresh {
				assertRetailPresentationRetainedAge(t, armed, row)
				found = true
			}
		}
		if !found {
			t.Fatal("refresh omitted the earned empty-choice music authority")
		}
		mark = trial.Mark()
		for _, incident := range []uint16{2934, 2805} {
			warmindAVInput(t, trial, source, earthMoonRetailIncident(t, source, 59162, incident))
		}
		warmindAVInput(t, trial, source, earthMoonRetailInput(t, source, 59162, SAKind06))
		if trial.activity.game.Snapshot().State["phase"] != "defend_wave_1" {
			t.Fatal("original earned terminal did not start defense")
		}
		found = false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic && row.State.Marker == 0 {
				if !slices.Equal(row.State.Arguments, []uint32{3}) {
					t.Fatal("terminal invented a music choice", row.State)
				}
				assertRetailPresentationRetainedAge(t, armed, row)
				found = true
			}
		}
		if !found {
			t.Fatal("terminal omitted retained1→3 update")
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_private_guard_terminal_actual_selected_writer", "observations": trial.Observations(), "population_observations": trial.PopulationObservations(), "final_state": trial.activity.game.Snapshot().State, "limits": []string{"Inferred upper guard arming can precede original59104; no exact callback/timing or audible credit", "Native bit1 selects null; terminal enables playing bit2 through mask3"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("WARMIND_AV_GUARD_TERMINAL %s", body)
	})
}

func TestWarmindAVMusicRejectsUnearnedGuardAndRetriesFrozenWrite(t *testing.T) {
	for _, early := range []bool{true, false} {
		t.Run(map[bool]string{true: "earlier-phase", false: "failed-writer"}[early], func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				phase := "infiltrate_skywatch"
				if early {
					phase = "scan_amplifiers"
				}
				trial, source := warmindAVPrivateTrial(t, phase)
				guard := earthMoonRetailInput(t, source, 58882, SAIncident)
				mark := trial.Mark()
				if early {
					warmindAVInput(t, trial, source, guard)
					trial.AssertNone(t, mark, warmindAVMusic)
					return
				}
				warmindAVInput(t, trial, source, earthMoonRetailInput(t, source, 58880, SAIncident))
				trial.Observe(t, 1, warmindAVPlayerBefore(t, source, guard))
				trial.AdvanceTo(t, guard.TimestampUS)
				session, request := trial.request(t, 1, guard)
				trial.connections[1].fail.Store(true)
				trial.activity.mu.Lock()
				err := trial.activity.input(trial.ctx, session, request)
				trial.activity.mu.Unlock()
				if err == nil || len(trial.activity.storyPending) == 0 {
					t.Fatal("control did not withhold a real frozen publication", err)
				}
				trial.AssertNone(t, mark, warmindAVMusic)
				prepared, ok := session.selectedCore.MissionAuthority[warmindAVMusic].(SequenceSensorState)
				if !ok || prepared.Marker != 0 || !slices.Equal(prepared.Arguments, []uint32{1}) {
					t.Fatal("control failed before preparing the music effect", prepared)
				}
				time.Sleep(time.Second)
				trial.connections[1].fail.Store(false)
				trial.activity.mu.Lock()
				err = trial.activity.drain(trial.ctx)
				trial.activity.mu.Unlock()
				if err != nil {
					t.Fatal("same frozen outbox retry", err)
				}
				found := 0
				for _, row := range trial.Observations()[mark:] {
					if row.Key == warmindAVMusic {
						if row.State.StartTick != prepared.StartTick || !slices.Equal(row.State.Arguments, []uint32{1}) {
							t.Fatal("frozen retry changed activation sample", prepared, row.State)
						}
						found++
					}
				}
				if found != 1 {
					t.Fatal("retry did not publish music exactly once", found)
				}
			})
		})
	}
}

func TestWarmindAVPendingWipeCancellationRetainsMusicAndCommittedResetRetiresIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := warmindAVPrivateTrial(t, "infiltrate_skywatch")
		warmindAVInput(t, trial, source, earthMoonRetailInput(t, source, 58882, SAIncident))
		var armed retailPresentationObservation
		for _, row := range trial.Observations() {
			if row.Key == warmindAVMusic && row.State.Marker == 0 {
				armed = row
			}
		}
		if armed.Key != warmindAVMusic {
			t.Fatal("missing earned arming before lifecycle control")
		}
		mark := trial.Mark()
		target := map[string]any{"scene": "terrestrial", "phase": "infiltrate_skywatch", "index": 72, "epoch": 1}
		trial.Dispatch(t, game.Event{ID: "warmind-av/pending-wipe", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": target}})
		if trial.activity.game.Snapshot().State["interrupted"] != true {
			t.Fatal("pending checkpoint control was not admitted")
		}
		trial.AssertNone(t, mark, warmindAVMusic)
		trial.Dispatch(t, game.Event{ID: "warmind-av/cancel", Type: "player.respawned", Data: map[string]any{"scene": "terrestrial", "epoch": 1, "checkpointCancelled": true}})
		if trial.activity.game.Snapshot().State["interrupted"] != false {
			t.Fatal("matching cancellation did not resume the existing attempt")
		}
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found := 0
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic {
				if !row.Refresh || !slices.Equal(row.State.Arguments, []uint32{1}) {
					t.Fatal("pending/cancel changed live music", row)
				}
				assertRetailPresentationRetainedAge(t, armed, row)
				found++
			}
		}
		if found != 1 {
			t.Fatal("cancellation refresh omitted retained music", found)
		}
		// Invoke the registered Reset at its committed-unload boundary. Common
		// native reload tests cover delivery of that boundary; this case checks
		// its actual constructor publication and registered retry projection.
		trial.Dispatch(t, game.Event{ID: "warmind-av/committed-wipe", Type: "combat.report", Data: map[string]any{"kind": "death", "solo": true, "checkpointWipe": true, "checkpointTarget": target}})
		primary := trial.sessions[1]
		if err := trial.activity.policy.Checkpoints.Reset(primary.selectedCore, "terrestrial"); err != nil {
			t.Fatal(err)
		}
		// A committed native scene constructor may reset an authority buffer
		// without an explicit F5 stopped command. Inspect its actual encoded
		// record and preserve that distinction in the test.
		body, err := primary.selectedCore.buildDestinationSensorSnapshot(72, true, true)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		found = 0
		for _, record := range parsed.Records {
			if record.Key != warmindAVMusic {
				continue
			}
			reader := newBubbleReader(record.Data)
			reset, present := reader.bit(), reader.bit()
			if !reset {
				t.Fatal("committed constructor omitted native authority reset")
			}
			if present {
				state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
				if err != nil || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
					t.Fatal("committed constructor retained prior arming", state, err)
				}
			}
			found++
		}
		if found != 1 {
			t.Fatal("committed constructor omitted owned music reset", found)
		}
		messages := selectedAccountResponseBatch([]SelectedAccountResponse{primary.towerBubble.sensorResponse(primary.serviceToken, body)})
		if err := primary.writeMessages(messages); err != nil {
			t.Fatal("actual committed constructor writer", err)
		}
		if err := trial.record(1, messages); err != nil {
			t.Fatal(err)
		}

		trial.Dispatch(t, game.Event{ID: "warmind-av/retry", Type: "strike.checkpoint.retry", Data: map[string]any{"scene": "terrestrial", "epoch": 2}})
		if trial.activity.game.Snapshot().State["phase"] != "infiltrate_skywatch" {
			t.Fatal("registered retry lost private checkpoint phase")
		}
		// Constructor and retry do not rearm the future cue by themselves.
		mark = trial.Mark()
		trial.Refresh(t, 1)
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic && row.State.Marker == 0 {
				t.Fatal("checkpoint entry fabricated upper-room progress")
			}
		}
	})
}

func TestWarmindAVActualPrimaryReplacementKeepsEarnedMusicAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := warmindAVPrivateTrial(t, "infiltrate_skywatch")
		warmindAVInput(t, trial, source, earthMoonRetailInput(t, source, 58882, SAIncident))
		var before retailPresentationObservation
		for _, row := range trial.Observations() {
			if row.Key == warmindAVMusic && row.State.Marker == 0 {
				before = row
			}
		}
		if before.Key != warmindAVMusic {
			t.Fatal("missing actual earned arming")
		}
		primary := trial.sessions[1]
		priorClock := primary.restorationWire().sensorClock()
		primary.closed.Store(true)
		replacement, _ := admitGeneratedMissionForTest(t, trial.main, "warmind-av-primary-replacement", warmindActivity)
		if err := replacement.attachGeneratedMission("warmind"); err != nil {
			t.Fatal(err)
		}
		if replacement.selectedCore == primary.selectedCore || !replacement.selectedCore.ResumedMission || trial.activity.sockets[0] != replacement {
			t.Fatal("test did not replace the actual admitted primary")
		}
		scene, err := destinationPackageScene("warmind", 72)
		if err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.policy.Adapter.InitializeScene(replacement.selectedCore, scene); err != nil {
			t.Fatal(err)
		}
		replacement.selectedCore.Published, replacement.selectedCore.ClientSceneInitialized = true, true
		replacement.restorationWire().current = &bubbleReference{Index: 72}
		admittedClock := replacement.restorationWire().sensorClock()
		if admittedClock.Sequence < priorClock.Sequence || admittedClock.Frame < priorClock.Frame {
			t.Fatal("actual replacement admission rewound the retained wire clock", priorClock, admittedClock)
		}
		// resumeGeneratedMission already transferred this clock. The generic
		// admitted-scene fixture seeds500; preserve the actual admitted value
		// across that test-only readiness helper, never fabricate a new anchor.
		admitStrikePresentationSceneForTest(t, replacement)
		replacement.restorationWire().restoreSensorClock(admittedClock)
		replacement.conn = &storyPartialWriteConn{}
		replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
		trial.sessions[1] = replacement
		mark := trial.Mark()
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		found := 0
		for _, row := range trial.Observations()[mark:] {
			if row.Key == warmindAVMusic {
				if !row.Refresh || row.State.Marker != 0 || !slices.Equal(row.State.Arguments, []uint32{1}) || row.State.StartTick != before.State.StartTick || row.State.Source != before.State.Source {
					t.Fatal("actual replacement constructor/refresh changed earned music age", before, row)
				}
				assertRetailPresentationRetainedAge(t, before, row)
				if row.State.StartTick < 0 || row.Header < uint32(row.State.StartTick) {
					t.Fatal("actual replacement published a negative native activation age", row)
				}
				t.Logf("WARMIND_REPLACEMENT_HEADER before=%d admitted=%d after=%d start=%d", before.Header, admittedClock.Sequence, row.Header, row.State.StartTick)
				found++
			}
		}
		if found != 1 {
			t.Fatal("replacement writer omitted earned music", found)
		}
	})
}

func TestWarmindAVPrivateFlowCurrentGenerationProbesReachActualTapCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := warmindAVPrivateTrialBefore(t, "infiltrate_skywatch", 58431)
		primary, main := trial.sessions[1], trial.main
		trial.activity.startedAt = trial.origin // Admitted in-progress launch precondition.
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
		inputs := 0
		for _, input := range source.OriginalInputs {
			if input.FrameOrder < 58431 || input.FrameOrder > 59162 {
				continue
			}
			if input.Kind == SAIncident {
				body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
				incident, err := DecodeStoryIncident(body[4:])
				if err != nil {
					t.Fatal(err)
				}
				_, _, triggerErr := DecodeSensorIncident2665(incident)
				if triggerErr != nil && !slices.Contains(incident.Events, uint16(2934)) && !slices.Contains(incident.Events, uint16(2805)) {
					continue
				}
			} else if input.Kind != SAKind06 {
				continue
			}
			trial.Input(t, 1, input)
			inputs++
		}
		if trial.activity.game.Snapshot().State["phase"] != "defend_wave_1" {
			t.Fatal("original route/Ghost terminal did not earn defense", trial.activity.game.Snapshot().State)
		}
		// The unchanged original stream lacks this server's restarted cohort
		// seed. Canonical native-schema probes explicitly acknowledge each
		// actually published allocation; they are not modified retail packets.
		for wave, indices := range [][]int{{30, 31, 32}, {33, 35, 37, 38, 39}, {40, 42}} {
			phase := fmt.Sprintf("defend_wave_%d", wave+1)
			for _, index := range indices {
				key := StorySensorKey{0x85639451, 1, index}
				demand, ok := trial.activity.publishedStrikeCaptureAuthority(primary, primary.selectedCore, key).(SquadSensorState)
				if !ok || demand.Generation == nil || demand.DesiredMemberCounts == nil {
					t.Fatal("wave has no actually written allocation", key, demand)
				}
				warmindAVSquadProbe(t, trial, key, *demand.Generation, 1, 2)
				if trial.activity.game.Snapshot().State["phase"] != phase {
					t.Fatal("unearned clear advanced wave", key)
				}
				warmindAVSquadProbe(t, trial, key, *demand.Generation, 2, 4)
				warmindAVSquadProbe(t, trial, key, *demand.Generation, 3, 2)
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "destroy_array" {
			t.Fatal("fresh ordered defense probes did not earn Tap", trial.activity.game.Snapshot().State)
		}
		tap := earthMoonRetailInput(t, source, 60744, SAKind06)
		trial.AdvanceTo(t, tap.TimestampUS)
		session, request := trial.request(t, 1, tap)
		_, err = runCinematicStoryOperation(t, main, func(ctx context.Context) error {
			return session.handleGeneratedStory(ctx, request)
		}, false)
		if err != nil {
			t.Fatal("actual Tap terminal/main completion writer", err)
		}
		if trial.activity.game.Snapshot().State["phase"] != "mission_complete" {
			t.Fatal("original private flow stopped before actual Tap terminal", trial.activity.game.Snapshot().State)
		}
		// Compare desired vectors independently decoded from the unchanged
		// hardware S05s. Seeds/generations and current all-clear scheduling
		// intentionally differ; quota does not count kills or visible actors.
		expected := map[StorySensorKey][][]int16{}
		expectedActors := map[StorySensorKey][]bool{}
		for _, output := range source.OriginalOutputs {
			if output.FrameOrder < 58401 || output.FrameOrder > 60627 {
				continue
			}
			body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if record.Key.Key == 0x85639451 && record.Key.Variant == 2 && record.Bits > 2 {
					expectedActors[record.Key] = append(expectedActors[record.Key], warmindAVActorEnabled(t, record.initialSensorRecord))
				}
				if record.Key.Key != 0x85639451 || record.Key.Variant != 1 || record.Bits <= 2 {
					continue
				}
				counts := warmindAVWrittenCounts(t, record.initialSensorRecord)
				if slices.ContainsFunc(counts, func(n int16) bool { return n > 0 }) {
					expected[record.Key] = append(expected[record.Key], counts)
				}
			}
		}
		actual := map[StorySensorKey][][]int16{}
		actualActors := map[StorySensorKey][]bool{}
		for _, row := range trial.PopulationObservations() {
			if row.Key.Key == 0x85639451 && row.Key.Variant == 2 && row.Record.Bits > 2 {
				actualActors[row.Key] = append(actualActors[row.Key], warmindAVActorEnabled(t, row.Record))
			}
			if row.Key.Key == 0x85639451 && row.Key.Variant == 1 && row.Record.Bits > 2 {
				actual[row.Key] = append(actual[row.Key], warmindAVWrittenCounts(t, row.Record))
			}
		}
		checked := 0
		for key, vectors := range expected {
			for _, vector := range vectors {
				if !slices.ContainsFunc(actual[key], func(got []int16) bool { return slices.Equal(got, vector) }) {
					t.Fatal("actual private writer omitted captured positive vector", key, vector, actual[key])
				}
				checked++
			}
		}
		if checked != 14 {
			t.Fatal("private positive-vector comparison became vacuous", checked)
		}

		actorsChecked := 0
		for key, states := range expectedActors {
			for _, enabled := range states {
				if !slices.Contains(actualActors[key], enabled) {
					t.Fatal("actual private writer omitted captured actor enable state", key, enabled, actualActors[key])
				}
				actorsChecked++
			}
		}
		if actorsChecked != 6 {
			t.Fatal("fixed-actor comparison became vacuous", actorsChecked)
		}

		receipt, found, err := main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletedAtUnixMilli == 0 {
			t.Fatal("private flow did not pass real award service", found, err)
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_private_route_original_inputs_defense_canonical_probes_original_tap_actual_writers", "original_route_input_messages": inputs, "canonical_defense_probe_messages": 30, "captured_positive_vectors_checked": checked, "captured_actor_states_checked": actorsChecked, "observations": trial.Observations(), "population_observations": trial.PopulationObservations(), "final_state": trial.activity.game.Snapshot().State, "award_receipt_found": found, "limits": []string{"Explicit private admission cutoff; public path covered separately", "Defense uses explicitly constructed current-published-generation probes; no claimed whole private native replay", "Conservative existing wave overlap policy retained; no fitted timer or hidden actor census"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("WARMIND_AV_PRIVATE_FLOW %s", body)
	})
}

// Independent native schema fields0(generation) and7(observation state) drive
// the real ingress, committed-sense adapter, script, projector and S05 writer.
func warmindAVSquadProbe(t *testing.T, trial *retailPresentationTrial, key StorySensorKey, generation, sequence uint32, state uint64) {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	fields := bapwire.SchemaFields{0: {Scalar: uint64(generation)}, 7: {Scalar: state}}
	if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
		t.Fatal(err)
	}
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	session := trial.sessions[1]
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, writer.Bytes(), 0)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal("canonical current-generation native ingress", err)
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if err := trial.activity.input(trial.ctx, session, request); err != nil {
		t.Fatal("canonical defense adapter and writer", err)
	}
}

func warmindAVWrittenCounts(t *testing.T, record initialSensorRecord) []int16 {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		return nil
	}
	fields, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true)
	if err != nil {
		t.Fatal("independent desired-vector scan", err)
	}
	if !fields[3].Present {
		return nil
	}
	return feedbackSquadCounts(t, record)
}

// Compare only the independently recovered80800868 prefix; source actors may
// carry placement/transform fields beyond this native enable-state assertion.
func warmindAVActorEnabled(t *testing.T, record initialSensorRecord) bool {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		t.Fatal("fixed-actor authority absent")
	}
	if reader.bit() {
		reader.u(31)
	}
	reader.u(2)
	reader.u(3)
	enabled := reader.bit()
	if reader.err != nil {
		t.Fatal("fixed-actor enable prefix truncated", reader.err)
	}
	return enabled
}
