package bap

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func roiRaidServitorMonitorPacket(key StorySensorKey, count, identifier int32, sequence uint32, epoch byte) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(uint64(epoch)<<1, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteUint(uint64(uint32(count)^0x80000000), 32)
	writer.WriteUint(uint64(uint32(identifier)^0x80000000), 32)
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestROIRaidAksisServitorCommandsJoinEveryInstalledDestination(t *testing.T) {
	var source struct {
		Destinations []struct {
			Index, Lane, Direction int
			Name                   string
			Filter                 struct {
				Index int
				Name  string
			}
		}
	}
	loadROIRaidAksisArtifact(t, "roi-raid-aksis-servitor-source.json.gz", &source)
	activity, session, _, _ := resumeAllocationFixture(t)
	session.selectedCore.Catalog = roiRaidCatalog
	population, err := roiRaidAksisPopulation("guard", 1, false, true)
	if err != nil {
		t.Fatal(err)
	}
	monitors, err := activity.roiRaidAksisServitorCommands(population, map[string]any{"phase": "guard", "sceneEpoch": float64(3)}, "test")
	if err != nil || len(source.Destinations) != 9 || len(monitors) != len(source.Destinations)*2 {
		t.Fatal("installed destination monitor cohort did not join the writer", err)
	}
	for index, wanted := range source.Destinations {
		filter, query := monitors[2*index], monitors[2*index+1]
		monitor, ok := query.State.(roiRaidAksisServitorMonitor)
		lane, direction, located := roiRaidAksisServitorLocation(wanted.Index)
		if !ok || !located || lane != wanted.Lane || direction != wanted.Direction || filter.Name != wanted.Filter.Name ||
			query.Name != wanted.Name || monitor.Filter != (SensorReference{roiRaidAksisRegistry, 33, int16(wanted.Filter.Index)}) {
			t.Fatalf("source destination %d does not match serving pair: %s / %s", wanted.Index, filter.Name, query.Name)
		}
	}
}

func TestROIRaidAksisServitorArrivalRequiresWrittenExactCurrentUnit(t *testing.T) {
	for _, trial := range []struct {
		name             string
		count, echoDelta int32
		change           string
		want             bool
	}{
		{name: "arrival", count: 1, want: true},
		{name: "empty", count: 0},
		{name: "aggregate", count: 2},
		{name: "stale-challenge", count: 1, echoDelta: 1},
		{name: "uncommitted-record", count: 1, change: "uncommitted"},
		{name: "unwritten-batch", count: 1, change: "unwritten"},
		{name: "previous-sequence", count: 1, change: "sequence"},
		{name: "replacement-join", count: 1, change: "join"},
		{name: "foreign-actor-filter", count: 1, change: "filter"},
		{name: "new-actor-generation", count: 1, change: "actor generation"},
		{name: "native-retired-actor", count: 1, change: "retired"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "guard")
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			connection := session.conn.(*storyPartialWriteConn)
			connection.fail = false
			core := session.selectedCore
			key := StorySensorKey{roiRaidAksisRegistry, 27, 178}
			if trial.change == "sequence" {
				core.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 30, LoadEpoch: core.Load.Epoch}
			}
			command := game.Command{ID: "guard-opening", Type: "encounter.activate", Objective: "aksis-containment"}
			if err := activity.projectROIRaid(t.Context(), command, activity.game.Snapshot().State); err != nil {
				t.Fatal(err)
			}
			monitor, available := core.MissionAuthority[key].(roiRaidAksisServitorMonitor)
			if !available || monitor.Actor != (StorySensorKey{roiRaidAksisRegistry, 2, 77}) || monitor.ActorGeneration != 1 ||
				monitor.Filter != (SensorReference{roiRaidAksisRegistry, 33, 181}) || !activity.storyApplied[monitor.DeliveryID] {
				t.Fatal("opening writer omitted the source-qualified Servitor singleton", monitor)
			}
			live := StorySenseRecord{Sensor: monitor.Actor, Sequence: 10,
				NativeFields: map[int]uint64{0: 1, 6: 0, 8: 14, 9: 0, 10: 0, 11: 0}}
			body := aKellRisingNativeActorBatch(t, live)
			writeMSBUintBits(body, 0, 10, uint64(core.Load.Epoch)<<1)
			request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
			commitActorInputForTest(t, core, request)
			if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
				t.Fatal(err)
			}
			actor := fmt.Sprintf("id:%08x:2:%d", monitor.Actor.Key, monitor.Actor.Index)
			if actors := activity.game.Snapshot().State["actors"].(map[string]any); actors[actor] == nil {
				t.Fatal("native fixture failed to observe the current actor")
			}
			switch trial.change {
			case "unwritten":
				delete(activity.storyApplied, monitor.DeliveryID)
			case "join":
				session.resourceJoinGeneration++
			case "filter":
				wrong := monitor.Actor
				wrong.Index += 2
				core.MissionAuthority[StorySensorKey{roiRaidAksisRegistry, 33, 181}] = roiRaidAksisServitorFilter(wrong)
			case "actor generation":
				core.MissionAuthority[monitor.Actor] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(2))}
			case "retired":
				live.LoadEpoch = core.Load.Epoch
				live.NativeFields[10] = 1
				core.Senses[monitor.Actor] = live
			}
			body = roiRaidServitorMonitorPacket(key, trial.count, monitor.Identifier+trial.echoDelta, 30, core.Load.Epoch)
			update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
			if err != nil || len(update.Records) != 1 || update.Records[0].Sensor != key {
				t.Fatal("native F27 fixture failed decode", err)
			}
			if trial.change != "uncommitted" {
				core.Senses[key] = update.Records[0]
			}
			err = activity.roiRaidInput(t.Context(), session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
			if err != nil {
				t.Fatal(err)
			}
			state := activity.game.Snapshot().State
			if (state["interrupted"] == true) != trial.want || len(state["pickups"].(map[string]any)) != 0 || state["completed"] == true {
				t.Fatal("Servitor monitor advanced an incorrect failure, carry or completion", state)
			}
		})
	}
}

