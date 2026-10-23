package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestEyeGateLordSecondPassOriginalScanRouteGapKeepsNativeContext(t *testing.T) {
	segment := loadRetailPresentationSegment(t, "venus-mars-brackets.json", "eye-conflux-output-gap")
	var sequenceHistory, incidents []map[string]any
	previous := map[StorySensorKey]SequenceSensorState{}
	for _, output := range segment.OriginalOutputs {
		body := retailPresentationBytes(t, output.InnerHex, output.InnerSHA256, output.ID)
		stream, err := parseSensorInitializationRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range stream.Records {
			if record.Key.Key != gateLordNarrative || record.Key.Variant != 5 || record.Key.Index < 6 || record.Key.Index > 9 || record.Bits <= 2 {
				continue
			}
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			prior, exists := previous[record.Key]
			if !exists || !equalRetailPresentationState(prior, state, true) {
				sequenceHistory = append(sequenceHistory, map[string]any{"frame": output.FrameOrder, "time_us": output.TimestampUS,
					"connection": output.ConnIndex, "key": record.Key, "state": state})
			}
			previous[record.Key] = state
		}
	}
	families := map[int]int{}
	getters := 0
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder <= 31874 || input.FrameOrder >= 31939 {
			continue
		}
		inner := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		schema, err := hex.DecodeString(input.SchemaHex)
		if err != nil || len(inner) < 4 || !bytes.Equal(inner[4:], schema) {
			t.Fatal("original complete inner and schema bytes disagree", input.ID, err)
		}
		switch input.Kind {
		case SAKind06:
			update, err := DecodeStorySense(schema)
			if err != nil {
				t.Fatal("complete original getter failed to decode", input.ID, err)
			}
			getters++
			for _, record := range update.Records {
				families[record.Sensor.Variant]++
			}
		case SAIncident:
			incident, err := DecodeStoryIncident(schema)
			if err != nil {
				t.Fatal(err)
			}
			incidents = append(incidents, map[string]any{"frame": input.FrameOrder, "connection": input.ConnIndex,
				"events": incident.Events, "sha256": input.InnerSHA256})
		}
	}
	if getters != 14 || len(incidents) != 6 || families[5] != 0 {
		t.Fatal("original scan/route gap census changed", getters, len(incidents), families)
	}
	blob, err := json.Marshal(map[string]any{"sequence_history": sequenceHistory, "complete_getter_batches": getters,
		"getter_family_counts": families, "incidents": incidents,
		"limits": []string{"Native output ordering does not recover its causal script callback.",
			"Family4/12 getters and unknown combat-event classes are preserved, not reinterpreted as speech completion."}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("EYE_SECOND_RETAIL_GAP_JSON=%s", blob)
	t.Logf("original F5:8 tick1973/frame31874 and F5:9 tick2064/frame31939 remain distinct; %s", fmt.Sprint(families))
}

func gateLordSecondCampus(t *testing.T) *gateLordAVTrial {
	t.Helper()
	cutoff := gateLordAVEarnedCampus(t).runtime.Snapshot().State
	cutoff["scene"] = ""
	trial := newGateLordAVTrial(t, cutoff, 168)
	trial.send(t, "strike.scene.ready", map[string]any{"id": "campus"})
	if trial.sessions[1].restorationWire().sensorEpoch != 0 {
		t.Fatal("original native fixture requires its declared epoch zero")
	}
	return trial
}

func gateLordSecondInput(t *testing.T, trial *gateLordAVTrial, frame int) {
	t.Helper()
	source := gateObjectNativeFrames(t)[frame]
	kind := SAKind06
	if source.Kind == "C12" {
		kind = SAIncident
	}
	trial.input(t, SelectedAccountRequest{ServiceToken: trial.sessions[1].serviceToken, Kind: kind, Body: source.body(t)})
}

func gateLordSecondProgressCount(trial *gateLordAVTrial, mark int) int {
	count := 0
	for _, row := range trial.Observations()[mark:] {
		if !row.Refresh && row.Key == (StorySensorKey{gateLordNarrative, 5, 14}) && row.State.Marker == 0 && row.State.StartTick >= 0 {
			count++
		}
	}
	return count
}

func gateLordSecondWriter(t *testing.T, trial *gateLordAVTrial, label string) {
	t.Helper()
	blob, err := json.Marshal(map[string]any{"label": label, "sequences": trial.Observations(), "populations": trial.PopulationObservations()})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("EYE_SECOND_GATE_PROGRESS_WRITER_JSON=%s", blob)
}

// The existing finite collector admits these original native object terminals.
// Progress speech does not assign a repeated identity to an individual gate,
// consume a quota, earn a kill or replace the separate all-six/Hydra proof.
func TestEyeGateLordSecondPassFirstEligibleNativeGateOwnsProgressSpeech(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := gateLordSecondCampus(t)
		defer gateLordSecondWriter(t, trial, "first-native-progress")
		mark := trial.Mark()
		trial.trigger(t, gateLordNarrative, 24)
		gateLordSecondInput(t, trial, 14932)
		gateLordSecondInput(t, trial, 16028)
		trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 14})
		before := trial.activity.game.Snapshot().State["stats"]
		gateLordSecondInput(t, trial, 16029)
		if count := gateLordSecondProgressCount(trial, mark); count != 1 {
			t.Fatal("first eligible original gate terminal omitted its distinct progress line", count)
		}
		state := trial.activity.game.Snapshot().State
		collected := trial.activity.actorCohorts["transfer-gates"]
		if collected == nil || len(collected.serials) != 1 || collected.emitted ||
			state["gatesCleared"] != false || state["campusCleared"] != false || state["completed"] != false ||
			len(state["clearedActors"].(map[string]any)) != 0 || !reflect.DeepEqual(state["stats"], before) {
			t.Fatal("presentation-only progress changed finite proof, individual gates or combat credit")
		}
		gateLordSecondInput(t, trial, 16029)
		gateLordSecondInput(t, trial, 16031)
		snapshot := trial.activity.game.Snapshot()
		definition := game.EyeGateLordDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(trial.ctx, snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		for _, frame := range []int{16985, 16986, 16988} {
			gateLordSecondInput(t, trial, frame)
		}
		if count := gateLordSecondProgressCount(trial, mark); count != 1 || len(trial.activity.actorCohorts["transfer-gates"].serials) != 2 {
			t.Fatal("duplicate, saved one-shot ownership or second distinct gate replayed progress", count)
		}
	})
}

