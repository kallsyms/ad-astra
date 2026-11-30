package bap

import (
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Decoder-boundary events below are reconstructed admitted premises. The
// registered script, persistent store, projector and selected writer are real;
// these inputs do not claim native player physics or retail packet timing.
func TestSummoningPitsMusicEarnedEncountersAndLifecycleThroughSelectedWriter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "pits.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		t.Helper()
		runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", game.SummoningPitsDefinition(), store)
		if err != nil {
			t.Fatal(err)
		}
		return runtime
	}
	runtime := open()
	var activity *activityInstance
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
			if _, supplied := data[key]; !supplied {
				data[key] = state[stateKey]
			}
		}
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(kind, err)
		}
		if activity != nil {
			if err := activity.drain(ctx); err != nil {
				t.Fatal("production mission projection", err)
			}
		}
	}
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	// The following fixture explicitly begins after initial route admission.
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session, attached := pitsAudioProjectorContext(t)
	activity = attached
	activity.game = runtime
	core := session.selectedCore
	connection := &retailPresentationConn{}
	session.conn = connection
	recorder := &retailPresentationTrial{origin: time.Now()}
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for {
			select {
			case batch := <-session.outbound:
				err := session.writeMessages(batch.messages)
				if err == nil {
					err = recorder.record(1, batch.messages)
				}
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	defer func() { cancel(); <-writerDone }()
	clock := func(frame uint32) {
		session.restorationWire().restoreSensorClock(sensorClockState{Sequence: frame, Frame: frame, At: time.Now()})
	}
	enter := func(id string, index int32) {
		t.Helper()
		scene, err := destinationPackageScene("summoning-pits", index)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core.Admission = &layout
		if err := core.initializeStoryScene(scene); err != nil {
			t.Fatal(err)
		}
		session.restorationWire().current = &bubbleReference{Index: index, Hash: EmptyDefinitionHash}
		admitStrikePresentationSceneForTest(t, session)
		send("strike.scene.ready", map[string]any{"id": id})
	}
	// Every negative or retained assertion publishes an actual refresh and
	// decodes both F5 records. An empty command outbox cannot satisfy it.
	refresh := func(gateMarker, bossMarker uint8) [2]SequenceSensorState {
		t.Helper()
		mark := len(recorder.Observations())
		rows, err := session.destinationCoreSensorSnapshot(NewSelectedAccountRequest(session.serviceToken, SAActivityClientRequestRefresh, nil, 0))
		if err != nil {
			t.Fatal(err)
		}
		messages := selectedAccountResponseBatch(rows)
		if err := session.writeMessages(messages); err != nil {
			t.Fatal(err)
		}
		if err := recorder.record(1, messages); err != nil {
			t.Fatal(err)
		}
		var states [2]SequenceSensorState
		for index, marker := range []uint8{gateMarker, bossMarker} {
			key := StorySensorKey{summoningPitsDialogue, 5, index}
			found := false
			for _, observation := range recorder.Observations()[mark:] {
				if observation.Key != key {
					continue
				}
				found = true
				states[index] = observation.State
				if observation.State.Marker != marker || observation.State.Source != nullSensorReference() ||
					marker == 0 && !reflect.DeepEqual(observation.State.Arguments, []uint32{2}) ||
					marker == 0 && observation.State.StartTick <= 0 ||
					marker == SequenceStoppedMarker && observation.State.StartTick != -1 {
					t.Fatal("wrong published music lifecycle/allowed branch", key, observation.State)
				}
			}
			if !found {
				t.Fatal("refresh omitted the watched music controller", key)
			}
		}
		return states
	}
	proposeWipe := func(scene, phase string, index int32) {
		t.Helper()
		send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": scene, "phase": phase, "index": index, "epoch": runtime.Snapshot().State["sceneEpoch"]}})
	}
	legacyWipe := func() {
		t.Helper()
		send("combat.report", map[string]any{"kind": "death", "solo": true})
		refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	}
	retry := func(failFirst bool) {
		t.Helper()
		serial++
		state := runtime.Snapshot().State
		if err := runtime.Dispatch(ctx, game.Event{ID: fmt.Sprint(serial), Type: "strike.checkpoint.retry", Data: map[string]any{
			"scene": state["scene"], "epoch": state["sceneEpoch"].(float64) + 1, "observationEpoch": state["observationEpoch"],
		}}); err != nil {
			t.Fatal("committed checkpoint retry", err)
		}
		if failFirst {
			key := StorySensorKey{summoningPitsDialogue, 5, 0}
			before := activity.publishedStrikeCaptureAuthority(session, core, key)
			mark := len(recorder.Observations())
			connection.fail.Store(true)
			err := activity.drain(ctx)
			connection.fail.Store(false)
			if err == nil || len(recorder.Observations()) != mark ||
				!reflect.DeepEqual(before, activity.publishedStrikeCaptureAuthority(session, core, key)) {
				t.Fatal("partial checkpoint stop became published", err, before)
			}
			clock(3500)
		}
		if err := activity.drain(ctx); err != nil {
			t.Fatal("frozen checkpoint output retry", err)
		}
	}
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": serial + 1,
			"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	enter("gatehouse", 96)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.interaction", map[string]any{"name": "gate-ghost", "epoch": -1})
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	gate := refresh(0, SequenceStoppedMarker)[0]
	initialGate := gate
	clock(2000)
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	send("strike.observation.restarted", nil)
	runtime = open()
	activity.game = runtime
	if err := activity.activityAdapter().Resume(ctx, activity, fmt.Sprintf("pits-retained-observer-%d", serial)); err != nil {
		t.Fatal("registered retained observer Resume", err)
	}
	if err := activity.drain(ctx); err != nil {
		t.Fatal("registered retained observer output", err)
	}
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("duplicate deployment or VM restoration restarted gate music", gate, got)
	}
	// A rejected proposal must not stop the currently published controller.
	send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "gatehouse", "phase": "gate-defense", "index": int32(96), "epoch": -1}})
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("rejected checkpoint target changed gate music", gate, got)
	}
	proposeWipe("gatehouse", "gate-defense", 96)
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("cancellable checkpoint proposal changed gate music", gate, got)
	}
	clock(2500)
	send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
	refresh(0, SequenceStoppedMarker)
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("accepted cancellation restarted earned gate defense", gate, got)
	}
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	proposeWipe("gatehouse", "gate-defense", 96)
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("duplicate cancellation or repeated proposal changed gate music age", gate, got)
	}
	proposeWipe("gatehouse", "gate-defense", 96)
	clock(3000)
	retry(true)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	restartedGate := refresh(0, SequenceStoppedMarker)[0]
	if restartedGate.StartTick <= gate.StartTick {
		t.Fatal("retry did not earn a new gate music activation", restartedGate)
	}
	gate = restartedGate
	for _, name := range []string{"sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03"} {
		clear(name)
	}
	if got := refresh(0, SequenceStoppedMarker)[0]; got.StartTick != gate.StartTick {
		t.Fatal("gate wave changes restarted music or advanced an unsupported branch", got)
	}
	send("strike.squad", map[string]any{"name": "sq_wave_boss", "epoch": -1, "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	refresh(0, SequenceStoppedMarker)
	clear("sq_wave_boss")
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	enter("route-5", 40)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	enter("pits", 112)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 15})
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.actor", map[string]any{"name": "phogoth", "epoch": -1, "sequence": 2,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 14})
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	clock(5000)
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 3,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 14})
	boss := refresh(SequenceStoppedMarker, 0)[1]
	clock(6000)
	send("strike.observation.restarted", nil)
	runtime = open()
	activity.game = runtime
	if err := activity.activityAdapter().Resume(ctx, activity, fmt.Sprintf("pits-retained-observer-%d", serial)); err != nil {
		t.Fatal("registered retained observer Resume", err)
	}
	if err := activity.drain(ctx); err != nil {
		t.Fatal("registered retained observer output", err)
	}
	if got := refresh(SequenceStoppedMarker, 0)[1]; got.StartTick != boss.StartTick {
		t.Fatal("observer or persisted VM restoration restarted boss music", got)
	}
	legacyWipe()
	clock(7000)
	send("player.respawned", map[string]any{"epoch": -1})
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("player.respawned", nil)
	resumed := refresh(SequenceStoppedMarker, 0)[1]
	if resumed.StartTick <= boss.StartTick {
		t.Fatal("matching interrupted respawn failed to resume boss music", resumed)
	}
	send("player.respawned", nil)
	if got := refresh(SequenceStoppedMarker, 0)[1]; got.StartTick != resumed.StartTick {
		t.Fatal("duplicate respawn restarted boss music", got)
	}
	proposeWipe("pits", "phogoth", 112)
	if got := refresh(SequenceStoppedMarker, 0)[1]; got.StartTick != resumed.StartTick {
		t.Fatal("cancellable boss retry proposal restarted or stopped music", resumed, got)
	}
	clock(8000)
	retry(false)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	send("strike.actor", map[string]any{"name": "phogoth", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 14})
	if got := refresh(SequenceStoppedMarker, 0)[1]; got.StartTick <= resumed.StartTick {
		t.Fatal("retry did not require a fresh earned boss activation", got)
	}
	enter("route-5", 40)
	refresh(SequenceStoppedMarker, SequenceStoppedMarker)
	t.Logf("D1_PITS_CHECKPOINT_MUSIC_JSON gate_initial=%d gate_after_committed_retry=%d boss_initial=%d boss_after_legacy_respawn=%d", initialGate.StartTick, restartedGate.StartTick, boss.StartTick, resumed.StartTick)
	t.Logf("Pits selected writer: %d decoded publications; gate/boss prerequisites, retained restoration, cancellable proposal age, legacy stop/resume and committed retry verified",
		len(recorder.Observations()))
}
