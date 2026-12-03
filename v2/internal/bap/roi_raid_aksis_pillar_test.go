package bap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type roiRaidPillarFixtureStore struct {
	state []byte
	seen  map[string]bool
}

func (store *roiRaidPillarFixtureStore) LoadGameState(context.Context, string) ([]byte, error) {
	return slices.Clone(store.state), nil
}

func (store *roiRaidPillarFixtureStore) CommitGameState(_ context.Context, _ string, revision uint64, state, _ []byte, ids ...string) error {
	var prior game.Snapshot
	if err := json.Unmarshal(store.state, &prior); err != nil {
		return err
	}
	if prior.Revision != revision {
		return fmt.Errorf("pillar fixture revision mismatch")
	}
	store.state = slices.Clone(state)
	for _, id := range ids {
		store.seen[id] = true
	}
	return nil
}

func (store *roiRaidPillarFixtureStore) GameEventSeen(_ context.Context, _ string, id string, _ uint64) (bool, error) {
	return store.seen[id], nil
}

func roiRaidAksisPillarFixture(t *testing.T, size int) ([]*activityInstance, []*Session) {
	t.Helper()
	members, sessions := roiRaidAksisEmpowermentPartyFixture(t, size)
	snapshot := members[0].game.Snapshot()
	// Earlier cannon, empowerment and three stuns are explicit policy fixture
	// prerequisites. Only the actual query publication/receipt is tested here.
	aksis := snapshot.State["aksis"].(map[string]any)
	aksis["stage"], aksis["stun"] = "density", 3
	aksis["densityDeadline"] = time.Now().Add(10 * time.Second).UnixMilli()
	snapshot.Pending = nil
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	store := &roiRaidPillarFixtureStore{state: data, seen: make(map[string]bool)}
	runtime, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.ROIRaidDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	for index, member := range members {
		member.game = runtime
		sessions[index].conn.(*storyPartialWriteConn).fail = false
	}
	t.Cleanup(func() {
		for _, member := range members {
			member.mu.Lock()
			member.cancelMissionDeadline()
			member.mu.Unlock()
		}
	})
	return members, sessions
}

func roiRaidAksisPillarRecord(t *testing.T, activity *activityInstance, source *Session, count int32, sequence uint32) StorySenseRecord {
	t.Helper()
	probe := activity.roiRaidAksisPillarSampler(false).Current
	if probe == nil {
		t.Fatal("pillar fixture lacks its actual query")
	}
	anyMatched, allMatched := uint64(0), uint64(0)
	if count == 1 {
		anyMatched, allMatched = 1, 1
	}
	record := StorySenseRecord{Sensor: StorySensorKey{roiRaidAksisRegistry, 28, 196},
		Sequence: sequence, LoadEpoch: source.selectedCore.Load.Epoch,
		NativeFields: map[int]uint64{0: anyMatched, 1: allMatched,
			2: uint64(uint32(count) ^ 0x80000000), 3: uint64(uint32(probe.Challenge) ^ 0x80000000)}}
	source.selectedCore.Senses[record.Sensor] = record
	return record
}

