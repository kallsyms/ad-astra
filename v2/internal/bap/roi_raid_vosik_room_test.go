package bap

import (
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidVosikRoomFixture(t *testing.T) (*activityInstance, *Session, *storyPartialWriteConn, <-chan []outboundMessage, time.Time) {
	t.Helper()
	raid, initial := roiRaidInputFixture(t, "nest-boss")
	activity, source, connection, written := resumeAllocationFixture(t)
	activity.kind, activity.policy, activity.selection, activity.game = raid.kind, raid.policy, raid.selection, raid.game
	source.selectedCore, source.towerBubble, source.serviceToken = initial.selectedCore, initial.towerBubble, initial.serviceToken
	source.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
	roiRaidAdmitPlayerFixture(activity, source)
	_, phase, _ := roiRaidPhase("nest-boss")
	if err := activity.roiRaidPlayerInput(t.Context(), source,
		SelectedAccountRequest{ServiceToken: source.serviceToken}, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	// Disclosed offline policy precondition: another producer selected the two
	// rooms and deadline. It is not evidence of native density or door closure.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "prepared-density", Type: "roi.vosik.density", Data: map[string]any{
		"epoch": 1, "source": "offline-density", "generation": 1, "sequence": 1,
		"atUnixMilli": now.UnixMilli(), "deadline": now.Add(10 * time.Second).UnixMilli(), "rooms": []int{0, 2},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	return activity, source, connection, written, now
}

func TestROIRaidVosikRoomQueryFreezesActualWholeWriteAndColdPlayer(t *testing.T) {
	activity, source, connection, written, now := roiRaidVosikRoomFixture(t)
	delete(source.selectedCore.MissionAuthority, source.selectedCore.primaryPlayerSensorKey())
	connection.fail = true
	if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("query bypassed actual native transport", err)
	}
	failed := <-written
	sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
	probe := sampler.Current
	if probe == nil || probe.Challenge != 1 || activity.publishedROIRaidPlayerProbe(source, probe.Binding, activity.game.Snapshot().State) {
		t.Fatal("failed cold query became a published personal binding")
	}
	connection.fail = false
	if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now.Add(10*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("retry retargeted or replaced the immutable query")
	}
	if !activity.publishedROIRaidPlayerProbe(source, probe.Binding, activity.game.Snapshot().State) {
		t.Fatal("whole native query write did not qualify cold F12")
	}
	vosik := activity.game.Snapshot().State["vosik"].(map[string]any)
	if vosik["nativeRoomQueryDeadline"] != float64(now.Add(roiRaidVosikRoomFreshness).UnixMilli()) {
		t.Fatal("whole-written query did not retain its bounded ordinary wakeup", vosik)
	}
	for room := range 4 {
		record := resumeAllocationRecord(t, failed, StorySensorKey{roiRaidVosikRegistry, 28, 149 + room})
		reader := newBubbleReader(record.Data)
		reader.bit()
		if !reader.bit() || readSensorReference(reader) != (SensorReference{roiRaidVosikRegistry, 33, 147}) ||
			reader.u(32) != 0x80000001 || reader.bit() || reader.err != nil || reader.Position != record.Bits {
			t.Fatal("actual room authority lost singleton filter, echo or framing", room, reader.err)
		}
	}
}

func TestROIRaidVosikRoomPostDeliveryDoesNotReenterRuntimeDrain(t *testing.T) {
	activity, _ := roiRaidInputFixture(t, "nest-boss")
	done := make(chan error, 1)
	go func() {
		done <- activity.game.Drain(t.Context(), func(game.Command) error {
			activity.projectingCommands = true
			defer func() { activity.projectingCommands = false }()
			return activity.roiRaidVosikRoomPostDelivery(t.Context())
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("nested room callback reacquired the mission runtime mutex")
	}
}

func roiRaidVosikRoomReports(probe *roiRaidVosikRoomProbe, source *Session, inside int) StorySenseUpdate {
	var update StorySenseUpdate
	for room := range 4 {
		positive := uint64(0)
		if room == inside {
			positive = 1
		}
		record := StorySenseRecord{Sensor: StorySensorKey{roiRaidVosikRegistry, 28, 149 + room},
			Sequence: 7, LoadEpoch: source.selectedCore.Load.Epoch,
			NativeFields: map[int]uint64{0: positive, 1: positive, 2: 0x80000000 + positive, 3: uint64(uint32(probe.Challenge) ^ 0x80000000)}}
		source.selectedCore.Senses[record.Sensor] = record
		update.Records = append(update.Records, record)
	}
	return update
}

func TestROIRaidVosikRoomSampleRequiresCurrentFullSingletonChallenge(t *testing.T) {
	for _, mutation := range []string{"qualified", "stale-echo", "missing-room", "aggregate-count", "wrong-filter", "stale-epoch", "forged-same-sequence", "target-death", "target-reentry", "expired", "overlap"} {
		t.Run(mutation, func(t *testing.T) {
			activity, source, connection, written, now := roiRaidVosikRoomFixture(t)
			connection.fail = false
			if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now); err != nil {
				t.Fatal(err)
			}
			<-written
			sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
			probe := sampler.Current
			update := roiRaidVosikRoomReports(probe, source, 0)
			at := now.Add(20 * time.Millisecond)
			switch mutation {
			case "stale-echo":
				update.Records[0].NativeFields[3]++
			case "missing-room":
				update.Records = update.Records[:3]
			case "aggregate-count":
				update.Records[0].NativeFields[2] = 0x80000002
			case "wrong-filter":
				source.selectedCore.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 33, 147}] = ObjectFilterState{Predicates: []ObjectFilterPredicate{PlayerFilterPredicate{}}}
			case "stale-epoch":
				update.Records[0].LoadEpoch++
			case "forged-same-sequence":
				record := source.selectedCore.Senses[update.Records[0].Sensor]
				record.NativeFields = map[int]uint64{0: 0, 1: 0, 2: 0x80000000, 3: 0x80000001}
				source.selectedCore.Senses[record.Sensor] = record
			case "target-death":
				activity.checkpointLife.dead = true
			case "target-reentry":
				source.resourceJoinGeneration++
			case "expired":
				at = now.Add(roiRaidVosikRoomFreshness + time.Millisecond)
			case "overlap":
				update.Records[1].NativeFields[0], update.Records[1].NativeFields[1], update.Records[1].NativeFields[2] = 1, 1, 0x80000001
			}
			if err := activity.roiRaidVosikRoomInputAt(t.Context(), source, update, activity.game.Snapshot().State, at); err != nil {
				t.Fatal(err)
			}
			players := activity.game.Snapshot().State["players"].(map[string]any)
			person := players["id:"+probe.Binding.Player].(map[string]any)
			if mutation == "qualified" {
				if person["safeRoom"] != float64(0) || sampler.Current != nil {
					t.Fatal("qualified full personal query did not retain room0", person)
				}
			} else if person["safeRoom"] != nil {
				t.Fatal("unqualified query selected a safe room", person)
			}
		})
	}
}