func TestROIRaidAksisServitorRearmFreezesThenWithdrawsOldLifetime(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	core := session.selectedCore
	core.Catalog = roiRaidCatalog
	core.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	state := map[string]any{"phase": "guard", "sceneEpoch": float64(3),
		"containment": map[string]any{"round": float64(0), "nodes": map[string]any{}}}
	key := StorySensorKey{roiRaidAksisRegistry, 27, 178}
	project := func(id, effect string) error {
		return activity.projectROIRaid(t.Context(), game.Command{ID: id, Type: "encounter.activate", Objective: effect}, state)
	}
	if err := project("start", "aksis-containment"); err != nil {
		t.Fatal(err)
	}
	opening := core.MissionAuthority[key].(roiRaidAksisServitorMonitor)
	<-written
	connection.fail = true
	if err := project("round", "aksis-containment-round-1"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("replacement did not reach the failed native writer", err)
	}
	<-written
	next := core.MissionAuthority[key].(roiRaidAksisServitorMonitor)
	if next.Identifier != opening.Identifier+1 || next.Actor == opening.Actor || next.ActorGeneration != 2 || activity.storyApplied[next.DeliveryID] {
		t.Fatal("new round lacked a fresh frozen actor and echo", opening, next)
	}
	session.mu.Lock()
	previous := activity.publishedStrikeCaptureAuthority(session, core, key)
	session.mu.Unlock()
	if previous != opening {
		t.Fatal("failed write replaced the last published query")
	}
	connection.fail = false
	if err := project("round", "aksis-containment-round-1"); err != nil {
		t.Fatal(err)
	}
	<-written
	if core.MissionAuthority[key] != next || !activity.storyApplied[next.DeliveryID] {
		t.Fatal("retry did not retain the original monitor scope")
	}
	if err := project("retire", "raid-wipe"); err != nil {
		t.Fatal(err)
	}
	<-written
	ended := core.MissionAuthority[key].(roiRaidAksisServitorMonitor)
	if ended.ActorGeneration != 0 || ended.Filter != nullSensorReference() || ended.Identifier != next.Identifier+1 {
		t.Fatal("wipe left the previous native actor filter armed", ended)
	}
}
