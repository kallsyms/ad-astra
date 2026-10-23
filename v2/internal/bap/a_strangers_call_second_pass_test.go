package bap

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"testing/synctest"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestAStrangersCallSecondPassFirstWaveRetryWaitsForOriginalConfluxInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		earned := newEarnedCheckpointTrial(t, aStrangersCallDefinitionFor(181, 10), aStrangersCallSpec())
		earned.send("strike.scene.ready", map[string]any{"id": "coast"})
		earned.send("strike.interaction", map[string]any{"name": "sensor_1"})
		earned.send("strike.interaction", map[string]any{"name": "sensor_2"})
		earned.send("strike.trigger", map[string]any{"name": "music-approach"})
		earned.send("strike.scene.ready", map[string]any{"id": "academy"})
		trial, send := newStrangerAVServing(t, earned.runtime.Snapshot().State, map[int]int32{1: 64})
		send("strike.interaction", map[string]any{"name": "conflux"})
		core := trial.sessions[1].selectedCore
		key := StorySensorKey{strangerAcademy, 1, 9}
		before := core.MissionAuthority[key].(SquadSensorState)
		music := strangerAVWriterState(t, trial, strangerAVMusic)
		proposal := func() {
			state := trial.activity.game.Snapshot().State
			send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
				"checkpointTarget": map[string]any{"scene": "academy", "phase": "defense", "index": 64, "epoch": state["sceneEpoch"]}})
		}
		proposal()
		state := trial.activity.game.Snapshot().State
		send("strike.checkpoint.retry", map[string]any{"scene": "academy", "epoch": state["sceneEpoch"].(float64) + 2})
		send("player.respawned", map[string]any{"checkpointCancelled": true})
		if state := trial.activity.game.Snapshot().State; state["phase"] != "defense" ||
			state["musicApproachOwned"] != true || !reflect.DeepEqual(before, core.MissionAuthority[key]) {
			t.Fatal("uncommitted retry or revive reset the current first defense")
		}
		if retained := strangerAVWriterState(t, trial, strangerAVMusic); !equalRetailPresentationState(music, retained, true) {
			t.Fatal("revive changed the current music occurrence", music, retained)
		}
		proposal()
		state = trial.activity.game.Snapshot().State
		if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: "stranger-second/committed-first-retry", Type: "strike.checkpoint.retry", Data: map[string]any{
			"scene": "academy", "epoch": state["sceneEpoch"].(float64) + 1,
		}}); err != nil {
			t.Fatal(err)
		}
		published := trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], core, key)
		trial.connections[1].fail.Store(true)
		trial.activity.mu.Lock()
		err := trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		trial.connections[1].fail.Store(false)
		if !errors.Is(err, io.ErrClosedPipe) || !reflect.DeepEqual(published, trial.activity.publishedStrikeCaptureAuthority(trial.sessions[1], core, key)) {
			t.Fatal("failed retry writer changed committed first-wave authority", err)
		}
		trial.activity.mu.Lock()
		err = trial.activity.drain(trial.ctx)
		trial.activity.mu.Unlock()
		if err != nil {
			t.Fatal("successful frozen retry output", err)
		}
		state = trial.activity.game.Snapshot().State
		if state["phase"] != "conflux" || state["confluxComplete"] == true ||
			state["sensor1Complete"] != true || state["sensor2Complete"] != true || state["musicApproachOwned"] != false {
			t.Fatal("committed first-wave wipe skipped the observed rescan or replayed coast consoles", state["phase"], state["confluxComplete"])
		}
		retired := core.MissionAuthority[key].(SquadSensorState)
		if retired.DesiredMemberCounts == nil || !reflect.DeepEqual(*retired.DesiredMemberCounts, []int16{0}) {
			t.Fatal("rescan retained first-wave demand", retired)
		}
		object := core.MissionAuthority[StorySensorKey{strangerAcademy, 4, 47}].(ObjectInitialState)
		if !object.Enabled {
			t.Fatal("rescan did not restore the exact installed conflux interaction")
		}
		stopped := strangerAVWriterState(t, trial, strangerAVMusic)
		if stopped.Marker != SequenceStoppedMarker {
			t.Fatal("unrepeated scan retained combat playback", stopped)
		}
		// Reopening this newly retained checkpoint must preserve the required
		// interaction. Old active-defense snapshots keep their existing phase.
		snapshot := trial.activity.game.Snapshot()
		definition := game.AStrangersCallDefinition()
		definition.ActivityHash = trial.activity.selection.ActivityHash
		reopened, err := game.OpenDefinition(trial.ctx, snapshot.ID, snapshot.Owner, definition, trial.main.server.Store)
		if err != nil {
			t.Fatal(err)
		}
		trial.activity.game = reopened
		send("strike.observation.restarted", nil)
		send("activity.ready", nil)
		send("strike.scene.ready", map[string]any{"id": "academy"})
		if trial.activity.game.Snapshot().State["phase"] != "conflux" {
			t.Fatal("retained rescan checkpoint reverted to automatic defense")
		}
		blob, err := os.ReadFile("testdata/a-strangers-call-conflux-native.json")
		if err != nil {
			t.Fatal(err)
		}
		var input struct {
			Body   string `json:"inner_body_hex"`
			SHA256 string `json:"body_sha256"`
			Bytes  int    `json:"body_bytes"`
		}
		if err := json.Unmarshal(blob, &input); err != nil {
			t.Fatal(err)
		}
		body := retailPresentationBytes(t, input.Body, input.SHA256, "original181/conflux5546")
		if len(body) != input.Bytes {
			t.Fatal("original conflux body length changed")
		}
		request := SelectedAccountRequest{ServiceToken: trial.sessions[1].serviceToken, Kind: SAIncident, Body: body}
		inputConflux := func() {
			t.Helper()
			trial.activity.mu.Lock()
			err := trial.activity.input(trial.ctx, trial.sessions[1], request)
			trial.activity.mu.Unlock()
			if err != nil {
				t.Fatal("original owned181 conflux input", err)
			}
		}
		inputConflux()
		state = trial.activity.game.Snapshot().State
		after := core.MissionAuthority[key].(SquadSensorState)
		if state["phase"] != "defense" || state["wave"] != float64(1) ||
			after.Generation == nil || before.Generation == nil || *after.Generation <= *before.Generation ||
			after.DesiredMemberCounts == nil || !reflect.DeepEqual(*after.DesiredMemberCounts, []int16{4}) {
			t.Fatal("original owned rescan failed to earn the renewed first cohort", state["phase"], after)
		}
		if restarted := strangerAVWriterState(t, trial, strangerAVMusic); restarted.Marker != 0 || restarted.StartTick <= music.StartTick ||
			!reflect.DeepEqual(restarted.Arguments, []uint32{4}) {
			t.Fatal("earned rescan did not start a fresh combat occurrence", music, restarted)
		}
		inputConflux()
		if duplicate := core.MissionAuthority[key].(SquadSensorState); !reflect.DeepEqual(after.Generation, duplicate.Generation) {
			t.Fatal("duplicate original rescan recreated the renewed cohort")
		}
		writer, err := json.Marshal(map[string]any{"sequences": trial.Observations(), "populations": trial.PopulationObservations()})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("D1_STRANGER_SECOND_PASS_WRITER_JSON=%s", writer)
	})
}

