package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

var dreadSurveyKey = StorySensorKey{dreadPatrolMission, 5, 9}

// This route is independent of presentation expectations and can run unchanged
// under the frozen implementation and damaging controls. Its 3.7s/6.3s split
// illustrates the footage's retained37% using the existing10s default; it is not
// a new measurement of the exact retail duration or native monitor timestamps.
func dreadSecondScoutOccurrence(t *testing.T, verify bool) {
	t.Helper()
	trial := newDreadAVScoutTrial(t)
	a, session := trial.activity, trial.sessions[1]
	if err := dreadAVProject(t, trial, "dread-second/committed-monitor", "current"); err != nil {
		t.Fatal(err)
	}
	var steps []map[string]any
	capture := func(id string) {
		t.Helper()
		trial.Refresh(t, 1)
		state := a.game.Snapshot().State
		steps = append(steps, map[string]any{"id": id, "phase": state["phase"], "settled_elapsed": state["scoutElapsed"],
			"inside": state["scoutInside"], "survey_active": state["scoutSurveyActive"], "deadline": state["scoutDeadline"]})
	}
	request := func(count int32) SelectedAccountRequest {
		revision := int32(a.game.Snapshot().State["scoutRevision"].(float64))
		return dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
			PlayerMonitorSense{AnyMatched: count > 0, AllMatched: true, MatchedCount: count, Unknown08: revision})
	}
	capture("before-first-occupancy")
	first := request(1)
	dreadAVInput(t, trial, first, true)
	capture("first-positive")
	firstState := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
	time.Sleep(3700 * time.Millisecond)
	empty := request(0)
	dreadAVInput(t, trial, empty, true)
	capture("empty-after-earned37percent")
	dreadAVInput(t, trial, first, true)
	capture("old-positive-cannot-reenter")
	if verify && (a.game.Snapshot().State["scoutInside"] != false || a.game.Snapshot().State["scoutElapsed"] != float64(3700)) {
		t.Fatal("accepted empty did not retain only earned occupancy", a.game.Snapshot().State)
	}
	time.Sleep(3 * time.Second)
	second := request(1)
	dreadAVInput(t, trial, second, true)
	capture("fresh-positive-resumes-remainder")
	secondState := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
	dreadAVInput(t, trial, empty, true)
	capture("old-empty-cannot-stop-new-occupancy")
	deadline := a.game.Snapshot().State["scoutDeadline"]
	dreadAVInput(t, trial, second, true)
	capture("duplicate-positive-retains-age")
	retained := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
	if verify && (retained.StartTick != secondState.StartTick || retained.Marker != secondState.Marker ||
		a.game.Snapshot().State["scoutDeadline"] != deadline) {
		t.Fatal("duplicate monitor restarted survey or remaining duration", secondState, retained)
	}
	time.Sleep(6299 * time.Millisecond)
	state := a.game.Snapshot().State
	trial.Dispatch(t, game.Event{ID: "dread-second/too-early", Type: "dread-patrol.timer.elapsed", Data: map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"revision": state["timerRevision"], "deadline": state["scoutDeadline"], "atUnixMilli": time.Now().UnixMilli()}})
	capture("remainder-not-yet-earned")
	if verify && a.game.Snapshot().State["phase"] != "scout" {
		t.Fatal("scouting completed before total qualified duration")
	}
	time.Sleep(time.Millisecond)
	state = a.game.Snapshot().State
	trial.Dispatch(t, game.Event{ID: "dread-second/earned", Type: "dread-patrol.timer.elapsed", Data: map[string]any{
		"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"],
		"revision": state["timerRevision"], "deadline": state["scoutDeadline"], "atUnixMilli": time.Now().UnixMilli()}})
	capture("total-qualified-duration-earned")
	var writer []map[string]any
	for _, row := range trial.Observations() {
		if row.Key == dreadSurveyKey && !row.Refresh {
			writer = append(writer, map[string]any{"marker": row.State.Marker, "start_tick": row.State.StartTick, "header": row.Header})
		}
	}
	finalState := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
	if verify {
		if a.game.Snapshot().State["phase"] != "plant1" || firstState.Marker == SequenceStoppedMarker || secondState.Marker == SequenceStoppedMarker || finalState.Marker != SequenceStoppedMarker {
			t.Fatal("earned occupancy or owned survey start/stop missing", steps, writer)
		}
		var markers []uint8
		for _, row := range trial.Observations() {
			if row.Key != dreadSurveyKey || row.Refresh || len(markers) > 0 && markers[len(markers)-1] == row.State.Marker {
				continue
			}
			markers = append(markers, row.State.Marker)
		}
		if len(markers) > 0 && markers[0] == SequenceStoppedMarker {
			markers = markers[1:]
		}
		if !reflect.DeepEqual(markers, []uint8{0, SequenceStoppedMarker, 0, SequenceStoppedMarker}) {
			t.Fatal("selected writer did not separate the two owned survey occurrences", markers)
		}
	}
	if directory := os.Getenv("D1_DREAD_SECOND_EXPORT_DIR"); directory != "" {
		if err := os.MkdirAll(directory, 0755); err != nil {
			t.Fatal(err)
		}
		body, err := json.MarshalIndent(map[string]any{"steps": steps, "survey_writer": writer,
			"completed_scout": a.game.Snapshot().State["phase"] == "plant1", "limits": []string{
				"Actual registered mission, native-shaped accepted F28, projector and successful selected writer.",
				"Explicit matching timer events preserve the existing deadline contract; synthetic time is not registered to video.",
				"No native audio rendering or retail server timestamp claim."}}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(directory+"/scout-occurrence.json", append(body, '\n'), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDreadPatrolSecondPassScoutExport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { dreadSecondScoutOccurrence(t, false) })
}

func TestDreadPatrolSecondPassNativeScoutEarnedTimeAndSurvey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { dreadSecondScoutOccurrence(t, true) })
}

