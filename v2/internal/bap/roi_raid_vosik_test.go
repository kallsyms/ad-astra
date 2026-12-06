package bap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidVosikNativeOpeningAndNormalMonitorProjection(t *testing.T) {
	scene, err := destinationPackageScene(roiRaidCatalog, 24<<3)
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range []string{"vosik-opening", "raid-wipe"} {
		commands, handled, err := roiRaidVosikCommands(game.Command{Type: "encounter.activate", Objective: effect},
			map[string]any{"phase": "nest-boss", "sceneEpoch": float64(1)})
		if !handled || err != nil || len(commands) == 0 {
			t.Fatal(effect, handled, err)
		}
		boss, desired := 0, 0
		for _, command := range commands {
			definition, err := scene.sensorNamed("9d51e118", command.Name, command.Family)
			if err != nil || !sensorResourceScopeAllows(definition, SelectedAccountPrimaryStream) {
				t.Fatal("Vosik command has no admitted installed controller", command.Name, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatal(command.Name, err)
				}
			}
			switch value := command.State.(type) {
			case ActorSensorState:
				boss++
				if definition.Index != 10 || value.Enabled != (effect == "vosik-opening") {
					t.Fatal("Vosik source actor or retirement changed")
				}
			case SquadSensorState:
				if value.DesiredMemberCounts != nil {
					for _, count := range *value.DesiredMemberCounts {
						desired += int(count)
					}
				}
			case ObjectInitialState:
				if value.Enabled {
					t.Fatal("opening or wipe activates an unselected monitor")
				}
			}
		}
		if boss != 1 || effect == "vosik-opening" && desired != 5 || effect == "raid-wipe" && desired != 0 {
			t.Fatal("fixed actor and finite source-category demand differ", boss, desired)
		}
	}
	for index := range 15 {
		state := map[string]any{"phase": "nest-boss", "vosik": map[string]any{"stage": "charges", "monitor": float64(index)}}
		commands, handled, err := roiRaidVosikCommands(game.Command{Type: "encounter.activate", Objective: fmt.Sprintf("vosik-monitor-%d", index)}, state)
		if !handled || err != nil {
			t.Fatal(index, handled, err)
		}
		active, requested, deviceTargets := 0, 0, 0
		for _, command := range commands {
			definition, err := scene.sensorNamed("9d51e118", command.Name, command.Family)
			if err != nil || definition.Index >= 129 {
				t.Fatal("normal monitor entered the separate hard-mode source group", err)
			}
			if command.Family == 22 {
				offset := definition.Index - 4*index
				want, known := map[int]float32{70: 1, 71: 0.4}[offset]
				if !known || !reflect.DeepEqual(command.DeviceTargets, []DeviceChannelTarget{{Channel: 0, Target: want}}) {
					t.Fatal("selected monitor did not request its original device profile", command)
				}
				deviceTargets++
				continue
			}
			object := command.State.(ObjectInitialState)
			if object.Enabled {
				active++
				if len(object.Arguments) == 1 && object.Arguments[0].ReportBoundEntity {
					requested++
					if definition.Index != 72+index*4 || !command.Restart {
						t.Fatal("selected damageable monitor lost its fresh native allocation")
					}
				}
			}
		}
		if active != 2 || requested != 1 || deviceTargets != 2 {
			t.Fatal("selected monitor needs distinct visual and damageable source objects and device requests", active, requested, deviceTargets)
		}
	}
}

