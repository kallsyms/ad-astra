package bap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
)

func guardianVolumeRetailCase(t *testing.T, id string, triggerIndex int) (*retailPresentationTrial, retailPresentationInput, retailPresentationAuthority) {
	t.Helper()
	segment := loadRetailPresentationSegment(t, "guardian-av-volumes.json", id)
	var input retailPresentationInput
	var owner uint64
	for _, candidate := range segment.OriginalInputs {
		if candidate.Kind != SAIncident {
			continue
		}
		inner := retailPresentationBytes(t, candidate.InnerHex, candidate.InnerSHA256, candidate.ID)
		incident, err := DecodeStoryIncident(inner[4:])
		if err != nil {
			t.Fatal(err)
		}
		character, sensor, err := DecodeSensorIncident2665(incident)
		if err == nil && sensor == (StorySensorKey{0x3c2f5ed5, 29, triggerIndex}) {
			input, owner = candidate, character
		}
	}
	if input.ID == "" {
		t.Fatal("fixture lacks original owned trigger", id)
	}
	var expected retailPresentationAuthority
	for _, anchor := range segment.Anchors {
		if anchor.Authority.Marker == 0 {
			expected = anchor.Authority
		}
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "guardian-intro", Selection: guardianActivity,
		Scenes: map[int]int32{1: 24}, OwnerCharacterKey: owner, OriginUS: input.TimestampUS,
		CutoffEvidence: []string{"Original Breach constructor and completed opening precede the bounded volume episode", input.ID}})
	// Guardian's opening/weapon producer is Go-owned. These are the declared
	// prior playable Current, not a seeded voice intent or replacement script.
	trial.sessions[1].restorationSent = map[string]bool{"guardian-gameplay-current": true, "guardian-wall-current": true}
	return trial, input, expected
}

func guardianVolumeInput(t *testing.T, trial *retailPresentationTrial, input retailPresentationInput) error {
	t.Helper()
	session, request := trial.request(t, 1, input)
	return session.handleGuardianSelectedAccount(trial.ctx, Plaintext{}, request, 0)
}

func guardianVolumePublication(t *testing.T, trial *retailPresentationTrial, mark int, index int, active bool) SequenceSensorState {
	t.Helper()
	key := StorySensorKey{0x3c2f5ed5, 5, index}
	var states []SequenceSensorState
	for _, observation := range trial.Observations()[mark:] {
		if observation.Key == key {
			states = append(states, observation.State)
		}
	}
	if len(states) != 1 || (states[0].Marker == 0) != active {
		t.Fatal("actual writer omitted or mispublished bounded voice", key, active, states)
	}
	return states[0]
}

func guardianVolumeReplacementState(t *testing.T, trial *retailPresentationTrial, index int) SequenceSensorState {
	t.Helper()
	old := trial.sessions[1]
	old.closed.Store(true)
	replacement, request := admitGeneratedMissionForTest(t, trial.main, t.Name()+"/replacement", guardianActivity)
	if err := replacement.attachGeneratedMission("guardian-intro"); err != nil {
		t.Fatal(err)
	}
	core := replacement.selectedCore
	if core == old.selectedCore || !core.ResumedMission {
		t.Fatal("test did not admit a distinct retained primary core")
	}
	replacement.restorationWire().current = &bubbleReference{Index: 24, Ordinal: 24, Kind: 1}
	if _, err := replacement.publishSelectedAccountCore(request); err != nil {
		t.Fatal(err)
	}
	core.Publication.stop()
	if _, err := core.buildDestinationSensorSnapshot(24, true, true); err != nil {
		t.Fatal(err)
	}
	core.Published, core.ClientSceneInitialized = true, true
	core.PendingMissionSceneLoad, core.Load.GoalPhase = nil, 0
	replacement.conn = &storyPartialWriteConn{}
	replacement.crypto, replacement.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
	rows, err := replacement.destinationCoreSensorSnapshot(NewSelectedAccountRequest(replacement.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil || len(rows) == 0 {
		t.Fatal("replacement lacks actual authority publication", err)
	}
	if err := replacement.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	var states []SequenceSensorState
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == (StorySensorKey{0x3c2f5ed5, 5, index}) {
				state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				states = append(states, state)
			}
		}
	}
	if len(states) != 1 {
		t.Fatal("new-primary writer omitted or duplicated voice", states)
	}
	return states[0]
}