func TestROIRaidAksisPillarColdWholeWriteThenPersonalObservation(t *testing.T) {
	members, sessions := roiRaidAksisPillarFixture(t, 3)
	activity, source := members[0], sessions[0]
	delete(source.selectedCore.MissionAuthority, source.selectedCore.primaryPlayerSensorKey())
	connection := source.conn.(*storyPartialWriteConn)
	connection.fail = true
	if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("personal query bypassed its failed native writer", err)
	}
	sampler := activity.roiRaidAksisPillarSampler(false)
	probe := sampler.Current
	if probe == nil || probe.Challenge != 1 || !probe.Binding.NeedsWrite || activity.storyApplied[probe.Binding.PublicationID] {
		t.Fatal("failed query did not retain its exact cold binding")
	}
	record := roiRaidAksisPillarRecord(t, activity, source, 1, 10)
	if err := activity.roiRaidAksisPillarInput(t.Context(), source, StorySenseUpdate{Records: []StorySenseRecord{record}}, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	if sampler.Current == nil {
		t.Fatal("an unwritten query granted personal protection")
	}
	connection.fail = false
	if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
		t.Fatal("frozen whole-write retry failed", err)
	}
	if sampler.Current != probe || !activity.storyApplied[probe.Binding.PublicationID] ||
		!activity.publishedROIRaidPlayerProbe(source, probe.Binding, activity.game.Snapshot().State) {
		t.Fatal("retry retargeted the prepared player or missed its cold F12 receipt")
	}
	if err := activity.roiRaidAksisPillarInput(t.Context(), source, StorySenseUpdate{Records: []StorySenseRecord{record}}, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	if sampler.Current == nil {
		t.Fatal("an early partial-write reply became a post-publication observation")
	}
	record = roiRaidAksisPillarRecord(t, activity, source, 1, 11)
	if err := activity.roiRaidAksisPillarInput(t.Context(), source, StorySenseUpdate{Records: []StorySenseRecord{record}}, activity.game.Snapshot().State); err != nil {
		t.Fatal(err)
	}
	state := activity.game.Snapshot().State
	person := state["players"].(map[string]any)["id:"+probe.Binding.Player].(map[string]any)
	if sampler.Current != nil || person["safePillar"] != float64(probe.Pillar) {
		t.Fatal("committed singleton occupancy did not reach its exact living target", person)
	}
}

func TestROIRaidAksisPillarRejectsStaleForeignAndUncommittedSamples(t *testing.T) {
	for _, name := range []string{"wrong-echo", "uncommitted", "expired-query", "new-epoch", "dead-target", "foreign-source", "aggregate"} {
		t.Run(name, func(t *testing.T) {
			members, sessions := roiRaidAksisPillarFixture(t, 3)
			activity, source := members[0], sessions[0]
			if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
				t.Fatal(err)
			}
			probe := activity.roiRaidAksisPillarSampler(false).Current
			record := roiRaidAksisPillarRecord(t, activity, source, 1, 10)
			state := activity.game.Snapshot().State
			switch name {
			case "wrong-echo":
				record.NativeFields[3]++
			case "uncommitted":
				delete(source.selectedCore.Senses, record.Sensor)
			case "expired-query":
				probe.CreatedAt = time.Now().Add(-2 * time.Second)
			case "new-epoch":
				state["sceneEpoch"] = float64(2)
			case "dead-target":
				activity.checkpointLife.dead = true
			case "foreign-source":
				activity, source = members[1], sessions[1]
			case "aggregate":
				record.NativeFields[2] = 0x80000002
			}
			if err := activity.roiRaidAksisPillarInput(t.Context(), source, StorySenseUpdate{Records: []StorySenseRecord{record}}, state); err != nil {
				t.Fatal(err)
			}
			person := activity.game.Snapshot().State["players"].(map[string]any)["id:"+probe.Binding.Player].(map[string]any)
			if person["safePillar"] != nil || activity.roiRaidAksisPillarSampler(false).Current == nil {
				t.Fatal("invalid sample assigned or consumed personal safety", person)
			}
		})
	}
}

func TestROIRaidAksisPillarSixPeopleShareOneSimulatorAndKeepPositiveCandidate(t *testing.T) {
	members, sessions := roiRaidAksisPillarFixture(t, 6)
	activity, source := members[0], sessions[0]
	seen := make(map[string]bool)
	for query := range 7 {
		if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
			t.Fatal(err)
		}
		sampler := activity.roiRaidAksisPillarSampler(false)
		probe := sampler.Current
		if probe == nil || probe.Freshness != 1750*time.Millisecond || sampler.Source != activity {
			t.Fatal("six-player query was not scoped to its common simulator and frozen bound")
		}
		if query == 6 {
			if !seen[probe.Binding.Player] || probe.Pillar != 0 {
				t.Fatal("positive player lost its current candidate on the next roster cycle")
			}
			break
		}
		if seen[probe.Binding.Player] {
			t.Fatal("serialized source starved an admitted player")
		}
		seen[probe.Binding.Player] = true
		record := roiRaidAksisPillarRecord(t, activity, source, 1, uint32(10+query))
		if err := activity.roiRaidAksisPillarInput(t.Context(), source, StorySenseUpdate{Records: []StorySenseRecord{record}}, activity.game.Snapshot().State); err != nil {
			t.Fatal(err)
		}
	}
	for _, member := range members {
		if member.roiRaidAksisPillarSampler(false) != activity.roiRaidAksisPillarSampler(false) {
			t.Fatal("participants allocated competing native monitor challenges")
		}
	}
}

