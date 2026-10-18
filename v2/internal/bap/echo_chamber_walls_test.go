package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func echoWallAuthority(t *testing.T, session *Session, index int) DeviceControllerState {
	t.Helper()
	return session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 22, 45 + index}].(DeviceControllerState)
}

func echoWallProjectionObject(trial *earnedCheckpointTrial, index int, live bool) {
	trial.t.Helper()
	names := []string{"wall_0_object", "wall_1_object"}
	trial.send("strike.object", map[string]any{"name": names[index], "generation": 1,
		"authorityGeneration": 1, "hasLiveEntity": live})
}

func echoWallProjectionCarry(trial *earnedCheckpointTrial, name string) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "hasParent": true, "parentCharacterKey": "2000000011f35ec8",
		"parentIsSelectedCharacter": true,
		"parentPlayerSensor":        map[string]any{"registry": 0x4786c0e0, "family": 12, "index": 5}})
}

func echoMovingWallProjectionTrial(t *testing.T) (*earnedCheckpointTrial, *activityInstance, *Session) {
	t.Helper()
	trial, activity, session := echoOptionalPublicationTrial(t)
	echoCheckpointDeposit(trial, "initial_deposit")
	echoOptionalProject(t, trial, activity, session)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	echoOptionalProject(t, trial, activity, session)
	echoWallProjectionObject(trial, 0, true)
	echoWallProjectionObject(trial, 1, true)
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	return trial, activity, session
}

func TestEchoWallProjectionAllocatesOnSummonAndRetainsChannels(t *testing.T) {
	trial, activity, session := echoOptionalPublicationTrial(t)
	core := session.selectedCore
	for index := range 2 {
		object, present := core.MissionAuthority[StorySensorKey{echoTracker, 4, 1 + index}].(ObjectInitialState)
		if present && (object.Enabled || object.Generation != 0) {
			t.Fatal("wall was allocated before the earned summon", object)
		}
	}
	before := []DeviceControllerState{echoWallAuthority(t, session, 0), echoWallAuthority(t, session, 1)}
	if before[0].Channels[0] != (DeviceControllerChannel{Target: 0, Revision: 1}) ||
		before[1].Channels[0] != (DeviceControllerChannel{Target: 1, Revision: 1, Immediate: true}) {
		t.Fatal("fresh mirrored phase basis is not initialized once", before)
	}
	echoCheckpointDeposit(trial, "initial_deposit")
	echoOptionalProject(t, trial, activity, session)
	for index := range 2 {
		object := core.MissionAuthority[StorySensorKey{echoTracker, 4, 1 + index}].(ObjectInitialState)
		if !object.Enabled || object.Generation != 1 || echoWallAuthority(t, session, index) != before[index] {
			t.Fatal("summon lost fresh wall lifetime or began motion", object)
		}
	}
	echoWallProjectionCarry(trial, "boss_deposit_0_carry")
	echoOptionalProject(t, trial, activity, session)
	echoCheckpointDeposit(trial, "boss_deposit_0")
	echoOptionalProject(t, trial, activity, session)
	echoWallProjectionObject(trial, 0, true)
	echoWallProjectionObject(trial, 1, true)
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0) != before[0] {
		t.Fatal("initial carry request borrowed a later delivery to start motion")
	}
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	for index := range 2 {
		got := echoWallAuthority(t, session, index)
		want := before[index]
		want.Channels[0] = DeviceControllerChannel{Target: float32(1 - index), Revision: 2}
		if got != want {
			t.Fatal("later carry changed unrelated channel or used immediate motion", index, got, want)
		}
	}
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0).Channels[0].Revision != 2 {
		t.Fatal("duplicate carrier restarted interpolation")
	}
}

type echoNativeWallFrame struct {
	Frame    int    `json:"frame"`
	Hex      string `json:"original_inner_schema_hex"`
	Sequence uint32 `json:"sequence"`
}