func TestROIRaidVosikRoomQueryRequiresOneGlobalAndMapSimulator(t *testing.T) {
	host, primary, _, other := roiRaidTwoAdmittedPlayersInPhase(t, "nest-boss")
	if !roiRaidVosikRoomSimulator(primary) || roiRaidVosikRoomSimulator(other) {
		t.Fatal("unowned cold room did not retain its unique host simulator")
	}
	binary.BigEndian.PutUint64(primary.selectedCore.Join.Identity.HardwareID[:], 1)
	binary.BigEndian.PutUint64(other.selectedCore.Join.Identity.HardwareID[:], 2)
	owners := new([65]bubbleSensorOwner)
	owners[64] = bubbleSensorOwner{owner: 1, enabled: true, generation: 1}
	owners[24] = bubbleSensorOwner{owner: 2, enabled: true, generation: 1}
	host.group.rooms["primary"].sensorOwnership = owners
	if roiRaidVosikRoomSimulator(primary) || roiRaidVosikRoomSimulator(other) {
		t.Fatal("split global/filter and map/volume owners became a personal simulator")
	}
	owners[24].owner = 1
	if !roiRaidVosikRoomSimulator(primary) || roiRaidVosikRoomSimulator(other) {
		t.Fatal("common simulator did not own both source domains")
	}
}

func TestROIRaidVosikRoomRetiresColdQueryWithoutInventingPlayerReceipt(t *testing.T) {
	for _, written := range []bool{false, true} {
		activity, source, connection, output, now := roiRaidVosikRoomFixture(t)
		key := source.selectedCore.primaryPlayerSensorKey()
		delete(source.selectedCore.MissionAuthority, key)
		connection.fail = !written
		err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now)
		if written && err != nil || !written && !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("unexpected optional query delivery", written, err)
		}
		<-output
		sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
		activity.retireROIRaidVosikRoomProbe(sampler)
		_, retained := source.selectedCore.MissionAuthority[key]
		if retained != written || sampler.Current != nil {
			t.Fatal("cold optional query retirement changed actual F12 write provenance", written, retained)
		}
	}
}

func TestROIRaidVosikRoomQuerySkipsUnadmittedRetainedPlayer(t *testing.T) {
	activity, source, connection, output, now := roiRaidVosikRoomFixture(t)
	// A policy row alone is not the current authenticated source F12 roster.
	if err := activity.game.Dispatch(t.Context(), game.Event{ID: "unadmitted-policy-row", Type: "roi.player.present", Data: map[string]any{
		"epoch": 1, "source": "offline-retained-player", "generation": 1, "sequence": 1,
		"atUnixMilli": now.UnixMilli(), "player": "0000000000000001", "playerLife": 1,
	}}); err != nil {
		t.Fatal(err)
	}
	connection.fail = false
	if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-output
	probe := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions).Current
	if probe == nil || probe.Binding.Character != source.selectedCore.Join.Identity.CharacterKey {
		t.Fatal("an unadmitted policy row stalled or retargeted the actual personal query")
	}
}

func TestROIRaidVosikRoomPartialOutsideRevokesPriorProtection(t *testing.T) {
	activity, source, connection, output, now := roiRaidVosikRoomFixture(t)
	connection.fail = false
	if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	<-output
	sampler := getActivityExtension[roiRaidVosikRoomSampler](&activity.extensions)
	first := sampler.Current
	if err := activity.roiRaidVosikRoomInputAt(t.Context(), source, roiRaidVosikRoomReports(first, source, 0),
		activity.game.Snapshot().State, now.Add(20*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := activity.roiRaidVosikRoomPostDeliveryAt(t.Context(), now.Add(121*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	<-output
	second := sampler.Current
	update := roiRaidVosikRoomReports(second, source, -1)
	update.Records = update.Records[:1]
	update.Records[0].Sequence++
	source.selectedCore.Senses[update.Records[0].Sensor] = update.Records[0]
	if err := activity.roiRaidVosikRoomInputAt(t.Context(), source, update, activity.game.Snapshot().State,
		now.Add(141*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	person := activity.game.Snapshot().State["players"].(map[string]any)["id:"+first.Binding.Player].(map[string]any)
	if person["safeRoom"] != nil || second.Received != 1 {
		t.Fatal("one current outside result waited for unrelated rooms before revoking safety", person)
	}
}