func TestROIRaidAksisPillarLeaseDoesNotRetargetGameplayHolder(t *testing.T) {
	members, sessions := roiRaidAksisPillarFixture(t, 3)
	activity, source := members[0], sessions[0]
	source.selectedCore.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 24, 54}] =
		HolderSensorState{Filter: SensorReference{roiRaidAksisRegistry, 33, 163}}
	if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); err == nil {
		t.Fatal("read query changed a filter consumed by a gameplay holder")
	}
	if source.conn.(*storyPartialWriteConn).writes != 0 {
		t.Fatal("holder lease check ran after a native write")
	}
}

func TestROIRaidAksisPillarRetirementPreservesActualColdWriteProvenance(t *testing.T) {
	for _, mode := range []string{"unwritten", "written", "later-authority"} {
		t.Run(mode, func(t *testing.T) {
			members, sessions := roiRaidAksisPillarFixture(t, 3)
			activity, source := members[0], sessions[0]
			key := source.selectedCore.primaryPlayerSensorKey()
			delete(source.selectedCore.MissionAuthority, key)
			source.conn.(*storyPartialWriteConn).fail = mode != "written"
			err := activity.roiRaidAksisPillarPostDelivery(t.Context())
			if mode == "written" && err != nil || mode != "written" && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal("unexpected query write result", err)
			}
			later := missionPlayerState{initialPlayerSensorState(source.selectedCore.Join.Identity.CharacterKey)}
			later.ObjectTokens = []uint32{0x12345678}
			if mode == "later-authority" {
				source.selectedCore.MissionAuthority[key] = later
			}
			sampler := activity.roiRaidAksisPillarSampler(false)
			id := sampler.Current.Binding.PublicationID
			activity.retireROIRaidAksisPillarProbe(sampler)
			retained, known := source.selectedCore.MissionAuthority[key]
			if known != (mode != "unwritten") || sampler.Current != nil || activity.storyPending[id] != nil {
				t.Fatal("query retirement invented or erased a native F12 receipt", mode, known)
			}
			if mode == "later-authority" && !reflect.DeepEqual(retained, later) {
				t.Fatal("query retirement replaced later player authority")
			}
		})
	}
}

func TestROIRaidAksisPillarOneSimulatorHandoffKeepsSeparateLeases(t *testing.T) {
	members, sessions := roiRaidAksisPillarFixture(t, 3)
	owners := new([65]bubbleSensorOwner)
	owners[64] = bubbleSensorOwner{owner: 1, enabled: true, generation: 1}
	owners[9] = bubbleSensorOwner{owner: 2, enabled: true, generation: 1}
	members[0].group.rooms["primary"].sensorOwnership = owners
	for _, member := range members {
		if err := member.roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
			t.Fatal(err)
		}
		if member.roiRaidAksisPillarSampler(false) != nil {
			t.Fatal("split global/map owners published a personal query")
		}
	}
	owners[9].owner = 1
	if err := members[0].roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
		t.Fatal(err)
	}
	sampler := members[0].roiRaidAksisPillarSampler(false)
	first := sampler.Current
	filterKey := StorySensorKey{roiRaidAksisRegistry, 33, 163}
	secondBaseline := ObjectFilterState{Predicates: []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: SensorReference{roiRaidCommonRegistry, 12, 5}},
	}}
	sessions[1].selectedCore.MissionAuthority[filterKey] = secondBaseline
	owners[64].owner, owners[9].owner = 2, 2
	if err := members[1].roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
		t.Fatal(err)
	}
	second := sampler.Current
	if second == nil || second == first || second.Challenge != first.Challenge+1 || sampler.Source != members[1] {
		t.Fatal("ownership handoff reset or reused a native challenge")
	}
	firstLease := getActivityExtension[roiRaidAksisPillarLease](&members[0].extensions)
	secondLease := getActivityExtension[roiRaidAksisPillarLease](&members[1].extensions)
	if firstLease == secondLease || !reflect.DeepEqual(secondLease.OriginalFilter, secondBaseline) {
		t.Fatal("successor inherited the former simulator's restoration state")
	}
	if err := members[1].releaseROIRaidAksisPillarLease(t.Context(), sampler, second.Guard.Definitions); err != nil {
		t.Fatal(err)
	}
	if secondLease.Active || !reflect.DeepEqual(sessions[1].selectedCore.MissionAuthority[filterKey], secondBaseline) {
		t.Fatal("successor did not restore its own prior filter")
	}
}