func TestDreadPatrolSecondPassSurveyObservationAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVMissionTrial(t)
		trial.beacon(0)
		session := trial.serving.sessions[1]
		positive := func() {
			t.Helper()
			state := trial.serving.activity.game.Snapshot().State
			request := dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
				PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: int32(state["scoutRevision"].(float64))})
			dreadAVInput(t, trial.serving, request, true)
		}
		positive()
		first := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
		if first.Marker == SequenceStoppedMarker {
			t.Fatal("current owned scout did not start survey audio")
		}
		time.Sleep(time.Second)
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
		trial.serving.Refresh(t, 1)
		if got := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState); !reflect.DeepEqual(first, got) {
			t.Fatal("cancellable wipe changed living survey authority", first, got)
		}
		definition, ok := trial.serving.activity.policy.gameDefinition()
		if !ok {
			t.Fatal("registered Dread definition missing")
		}
		definition.ActivityHash = dreadPatrolSelection.ActivityHash
		reopened, err := game.OpenDefinition(trial.serving.ctx, trial.serving.activity.id,
			trial.serving.activity.owner, definition, trial.serving.main.server.Store)
		if err != nil || reopened.Snapshot().State["scoutSurveyActive"] != true {
			t.Fatal("persistent VM lost the live owned survey occurrence", err)
		}
		trial.serving.activity.game = reopened
		trial.send("strike.observation.restarted", nil)
		trial.scene("hull", 8)
		trial.serving.Refresh(t, 1)
		if got := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState); got.StartTick != first.StartTick || got.Marker != first.Marker {
			t.Fatal("observer replacement reset retained survey age", first, got)
		}
		state := trial.serving.activity.game.Snapshot().State
		if state["scoutElapsed"] != float64(0) || state["scoutDeadline"] != float64(0) {
			t.Fatal("observation loss invented unobserved occupancy time", state)
		}
		positive()
		trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
		trial.send("strike.checkpoint.retry", map[string]any{"scene": "hull", "epoch": trial.serving.activity.game.Snapshot().State["sceneEpoch"].(float64) + 1})
		trial.serving.Refresh(t, 1)
		if got := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState); got.Marker != SequenceStoppedMarker || got.StartTick != -1 {
			t.Fatal("committed retry did not release survey audio", got)
		}
		trial.scene("hull", 8)
		positive()
		trial.scene("mausoleum", 152)
		if got := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState); got.Marker != SequenceStoppedMarker {
			t.Fatal("admitted departure retained old survey audio", got)
		}
	})
}