func echoNativeWallFrames(t *testing.T) []echoNativeWallFrame {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-echo-wall-sensed-endpoint-review/native-f22-fixture.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Frames []echoNativeWallFrame `json:"frames"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Frames) != 3 {
		t.Fatal("native wall fixture missing", err)
	}
	return fixture.Frames
}

func TestEchoNativeWallEndpointFeedbackUsesActualSparseRevision(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	frames := echoNativeWallFrames(t)
	for index, frame := range frames {
		body, err := hex.DecodeString(frame.Hex)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil || len(update.Records) != 1 {
			t.Fatal("complete native C06 failed", frame.Frame, err)
		}
		record := update.Records[0]
		if record.Sensor != (StorySensorKey{echoTracker, 22, 45}) || record.Sequence != frame.Sequence {
			t.Fatal("native record identity differs", record)
		}
		kind, data, ok := authoredStrikeSenseData(record, echoWallAuthority(t, session, 0))
		if !ok || kind != "device" {
			t.Fatal("typed wall authority rejected native feedback", kind, data)
		}
		if _, present := data["appliedRevision"]; present != (index == 0) {
			t.Fatal("sparse revision presence changed", data)
		}
		_, err = runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06, Body: body}, trial.scenes)
		})
		if err != nil {
			t.Fatal("actual current-primary C06 input rejected native wall feedback", err)
		}
		wantRevision := int16(2)
		if echoWallAuthority(t, session, 0).Channels[0].Revision != wantRevision ||
			echoWallAuthority(t, session, 1).Channels[0].Revision != 2 {
			t.Fatal("single-wall endpoint reversed the pair prematurely", index)
		}
	}
	trial.send("strike.device", map[string]any{"name": "wall_1", "authorityTarget": 0,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 0})
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0).Channels[0] != (DeviceControllerChannel{Target: 0, Revision: 3}) ||
		echoWallAuthority(t, session, 1).Channels[0] != (DeviceControllerChannel{Target: 1, Revision: 3}) {
		t.Fatal("paired matching native endpoints did not reverse together")
	}
	// An old revision cannot seed the new target even when its current is0.
	trial.send("strike.device", map[string]any{"name": "wall_0", "sequence": 603,
		"authorityTarget": 0, "authorityRevision": 3, "appliedRevision": 2, "motionCurrent": 0})
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0).Channels[0].Revision != 3 {
		t.Fatal("stale applied revision renewed motion")
	}
}

func TestDeviceControllerSenseRejectsMalformedAndPreservesSignedRevision(t *testing.T) {
	demand := DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: 1, Revision: 2}}}
	record := StorySenseRecord{Sensor: StorySensorKey{echoTracker, 22, 45}, Sequence: 1, NativeFields: map[int]uint64{0: uint64(math.Float32bits(1)), 1: 0x7fffffff}}
	data, ok := deviceControllerMotionSenseData(record, demand)
	if !ok || data["appliedRevision"] != int32(-1) {
		t.Fatal("sensed signed32 bias confused with authority signed16", data)
	}
	for _, fields := range []map[int]uint64{{}, {0: uint64(math.Float32bits(float32(math.NaN())))}, {0: uint64(math.Float32bits(2))}, {0: 1 << 32}, {1: 1 << 32}} {
		record.NativeFields = fields
		if _, ok := deviceControllerMotionSenseData(record, demand); ok {
			t.Fatal("malformed/absent feedback admitted", fields)
		}
	}
	record.NativeFields = map[int]uint64{1: 0x80000002}
	record.Sensor.Variant = 4
	if _, ok := deviceControllerMotionSenseData(record, demand); ok {
		t.Fatal("foreign family used device feedback")
	}
}

func TestEchoWallPublicationFailedWriteRetriesFrozenLeg(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	trial.send("strike.device", map[string]any{"name": "wall_0", "authorityTarget": 1, "authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 1})
	trial.send("strike.device", map[string]any{"name": "wall_1", "authorityTarget": 0, "authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 0})
	var command game.Command
	for _, row := range trial.runtime.Snapshot().Pending {
		if row.Type == "encounter.activate" && row.Objective == "boss_wall_0" {
			command = row
		}
	}
	if command.ID == "" {
		t.Fatal("native endpoint produced no next leg")
	}
	state := trial.runtime.Snapshot().State
	conn := session.conn.(*storyPartialWriteConn)
	conn.fail = true
	first, err := runEchoOptionalPublication(t, session, func(ctx context.Context) error { return trial.spec.adapter().Project(ctx, activity, command, state) })
	if !errors.Is(err, io.ErrClosedPipe) || len(first) != 2 || first[1].Key != activityScoreboardKey || len(activity.storyPending) != 1 {
		t.Fatal("failed motion lost frozen publication", first, err)
	}
	before := echoWallAuthority(t, session, 0)
	if before.Channels[0] != (DeviceControllerChannel{Target: 0, Revision: 3}) {
		t.Fatal("next leg authority incorrect", before)
	}
	conn.fail = false
	retry, err := runEchoOptionalPublication(t, session, session.resumePendingMissionPublications)
	if err != nil || len(retry) != len(first) || len(activity.storyPending) != 0 {
		t.Fatal("retry rebuilt motion ID/bytes/revision", err)
	}
	for index := range first {
		if first[index].Key != retry[index].Key || first[index].Bits != retry[index].Bits || !bytes.Equal(first[index].Data, retry[index].Data) {
			t.Fatal("retry changed the frozen motion or admitted world clock", index)
		}
	}
	_, err = runEchoOptionalPublication(t, session, func(ctx context.Context) error { return trial.spec.adapter().Project(ctx, activity, command, state) })
	if err != nil || !reflect.DeepEqual(echoWallAuthority(t, session, 0), before) {
		t.Fatal("same command repeated interpolation", err)
	}
}

func TestEchoWallLossAndReentryDoNotReallocateOrGateDelivery(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	echoWallProjectionObject(trial, 0, false)
	echoOptionalProject(t, trial, activity, session)
	for index := range 2 {
		got := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 4, 1 + index}].(ObjectInitialState)
		if got.Enabled || got.Generation != 2 {
			t.Fatal("allocation-loss fallback did not retire both", got)
		}
	}
	echoCheckpointDeposit(trial, "boss_deposit_1")
	echoOptionalProject(t, trial, activity, session)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOptionalProject(t, trial, activity, session)
	for index := range 2 {
		got := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 4, 1 + index}].(ObjectInitialState)
		if got.Enabled || got.Generation != 2 {
			t.Fatal("ordinary reentry recreated a collider after loss", got)
		}
	}
	state := trial.runtime.Snapshot().State
	if state["bossCycle"] != float64(2) || state["bossRoute"] != float64(2) || state["completed"] == true {
		t.Fatal("wall fallback changed earned progression", state)
	}
}

func TestEchoWallReentryRetainsTargetsAndRequiresNewPickup(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	before := []DeviceControllerState{echoWallAuthority(t, session, 0), echoWallAuthority(t, session, 1)}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOptionalProject(t, trial, activity, session)
	for index := range 2 {
		object := session.selectedCore.MissionAuthority[StorySensorKey{echoTracker, 4, 1 + index}].(ObjectInitialState)
		if !object.Enabled || object.Generation != 1 || echoWallAuthority(t, session, index) != before[index] {
			t.Fatal("ordinary reentry restarted wall allocation or target interpolation", index, object)
		}
	}
	trial.send("strike.device", map[string]any{"name": "wall_0", "authorityTarget": 1,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 1})
	echoWallProjectionObject(trial, 0, true)
	echoWallProjectionObject(trial, 1, true)
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0) != before[0] {
		t.Fatal("old endpoint or new allocation report restarted suspended motion")
	}
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0) != before[0] {
		t.Fatal("fresh pickup reissued the same target with a new revision")
	}
	trial.send("strike.device", map[string]any{"name": "wall_0", "authorityTarget": 1,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 1})
	trial.send("strike.device", map[string]any{"name": "wall_1", "authorityTarget": 0,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 0})
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0).Channels[0] != (DeviceControllerChannel{Target: 0, Revision: 3}) {
		t.Fatal("fresh current endpoint did not resume the retained episode")
	}
}

func TestEchoReentryCachesPrePickupNativeACKForSparseEndpoint(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	before := echoWallAuthority(t, session, 0)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOptionalProject(t, trial, activity, session)
	echoWallProjectionObject(trial, 0, true)
	echoWallProjectionObject(trial, 1, true)
	echoOptionalProject(t, trial, activity, session)
	frames := echoNativeWallFrames(t)
	wall1Before := echoWallAuthority(t, session, 1)
	trial.send("strike.device", map[string]any{"name": "wall_1", "authorityTarget": 0,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 0})
	input := func(frame echoNativeWallFrame) {
		t.Helper()
		body, err := hex.DecodeString(frame.Hex)
		if err != nil {
			t.Fatal(err)
		}
		_, err = runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06, Body: body}, trial.scenes)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	input(frames[0]) // Native applied-revision ACK before the next owned pickup.
	if trial.runtime.Snapshot().State["bossWallMotionActive"] != false || echoWallAuthority(t, session, 0) != before {
		t.Fatal("a pre-pickup ACK restarted the suspended episode")
	}
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	if echoWallAuthority(t, session, 0) != before {
		t.Fatal("pickup reissued the retained target with a new revision")
	}
	input(frames[1]) // Current only; no redundant applied revision.
	input(frames[2]) // Current only at the acknowledged endpoint.
	if got := echoWallAuthority(t, session, 0).Channels[0]; got != (DeviceControllerChannel{Target: 0, Revision: 3}) {
		t.Fatalf("pre-pickup current-lifetime ACK was discarded; sparse endpoint stranded the retained episode: %+v", got)
	}
	if got := echoWallAuthority(t, session, 1).Channels[0]; got != (DeviceControllerChannel{Target: 1, Revision: wall1Before.Channels[0].Revision + 1}) {
		t.Fatal("paired endpoint did not retain wall1's own revision", got)
	}
}

func TestEchoReentryConsumesPrePickupNativeEndpointWithoutRedundantFeedback(t *testing.T) {
	trial, activity, session := echoMovingWallProjectionTrial(t)
	before := echoWallAuthority(t, session, 0)
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	echoOptionalProject(t, trial, activity, session)
	echoWallProjectionObject(trial, 0, true)
	echoWallProjectionObject(trial, 1, true)
	echoOptionalProject(t, trial, activity, session)
	wall1Before := echoWallAuthority(t, session, 1)
	trial.send("strike.device", map[string]any{"name": "wall_1", "authorityTarget": 0,
		"authorityRevision": 2, "appliedRevision": 2, "motionCurrent": 0})
	for _, frame := range echoNativeWallFrames(t) {
		body, err := hex.DecodeString(frame.Hex)
		if err != nil {
			t.Fatal(err)
		}
		_, err = runEchoOptionalPublication(t, session, func(ctx context.Context) error {
			return activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{Kind: SAKind06, Body: body}, trial.scenes)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if trial.runtime.Snapshot().State["bossWallMotionActive"] != false || echoWallAuthority(t, session, 0) != before {
		t.Fatal("pre-pickup native endpoint restarted the suspended episode")
	}
	echoWallProjectionCarry(trial, "boss_deposit_1_carry")
	echoOptionalProject(t, trial, activity, session)
	if got := echoWallAuthority(t, session, 0).Channels[0]; got != (DeviceControllerChannel{Target: 0, Revision: 3}) {
		t.Fatalf("settled current-lifetime endpoint required redundant native feedback after fresh pickup: %+v", got)
	}
	if got := echoWallAuthority(t, session, 1).Channels[0]; got != (DeviceControllerChannel{Target: 1, Revision: wall1Before.Channels[0].Revision + 1}) {
		t.Fatal("cached paired endpoint did not retain wall1's own revision", got)
	}
}