func TestEyeGateLordSecondPassIneligibleOrSavedCompletedGatesDoNotOwnProgress(t *testing.T) {
	for _, scenario := range []string{"missing native baselines", "saved Campus completion"} {
		t.Run(scenario, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var trial *gateLordAVTrial
				if scenario == "saved Campus completion" {
					trial = newGateLordAVTrial(t, gateLordAVEarnedSteps(t), 168)
					trial.send(t, "strike.scene.ready", map[string]any{"id": "campus"})
				} else {
					trial = gateLordSecondCampus(t)
				}
				mark := trial.Mark()
				gateLordSecondInput(t, trial, 16029)
				trial.AssertNone(t, mark, StorySensorKey{gateLordNarrative, 5, 14})
				if scenario == "missing native baselines" {
					gateLordSecondInput(t, trial, 14932)
					gateLordSecondInput(t, trial, 16985)
					gateLordSecondInput(t, trial, 16986)
					if gateLordSecondProgressCount(trial, mark) != 1 {
						t.Fatal("first later eligible native terminal failed to own progress")
					}
				}
			})
		})
	}
}

func TestEyeGateLordSecondPassFailedEarlierWriterRetainsLaterProgressIntent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := gateLordSecondCampus(t)
		defer gateLordSecondWriter(t, trial, "failed-earlier-writer")
		gateLordSecondInput(t, trial, 14932)
		gateLordSecondInput(t, trial, 16028)
		activity := trial.activity
		state := activity.game.Snapshot().State
		// This labelled decoder-boundary trigger queues the earlier warning.
		// The subsequent progress producer remains the original native C12.
		if err := activity.game.Dispatch(trial.ctx, game.Event{ID: "eye-second/queued-warning", Type: "strike.trigger", Data: map[string]any{
			"name": "narrative-gates", "scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal(err)
		}
		mark := trial.Mark()
		trial.connections[1].fail.Store(true)
		source := gateObjectNativeFrames(t)[16029]
		activity.mu.Lock()
		err := activity.input(trial.ctx, trial.sessions[1], SelectedAccountRequest{ServiceToken: trial.sessions[1].serviceToken, Kind: SAIncident, Body: source.body(t)})
		activity.mu.Unlock()
		if !errors.Is(err, io.ErrClosedPipe) || trial.Mark() != mark {
			t.Fatal("earlier real selected write did not fail without publication", err)
		}
		pending := activity.game.Snapshot().Pending
		if len(pending) < 2 {
			t.Fatal("failed writer lost later presentation intent", pending)
		}
		later := false
		for _, command := range pending[1:] {
			deliveryID := command.Type + "/" + command.Objective + "/" + command.ID
			if command.Objective == "presentation/md_vn07_020_50" && activity.storyPending[deliveryID] == nil {
				later = true
			}
		}
		first := pending[0]
		plan := activity.storyPending[first.Type+"/"+first.Objective+"/"+first.ID]
		if !later || plan == nil || len(plan.batches) == 0 {
			t.Fatal("progress was not a later unprepared command", pending)
		}
		frozen := clonePublicationRows(plan.batches[0].rows)
		activity.mu.Lock()
		err = activity.drain(trial.ctx)
		activity.mu.Unlock()
		if !errors.Is(err, io.ErrClosedPipe) || !reflect.DeepEqual(frozen, plan.batches[0].rows) {
			t.Fatal("failed earlier retry changed its immutable plan", err)
		}
		trial.connections[1].fail.Store(false)
		activity.mu.Lock()
		err = activity.drain(trial.ctx)
		activity.mu.Unlock()
		if err != nil || !reflect.DeepEqual(frozen, plan.batches[0].rows) || gateLordSecondProgressCount(trial, mark) != 1 {
			t.Fatal("successful retry lost later earned progress or changed frozen bytes", err)
		}
	})
}
