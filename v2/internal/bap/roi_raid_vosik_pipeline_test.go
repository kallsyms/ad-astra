package bap

import (
	"errors"
	"io"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidVosikPipelineFixture(t *testing.T) (*activityInstance, *Session) {
	t.Helper()
	activity, session := roiRaidInputFixture(t, "nest-boss")
	roiRaidAdmitPlayerFixture(activity, session)
	snapshot := activity.game.Snapshot()
	activity.id, activity.owner = snapshot.ID, snapshot.Owner
	session.resourceJoinGeneration = 1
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

func TestROIRaidVosikPipelinePublishesFirstRealDispenserAfterOpening(t *testing.T) {
	activity, session := roiRaidVosikPipelineFixture(t)
	connection := session.conn.(*storyPartialWriteConn)
	if err := activity.roiRaidVosikDispenserPostDelivery(t.Context()); err != nil ||
		activity.game.Snapshot().State["vosik"].(map[string]any)["chargePlan"] != nil {
		t.Fatal("the upper Nest approach started drops before the arena observation", err)
	}
	for i, trial := range []struct {
		key       StorySensorKey
		challenge uint64
		inside    bool
		commit    bool
	}{
		{StorySensorKey{roiRaidScenarioRegistry, 28, 223}, 1, true, true},
		{roiRaidVosikFightMonitor, 1, true, false},
		{roiRaidVosikFightMonitor, 1, false, true},
		{roiRaidVosikFightMonitor, 2, true, true},
	} {
		request := roiRaidVosikFightRequest(session, trial.key, uint64(10+i), trial.challenge, trial.inside)
		if trial.commit {
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(err)
			}
		}
		if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
			t.Fatal(err)
		}
		if activity.game.Snapshot().State["vosik"].(map[string]any)["nativeFightStarted"] == true {
			t.Fatal("foreign, unpublished, outside, or stale match started the fight", trial)
		}
	}
	admitROIRaidVosikFight(t, activity, session)
	connection.fail = true
	if err := activity.roiRaidVosikDispenserPostDelivery(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("native admitted opening did not reach the charge writer", err)
	}
	snapshot := activity.game.Snapshot()
	value := snapshot.State["vosik"].(map[string]any)
	plan := value["chargePlan"].(map[string]any)
	if value["batch"] != float64(1) || plan["layout"] != float64(0) || len(snapshot.Pending) != 1 || plan["activatedAt"] != nil {
		t.Fatal("failed write lost the first decision or invented active motion", value, snapshot.Pending)
	}
	id := roiRaidVosikDispenserDeliveryID(1, 0, 1)
	if activity.storyApplied[id] || activity.storyPending[id] == nil {
		t.Fatal("failed command never reached the ordinary frozen writer", id)
	}
	connection.fail = false
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	for index := 37; index <= 45; index++ {
		motion := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 22, index}].(DeviceControllerState).Channels[0]
		if (motion.Target == 1) != ((index-37)%3 == 0) || motion.Revision <= 0 {
			t.Fatal("published motion differed from the three original lane placements", index, motion)
		}
	}
	if !activity.storyApplied[id] || len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("first batch did not finish publication")
	}
	var endpoints, acknowledgements []StorySenseRecord
	for lane := range 3 {
		key := StorySensorKey{roiRaidVosikRegistry, 22, 37 + 3*lane}
		revision := session.selectedCore.MissionAuthority[key].(DeviceControllerState).Channels[0].Revision
		acknowledgements = append(acknowledgements, StorySenseRecord{Sensor: key, Sequence: 4, LoadEpoch: 3,
			NativeFields: map[int]uint64{1: uint64(uint32(revision) ^ 0x80000000)}})
		endpoints = append(endpoints, StorySenseRecord{Sensor: key, Sequence: 5, LoadEpoch: 3,
			NativeFields: map[int]uint64{0: uint64(math.Float32bits(1))}})
	}
	observe := func(records []StorySenseRecord) {
		t.Helper()
		request := roiRaidDeviceMotionRequest(session, records)
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal("normal destination C06 commit rejected the dispenser reports", err)
		}
		roiRaidDispatchInput(t, activity, session, request)
	}
	observe(append(acknowledgements, endpoints[:2]...))
	if value := activity.game.Snapshot().State["vosik"].(map[string]any); value["dispenserDeadline"] != nil {
		t.Fatal("partial endpoint feedback started the monitor clock", value)
	}
	observe(endpoints[2:])
	value = activity.game.Snapshot().State["vosik"].(map[string]any)
	deadline, qualified := value["dispenserDeadline"].(float64)
	if !qualified || deadline <= float64(time.Now().UnixMilli()) || value["impacts"] != float64(0) {
		t.Fatal("all three native endpoints did not start the one collection window", value)
	}
	observe(endpoints)
	if actual := activity.game.Snapshot().State["vosik"].(map[string]any)["dispenserDeadline"]; actual != deadline {
		t.Fatal("duplicate endpoints refreshed the clock", actual, deadline)
	}
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "arrival-at-the-deadline", Type: "roi.elapsed", Data: map[string]any{
		"epoch": 1, "source": "raid-clock", "generation": 1, "sequence": deadline, "atUnixMilli": deadline,
	}}); err != nil {
		t.Fatal(err)
	}
	value = activity.game.Snapshot().State["vosik"].(map[string]any)
	if value["monitor"] != float64(0) || value["monitorDeadline"] != deadline+8000 {
		t.Fatal("actual dispenser observation did not select the scheduled monitor", value)
	}
	if err := activity.drain(t.Context()); err != nil {
		t.Fatal(err)
	}
	for index, want := range map[int]float32{70: 1, 71: 0.4} {
		key := StorySensorKey{roiRaidVosikRegistry, 22, index}
		motion := session.selectedCore.MissionAuthority[key].(DeviceControllerState).Channels[0]
		if motion.Target != want || motion.Revision <= 0 {
			t.Fatal("the selected monitor did not publish both native profiles", key, motion)
		}
	}
	monitor := StorySensorKey{roiRaidVosikRegistry, 4, 72}
	authority := session.selectedCore.MissionAuthority[monitor].(ObjectInitialState)
	living := StorySenseRecord{Sensor: monitor, State: authority.Generation, Sequence: 21, Enabled: true,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
	dead := living
	dead.Sequence, dead.Enabled = 22, false
	body := carryRecoverySenseBatch(living, dead)
	writeMSBUintBits(body, 0, 10, uint64(session.selectedCore.Load.Epoch)<<1)
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal("monitor life reports failed ordinary C06 admission", err)
	}
	roiRaidDispatchInput(t, activity, session, request)
	value = activity.game.Snapshot().State["vosik"].(map[string]any)
	retired := session.selectedCore.MissionAuthority[monitor].(ObjectInitialState)
	if value["monitor"] != nil || retired.Enabled || value["batch"] != float64(2) || value["stage"] != "charges" {
		t.Fatal("current selected monitor death did not retire its life and start a new batch", value, retired)
	}
}

