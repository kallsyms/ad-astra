package bap

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func darkWithinAVWizardInput(t *testing.T, source retailPresentationSegment) retailPresentationInput {
	t.Helper()
	var matches []retailPresentationInput
	for _, input := range source.OriginalInputs {
		if input.FrameOrder != 51219 || input.Kind != SAIncident {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		incident, err := DecodeStoryIncident(body[4:])
		if err == nil && darkWithinWizardKill(incident) {
			matches = append(matches, input)
		}
	}
	if len(matches) != 1 {
		t.Fatal("independent capture does not contain exactly one classified Gotra terminal", len(matches))
	}
	return matches[0]
}

// The private-combat cutoff is explicit. Earlier route/Ghost admission has its
// separate original and paired tests; this fixture does not pretend to replay
// those prior events or to witness their enemies from a video camera.
func darkWithinAVCompletionTrial(t *testing.T, phase string) (*retailPresentationTrial, retailPresentationSegment) {
	t.Helper()
	source := loadRetailPresentationSegment(t, "dark-within-av-completion.json", "dark-within-completion")
	player := earthMoonRetailPlayerInput(t, source, 51210)
	trial := newRetailPresentationTrial(t, retailPresentationOptions{
		Kind: "dark-within", Selection: darkWithinActivity, Scenes: map[int]int32{1: 64},
		OwnerCharacterKey: 0x200000000ef35ec8,
		CutoffState:       map[string]any{"phase": phase, "scene": "lunar", "sceneEpoch": 1, "observationEpoch": 0},
		CutoffEvidence:    []string{player.ID, "original Ghost46345, private crossing46805 and music46827 precede the explicit combat cutoff"},
		OriginUS:          player.TimestampUS,
	})
	trial.Observe(t, 1, player)
	for _, frame := range []int{46827, 47324} {
		for _, anchor := range earthMoonRetailAnchors(t, source, frame, 0x8bd80dbe) {
			trial.PriorSequence(t, 1, anchor)
		}
	}
	primary, main := trial.sessions[1], trial.main
	// This bounded fixture has an admitted in-progress launch. Its synthetic
	// wall clock is only a completion-service precondition, not video timing.
	trial.activity.startedAt = trial.origin
	// Publish the same normal selected character/resource baseline used by the
	// completion path. The retained script's activity identity comes from the
	// shared harness's registered Definition, not a rewritten completion fact.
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
	return trial, source
}

func darkWithinAVServeWizard(t *testing.T, trial *retailPresentationTrial, source retailPresentationSegment) {
	t.Helper()
	input := darkWithinAVWizardInput(t, source)
	trial.AdvanceTo(t, input.TimestampUS)
	primary, request := trial.request(t, 1, input)
	// Reuse the common actual main writer. The selected writer is already
	// running in retailPresentationTrial and records its successful S05s.
	_, err := runCinematicStoryOperation(t, trial.main, func(ctx context.Context) error {
		return primary.handleGeneratedStory(ctx, request)
	}, false)
	if err != nil {
		t.Fatal("actual owned terminal/completion writer", err)
	}
}

func TestDarkWithinAVExistingResultsOwnerCompletesThroughActualWriters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := darkWithinAVCompletionTrial(t, "combat")
		mark := trial.Mark()
		darkWithinAVServeWizard(t, trial, source)
		if trial.activity.game.Snapshot().State["phase"] != "hive_cleared" {
			t.Fatal("actual Gotra report did not complete the registered mission")
		}
		stop, outro, speech := -1, -1, -1
		var ending retailPresentationObservation
		for i, row := range trial.Observations()[mark:] {
			if row.Key.Key != 0x8bd80dbe || row.Refresh {
				continue
			}
			switch {
			case row.Key.Index == 14 && row.State.Marker == 255:
				stop = i
			case row.Key.Index == 13 && row.State.Marker == 0:
				outro = i
			case row.Key.Index == 10 && row.State.Marker == 0:
				if speech >= 0 {
					t.Fatal("normal ending was duplicated across completion and Results")
				}
				speech, ending = i, row
			case row.Key.Index == 11 && row.State.Marker == 0:
				t.Fatal("ordinary ending also activated its unearned alternate")
			}
		}
		if stop < 0 || outro <= stop || speech <= outro {
			t.Fatal("actual writer lost cleanup→outro→Results speech order", stop, outro, speech)
		}
		account, character, err := trial.main.accountProjectionState(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		receipt, found, err := trial.main.server.Store.ActivityAwardReceipt(t.Context(), trial.activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletedAtUnixMilli == 0 || account.ID == "" {
			t.Fatal("Results speech was tested without the real completion receipt", found, err)
		}
		mark = trial.Mark()
		darkWithinAVServeWizard(t, trial, source)
		trial.AssertNone(t, mark, StorySensorKey{0x8bd80dbe, 5, 10})
		time.Sleep(time.Second)
		trial.Refresh(t, 1)
		foundRefresh := false
		for _, row := range trial.Observations()[mark:] {
			if row.Key == ending.Key && row.Refresh {
				assertRetailPresentationRetainedAge(t, ending, row)
				foundRefresh = true
			}
		}
		if !foundRefresh {
			t.Fatal("refresh omitted the earned ending authority")
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "actual_selected_writer_after_original51219",
			"observations": trial.Observations(), "final_state": trial.activity.game.Snapshot().State,
			"completion_receipt_found": found,
			"limits":                   []string{"Explicit private-combat cutoff; earlier gameplay is covered separately", "Controller output does not prove audible playback or the exact later retail callback"}})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("DARK_WITHIN_AV_COMPLETION %s", body)
	})
}

