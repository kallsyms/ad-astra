package bap

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidAksisScheduleReadyFixture(t *testing.T) (*activityInstance, *Session) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "guard")
	roiRaidAdmitPlayerFixture(activity, session)
	snapshot := activity.game.Snapshot()
	activity.id, activity.owner = snapshot.ID, snapshot.Owner
	session.resourceJoinGeneration = 1
	// F12 startup and player admission use the regular input adapter. The
	// fixture writer intentionally fails the ordinary opening publication.
	roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, nil, 0))
	connection := session.conn.(*storyPartialWriteConn)
	connection.fail = false
	activity.projectingCommands = true
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	activity.projectingCommands = false
	return activity, session
}

func TestROIRaidAksisScheduleNormalPostDeliveryFreezesTargetsAcrossFailedWrite(t *testing.T) {
	activity, session := roiRaidAksisScheduleReadyFixture(t)
	connection := session.conn.(*storyPartialWriteConn)
	connection.fail = true
	if err := activity.roiRaidAksisSchedulePostDelivery(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("normal server selection did not reach the failing target writer", err)
	}
	selected := activity.game.Snapshot()
	containment := selected.State["containment"].(map[string]any)
	targets := containment["targets"].([]any)
	if len(targets) != 2 || len(selected.Pending) == 0 || len(containment["nodes"].(map[string]any)) != 0 {
		t.Fatal("failed publication lost its frozen distinct target decision or invented an impact", containment)
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal("normal whole-write retry could not publish its original pair", err)
	}
	after := activity.game.Snapshot()
	if len(after.Pending) != 0 || !reflect.DeepEqual(targets, after.State["containment"].(map[string]any)["targets"]) {
		t.Fatal("retry reselected targets or acknowledged only part of the frozen write")
	}
	for vent := range 7 {
		selected := targets[0] == float64(vent) || targets[1] == float64(vent)
		object := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidGuardRegistry, 4, 41 + 2*vent}].(ObjectInitialState)
		motion := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidGuardRegistry, 22, 42 + 2*vent}].(DeviceControllerState)
		if object.Enabled != selected || (motion.Channels[0].Target == 1) != selected ||
			(selected && (len(object.Arguments) != 1 || !object.Arguments[0].ReportBoundEntity)) {
			t.Fatal("actual published target pair differs from durable decision", vent, object, motion)
		}
	}
}

func TestROIRaidAksisScheduleRequiresActualCurrentSceneAndLivingAdmission(t *testing.T) {
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, *Session)
	}{
		{"different-scene", func(_ *activityInstance, s *Session) { s.towerBubble.current.Index = 8 }},
		{"unpublished-constructor", func(_ *activityInstance, s *Session) { s.selectedCore.Published = false }},
		{"zero-join", func(_ *activityInstance, s *Session) { s.resourceJoinGeneration = 0 }},
		{"replaced-admission", func(_ *activityInstance, s *Session) { s.selectedCore.combatAdmissionIdentity[0] ^= 1 }},
		{"native-loading", func(_ *activityInstance, s *Session) { s.selectedCore.Load.GoalPhase = 1 }},
		{"actual-player-dead", func(a *activityInstance, _ *Session) { a.checkpointLife.dead = true }},
		{"closed-simulator", func(_ *activityInstance, s *Session) { s.closed.Store(true) }},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidAksisScheduleReadyFixture(t)
			if _, admitted := activity.roiRaidAksisScheduleAdmission(activity.game.Snapshot().State); !admitted {
				t.Fatal("baseline did not have an actual current living simulator admission")
			}
			trial.mutate(activity, session)
			if err := activity.roiRaidAksisSchedulePostDelivery(t.Context()); err != nil {
				t.Fatal(err)
			}
			value := activity.game.Snapshot().State["containment"].(map[string]any)
			if value["targets"] != nil {
				t.Fatal("stale logical living state bypassed actual native admission", value)
			}
		})
	}
}

func TestROIRaidAksisScheduleNativeBackIngressArmsSharedAbsoluteDeadline(t *testing.T) {
	activity, sessions, _ := roiRaidAksisBackFixture(t, true)
	snapshot := activity.game.Snapshot()
	activity.id = snapshot.ID
	core := sessions[0].selectedCore
	key := StorySensorKey{roiRaidAksisRegistry, 2, 93}
	// This encoded positive F2 is an actual adapter fixture. Prior carried
	// charges in BackFixture remain disclosed semantic prerequisites.
	record := StorySenseRecord{Sensor: key, State: 1, Sequence: 20,
		NativeFields: map[int]uint64{0: 1, 6: 0, 8: 14, 9: 0, 10: 0, 11: 0}}
	body := aKellRisingNativeActorBatch(t, record)
	writeMSBUintBits(body, 0, 10, uint64(core.Load.Epoch)<<1)
	request := NewSelectedAccountRequest(sessions[0].serviceToken, SAKind06, body, 0)
	commitActorInputForTest(t, core, request)
	if err := activity.roiRaidInput(t.Context(), sessions[0], request); err != nil {
		t.Fatal(err)
	}
	character := sessions[0].selectedCore.Join.Identity.CharacterKey
	back := roiRaidAksisBackRequest(t, sessions[0], ROIRaidNativeAksisBackUsed, character, 71)
	roiRaidDispatchInput(t, activity, sessions[0], back)
	state := activity.game.Snapshot().State
	value := state["aksis"].(map[string]any)
	if value["stage"] != "damage" || value["stun"] != float64(1) {
		t.Fatal("real native back adapter did not enter its earned damage window", value)
	}
	deadline := activity.roiRaidAksisScheduleDeadline(state)
	if deadline == nil || deadline.Event.Type != "roi.elapsed" || deadline.At != int64(value["damageDeadline"].(float64)) ||
		deadline.Event.Data["source"] != "aksis-schedule-clock" {
		t.Fatal("ordinary native back did not reach the shared frozen timer", deadline)
	}
	data := cloneROIRaidScheduleState(t, deadline.Event.Data)
	data["atUnixMilli"] = deadline.At
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: deadline.Event.ID, Type: "roi.elapsed", Data: data}); err != nil {
		t.Fatal(err)
	}
	decision := roiRaidAksisScheduleDecision(activity.game.Snapshot(), deadline.At, 1)
	if decision == nil || decision.Type != "roi.aksis.teleport" || decision.Data["deadline"] != deadline.At+game.ROIRaidAksisStunWindowMillis {
		t.Fatal("shared absolute timer could not schedule the next earned teleport", decision)
	}
}