func TestROIRaidVosikPipelineOpensDamageOnlyOnCurrentSelectiveShieldDepletion(t *testing.T) {
	for _, trial := range []string{"depleted", "first-zero", "full-then-zero", "changed-join", "retired", "no-selective-gate"} {
		t.Run(trial, func(t *testing.T) {
			activity, session := roiRaidVosikPipelineFixture(t)
			admitROIRaidVosikFight(t, activity, session)
			if err := activity.roiRaidVosikDispenserPostDelivery(t.Context()); err != nil {
				t.Fatal(err)
			}
			core := session.selectedCore
			key := StorySensorKey{roiRaidVosikRegistry, 2, 10}
			generation := *core.MissionAuthority[key].(ActorSensorState).Generation
			observe := func(sequence uint32, shield, retired uint64) {
				t.Helper()
				record := StorySenseRecord{Sensor: key, Sequence: sequence,
					NativeFields: map[int]uint64{0: uint64(generation), 6: 0, 9: shield, 10: retired, 11: 0}}
				body := aKellRisingNativeActorBatch(t, record)
				writeMSBUintBits(body, 0, 10, uint64(core.Load.Epoch)<<1)
				update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
				if err != nil {
					t.Fatal(err)
				}
				commitActorRecordsForTest(core, update.Records...)
				roiRaidDispatchInput(t, activity, session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			}
			if trial == "full-then-zero" {
				observe(10, 15, 0)
			} else if trial != "first-zero" {
				observe(10, 8, 0)
			}
			retired := uint64(0)
			switch trial {
			case "changed-join":
				session.resourceJoinGeneration++
			case "retired":
				retired = 1
			case "no-selective-gate":
				core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 24, 55}] = HolderSensorState{
					Filter: SensorReference{roiRaidVosikRegistry, 33, 146}}
			}
			observe(11, 0, retired)
			value := activity.game.Snapshot().State["vosik"].(map[string]any)
			if (value["stage"] == "damage") != (trial == "depleted") || value["impacts"] != float64(0) {
				t.Fatal("native shield input gained the wrong outcome or attributed an impact", value)
			}
			if trial == "depleted" {
				for _, index := range []int{51, 53, 55} {
					holder := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 24, index}].(HolderSensorState)
					if holder != (HolderSensorState{Filter: nullSensorReference()}) {
						t.Fatal("qualified shield loss did not withdraw the actual holder", index, holder)
					}
				}
				if got := *core.MissionAuthority[key].(ActorSensorState).Generation; got != generation {
					t.Fatal("damage gate changed the original Vosik actor lifetime", got, generation)
				}
				testROIRaidVosikDamageExpiryOffersRooms(t, activity, session, value)
			}
		})
	}
}