func TestDarkWithinAVGotraTerminalCannotSkipGhostAndHivePhase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, source := darkWithinAVCompletionTrial(t, "enter_hive")
		mark := trial.Mark()
		darkWithinAVServeWizard(t, trial, source)
		if trial.activity.game.Snapshot().State["phase"] != "enter_hive" {
			t.Fatal("earlier phase accepted final Wizard completion")
		}
		trial.AssertNone(t, mark, StorySensorKey{0x8bd80dbe, 5, 10}, StorySensorKey{0x8bd80dbe, 5, 13})
	})
}

func TestDarkWithinAVPopulationRecorderRequiresSuccessfulWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial, _ := darkWithinAVCompletionTrial(t, "enter_hive")
		mark := trial.PopulationMark()
		commands, err := storyEffectCommands("encounter.activate/dark_lunar_50")
		if err != nil {
			t.Fatal(err)
		}
		trial.connections[1].fail.Store(true)
		trial.activity.mu.Lock()
		// Original C12 frame46567 reports this exact private trigger. This
		// decoder-boundary control targets publication, not retail causality.
		err = trial.activity.projectStoryCommands(trial.ctx, "dark-within-av-population-recorder", commands)
		trial.activity.mu.Unlock()
		if err == nil {
			t.Fatal("negative control did not fail its selected write")
		}
		if trial.PopulationMark() != mark {
			t.Fatal("failed publication became an actual population observation")
		}
		trial.connections[1].fail.Store(false)
		trial.activity.mu.Lock()
		err = trial.activity.projectStoryCommands(trial.ctx, "dark-within-av-population-recorder", commands)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal("retrying the pending publication", err)
		}
		key := StorySensorKey{0x41d61614, 1, 29}
		found := false
		for i, row := range trial.PopulationObservations()[mark:] {
			if row.Key != key || len(row.Record.Data) == 0 {
				continue
			}
			found = true
			original := row.Record.Data[0]
			row.Record.Data[0] ^= 255
			if trial.PopulationObservations()[mark+i].Record.Data[0] != original {
				t.Fatal("population getter exposed mutable recorder storage")
			}
		}
		if !found {
			t.Fatal("successful retry omitted actual trooper allocation record")
		}
		mark = trial.PopulationMark()
		trial.Refresh(t, 1)
		found = false
		for _, row := range trial.PopulationObservations()[mark:] {
			if !row.Refresh {
				t.Fatal("population refresh lost its provenance")
			}
			found = found || row.Key == key
		}
		if !found {
			t.Fatal("refresh omitted the published population record")
		}
	})
}