func TestROIRaidVosikAndVentBeginNewBoundSenseSequence(t *testing.T) {
	for _, trial := range []struct {
		name    string
		key     StorySensorKey
		restart bool
	}{
		{"last-normal-monitor", StorySensorKey{roiRaidVosikRegistry, 4, 128}, true},
		{"visual-monitor", StorySensorKey{roiRaidVosikRegistry, 4, 125}, false},
		{"last-room-lock", StorySensorKey{roiRaidVosikRegistry, 4, 66}, true},
		{"adjacent-room-controller", StorySensorKey{roiRaidVosikRegistry, 4, 65}, false},
		{"last-vent", StorySensorKey{roiRaidGuardRegistry, 4, 53}, true},
		{"adjacent-object", StorySensorKey{roiRaidGuardRegistry, 4, 52}, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			old := StorySenseRecord{Sensor: trial.key, Sequence: 30, State: 1}
			core := &selectedAccountCore{Selection: roiRaidNormalSelection, Catalog: roiRaidCatalog,
				Senses: map[StorySensorKey]StorySenseRecord{trial.key: old},
				MissionAuthority: map[StorySensorKey]missionSensorState{
					trial.key: ObjectInitialState{Enabled: true, Generation: 2,
						Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}},
				}}
			current := StorySenseRecord{Sensor: trial.key, Sequence: 1, State: 2}
			if admitted := core.admitSenseSequence(current); admitted != trial.restart {
				t.Fatal("selected F4 generation did not own the expected sequence scope", admitted)
			}
			if trial.restart {
				core.Senses[trial.key] = current
				old.Sequence = 31
				if core.admitSenseSequence(old) || core.admitSenseSequence(current) {
					t.Fatal("stale generation or duplicate advanced the current sequence")
				}
			}
		})
	}
}

func TestROIRaidVosikActualOpeningFreezesFailedNativeWrite(t *testing.T) {
	activity, session, connection, written := resumeAllocationFixture(t)
	definition := roiRaidCandidateDefinition()
	activity.kind, activity.policy, activity.selection = definition.Kind, &definition, roiRaidNormalSelection
	session.selectedCore.Catalog = roiRaidCatalog
	session.selectedCore.Admission = &ActivityAdmissionLayout{Registry: roiRaidCommonRegistry, FirstPlayer: 4, PlayerSlots: 16}
	command := game.Command{ID: "vosik-native-opening", Type: "encounter.activate", Objective: "vosik-opening"}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	connection.fail = true
	state := map[string]any{"phase": "nest-boss", "sceneEpoch": float64(1)}
	if err := activity.projectROIRaid(ctx, command, state); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("opening bypassed native transport", err)
	}
	failed := <-written
	connection.fail = false
	if err := activity.projectROIRaid(ctx, command, state); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("native Vosik retry replaced its frozen allocation")
	}
	actor := session.selectedCore.MissionAuthority[StorySensorKey{roiRaidVosikRegistry, 2, 10}].(ActorSensorState)
	if !actor.Enabled || actor.Generation == nil || *actor.Generation == 0 {
		t.Fatal("actual Vosik source actor was not published")
	}
}