func TestROIRaidAksisPillarLeaseRetriesFrozenRestoreAndPreservesReplacement(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		members, sessions := roiRaidAksisPillarFixture(t, 3)
		activity, source := members[0], sessions[0]
		filterKey := StorySensorKey{roiRaidAksisRegistry, 33, 163}
		monitorKey := StorySensorKey{roiRaidAksisRegistry, 28, 196}
		original := ObjectFilterState{Predicates: []ObjectFilterPredicate{
			PlayerSensorReferenceFilterPredicate{Player: SensorReference{roiRaidCommonRegistry, 12, 6}},
		}}
		source.selectedCore.MissionAuthority[filterKey] = original
		monitor := PlayerMonitorState{Filter: SensorReference{roiRaidAksisRegistry, 33, 200}, Unknown08: 42}
		source.selectedCore.MissionAuthority[monitorKey] = monitor
		if err := activity.roiRaidAksisPillarPostDelivery(t.Context()); err != nil {
			t.Fatal(err)
		}
		sampler := activity.roiRaidAksisPillarSampler(false)
		definitions := sampler.Current.Guard.Definitions
		activity.retireROIRaidAksisPillarProbe(sampler)
		lease := getActivityExtension[roiRaidAksisPillarLease](&activity.extensions)
		connection := source.conn.(*storyPartialWriteConn)
		if replacement {
			later := ObjectFilterState{}
			source.selectedCore.MissionAuthority[filterKey] = later
			before := connection.writes
			if err := activity.releaseROIRaidAksisPillarLease(t.Context(), sampler, definitions); err != nil {
				t.Fatal(err)
			}
			if lease.Active || connection.writes != before || !reflect.DeepEqual(source.selectedCore.MissionAuthority[filterKey], later) {
				t.Fatal("query cleanup overwrote a later gameplay publication")
			}
			continue
		}
		connection.fail = true
		if err := activity.releaseROIRaidAksisPillarLease(t.Context(), sampler, definitions); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("restoration bypassed failed native write", err)
		}
		id := lease.RestoreID
		if id == "" || !lease.Active || activity.storyPending[id] == nil {
			t.Fatal("failed restoration discarded its immutable plan")
		}
		connection.fail = false
		if err := activity.releaseROIRaidAksisPillarLease(t.Context(), sampler, definitions); err != nil {
			t.Fatal(err)
		}
		if lease.Active || lease.RestoreID != "" || !activity.storyApplied[id] ||
			!reflect.DeepEqual(source.selectedCore.MissionAuthority[filterKey], original) ||
			!reflect.DeepEqual(source.selectedCore.MissionAuthority[monitorKey], monitor) {
			t.Fatal("whole-write restoration lost the original source authority")
		}
	}
}

func TestROIRaidAksisRegisteredEmpowermentWholeWriteAvoidsNestedSnapshot(t *testing.T) {
	previous, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = roiRaidCandidateDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = previous
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	members, sessions := roiRaidAksisEmpowermentPartyFixture(t, 3)
	for _, source := range sessions {
		source.conn.(*storyPartialWriteConn).fail = false
	}
	done := make(chan error, 1)
	go func() { done <- members[0].drain(t.Context()) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("registered whole-write completion reentered the locked runtime")
	}
	if current := members[0].game.Snapshot().State["aksis"].(map[string]any)["empowermentRevision"]; current != float64(1) {
		t.Fatal("avoiding nested Snapshot lost the outer whole-party commit", current)
	}
}