func darkWithinAVObservePlayerBefore(t *testing.T, trial *retailPresentationTrial, source retailPresentationSegment, before retailPresentationInput) {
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
		t.Fatal("private step lacks an original preceding player observation", before.ID)
	}
	trial.Observe(t, 1, latest)
}

func darkWithinAVWrittenCounts(t *testing.T, record initialSensorRecord) []int16 {
	t.Helper()
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		return nil
	}
	fields, err := scanSelectedSchemaState(reader, 0x8080071e, -1, 0, true)
	if err != nil {
		t.Fatal("independent desired-vector field scan", err)
	}
	if !fields[3].Present {
		return nil
	}
	return feedbackSquadCounts(t, record)
}

func darkWithinAVActorEnabled(t *testing.T, record initialSensorRecord) bool {
	t.Helper()
	// Only the independently recovered80800868 prefix is compared. Retail
	// fixed actors also carry optional transforms outside this assertion.
	reader := newBubbleReader(record.Data)
	reader.bit()
	if !reader.bit() {
		t.Fatal("fixed-actor authority is absent")
	}
	if reader.bit() {
		reader.u(31)
	}
	reader.u(2)
	reader.u(3)
	enabled := reader.bit()
	if reader.err != nil {
		t.Fatal("fixed-actor prefix was truncated", reader.err)
	}
	return enabled
}