func TestDreadPatrolSecondPassIndependentSurveySource(t *testing.T) {
	body, err := os.ReadFile("testdata/dread-patrol-survey-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenario string
		Sources  []struct {
			Tag, SHA256 string
			RawHex      string `json:"raw_hex"`
		}
	}
	if err := json.Unmarshal(body, &fixture); err != nil || fixture.Scenario != "812700e8" {
		t.Fatal("independent installed survey fixture", err)
	}
	raw := make(map[string][]byte)
	for _, source := range fixture.Sources {
		data, err := hex.DecodeString(source.RawHex)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != source.SHA256 {
			t.Fatal("installed source changed", source.Tag, err)
		}
		raw[source.Tag] = data
	}
	config := raw["8127ccaa"]
	if binary.BigEndian.Uint32(config[480:]) != 1 || binary.BigEndian.Uint32(config[484:]) != 28 || config[488] != 2 ||
		binary.BigEndian.Uint32(config[528:]) != dreadPatrolMission || binary.BigEndian.Uint32(config[532:]) != 0x3a00004c {
		t.Fatal("survey no longer has its exact mode2/scout-volume prerequisite")
	}
	descriptor := raw["8165744e"]
	if binary.BigEndian.Uint32(descriptor[4:]) != 0x9ecf5f2a || binary.BigEndian.Uint32(descriptor[8:]) != 0xce2bb202 ||
		binary.BigEndian.Uint32(descriptor[32:]) != 0x81657463 {
		t.Fatal("survey primary/secondary bank ownership changed")
	}
	bank := raw["81657463"]
	for offset, expected := range map[int]uint32{
		2183: 0x9ecf5f2a, 2191: 20283561, 2195: 418232941, 2199: 498973909, 2203: 953299290,
		2156: 801838464, 2164: 500, 2168: 500,
		2291: 0xce2bb202, 2299: 587090764, 2218: 801838464,
		1504: 0, 1600: 0,
	} {
		if binary.BigEndian.Uint32(bank[offset:]) != expected {
			t.Fatal("source entry actions, authored delay, loop or secondary stop changed", offset)
		}
	}
	if bank[1487] != 7 || bank[1587] != 7 {
		t.Fatal("source Loop property identifiers changed")
	}
}

func TestDreadPatrolSecondPassFailedWriteThenEmptyReleasesSurvey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		trial := newDreadAVScoutTrial(t)
		a, session := trial.activity, trial.sessions[1]
		if err := dreadAVProject(t, trial, "dread-second/committed-monitor-before-failure", "current"); err != nil {
			t.Fatal(err)
		}
		revision := int32(a.game.Snapshot().State["scoutRevision"].(float64))
		positive := dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
			PlayerMonitorSense{AnyMatched: true, AllMatched: true, MatchedCount: 1, Unknown08: revision})
		if _, err := session.destinationCoreSensorFeedback(positive); err != nil {
			t.Fatal(err)
		}
		mark := len(trial.Observations())
		trial.connections[1].fail.Store(true)
		a.mu.Lock()
		err := a.input(trial.ctx, session, positive)
		a.mu.Unlock()
		if err == nil || len(a.storyPending) == 0 || a.game.Snapshot().State["scoutSurveyActive"] != true {
			t.Fatal("real failed writer did not retain the accepted occupancy and pending output", err)
		}
		time.Sleep(time.Second)
		trial.connections[1].fail.Store(false)
		empty := dreadAVMonitorRequest(t, session, session.restorationWire().sensorEpoch,
			PlayerMonitorSense{AllMatched: true, Unknown08: revision})
		dreadAVInput(t, trial, empty, true)
		trial.Refresh(t, 1)
		if a.game.Snapshot().State["scoutSurveyActive"] != false {
			t.Fatal("accepted empty was suppressed by unrelated pending output")
		}
		// The ordinary adapter first drains the previously earned start;
		// the wrapper then admits this empty F28 and releases it. The native
		// F58 prerequisite still gates that earlier start while outside.
		// Do not mislabel publication before admission as publication after it.
		stopped := session.selectedCore.MissionAuthority[dreadSurveyKey].(SequenceSensorState)
		if stopped.Marker != SequenceStoppedMarker || stopped.StartTick != -1 {
			t.Fatal("accepted exit left the failed occurrence active", stopped)
		}
		afterExit := len(trial.Observations())
		trial.Refresh(t, 1)
		trial.Refresh(t, 1)
		for _, row := range trial.Observations()[afterExit:] {
			if row.Key == dreadSurveyKey && row.State.Marker != SequenceStoppedMarker {
				t.Fatal("later pending output restarted the accepted empty survey", row)
			}
		}
		if directory := os.Getenv("D1_DREAD_SECOND_EXPORT_DIR"); directory != "" {
			var rows []map[string]any
			for _, row := range trial.Observations()[mark:] {
				if row.Key == dreadSurveyKey {
					rows = append(rows, map[string]any{"header": row.Header, "marker": row.State.Marker, "start_tick": row.State.StartTick, "refresh": row.Refresh})
				}
			}
			body, err := json.MarshalIndent(map[string]any{"writer": rows, "final_stopped": true,
				"limit": "Ordinary drain precedes wrapper admission of the incoming emptyF28; an earlier earned start can publish before that admission. SourceF58 independently gates native start outside."}, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(directory+"/failed-write-order.json", append(body, '\n'), 0644); err != nil {
				t.Fatal(err)
			}
		}
	})
}
