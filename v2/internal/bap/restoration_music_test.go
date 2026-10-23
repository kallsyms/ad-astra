package bap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Complete original C06 messages at a bounded capture cutoff. The source and
// expected S05 remain independent of the mission policy under test.
func restorationMusicOriginalInputs(t *testing.T, from, through int) []SelectedAccountRequest {
	t.Helper()
	path, err := resolveRepoRelativePath(restorationFixtureSource)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 4<<20)
	var result []SelectedAccountRequest
	for scanner.Scan() {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.FrameOrder < from || row.FrameOrder > through || row.ID != int(MsgSelectedAccountReq) {
			continue
		}
		request, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil || request.Kind != SAKind06 {
			continue
		}
		update, err := DecodeStorySense(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		for _, record := range update.Records {
			if record.Sensor.Key == 0xb41e2f1d && (record.Sensor.Variant == 1 && record.Sensor.Index == 2 || record.Sensor.Variant == 2 && record.Sensor.Index == 3) {
				result = append(result, request)
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Fatal("missing original Riksis input", from, through)
	}
	return result
}

func restorationMusicFeed(t *testing.T, trial *retailPresentationTrial, request SelectedAccountRequest) error {
	t.Helper()
	session := trial.sessions[1]
	request.ServiceToken = session.serviceToken
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		return err
	}
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	return trial.activity.input(trial.ctx, session, request)
}

func restorationMusicTrial(t *testing.T) *retailPresentationTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "restoration", Selection: restorationActivity,
		Scenes: map[int]int32{1: 104}, OwnerCharacterKey: 0x200000000ef35ec8,
		CutoffState:    map[string]any{"phase": "archon_combat", "scene": "dock13", "sceneEpoch": 1, "observationEpoch": 0},
		CutoffEvidence: []string{"Original Archon approach and initial squad/actor publication precede bounded4107..4132 and5133; support clears deliberately withheld, no completed squad state seeded"}})
	session := trial.sessions[1]
	player := startupPlayerSensorRequest(t, SelectedAccountRequest{ServiceToken: session.serviceToken}, session.selectedCore.primaryPlayerSensorKey(), 13, 10000, true, true)
	if err := restorationMusicFeed(t, trial, player); err != nil {
		t.Fatal(err)
	}
	for _, effect := range []string{"restoration_archon", "restoration_archon_wave"} {
		commands, err := storyEffectCommands("encounter.activate/" + effect)
		if err != nil {
			t.Fatal(err)
		}
		if err := trial.activity.projectStoryCommands(trial.ctx, "test/qualified-"+effect, commands); err != nil {
			t.Fatal(err)
		}
	}
	return trial
}

func restorationMusicState(t *testing.T, trial *retailPresentationTrial) retailPresentationObservation {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	var result []retailPresentationObservation
	for _, output := range trial.Observations()[mark:] {
		if output.Key == (StorySensorKey{0x0de80b0d, 5, 1}) {
			result = append(result, output)
		}
	}
	if len(result) != 1 {
		t.Fatal("nonvacuous selected writer music refresh missing", result)
	}
	return result[0]
}