func TestGuardianRetailVolumeVoicesPublishOnceAndRetainAge(t *testing.T) {
	t.Parallel()
	for _, item := range []struct {
		id      string
		trigger int
		voice   int
	}{
		{"guardian-wall-above-warning", 47, 10},
		{"guardian-mine-warning", 49, 24},
	} {
		t.Run(item.id, func(t *testing.T) {
			trial, input, expected := guardianVolumeRetailCase(t, item.id, item.trigger)
			session := trial.sessions[1]
			_, request := trial.request(t, 1, input)
			trigger := StorySensorKey{0x3c2f5ed5, 29, item.trigger}
			// Every negative is followed by a real nonempty selected-writer
			// refresh. A quiet outbox cannot satisfy the stopped assertion.
			negative := func(label string) {
				t.Helper()
				mark := trial.Mark()
				trial.Refresh(t, 1)
				state := guardianVolumePublication(t, trial, mark, item.voice, false)
				if state.StartTick != -1 {
					t.Fatal(label, "negative invented an activation age", state)
				}
			}
			session.selectedCore.ClientSceneInitialized = false
			if err := session.handleGuardianIncident(trial.ctx, request, request.Body); err != nil {
				t.Fatal(err)
			}
			session.selectedCore.ClientSceneInitialized = true
			negative("uninitialized scene")
			foreign := NewSelectedAccountRequest(session.serviceToken, SAIncident,
				triggerIncidentBody(t, session.selectedCore.Join.Identity.CharacterKey+1, trigger), 0)
			if err := session.handleGuardianIncident(trial.ctx, foreign, foreign.Body); err != nil {
				t.Fatal(err)
			}
			negative("foreign player")
			session.towerBubble.current = &bubbleReference{Index: 96, Ordinal: 96, Kind: 1}
			if err := guardianVolumeInput(t, trial, input); err != nil {
				t.Fatal(err)
			}
			session.towerBubble.current = &bubbleReference{Index: 24, Ordinal: 24, Kind: 1}
			negative("foreign scene")
			retainedTrigger := session.selectedCore.MissionAuthority[trigger]
			session.selectedCore.MissionAuthority[trigger] = TriggerInitialState{Enabled: false}
			if err := guardianVolumeInput(t, trial, input); err != nil {
				t.Fatal(err)
			}
			negative("disabled source volume")
			session.selectedCore.MissionAuthority[trigger] = retainedTrigger
			segment := loadRetailPresentationSegment(t, "guardian-av-volumes.json", item.id)
			for _, neighbor := range segment.OriginalInputs {
				if neighbor.Kind != SAIncident || neighbor.ID == input.ID {
					continue
				}
				if err := guardianVolumeInput(t, trial, neighbor); err != nil {
					t.Fatal(err)
				}
			}
			// This exercises the chosen source-volume policy, including sending
			// mine-nux57 before mine49. It does not eliminate57 as a retail cause.
			negative("neighbor before selected source")
			mark := trial.Mark()
			if err := guardianVolumeInput(t, trial, input); err != nil {
				t.Fatal(err)
			}
			state := guardianVolumePublication(t, trial, mark, item.voice, true)
			if !equalRetailPresentationState(state, expected.state(t), false) || state.StartTick < 0 {
				t.Fatal("original semantic voice vector differs", state, expected)
			}
			mark = trial.Mark()
			if err := guardianVolumeInput(t, trial, input); err != nil {
				t.Fatal(err)
			}
			if trial.Mark() != mark {
				t.Fatal("duplicate incident republished a one-shot voice")
			}
			trial.Refresh(t, 1)
			retained := guardianVolumePublication(t, trial, mark, item.voice, true)
			if !equalRetailPresentationState(retained, state, true) {
				t.Fatal("refresh restarted a voice", state, retained)
			}
			replacement := guardianVolumeReplacementState(t, trial, item.voice)
			if !equalRetailPresentationState(replacement, state, true) {
				t.Fatal("new-primary constructor replayed or lost voice", state, replacement)
			}
			var emissions []map[string]any
			for _, observation := range trial.Observations() {
				if observation.Key == (StorySensorKey{0x3c2f5ed5, 5, item.voice}) {
					emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", observation.Key.Key, observation.Key.Variant, observation.Key.Index),
						"marker": observation.State.Marker, "arguments": observation.State.Arguments, "source": "actual_selected_writer", "header_sequence": observation.Header, "refresh": observation.Refresh})
				}
			}
			data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
				"limits": []string{"Original owned C12 through actual Go producer and selected writer", "No recording clock assigned to synthetic admission; no native audible playback"}})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("GUARDIAN_AV_RUNTIME %s", data)
		})
	}
}

