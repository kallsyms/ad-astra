package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The preceding travel is exercised through the registered script, then this
// fixture supplies an explicitly admitted guard encounter. Events below are
// reconstructed decoder-boundary premises, not claimed retail input packets.
func TestNexusMusicEarnedStagesAndLifecycleThroughSelectedWriter(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "nexus.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	open := func() *game.Instance {
		t.Helper()
		runtime, err := game.OpenDefinition(ctx, t.Name(), "guardian", game.NexusDefinition(), store)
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
			t.Fatal(err)
		}
		if activity != nil {
			if err := activity.drain(ctx); err != nil {
				t.Fatal("actual mission projection", err)
			}
		}
	}
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "sequence": serial + 1,
			"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	for i := 1; i <= 3; i++ {
		clear(fmt.Sprintf("servitor_%d", i))
	}
	send("strike.scene.ready", map[string]any{"id": "dig_site"})
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	// Earlier scene publications are outside this admitted-cutoff fixture.
	if err := runtime.Drain(ctx, func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session, attached := newNexusCohortSession(t)
	activity = attached
	activity.game = runtime
	core := session.selectedCore
	scene, err := destinationPackageScene("nexus", nexusRuinsScene)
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
	session.restorationWire().current = &bubbleReference{Index: nexusRuinsScene, Hash: EmptyDefinitionHash}
	admitStrikePresentationSceneForTest(t, session)
	musicKey := StorySensorKey{nexusDialogueRegistry, 5, 1}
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
	assertState := func(marker uint8, mask uint32) SequenceSensorState {
		t.Helper()
		state, ok := core.MissionAuthority[musicKey].(SequenceSensorState)
		if !ok || state.Marker != marker || state.Source != nullSensorReference() {
			t.Fatal("wrong retained music authority", state)
		}
		if marker == 0 && !reflect.DeepEqual(state.Arguments, []uint32{mask}) {
			t.Fatal("music update lost its source-backed allowed mask", state)
		}
		if marker == SequenceStoppedMarker && state.StartTick != -1 {
			t.Fatal("stopped music retained an active activation tick", state)
		}
		return state
	}
	refresh := func(marker uint8, mask uint32) SequenceSensorState {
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
		found := false
		for _, observation := range recorder.Observations()[mark:] {
			if observation.Key == musicKey {
				found = true
				if observation.State.Marker != marker || marker == 0 && !reflect.DeepEqual(observation.State.Arguments, []uint32{mask}) {
					t.Fatal("forced native publication changed music state", observation)
				}
			}
		}
		if !found {
			t.Fatal("negative/retained assertion did not force a music publication")
		}
		return assertState(marker, mask)
	}
	refresh(SequenceStoppedMarker, 0)
	for i := 1; i <= 5; i++ {
		clear(fmt.Sprintf("guard_%d", i))
	}
	send("strike.squad", map[string]any{"name": "guard_6", "epoch": -1, "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	refresh(SequenceStoppedMarker, 0)
	clear("guard_6")
	started := refresh(0, 2)
	if runtime.Snapshot().State["phase"] != "boss" || started.StartTick <= 0 {
		t.Fatal("last earned guard did not admit the boss and music", started)
	}
	clock(2000)
	clear("guard_6")
	send("strike.actor", map[string]any{"name": "sekrion", "sequence": 1,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 10, "retired": false})
	if got := refresh(0, 2); got.StartTick != started.StartTick {
		t.Fatal("duplicate guard or first reinforcement restarted music", got)
	}
	send("strike.actor", map[string]any{"name": "sekrion", "epoch": -1, "sequence": 2,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 5, "retired": false})
	refresh(0, 2)
	send("strike.actor", map[string]any{"name": "sekrion", "sequence": 3,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": 5, "retired": false})
	late := refresh(0, 4)
	if late.StartTick != started.StartTick {
		t.Fatal("allowed2→4 update reset active age", late)
	}
	mark := len(recorder.Observations())
	send("strike.observation.restarted", nil)
	if got := refresh(0, 4); got.StartTick != started.StartTick {
		t.Fatal("observation reset replaced the earned music activation", got)
	}
	runtime = open()
	activity.game = runtime
	send("strike.observation.restarted", nil)
	if got := refresh(0, 4); got.StartTick != started.StartTick {
		t.Fatal("VM reopen failed to restore the late music mask and active age", got)
	}
	for _, observation := range recorder.Observations()[mark:] {
		if observation.Key == musicKey && observation.State.Marker == SequenceStoppedMarker {
			t.Fatal("transient observation/VM restoration stopped active music", observation)
		}
	}
	send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "ruins", "phase": "boss", "index": nexusRuinsScene, "epoch": -1}})
	if got := refresh(0, 4); got.StartTick != started.StartTick || runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("stale rejected checkpoint proposal interrupted earned music", got)
	}
	proposeWipe := func() {
		t.Helper()
		state := runtime.Snapshot().State
		send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
			"checkpointTarget": map[string]any{"scene": "ruins", "phase": "boss", "index": nexusRuinsScene, "epoch": state["sceneEpoch"]}})
		if got := refresh(0, 4); got.StartTick != started.StartTick {
			t.Fatal("pending checkpoint proposal retired or restarted earned music", got)
		}
	}
	proposeWipe()
	clock(2500)
	send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
	refresh(0, 4)
	send("player.respawned", map[string]any{"checkpointCancelled": true, "scene": "engineering"})
	refresh(0, 4)
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	cancelled := refresh(0, 4)
	if cancelled.StartTick != started.StartTick {
		t.Fatal("cancelled pending checkpoint replaced the retained music occurrence", cancelled)
	}
	send("player.respawned", map[string]any{"checkpointCancelled": true})
	if got := refresh(0, 4); got.StartTick != cancelled.StartTick {
		t.Fatal("duplicate cancellation restarted resumed music", got)
	}
	// Historical immediate interruption has already retired playback. Its
	// same-epoch respawn must still start a fresh occurrence of the earned mask.
	send("combat.report", map[string]any{"kind": "death", "solo": true})
	refresh(SequenceStoppedMarker, 0)
	clock(3000)
	send("player.respawned", map[string]any{"epoch": -1})
	refresh(SequenceStoppedMarker, 0)
	send("player.respawned", nil)
	respawned := refresh(0, 4)
	if respawned.StartTick <= cancelled.StartTick {
		t.Fatal("same-epoch respawn did not resume the earned late music", respawned)
	}
	send("player.respawned", nil)
	if got := refresh(0, 4); got.StartTick != respawned.StartTick {
		t.Fatal("duplicate ordinary respawn restarted resumed music", got)
	}
	state := runtime.Snapshot().State
	send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true,
		"checkpointTarget": map[string]any{"scene": "ruins", "phase": "boss", "index": nexusRuinsScene, "epoch": state["sceneEpoch"]}})
	if got := refresh(0, 4); got.StartTick != respawned.StartTick {
		t.Fatal("modern retry proposal stopped music before the reset committed", got)
	}
	clock(4000)
	state = runtime.Snapshot().State
	send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	refresh(SequenceStoppedMarker, 0)
	for i := 1; i <= 6; i++ {
		clear(fmt.Sprintf("guard_%d", i))
	}
	restarted := refresh(0, 2)
	if restarted.StartTick <= started.StartTick {
		t.Fatal("earned retry did not stop before a new activation", started, restarted)
	}
	// Supply a committed authored destination and its fresh owned player before
	// dispatching the corresponding scene event; an observation reset is not it.
	scene, err = destinationPackageScene("nexus", 40)
	if err != nil {
		t.Fatal(err)
	}
	layout, err = destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	core.Admission = &layout
	if err := core.initializeStoryScene(scene); err != nil {
		t.Fatal(err)
	}
	session.restorationWire().current = &bubbleReference{Index: 40, Hash: EmptyDefinitionHash}
	admitStrikePresentationSceneForTest(t, session)
	clock(6000)
	send("strike.scene.ready", map[string]any{"id": "dig_site"})
	refresh(SequenceStoppedMarker, 0)
	t.Logf("Nexus selected writer: %d decoded publications, boss start %d, late mask start %d, retry start %d",
		len(recorder.Observations()), started.StartTick, late.StartTick, restarted.StartTick)
	publications, err := json.Marshal(recorder.Observations())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NEXUS_MUSIC_PUBLICATIONS %s", publications)
}