func testROIRaidVosikDamageExpiryOffersRooms(t *testing.T, activity *activityInstance, session *Session, value map[string]any) {
	t.Helper()
	expire := func(id string, deadline float64) {
		t.Helper()
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: id, Type: "roi.elapsed", Data: map[string]any{
			"epoch": 1, "source": "raid-clock", "generation": 1, "sequence": deadline, "atUnixMilli": deadline,
		}}); err != nil {
			t.Fatal(err)
		}
		if err := activity.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	boundary := value["damageDeadline"].(float64)
	expire("damage-expiry", boundary)
	snapshot := activity.game.Snapshot()
	cycle := snapshot.State["vosik"].(map[string]any)
	if cycle["stage"] != "density" || cycle["densityDeadline"] != boundary+14000 || cycle["round"] != float64(0) {
		t.Fatal("real native damage expiry did not offer the first timed rooms", cycle)
	}
	core := session.selectedCore
	for room := range 4 {
		lock := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 4, 57 + 3*room}].(ObjectInitialState)
		light := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 22, 59 + 3*room}].(DeviceControllerState)
		motion := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 22, 58 + 3*room}].(DeviceControllerState)
		if room < 2 {
			if !lock.Enabled || lock.Generation == 0 || len(lock.Arguments) != 1 || !lock.Arguments[0].ReportBoundEntity ||
				motion.Channels[0].Target != 0.3 || light.Channels[0].Target != 1 {
				t.Fatal("offered room did not write the actual occupied-source controls", room, lock, motion, light)
			}
		} else if lock.Enabled || motion.Channels[0].Target != 0 || light.Channels[0].Target != 0 {
			t.Fatal("the same offer enabled an unselected authored room", room, lock, motion, light)
		}
	}
	wipeKey := StorySensorKey{roiRaidVosikRegistry, 24, 47}
	wipeBefore := core.MissionAuthority[wipeKey]
	playerKey := "id:0000000012345678"
	playerBefore := snapshot.State["players"].(map[string]any)[playerKey].(map[string]any)
	expire("room-expiry", cycle["densityDeadline"].(float64))
	snapshot = activity.game.Snapshot()
	cycle = snapshot.State["vosik"].(map[string]any)
	playerAfter := snapshot.State["players"].(map[string]any)[playerKey].(map[string]any)
	if cycle["stage"] != "await-density-outcome" || cycle["round"] != float64(0) ||
		snapshot.State["interrupted"] == true || playerAfter["alive"] != playerBefore["alive"] ||
		playerAfter["life"] != playerBefore["life"] || playerAfter["connected"] != playerBefore["connected"] ||
		!reflect.DeepEqual(core.MissionAuthority[wipeKey], wipeBefore) {
		t.Fatal("expiring an offer without native results manufactured a wipe, survival or rearm", snapshot.State)
	}
	for room := range 4 {
		lock := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 4, 57 + 3*room}].(ObjectInitialState)
		light := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 22, 59 + 3*room}].(DeviceControllerState)
		motion := core.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 22, 58 + 3*room}].(DeviceControllerState)
		if lock.Enabled || motion.Channels[0].Target != 0 || light.Channels[0].Target != 0 {
			t.Fatal("expired physical room authority survived its attempt", room, lock, motion, light)
		}
	}
}

func admitROIRaidVosikFight(t *testing.T, activity *activityInstance, session *Session) {
	t.Helper()
	request := roiRaidVosikFightRequest(session, roiRaidVosikFightMonitor, 20, 1, true)
	if _, err := session.destinationCoreSensorFeedback(request); err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
		t.Fatal(err)
	}
	if activity.game.Snapshot().State["vosik"].(map[string]any)["nativeFightStarted"] != true {
		t.Fatal("current committed native start-fight monitor did not start the fight")
	}
}

func roiRaidVosikFightRequest(session *Session, key StorySensorKey, sequence, challenge uint64, inside bool) SelectedAccountRequest {
	var body SchemaBitWriter
	body.WriteUint(uint64(session.selectedCore.Load.Epoch)<<1, 10)
	body.WriteBit(true)
	body.WriteUint(uint64(key.Key), 32)
	body.WriteUint(uint64(key.Variant+1), 7)
	body.WriteUint(uint64(key.Index+32768), 16)
	body.WriteBit(true)
	body.WriteBit(inside)
	body.WriteBit(inside)
	count := uint64(0)
	if inside {
		count = 1
	}
	body.WriteUint(0x80000000+count, 32)
	body.WriteUint(0x80000000+challenge, 32)
	body.WriteUint(sequence, 32)
	body.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, body.Bytes(), 0)
}

func roiRaidDeviceMotionRequest(session *Session, records []StorySenseRecord) SelectedAccountRequest {
	var body SchemaBitWriter
	body.WriteUint(uint64(session.selectedCore.Load.Epoch)<<1, 10)
	for _, record := range records {
		body.WriteBit(true)
		body.WriteUint(uint64(record.Sensor.Key), 32)
		body.WriteUint(uint64(record.Sensor.Variant+1), 7)
		body.WriteUint(uint64(record.Sensor.Index+32768), 16)
		body.WriteBit(true)
		// F22 carries optional motion position/revision fields for all
		// three channels. This sample only observes channel zero.
		for index := range 6 {
			value, exists := record.NativeFields[index]
			body.WriteBit(exists)
			if exists {
				body.WriteUint(value, 32)
			}
		}
		body.WriteUint(uint64(record.Sequence), 32)
	}
	body.WriteBit(false)
	return NewSelectedAccountRequest(session.serviceToken, SAKind06, body.Bytes(), 0)
}