func restorationMusicOriginalStop(t *testing.T) SequenceSensorState {
	t.Helper()
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	row, present := rows[storyProjectionRow{1, 5141, 161}]
	if !present {
		t.Fatal("missing immutable original5141")
	}
	stream, err := parseSensorInitializationRecords(row.Body)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range stream.Records {
		if record.Key == (StorySensorKey{0x0de80b0d, 5, 1}) {
			state, err := decodeRetailPresentationSequence(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			if state.StartTick != -1 || state.Marker != 255 || !reflect.DeepEqual(state.Arguments, []uint32{15}) {
				t.Fatal("original oracle changed", state)
			}
			return state
		}
	}
	t.Fatal("original5141 lacks music stop")
	return SequenceSensorState{}
}

func TestRestorationMusicOriginalRiksisClearPrecedesSupportingCompletion(t *testing.T) {
	trial := restorationMusicTrial(t)
	before := restorationMusicState(t, trial)
	if before.State.Marker != 0 || !reflect.DeepEqual(before.State.Arguments, []uint32{15}) {
		t.Fatal("missing active boss music", before)
	}
	terminal := restorationMusicOriginalInputs(t, 5133, 5133)
	// A terminal with no current-life generation/active witness earns nothing.
	for _, request := range terminal {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	if actual := restorationMusicState(t, trial); actual.State.Marker != 0 {
		t.Fatal("unearned terminal stopped music", actual)
	}
	for _, request := range restorationMusicOriginalInputs(t, 4090, 4132) {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	if actual := restorationMusicState(t, trial); actual.State.Marker != 0 {
		t.Fatal("arrival/active observation stopped music", actual)
	}
	mark := trial.Mark()
	for _, request := range terminal {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	after := restorationMusicState(t, trial)
	expected := restorationMusicOriginalStop(t)
	if after.State.Marker != expected.Marker || after.State.Source != expected.Source || !reflect.DeepEqual(after.State.Arguments, expected.Arguments) || after.State.StartTick != expected.StartTick {
		t.Fatal("Riksis boundary differs from original stopped clock/arguments", before, after, expected)
	}
	if state := trial.activity.game.Snapshot().State; state["phase"] != "archon_combat" || state["archonMusicStopped"] != true {
		t.Fatal("music release bypassed remaining supporting gate", state)
	}
	for _, request := range terminal {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	stops := 0
	for _, output := range trial.Observations()[mark:] {
		if !output.Refresh && output.Key == after.Key && output.State.Marker == 255 {
			stops++
		}
	}
	if stops != 1 {
		t.Fatal("duplicate native terminal reissued ending", stops)
	}
	if _, err := trial.sessions[1].selectedCore.buildDestinationSensorSnapshot(104, true, true); err != nil {
		t.Fatal(err)
	}
	if retained := restorationMusicState(t, trial); !equalRetailPresentationState(retained.State, after.State, true) {
		t.Fatal("constructor restarted stopped music", retained, after)
	}
	t.Logf("RESTORATION_ENDING_RUNTIME %s", mustJSONRestorationObservations(t, trial.Observations()))
}

func TestRestorationMusicSupportsAndPendingDeliveryDoNotMoveBossBoundary(t *testing.T) {
	trial := restorationMusicTrial(t)
	for _, request := range restorationMusicOriginalInputs(t, 4090, 4132) {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	// These are explicit admitted script-boundary observations for the three
	// independent supports; original boss input remains unchanged and separate.
	for _, name := range []string{"archon_4", "archon_6", "archon_8"} {
		for sequence, state := range []int{4, 2} {
			trial.Dispatch(t, game.Event{ID: fmt.Sprintf("support/%s/%d", name, sequence), Type: "encounter.state", Data: map[string]any{"group": name, "state": state, "sequence": sequence + 10000}})
		}
	}
	if state := restorationMusicState(t, trial); state.State.Marker != 0 {
		t.Fatal("supports alone stopped music", state)
	}
	// Reopen a support so no completion/reward output can masquerade as the
	// independently earned music release in this failed-delivery experiment.
	trial.Dispatch(t, game.Event{ID: "support/reopened", Type: "encounter.state", Data: map[string]any{"group": "archon_8", "state": 4, "sequence": 20000}})
	trial.connections[1].fail.Store(true)
	terminal := restorationMusicOriginalInputs(t, 5133, 5133)
	failed := false
	for _, request := range terminal {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			failed = true
		}
	}
	if !failed {
		t.Fatal("controlled writer did not fail")
	}
	trial.connections[1].fail.Store(false)
	for _, request := range terminal {
		if err := restorationMusicFeed(t, trial, request); err != nil {
			t.Fatal(err)
		}
	}
	if state := restorationMusicState(t, trial); state.State.Marker != 255 {
		t.Fatal("frozen retry lost ending release", state)
	}
	encoded, err := json.Marshal(trial.activity.game.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("RESTORATION_ENDING_RETRY_STATE %s", encoded)
}