func TestGuardianRetailVolumeVoiceRetriesFailedWriter(t *testing.T) {
	t.Parallel()
	trial, input, _ := guardianVolumeRetailCase(t, "guardian-mine-warning", 49)
	session := trial.sessions[1]
	trial.connections[1].fail.Store(true)
	mark := trial.Mark()
	if err := guardianVolumeInput(t, trial, input); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("writer control did not fail", err)
	}
	if trial.Mark() != mark || session.restorationSent["guardian-effect/tripmine-warning"] {
		t.Fatal("failed write earned publication")
	}
	key := StorySensorKey{0x3c2f5ed5, 5, 24}
	prepared, ok := session.selectedCore.MissionAuthority[key].(SequenceSensorState)
	if !ok || prepared.Marker != 0 {
		t.Fatal("failed attempt did not freeze the intended voice")
	}
	trial.connections[1].fail.Store(false)
	if err := guardianVolumeInput(t, trial, input); err != nil {
		t.Fatal(err)
	}
	written := guardianVolumePublication(t, trial, mark, 24, true)
	if !equalRetailPresentationState(written, prepared, true) || !session.restorationSent["guardian-effect/tripmine-warning"] {
		t.Fatal("retry changed the frozen voice or failed its receipt", written, prepared)
	}
}

func TestGuardianRetailMusicChoiceRetainsObservedAge(t *testing.T) {
	t.Parallel()
	segment := loadRetailPresentationSegment(t, "guardian-av-volumes.json", "guardian-music-tripmine-choice")
	var input retailPresentationInput
	var owner uint64
	for _, candidate := range segment.OriginalInputs {
		if candidate.Kind != SAIncident {
			continue
		}
		inner := retailPresentationBytes(t, candidate.InnerHex, candidate.InnerSHA256, candidate.ID)
		incident, err := DecodeStoryIncident(inner[4:])
		if err != nil {
			t.Fatal(err)
		}
		character, key, err := DecodeSensorIncident2665(incident)
		if err == nil && key == (StorySensorKey{0xfc0e45a3, 29, 115}) {
			input, owner = candidate, character
		}
	}
	if input.ID == "" || len(segment.Anchors) != 2 {
		t.Fatal("missing independent music/input boundary")
	}
	before, after := segment.Anchors[0].Authority, segment.Anchors[1].Authority
	if before.StartTick != after.StartTick || before.Marker != after.Marker {
		t.Fatal("original capture was not a retained argument change")
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "guardian-intro", Selection: guardianActivity,
		Scenes: map[int]int32{1: 24}, OwnerCharacterKey: owner,
		CutoffEvidence: []string{segment.Anchors[0].ID, "Explicit observed prior mask, with unresolved producer"}})
	trial.sessions[1].restorationSent = map[string]bool{"guardian-gameplay-current": true, "guardian-wall-current": true}
	// Publish the independently observed prior vector through the actual writer.
	// Its serving activation clock is sampled normally, not copied from retail.
	prior := primarySequenceCommand(0x3c2f5ed5, "seq_m_cue1", before.Marker, before.Arguments...)
	mark := trial.Mark()
	if err := trial.activity.projectStoryCommands(trial.ctx, "observed-music-cutoff", []storySensorCommand{prior}); err != nil {
		t.Fatal(err)
	}
	started := guardianVolumePublication(t, trial, mark, 0, true)
	mark = trial.Mark()
	if err := guardianVolumeInput(t, trial, input); err != nil {
		t.Fatal(err)
	}
	changed := guardianVolumePublication(t, trial, mark, 0, true)
	if !equalRetailPresentationState(changed, after.state(t), false) || changed.StartTick != started.StartTick {
		t.Fatal("retained mask update restarted music", started, changed, after)
	}
	mark = trial.Mark()
	trial.Refresh(t, 1)
	if state := guardianVolumePublication(t, trial, mark, 0, true); !equalRetailPresentationState(state, changed, true) {
		t.Fatal("refresh lost retained music state", changed, state)
	}
}

// Decode only independently declared F1 fields needed by this bounded test.
// The original fixture and the real writer both use the shared schema scanner.
type guardianSniperPublication struct {
	Counts              []int16
	Generation, Seed    uint32
	Routing, Attachment int32
}

func guardianSniperRecord(t *testing.T, record initialSensorRecord) guardianSniperPublication {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		t.Fatal("sniper authority absent")
	}
	fields, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	result := guardianSniperPublication{Routing: -1, Attachment: -1}
	if fields[3].Present {
		for i := 0; i < int(fields[3].Children[0].Value); i++ {
			result.Counts = append(result.Counts, int16(uint16(fields[3].Children[1].Children[i].Value)^0x8000))
		}
	}
	if fields[5].Present {
		result.Generation = uint32(fields[5].Value)
	}
	if fields[6].Present {
		result.Seed = uint32(fields[6].Value)
	}
	if fields[12].Present {
		result.Routing = int32(fields[12].Value) - 1
	}
	if fields[13].Present {
		result.Attachment = int32(fields[13].Value) - 1
	}
	return result
}

