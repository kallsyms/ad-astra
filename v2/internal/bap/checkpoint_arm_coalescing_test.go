package bap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type checkpointArmCoalescingTrial struct {
	t             *testing.T
	ctx           context.Context
	activity      *activityInstance
	session       *Session
	solo          bool
	generated     int
	eventSerial   int
	failNextWrite atomic.Bool
}

func newCheckpointArmCoalescingTrial(t *testing.T) *checkpointArmCoalescingTrial {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	store, account, character := checkpointPlayerTestStore(t, ctx)
	owner := account.ID + "/" + character.ID
	runtime, err := game.OpenDefinition(ctx, t.Name(), owner, game.ShadowCallDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	definition := shadowCallDefinition()
	scene, err := destinationPackageScene(definition.Catalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := destinationAdmissionLayout(scene)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	activity := &activityInstance{id: t.Name(), kind: definition.Kind, owner: owner, policy: &definition, game: runtime}
	session := &Session{server: &Server{Store: store}, activity: activity, restorationSocket: 1,
		selectedCoreOwned: true, resourceJoinGeneration: 7, outbound: make(chan outboundBatch, 8)}
	activity.sockets[0] = session
	session.selectedCore = &selectedAccountCore{Catalog: definition.Catalog, Selection: shadowCallSelection,
		Definition: definition.Global, Admission: &layout, Role: SelectedAccountPrimaryStream, Published: true,
		PlayerCharacterKey: characterKey, Story: &storyMissionState{Kind: definition.Kind},
		MissionAuthority: map[StorySensorKey]missionSensorState{}, VisitedSensors: map[StorySensorKey]bool{}, VisitedScenes: map[int32]bool{}}
	if err := shadowCallSpec().initializeScene(session.selectedCore, scene); err != nil {
		t.Fatal(err)
	}
	wire := session.restorationWire()
	wire.current = &bubbleReference{Ordinal: 8, Index: 8, Hash: shadowCallGantrySpawn}
	wire.members = make([]bubbleMember, 40)
	for index := range wire.members {
		wire.members[index].Index = -1
	}
	wire.members[1] = bubbleMember{Index: 8, Kind: 0, Owner: 1, Group: 0, Ready: true, Unknown20: 1}
	wire.sensorOwner = characterKey
	wire.sensorOwners[1] = bubbleSensorOwner{owner: characterKey, enabled: true, generation: 1}
	wire.sensorSequence = 2775
	trial := &checkpointArmCoalescingTrial{t: t, ctx: ctx, activity: activity, session: session, solo: true}
	go func() {
		for {
			select {
			case batch := <-session.outbound:
				var err error
				if trial.failNextWrite.Swap(false) {
					err = fmt.Errorf("injected countdown write failure")
				}
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	t.Cleanup(func() {
		activity.mu.Lock()
		defer activity.mu.Unlock()
		activity.checkpoint.cancel()
		activity.cancelMissionDeadline()
	})
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
	trial.send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": 2000})
	return trial
}

func (trial *checkpointArmCoalescingTrial) send(kind string, extra map[string]any) {
	trial.t.Helper()
	trial.eventSerial++
	state := trial.activity.game.Snapshot().State
	data := map[string]any{"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"]}
	for key, value := range extra {
		data[key] = value
	}
	if err := trial.activity.game.Dispatch(trial.ctx, game.Event{ID: fmt.Sprintf("arm-test/%d", trial.eventSerial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
	// These unit cases isolate arming after a durable event/drain boundary.
	// The separate captured replay exercises actual publication and scheduling.
	if err := trial.activity.game.Drain(trial.ctx, func(game.Command) error { return nil }); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *checkpointArmCoalescingTrial) expire() {
	trial.t.Helper()
	deadline := trial.activity.game.Snapshot().State["deadline"].(float64)
	trial.send("strike.shadow.elapsed", map[string]any{"deadline": deadline, "atUnixMilli": int64(deadline)})
}

func (trial *checkpointArmCoalescingTrial) arm(identity string, verifySolo func() bool) error {
	trial.t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	if verifySolo == nil {
		verifySolo = func() bool { return trial.solo }
	}
	err := trial.activity.checkpoint.arm(trial.ctx, trial.activity, trial.session, identity, verifySolo,
		func(name string, _ byte) ([]byte, error) {
			trial.generated++
			return trial.activity.policy.Checkpoints.Generate(name)
		})
	if trial.activity.checkpoint.timer != nil {
		trial.activity.checkpoint.timer.Stop()
	}
	return err
}

func (trial *checkpointArmCoalescingTrial) begin() {
	trial.t.Helper()
	trial.activity.mu.Lock()
	defer trial.activity.mu.Unlock()
	trial.activity.checkpoint.timer = nil
	if err := trial.activity.checkpoint.beginNow(trial.ctx, trial.activity, trial.session); err != nil {
		trial.t.Fatal(err)
	}
}

func TestCheckpointArmCoalescesTimeoutAndDeathInBothOrders(t *testing.T) {
	t.Parallel()
	for _, timeoutFirst := range []bool{false, true} {
		for _, beginBeforeSecond := range []bool{false, true} {
			t.Run(fmt.Sprintf("timeoutFirst=%t/begun=%t", timeoutFirst, beginBeforeSecond), func(t *testing.T) {
				trial := newCheckpointArmCoalescingTrial(t)
				first, second := "owned-death", "shadow-timeout"
				if timeoutFirst {
					first, second = second, first
					trial.expire()
				} else {
					trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				}
				if err := trial.arm(first, nil); err != nil {
					t.Fatal(err)
				}
				if beginBeforeSecond {
					trial.begin()
				}
				checkpoint := &trial.activity.checkpoint
				state, serial, generated, timer := checkpoint.state, checkpoint.serial, trial.generated, checkpoint.timer
				if timeoutFirst {
					trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				} else {
					trial.expire()
				}
				if err := trial.arm(second, nil); err != nil {
					t.Fatal(err)
				}
				if checkpoint.state != state || checkpoint.serial != serial || checkpoint.state.deathID != first || trial.generated != generated || checkpoint.timer != timer {
					t.Fatalf("second trigger replaced active reset: identity=%q serial=%d generated=%d", checkpoint.state.deathID, checkpoint.serial, trial.generated)
				}
			})
		}
	}
}

func TestCheckpointArmRetainsFrozenCountdown(t *testing.T) {
	t.Parallel()
	trial := newCheckpointArmCoalescingTrial(t)
	trial.expire()
	trial.failNextWrite.Store(true)
	if err := trial.arm("shadow-timeout", nil); err == nil {
		t.Fatal("countdown write failure was not injected")
	}
	checkpoint := &trial.activity.checkpoint
	if checkpoint.pending == nil || checkpoint.countdownPublished {
		t.Fatal("failed countdown did not retain frozen delivery")
	}
	state, pending, serial, generated := checkpoint.state, checkpoint.pending, checkpoint.serial, trial.generated
	if err := trial.arm("owned-death", nil); err != nil {
		t.Fatal(err)
	}
	if checkpoint.state != state || checkpoint.pending != pending || checkpoint.serial != serial || trial.generated != generated {
		t.Fatal("competing trigger replaced the frozen countdown")
	}
}

func TestCheckpointArmDoesNotRetainBareState(t *testing.T) {
	t.Parallel()
	for _, identity := range []string{"", "owned-death"} {
		t.Run(fmt.Sprintf("identity=%q", identity), func(t *testing.T) {
			trial := newCheckpointArmCoalescingTrial(t)
			trial.expire()
			bare := &sceneCheckpoint{deathID: identity}
			trial.activity.checkpoint.state = bare
			if err := trial.arm("owned-death", nil); err != nil {
				t.Fatal(err)
			}
			checkpoint := &trial.activity.checkpoint
			if checkpoint.state == bare || checkpoint.state.step != 0 || checkpoint.timer == nil || !checkpoint.countdownPublished || trial.generated != 1 {
				t.Fatal("bare step0 suppressed a real owned countdown")
			}
		})
	}
}

func TestCheckpointArmStartsNewOperationAfterInvalidation(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"completed", "prior solo proof", "scene epoch", "core replacement", "join generation"} {
		t.Run(reason, func(t *testing.T) {
			trial := newCheckpointArmCoalescingTrial(t)
			trial.expire()
			if err := trial.arm("owned-death", nil); err != nil {
				t.Fatal(err)
			}
			checkpoint := &trial.activity.checkpoint
			previous, serial := checkpoint.state, checkpoint.serial
			var verify func() bool
			switch reason {
			case "completed", "scene epoch":
				trial.send("strike.checkpoint.retry", map[string]any{"epoch": float64(2)})
				trial.send("strike.shadow.start", map[string]any{"atUnixMilli": 250000})
				trial.expire()
				if reason == "completed" {
					// Completion is the invalidation under test; readiness and
					// all intermediate transport phases remain fixture-tested.
					checkpoint.state.step = 7
				}
			case "prior solo proof":
				trial.solo = false
				verify = func() bool { return true }
			case "core replacement":
				replacement := *trial.session.selectedCore
				trial.session.selectedCore = &replacement
			case "join generation":
				trial.session.resourceJoinGeneration++
			}
			// Even a repeated event ID cannot coalesce across invalidation.
			if err := trial.arm("owned-death", verify); err != nil {
				t.Fatal(err)
			}
			if checkpoint.state == previous || checkpoint.serial != serial+1 || checkpoint.state.step != 0 || checkpoint.timer == nil || !checkpoint.countdownPublished {
				t.Fatalf("invalidated operation retained: state=%+v serial=%d previous=%d", checkpoint.state, checkpoint.serial, serial)
			}
			if checkpoint.admissionCore != trial.session.selectedCore || checkpoint.admissionGeneration != trial.session.resourceJoinGeneration {
				t.Fatal("new operation did not pin the replacement admission")
			}
		})
	}
}

func TestCheckpointArmRetainsSameAdmissionWhileCurrentIsUnloaded(t *testing.T) {
	t.Parallel()
	trial := newCheckpointArmCoalescingTrial(t)
	trial.expire()
	if err := trial.arm("shadow-timeout", nil); err != nil {
		t.Fatal(err)
	}
	trial.begin()
	data, err := os.ReadFile("../../testdata/research/rpcs3/analysis/20261015-sleeper-shadow-checkpoint/native-first-reload.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frames []shadowCheckpointNativeFrame `json:"frames"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, frame := range fixture.Frames {
		if frame.Frame < 726 || frame.Frame > 734 {
			continue
		}
		body := frame.body(t)
		request := NewSelectedAccountRequest(trial.session.serviceToken, frame.Kind, body, 0)
		if _, err := trial.session.handleGeneratedCheckpointControl(trial.ctx, request); err != nil {
			t.Fatalf("native frame%d: %v", frame.Frame, err)
		}
	}
	checkpoint := &trial.activity.checkpoint
	wire := trial.session.restorationWire()
	if checkpoint.state.step != 2 || wire.current == nil || wire.current.Ordinal != -1 || wire.sensorOwners[1].enabled {
		t.Fatal("actual source withdrawal did not unload Current")
	}
	state, serial, generated := checkpoint.state, checkpoint.serial, trial.generated
	if err := trial.arm("owned-death-during-unload", nil); err != nil {
		t.Fatal("same admission incorrectly required a fresh owned Current", err)
	}
	if checkpoint.state != state || checkpoint.serial != serial || trial.generated != generated {
		t.Fatal("same-admission source withdrawal replaced the active reset")
	}
}