func TestAStrangersCallSecondPassOriginalRouteGapPreservesAllInputRecords(t *testing.T) {
	segment := loadRetailPresentationSegment(t, "earth-moon-july-brackets.json", "strangers-call-second-sensor-gap")
	var cues []int
	for _, anchor := range segment.Anchors {
		cues = append(cues, anchor.Resource.Index)
	}
	if !reflect.DeepEqual(cues, []int{11, 12}) {
		t.Fatal("original output gap lost its distinct acknowledged/follow-up owners", cues)
	}
	decodedRecords, triggerRecords := 0, 0
	for _, input := range segment.OriginalInputs {
		if input.FrameOrder <= 62410 || input.FrameOrder >= 62452 || input.Kind != SAKind06 {
			continue
		}
		body := retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
		update, err := DecodeStorySense(body[4:])
		if err != nil {
			t.Fatal("original complete C06 gap record failed to decode", input.ID, err)
		}
		for _, record := range update.Records {
			decodedRecords++
			if record.Sensor.Variant == 29 {
				triggerRecords++
			}
			t.Logf("original gap input=%s sensor=%v state=%d sequence=%d", input.ID, record.Sensor, record.State, record.Sequence)
		}
	}
	if decodedRecords != 6 || triggerRecords != 0 {
		t.Fatal("original gap input scope changed; recheck the unresolved route producer", decodedRecords, triggerRecords)
	}
}
