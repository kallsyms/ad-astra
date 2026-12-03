package bap

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func sameSiteFoundryRearmFixture(foundry map[string]any, generation int32) game.Command {
	const deadline = 1_796_231_136_728
	foundry["beaconOffers"] = map[string]any{
		"17": map[string]any{"epoch": float64(1), "rev": float64(1)},
		"5": map[string]any{
			"epoch": float64(1), "rev": float64(2), "origin": float64(5), "deadline": float64(deadline),
			"originGeneration": float64(generation), "originSequence": float64(9),
		},
	}
	foundry["nativeBeacons"] = map[string]any{"9248431d:4:5": map[string]any{
		"epoch": float64(1), "generation": float64(generation), "retiredSequence": float64(9),
		"hadBoundLive": true, "hasLiveEntity": false,
	}}
	return game.Command{ID: "same-site", Type: "encounter.activate", Objective: "foundry-beacon-next-0-2", DeadlineUnixMilli: deadline}
}

func TestROIRaidFoundryRechargeRequiresExactRetiredLifetime(t *testing.T) {
	state, foundry := spatialFoundryBeaconFixture()
	command := sameSiteFoundryRearmFixture(foundry, 7)
	updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state)
	if !handled || err != nil || len(updates) != 1 {
		t.Fatalf("recharge returned %v, handled %t, error %v", updates, handled, err)
	}
	update := updates[0]
	expected := ObjectInitialState{Enabled: true, Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
	expected, err = expected.withDeviceChannelTargets([]DeviceChannelTarget{
		{Channel: objectDeviceMotionChannel, Target: 0, Immediate: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if update.Role != 1 || update.Registry != roiRaidFoundryRegistry || update.Name != "station_zero_beacon[2]" ||
		update.Family != 4 || !update.Restart || !reflect.DeepEqual(update.State, expected) {
		t.Fatalf("wrong same-site allocation %+v", update)
	}
	for _, control := range []struct {
		name  string
		offer bool
		field string
		value any
	}{
		{name: "foreign generation", offer: true, field: "originGeneration", value: float64(6)},
		{name: "foreign retirement", offer: true, field: "originSequence", value: float64(8)},
		{name: "missing bound lifetime", field: "hadBoundLive", value: nil},
		{name: "still live", field: "hasLiveEntity", value: true},
		{name: "missing explicit liveness", field: "hasLiveEntity", value: nil},
		{name: "foreign attempt", field: "epoch", value: float64(2)},
	} {
		t.Run(control.name, func(t *testing.T) {
			state, foundry := spatialFoundryBeaconFixture()
			command := sameSiteFoundryRearmFixture(foundry, 7)
			lifetime := foundry["nativeBeacons"].(map[string]any)["9248431d:4:5"].(map[string]any)
			if control.offer {
				lifetime = foundry["beaconOffers"].(map[string]any)["5"].(map[string]any)
			}
			lifetime[control.field] = control.value
			if updates, handled, err := roiRaidFoundryBeaconRearmCommands(command, state); !handled || err == nil || len(updates) != 0 {
				t.Fatalf("unqualified lifetime returned %v, handled %t, error %v", updates, handled, err)
			}
		})
	}
}

func TestROIRaidFoundryRechargeRetryAdvancesOnlyTheOriginalAllocation(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	core := session.selectedCore
	core.Catalog, core.Selection = roiRaidCatalog, roiRaidNormalSelection
	core.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state, foundry := spatialFoundryBeaconFixture()
	opening := game.Command{ID: "same-site-opening", Type: "encounter.activate", Objective: "foundry-opening"}
	if err := activity.projectROIRaid(t.Context(), opening, state); err != nil {
		t.Fatal(err)
	}
	<-written
	published := func(index int) ObjectInitialState {
		key := StorySensorKey{roiRaidFoundryRegistry, 4, index}
		return activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
	}
	before := make(map[int]ObjectInitialState)
	for index := roiRaidFoundryFirstBeacon; index <= roiRaidFoundryLastBeacon; index++ {
		before[index] = published(index)
	}
	original := before[5]
	command := sameSiteFoundryRearmFixture(foundry, original.Generation)

	connection.fail = true
	if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("expected writer failure", err)
	}
	firstWrite := <-written
	if !reflect.DeepEqual(published(5), original) {
		t.Fatal("failed write advanced published authority")
	}
	connection.fail = false
	delete(foundry, "beaconOffers") // A frozen retry owns the original command and bytes.
	delete(foundry, "nativeBeacons")
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil {
		t.Fatal(err)
	}
	if next := <-written; !reflect.DeepEqual(firstWrite, next) {
		t.Fatal("whole-write retry changed the original native publication")
	}
	for index, expected := range before {
		if index == 5 {
			expected.Generation++
		}
		if actual := published(index); !reflect.DeepEqual(actual, expected) {
			t.Fatalf("beacon %d changed to %+v, want %+v", index, actual, expected)
		}
	}
	if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
		t.Fatal("duplicate recharge returned a second allocation", err)
	}
}

func TestROIRaidFoundryRechargeUsesNativeGenerationSequence(t *testing.T) {
	const generation = 8
	key := StorySensorKey{roiRaidFoundryRegistry, 4, 5}
	demand, err := roiRaidFoundryBeaconState(true)
	if err != nil {
		t.Fatal(err)
	}
	demand.Generation = generation
	old := StorySenseRecord{Sensor: key, State: generation - 1, Sequence: 9}
	core := &selectedAccountCore{
		Catalog: roiRaidCatalog, Selection: roiRaidNormalSelection,
		MissionAuthority: map[StorySensorKey]missionSensorState{key: demand},
		Senses:           map[StorySensorKey]StorySenseRecord{key: old},
	}
	stale := StorySenseRecord{Sensor: key, State: generation - 1, Sequence: 10}
	if core.admitSenseSequence(stale) {
		t.Fatal("replayed older allocation poisoned the new sequence domain")
	}
	fresh := StorySenseRecord{Sensor: key, State: generation, Sequence: 1}
	if !core.admitSenseSequence(fresh) {
		t.Fatal("first real sequence of a new allocation was rejected")
	}
	core.Senses[key] = fresh
	next := StorySenseRecord{Sensor: key, State: generation, Sequence: 2}
	if core.admitSenseSequence(fresh) || !core.admitSenseSequence(next) || core.admitSenseSequence(stale) {
		t.Fatal("new allocation did not maintain its independent sequence highwater")
	}
	core.Selection = DirectorSelection{}
	core.Senses[key] = old
	if core.admitSenseSequence(fresh) || !core.admitSenseSequence(stale) {
		t.Fatal("ordinary object sense behavior changed outside normal Foundry")
	}
}

func TestROIRaidFoundryColdRecoveryRetainsTheExactGuardThroughWriter(t *testing.T) {
	for _, mode := range []string{"same-receiver", "rapid-ack", "replacement-receiver", "replacement-connection", "wipe", "late-positive", "wrong-generation"} {
		t.Run(mode, func(t *testing.T) {
			activity, session, connection, written := roiRaidStationWriterFixture(t)
			session.id = "original-test-connection"
			core := session.selectedCore
			key := StorySensorKey{roiRaidFoundryRegistry, 4, 17}
			demand, err := roiRaidFoundryBeaconState(true)
			if err != nil {
				t.Fatal(err)
			}
			demand.Generation = 4
			core.MissionAuthority[key] = demand
			core.Senses[key] = StorySenseRecord{Sensor: key, State: 4, Sequence: 7, LoadEpoch: core.Load.Epoch}
			publisher := map[string]any{"admission": fmt.Sprintf("%x", core.combatAdmissionIdentity),
				"join": fmt.Sprintf("%016x", session.resourceJoinGeneration), "receiver": session.id,
				"loadEpoch": float64(core.Load.Epoch)}
			state, foundry := spatialFoundryBeaconFixture()
			const deadline = 1_796_234_000_000
			foundry["beaconOffers"] = map[string]any{"17": map[string]any{
				"epoch": float64(1), "origin": float64(17), "originGeneration": float64(3), "originSequence": float64(6),
				"originPublisher": publisher, "recovery": map[string]any{
					"deadline": float64(deadline), "generation": float64(4), "sequence": float64(7),
					"admission": publisher["admission"], "join": publisher["join"],
					"receiver": publisher["receiver"], "loadEpoch": publisher["loadEpoch"],
				},
			}}
			command := game.Command{ID: "once-cold", Type: "encounter.activate", Objective: "foundry-beacon-next-1-4",
				DeadlineUnixMilli: deadline}
			id := command.Type + "/" + command.Objective + "/" + command.ID
			published := func() ObjectInitialState {
				authority, _ := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState)
				return authority
			}
			if mode == "wrong-generation" {
				record := core.Senses[key]
				record.State = 3
				core.Senses[key] = record
				if err := activity.projectROIRaid(t.Context(), command, state); err != nil ||
					len(written) != 0 || published().Generation != 4 || !activity.retiredMissionPublications[id] {
					t.Fatal("wrong generation produced a recovery allocation", err)
				}
				return
			}

			connection.fail = true
			if err := activity.projectROIRaid(t.Context(), command, state); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("expected controlled write failure", err)
			}
			first := <-written
			if published().Generation != 4 || activity.storyApplied[id] {
				t.Fatal("failed write advanced live authority")
			}
			connection.fail = false
			switch mode {
			case "rapid-ack":
				core.Senses[key] = StorySenseRecord{Sensor: key, State: 5, Sequence: 8,
					LoadEpoch: core.Load.Epoch, Enabled: true}
			case "replacement-receiver":
				replacement := *core
				replacement.MissionAuthority = map[StorySensorKey]missionSensorState{key: demand}
				session.selectedCore = &replacement
				session.resourceJoinGeneration++
			case "replacement-connection":
				session.id = "replacement-test-connection"
			case "wipe":
				state["interrupted"] = true
			case "late-positive":
				record := core.Senses[key]
				record.Sequence++
				record.Enabled = true
				core.Senses[key] = record
			}
			if err := activity.projectROIRaid(t.Context(), command, state); err != nil {
				t.Fatal(err)
			}
			if mode != "same-receiver" && mode != "rapid-ack" {
				if len(written) != 0 || activity.storyPending[id] != nil || activity.storyApplied[id] ||
					!activity.retiredMissionPublications[id] {
					t.Fatal("stale proof delivered or blocked the original recovery", mode)
				}
				return
			}
			second := <-written
			if !reflect.DeepEqual(first, second) || !activity.storyApplied[id] || published().Generation != 5 {
				t.Fatal("same-receiver retry failed to commit its one frozen generation")
			}
			if err := activity.projectROIRaid(t.Context(), command, state); err != nil || len(written) != 0 {
				t.Fatal("duplicate recover publication requested another native allocation", err)
			}
		})
	}
}

func TestROIRaidFoundryColdRecoveryWakesAtSettledAbsence(t *testing.T) {
	state, foundry := spatialFoundryBeaconFixture()
	state["started"] = true
	foundry["beaconOffers"] = map[string]any{"17": map[string]any{"recoveryDueAt": float64(15001)}}
	if deadline := roiRaidNextDeadline(state); deadline == nil || deadline.At != 15001 {
		t.Fatal("settled-absence deadline did not wake the raid policy", deadline)
	}
}