func guardianSniperRefresh(t *testing.T, trial *retailPresentationTrial) guardianSniperPublication {
	t.Helper()
	session := trial.sessions[1]
	rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
	if err != nil || len(rows) == 0 {
		t.Fatal("sniper check lacks real refresh", err)
	}
	if err := session.writeMessages(selectedAccountResponseBatch(rows)); err != nil {
		t.Fatal(err)
	}
	var result []guardianSniperPublication
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, err := parseSensorInitializationRecords(row.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == (StorySensorKey{0x9243dffb, 1, 19}) {
				result = append(result, guardianSniperRecord(t, record.initialSensorRecord))
			}
		}
	}
	if len(result) != 1 {
		t.Fatal("actual writer omitted/duplicated sniper authority", result)
	}
	return result[0]
}

func TestGuardianRetailSecondDropshipEarnsSourceSniper(t *testing.T) {
	t.Parallel()
	segment := loadRetailPresentationSegment(t, "guardian-av-volumes.json", "guardian-divide-second-sniper")
	inputs := map[int]retailPresentationInput{}
	for _, input := range segment.OriginalInputs {
		if input.Kind != SAKind06 {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		sense, err := DecodeStorySense(inner[4:])
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range sense.Records {
			if record.Sensor == (StorySensorKey{0x9243dffb, 2, 11}) {
				for _, frame := range []int{2412, 2440, 2460} {
					if input.FrameOrder == frame {
						inputs[frame] = input
					}
				}
			}
		}
	}
	if len(inputs) != 3 {
		t.Fatal("original handshake inputs missing", inputs)
	}
	var expected *guardianSniperPublication
	for _, output := range segment.OriginalOutputs {
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key == (StorySensorKey{0x9243dffb, 1, 19}) {
				state := guardianSniperRecord(t, record.initialSensorRecord)
				expected = &state
			}
		}
	}
	if expected == nil || !reflect.DeepEqual(expected.Counts, []int16{1}) {
		t.Fatal("source sniper demand missing", expected)
	}
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "guardian-intro", Selection: guardianActivity,
		Scenes: map[int]int32{1: 96}, OriginUS: inputs[2412].TimestampUS,
		CutoffEvidence: []string{"Original Divide Current and second-ship approach precede bounded acknowledgment episode"}})
	session := trial.sessions[1]
	session.restorationSent = map[string]bool{"guardian-gameplay-current": true}
	feed := func(frame int) {
		t.Helper()
		if err := guardianVolumeInput(t, trial, inputs[frame]); err != nil {
			t.Fatal(err)
		}
	}
	inactive := func(label string) {
		t.Helper()
		if state := guardianSniperRefresh(t, trial); len(state.Counts) != 0 || state.Generation != 0 {
			t.Fatal(label, "premature demand", state)
		}
	}
	// An acknowledgment cannot earn the encounter before its prior ship phase.
	for _, frame := range []int{2412, 2440, 2460} {
		feed(frame)
	}
	inactive("unearned second ship")
	session.restorationSent["guardian-effect/divide-enemies"] = true
	session.guardianState().dropships = nil
	// A departure path arriving before the passenger release remains pending.
	feed(2460)
	inactive("withheld passengers")
	feed(2412)
	inactive("drop path alone")
	feed(2440)
	state := guardianSniperRefresh(t, trial)
	if !reflect.DeepEqual(state.Counts, expected.Counts) || state.Routing != expected.Routing ||
		state.Attachment != expected.Attachment || state.Generation == 0 {
		t.Fatal("reconstructed phase did not publish original demand/routing", state, expected)
	}
	for _, frame := range []int{2412, 2440, 2460} {
		feed(frame)
	}
	retained := guardianSniperRefresh(t, trial)
	if !reflect.DeepEqual(retained, state) {
		t.Fatal("duplicate/refresh respawned sniper", state, retained)
	}
	if _, err := session.selectedCore.buildDestinationSensorSnapshot(96, true, true); err != nil {
		t.Fatal(err)
	}
	if constructor := guardianSniperRefresh(t, trial); !reflect.DeepEqual(constructor, state) {
		t.Fatal("retained constructor reset sniper", state, constructor)
	}
	t.Logf("GUARDIAN_SNIPER_WRITER counts=%v routing=%d attachment=%d generation=%d; source80cc3630; second-departure producer inferred", state.Counts, state.Routing, state.Attachment, state.Generation)
}