func TestDarkWithinAVOriginalPrivateFlowWritesWavesAndRetainsMusicAge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := loadRetailPresentationSegment(t, "dark-within-av-private-flow.json", "dark-within-private-flow")
		player := earthMoonRetailPlayerInput(t, source, 46214)
		trial := newRetailPresentationTrial(t, retailPresentationOptions{
			Kind: "dark-within", Selection: darkWithinActivity, Scenes: map[int]int32{1: 64},
			OwnerCharacterKey: 0x200000000ef35ec8,
			CutoffState:       map[string]any{"phase": "reach_skywatch", "scene": "lunar", "sceneEpoch": 1, "observationEpoch": 0},
			CutoffEvidence:    []string{player.ID, "Original Lunar admission before46287; public travel is outside this private-flow fixture"},
			OriginUS:          player.TimestampUS,
		})
		trial.Observe(t, 1, player)
		var initialMusic retailPresentationObservation
		for _, anchor := range earthMoonRetailAnchors(t, source, 46221, 0x8bd80dbe) {
			row := trial.PriorSequence(t, 1, anchor)
			if row.Key.Index == 14 {
				initialMusic = row
			}
		}
		if initialMusic.Key.Key == 0 {
			t.Fatal("original private admission lacks ongoing music")
		}
		mark, populationMark := trial.Mark(), trial.PopulationMark()
		for _, frame := range []int{46287, 46343, 46521, 46548, 46562, 46567, 46802, 46805, 46886, 47111, 47186, 47321, 47449} {
			var inputs []retailPresentationInput
			for _, input := range source.OriginalInputs {
				if input.FrameOrder != frame {
					continue
				}
				if input.Kind == SAIncident {
					body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
					incident, err := DecodeStoryIncident(body[4:])
					if err != nil {
						t.Fatal(err)
					}
					if _, _, err := DecodeSensorIncident2665(incident); err == nil || slices.Contains(incident.Events, uint16(2934)) || slices.Contains(incident.Events, uint16(2805)) {
						inputs = append(inputs, input)
					}
				} else if frame == 46343 && input.Kind == SAKind06 {
					body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
					update, err := DecodeStorySense(body[4:])
					if err != nil {
						t.Fatal(err)
					}
					for _, record := range update.Records {
						if record.Sensor == (StorySensorKey{0x41d61614, 4, 46}) {
							inputs = append(inputs, input)
							break
						}
					}
				}
			}
			if len(inputs) == 0 {
				t.Fatal("original private input disappeared", frame)
			}
			for _, input := range inputs {
				darkWithinAVObservePlayerBefore(t, trial, source, input)
				trial.Input(t, 1, input)
			}
		}
		if trial.activity.game.Snapshot().State["phase"] != "combat" {
			t.Fatal("original earned Ghost and crossing did not reach private combat", trial.activity.game.Snapshot().State)
		}
		masks := []uint32{}
		for _, row := range trial.Observations()[mark:] {
			if row.Key == initialMusic.Key && row.State.Marker == 0 && !row.Refresh {
				assertRetailPresentationRetainedAge(t, initialMusic, row)
				masks = append(masks, row.State.Arguments...)
			}
		}
		if !slices.Equal(masks, []uint32{7, 15}) {
			t.Fatal("private progression changed captured allowed masks or activation age", masks)
		}
		// Desired vectors are decoded independently from full original S05s.
		// Fresh generations/seeds intentionally differ; counts are not kills.
		expected := map[StorySensorKey][][]int16{}
		expectedActors := map[StorySensorKey][]bool{}
		for _, output := range source.OriginalOutputs {
			if output.FrameOrder < 46280 || output.FrameOrder > 47460 {
				continue // This flow stops before the separately tested terminal.
			}
			body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range stream.Records {
				if record.Key.Key == 0x41d61614 && record.Key.Variant == 2 && record.Bits > 2 {
					expectedActors[record.Key] = append(expectedActors[record.Key], darkWithinAVActorEnabled(t, record.initialSensorRecord))
				}
				if record.Key.Key != 0x41d61614 || record.Key.Variant != 1 || record.Bits <= 2 {
					continue
				}
				counts := darkWithinAVWrittenCounts(t, record.initialSensorRecord)
				if len(counts) > 0 && slices.ContainsFunc(counts, func(n int16) bool { return n > 0 }) {
					expected[record.Key] = append(expected[record.Key], counts)
				}
			}
		}
		actual := map[StorySensorKey][][]int16{}
		actualActors := map[StorySensorKey][]bool{}
		for _, row := range trial.PopulationObservations()[populationMark:] {
			if row.Key.Key == 0x41d61614 && row.Key.Variant == 2 && row.Record.Bits > 2 {
				actualActors[row.Key] = append(actualActors[row.Key], darkWithinAVActorEnabled(t, row.Record))
			}
			if row.Key.Key == 0x41d61614 && row.Key.Variant == 1 && row.Record.Bits > 2 {
				actual[row.Key] = append(actual[row.Key], darkWithinAVWrittenCounts(t, row.Record))
			}
		}
		checked := 0
		for key, vectors := range expected {
			for _, vector := range vectors {
				if !slices.ContainsFunc(actual[key], func(got []int16) bool { return slices.Equal(got, vector) }) {
					t.Fatal("actual private writer omitted a captured positive demand vector", key, vector, actual[key])
				}
				checked++
			}
		}
		if checked < 8 {
			t.Fatal("private demand check became vacuous", checked)
		}
		actorsChecked := 0
		for key, enabledStates := range expectedActors {
			for _, enabled := range enabledStates {
				if !slices.Contains(actualActors[key], enabled) {
					t.Fatal("actual private writer omitted a captured fixed-actor enable/retirement", key, enabled, actualActors[key])
				}
				actorsChecked++
			}
		}
		if actorsChecked != 9 {
			t.Fatal("fixed-actor comparison became vacuous", actorsChecked)
		}
		// Extend the independent oracle beyond the old presentation bracket:
		// all15 positive ordinary actors, including the nine initial46378
		// enables, must reach this same successful registered writer.
		fullActorCensus := darkWithinAVOriginalPositiveActorCensus(t)
		for key := range fullActorCensus {
			if !slices.Contains(actualActors[key], true) {
				t.Fatal("actual writer omitted full-source positive fixed actor", key, actualActors[key])
			}
		}
		body, err := json.Marshal(map[string]any{"runtime_kind": "registered_private_flow_actual_selected_writer", "observations": trial.Observations(), "population_observations": trial.PopulationObservations(), "captured_positive_vectors_checked": checked, "captured_actor_states_checked": actorsChecked, "full_source_positive_actor_identities_checked": len(fullActorCensus), "final_state": trial.activity.game.Snapshot().State})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("DARK_WITHIN_AV_PRIVATE_FLOW %s", body)
	})
}