func TestROIRaidVosikMonitorRequiresCurrentRequestedBoundDeadLife(t *testing.T) {
	for _, trial := range []struct {
		name                               string
		mutate                             func(*Session, *StorySenseRecord)
		live                               bool
		bound                              bool
		allow                              bool
		pendingSelection, unrelatedPending bool
		sameBatch                          bool
	}{
		{name: "qualified", live: true, bound: true, allow: true},
		{name: "qualified-same-batch", bound: true, sameBatch: true, allow: true},
		{name: "cold-zero", bound: true},
		{name: "missing-getter", live: true},
		{name: "wrong-object", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.Sensor.Index = 76 }},
		{name: "wrong-generation", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.State++ }},
		{name: "wrong-native-epoch", live: true, bound: true, mutate: func(_ *Session, r *StorySenseRecord) { r.LoadEpoch++ }},
		{name: "forged-same-sequence", live: true, bound: true, mutate: func(s *Session, r *StorySenseRecord) {
			committed := s.selectedCore.Senses[r.Sensor]
			committed.Enabled = true
			s.selectedCore.Senses[r.Sensor] = committed
		}},
		{name: "unrequested", live: true, bound: true, mutate: func(s *Session, r *StorySenseRecord) {
			demand := s.selectedCore.MissionAuthority[r.Sensor].(ObjectInitialState)
			demand.Arguments = nil
			s.selectedCore.MissionAuthority[r.Sensor] = demand
		}},
		{name: "replacement-join", live: true, bound: true, mutate: func(s *Session, _ *StorySenseRecord) { s.resourceJoinGeneration++ }},
		{name: "same-monitor-unwritten-rearm", live: true, bound: true, pendingSelection: true},
		{name: "unrelated-pending-effect", live: true, bound: true, unrelatedPending: true, allow: true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, session := roiRaidInputFixture(t, "nest-boss")
			roiRaidAdmitPlayerFixture(activity, session)
			session.resourceJoinGeneration = 1
			// Disclosed offline source precondition: the cadence owner selected
			// normal monitor0 and its request was successfully published. The
			// tested producer below remains the real encoded native F4 observer.
			at := time.Now().UnixMilli()
			if err := activity.game.Dispatch(t.Context(), game.Event{ID: "source-monitor-arm", Type: "roi.vosik.monitor", Data: map[string]any{
				"epoch": 1, "source": "source-monitor", "generation": 1, "sequence": 1, "atUnixMilli": at,
				"monitor": 0, "deadline": at + 60000,
			}}); err != nil {
				t.Fatal(err)
			}
			if err := activity.game.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{roiRaidVosikRegistry, 4, 72}
			session.selectedCore.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 7,
				Arguments: []ObjectInitialArgument{{ReportBoundEntity: true}}}
			boundRecord := func(sequence uint32, living, bound bool) StorySenseRecord {
				record := StorySenseRecord{Sensor: key, State: 7, Sequence: sequence, Enabled: living}
				if bound {
					record.Values = []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}
				}
				return record
			}
			input := func(sequence uint32, living, bound bool, mutate bool) {
				t.Helper()
				record := boundRecord(sequence, living, bound)
				records := []StorySenseRecord{record}
				if trial.sameBatch && sequence == 11 {
					records = []StorySenseRecord{boundRecord(10, true, true), record}
				}
				body := carryRecoverySenseBatch(records...)
				writeMSBUintBits(body, 0, 10, 6)
				decoded, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
				if err != nil {
					t.Fatal(err)
				}
				record = decoded.Records[len(decoded.Records)-1]
				session.selectedCore.Senses[key] = record
				if mutate && trial.mutate != nil {
					trial.mutate(session, &record)
					// Re-encode actual native changes; committed-payload mutation
					// intentionally stays distinct from this original body.
					if trial.name != "forged-same-sequence" {
						body = carryRecoverySenseBatch(record)
						writeMSBUintBits(body, 0, 10, uint64(record.LoadEpoch)<<1)
						decoded, err = decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
						if err != nil {
							t.Fatal(err)
						}
						session.selectedCore.Senses[record.Sensor] = decoded.Records[0]
					}
				}
				session.selectedCore.freshObjectSenses = make(map[committedObjectSenseKey]time.Time)
				if !mutate || trial.name != "forged-same-sequence" {
					for index, accepted := range decoded.Records {
						session.selectedCore.freshObjectSenses[committedObjectSenseKey{accepted.Sensor, accepted.Sequence, index}] = time.Now()
					}
				}
				_, phase, _ := roiRaidPhase("nest-boss")
				if err := activity.roiRaidVosikInput(t.Context(), session, NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0), activity.game.Snapshot().State, phase); err != nil {
					t.Fatal("actual native Vosik monitor input", err)
				}
			}
			if trial.live {
				input(10, true, true, false)
			}
			if trial.pendingSelection || trial.unrelatedPending {
				kind := "roi.vosik.monitor"
				data := map[string]any{"epoch": 1, "source": "source-native-next", "generation": 1, "sequence": 2,
					"atUnixMilli": time.Now().UnixMilli(), "monitor": 0, "deadline": time.Now().UnixMilli() + 60000}
				if trial.unrelatedPending {
					kind, data["batch"] = "roi.vosik.charges", 1
				}
				if err := activity.game.Dispatch(t.Context(), game.Event{ID: "next-source-intent", Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
				if len(activity.game.Snapshot().Pending) != 1 {
					t.Fatal("negative publication fixture did not retain its one new effect")
				}
			}
			input(11, false, trial.bound, true)
			vosik := activity.game.Snapshot().State["vosik"].(map[string]any)
			if cleared := vosik["monitor"] == nil; cleared != trial.allow {
				t.Fatalf("current native monitor cleared=%v, want %v; state=%v", cleared, trial.allow, vosik)
			}
			if activity.game.Snapshot().State["phaseCleared"] == true {
				t.Fatal("a monitor terminal completed Vosik")
			}
			if trial.allow {
				input(12, false, true, false)
				if activity.game.Snapshot().State["phaseCleared"] == true {
					t.Fatal("duplicate monitor completed the raid")
				}
			}
		})
	}
}