func TestROIRaidAksisRegisteredDensityDrainArmsActualPillarQuery(t *testing.T) {
	previous, existed := activityDefinitions[roiRaidNormalSelection]
	activityDefinitions[roiRaidNormalSelection] = roiRaidCandidateDefinition()
	t.Cleanup(func() {
		if existed {
			activityDefinitions[roiRaidNormalSelection] = previous
		} else {
			delete(activityDefinitions, roiRaidNormalSelection)
		}
	})
	members, _ := roiRaidAksisPillarFixture(t, 3)
	snapshot := members[0].game.Snapshot()
	// The earned density command is an explicit prerequisite scaffold here.
	// Its actual native serving drain and optional query must both finish.
	snapshot.Pending = []game.Command{{ID: "fixture-density", Type: "encounter.activate", Objective: "aksis-density"}}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	store := &roiRaidPillarFixtureStore{state: data, seen: make(map[string]bool)}
	runtime, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.ROIRaidDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range members {
		member.game = runtime
	}
	done := make(chan error, 1)
	go func() { done <- members[0].drain(t.Context()) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("native density publication reentered the locked runtime")
	}
	sampler := members[0].roiRaidAksisPillarSampler(false)
	if sampler == nil || sampler.Current == nil || !sampler.Current.Armed ||
		!members[0].storyApplied[sampler.Current.Binding.PublicationID] {
		t.Fatal("production outer drain did not arm its actual native query")
	}
	for _, raw := range runtime.Snapshot().State["players"].(map[string]any) {
		if raw.(map[string]any)["safePillar"] != nil {
			t.Fatal("query publication manufactured an occupancy sample")
		}
	}
}

func TestROIRaidAksisPillarFilterUsesIndependentNativeVolumeWire(t *testing.T) {
	var source struct {
		Contains bool                           `json:"broad_monitor_contains_complete_pillars"`
		Schemas  map[string]roiRaidNativeSchema `json:"native_schemas"`
		Lease    struct {
			Configs int `json:"covered_controller_configs"`
		} `json:"query_filter_lease"`
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-pillar-source-v2.json.gz", &source)
	if !source.Contains || source.Lease.Configs != 202 {
		t.Fatal("source query volume no longer contains the complete pillars")
	}
	fields := source.Schemas["8080046e"].Fields
	probe := &roiRaidAksisPillarProbe{Pillar: 2, Challenge: 17,
		Binding: roiRaidPlayerProbeBinding{Reference: SensorReference{roiRaidCommonRegistry, 12, 4}}}
	probe.Filter = ObjectFilterState{Predicates: []ObjectFilterPredicate{
		PlayerSensorReferenceFilterPredicate{Player: probe.Binding.Reference},
		VolumeFilterPredicate{Operation: ObjectFilterExclude, Inside: false,
			Volume: SensorReference{roiRaidAksisRegistry, 58, roiRaidAksisPillarVolumes[2]}},
	}}
	var writer SchemaBitWriter
	if err := probe.Filter.Predicates[1].writeFilter(&writer); err != nil {
		t.Fatal(err)
	}
	reader := newBubbleReader(writer.Bytes())
	if reader.u(32) != 0x8080046e || len(fields) != 3 ||
		int(reader.u(fields[0].Width))-int(fields[0].Parameter) != int(ObjectFilterExclude) || reader.bit() ||
		readSensorReference(reader) != (SensorReference{roiRaidAksisRegistry, 58, 229}) || reader.Position != writer.BitLen() {
		t.Fatal("native descriptor did not recover the intended exclude-outside predicate", fields, reader.err)
	}
	commands := roiRaidAksisPillarProbeCommands(probe, nil)
	if len(commands) != 2 || !reflect.DeepEqual(commands[0].State, probe.Filter) || commands[1].State.(PlayerMonitorState).Unknown08 != 17 {
		t.Fatal("native query changed its immutable filter or echoed challenge")
	}
}
