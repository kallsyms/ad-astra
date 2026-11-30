package bap

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func carryRecoveryTrial(t *testing.T) (*activityInstance, map[string]any, authoredStrikeSpec, map[int32]resolvedStrikeScene) {
	t.Helper()
	activity, snapshot, spec, scenes := echoCarryTrial(t)
	session := activity.sockets[0]
	session.resourceJoinGeneration = 3
	session.towerBubble.current = &bubbleReference{Index: 168}
	core := session.selectedCore
	core.Role = SelectedAccountPrimaryStream
	pickup := StorySensorKey{echoSouthern, 4, 122}
	core.Senses = map[StorySensorKey]StorySenseRecord{pickup: {
		Sensor: pickup, State: 7, Sequence: 8,
		Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}},
	}}
	snapshot["sceneEpoch"], snapshot["observationEpoch"] = float64(2), float64(4)
	witness := snapshot["objects"].(map[string]any)[spec.Carries[0].ID].(map[string]any)
	witness["hasLiveEntity"], witness["hadLiveEntity"], witness["boundDead"], witness["sequence"] = false, true, true, float64(8)
	snapshot["carryRecoveryRequests"] = map[string]any{spec.Carries[0].ID: map[string]any{
		"scene": "campus", "epoch": float64(2), "observationEpoch": float64(4),
		"resourceJoin": "0000000000000003", "authorityGeneration": float64(7), "sequence": float64(8),
	}}
	return activity, snapshot, spec, scenes
}

func TestAuthoredCarryRecoveryRestartsOnlyCurrentRequiredDeadPickup(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		mutate func(*activityInstance, map[string]any, map[string]any, map[string]any)
		want   bool
	}{
		{name: "current requested death after prior live", want: true},
		{name: "dropped live", mutate: func(_ *activityInstance, _ map[string]any, witness, _ map[string]any) {
			witness["hasLiveEntity"] = true
		}},
		{name: "no prior live", mutate: func(_ *activityInstance, _ map[string]any, witness, _ map[string]any) {
			witness["hadLiveEntity"] = false
		}},
		{name: "missing getter", mutate: func(_ *activityInstance, _ map[string]any, witness, _ map[string]any) { witness["boundDead"] = false }},
		{name: "old generation", mutate: func(_ *activityInstance, _ map[string]any, _, request map[string]any) {
			request["authorityGeneration"] = float64(6)
		}},
		{name: "old scene epoch", mutate: func(_ *activityInstance, _ map[string]any, _, request map[string]any) { request["epoch"] = float64(1) }},
		{name: "old observation epoch", mutate: func(_ *activityInstance, _ map[string]any, _, request map[string]any) {
			request["observationEpoch"] = float64(3)
		}},
		{name: "new resource join", mutate: func(activity *activityInstance, _ map[string]any, _, _ map[string]any) {
			activity.sockets[0].resourceJoinGeneration++
		}},
		{name: "earned deposit advanced gate", mutate: func(_ *activityInstance, snapshot map[string]any, _, _ map[string]any) {
			snapshot["southernGate"] = float64(1)
		}},
		{name: "completed", mutate: func(_ *activityInstance, snapshot map[string]any, _, _ map[string]any) { snapshot["completed"] = true }},
		{name: "interrupted", mutate: func(_ *activityInstance, snapshot map[string]any, _, _ map[string]any) {
			snapshot["interrupted"] = true
		}},
		{name: "later native observation", mutate: func(activity *activityInstance, _ map[string]any, _, _ map[string]any) {
			core := activity.sockets[0].selectedCore
			key := StorySensorKey{echoSouthern, 4, 122}
			record := core.Senses[key]
			record.Sequence++
			core.Senses[key] = record
		}},
		{name: "native bound entity omitted", mutate: func(activity *activityInstance, _ map[string]any, _, _ map[string]any) {
			core := activity.sockets[0].selectedCore
			key := StorySensorKey{echoSouthern, 4, 122}
			record := core.Senses[key]
			record.Values = nil
			core.Senses[key] = record
		}},
		{name: "unrequested native getter", mutate: func(activity *activityInstance, _ map[string]any, _, _ map[string]any) {
			core := activity.sockets[0].selectedCore
			key := StorySensorKey{echoSouthern, 4, 122}
			demand := core.MissionAuthority[key].(ObjectInitialState)
			demand.Arguments = nil
			core.MissionAuthority[key] = demand
		}},
		{name: "authority replaced", mutate: func(activity *activityInstance, _ map[string]any, _, _ map[string]any) {
			core := activity.sockets[0].selectedCore
			key := StorySensorKey{echoSouthern, 4, 122}
			demand := core.MissionAuthority[key].(ObjectInitialState)
			demand.Generation++
			core.MissionAuthority[key] = demand
		}},
		{name: "undeclared object request", mutate: func(_ *activityInstance, snapshot map[string]any, _, request map[string]any) {
			snapshot["carryRecoveryRequests"] = map[string]any{"unrelated-object": request}
		}},
	} {
		t.Run(trial.name, func(t *testing.T) {
			activity, snapshot, spec, scenes := carryRecoveryTrial(t)
			name := spec.Carries[0].ID
			witness := snapshot["objects"].(map[string]any)[name].(map[string]any)
			request := snapshot["carryRecoveryRequests"].(map[string]any)[name].(map[string]any)
			if trial.mutate != nil {
				trial.mutate(activity, snapshot, witness, request)
			}
			commands, err := activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
			if err != nil || (len(commands) == 1) != trial.want {
				t.Fatalf("recovery commands=%+v, want=%v, error=%v", commands, trial.want, err)
			}
			if !trial.want {
				return
			}
			command := commands[0]
			key, err := command.sensorKey(spec.Catalog)
			if err != nil || key != (StorySensorKey{echoSouthern, 4, 122}) || !command.Restart {
				t.Fatal("recovery did not select only the authored current pickup", command, err)
			}
			core := activity.sockets[0].selectedCore
			prior := core.MissionAuthority[key].(ObjectInitialState)
			if !reflect.DeepEqual(command.State, prior) {
				t.Fatal("recovery altered pickup arguments or selector")
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, true, 1); err != nil {
				t.Fatal(err)
			}
			if current := core.MissionAuthority[key].(ObjectInitialState); current.Generation != 8 {
				t.Fatal("explicit recovery did not advance the object lifetime", current)
			}
			duplicate, err := activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
			if err != nil || len(duplicate) != 0 {
				t.Fatal("old-generation recovery restarted its replacement", duplicate, err)
			}
		})
	}
}

// Encode the independently decoded native object shape, so the real adapter's
// per-record dispatch and batch boundary are exercised together.
func carryRecoverySenseBatch(records ...StorySenseRecord) []byte {
	var w SchemaBitWriter
	w.WriteUint(0, 10)
	for _, record := range records {
		w.WriteBit(true)
		w.WriteUint(uint64(record.Sensor.Key), 32)
		w.WriteUint(uint64(record.Sensor.Variant+1), 7)
		w.WriteUint(uint64(record.Sensor.Index+32768), 16)
		w.WriteBit(true)
		w.WriteUint(uint64(uint32(record.State)^0x80000000), 32)
		w.WriteBit(record.Enabled)
		w.WriteUint(uint64(uint32(record.Counter)^0x80000000), 32)
		w.WriteUint(uint64(record.Words[0]), 32)
		w.WriteUint(uint64(record.Words[1]), 32)
		w.WriteUint(uint64(len(record.Values)), 2)
		for _, value := range record.Values {
			w.WriteBit(true)
			w.WriteUint(uint64(value.Schema), 32)
			if value.BoundEntity != nil {
				w.WriteBit(value.BoundEntity.HasParent)
				w.WriteUint(value.BoundEntity.ParentCharacterKey, 64)
			} else {
				w.WriteBit(value.Bool)
				w.WriteUint(uint64(uint32(value.Integers[0])^0x80000000), 32)
			}
		}
		w.WriteUint(uint64(record.Sequence), 32)
	}
	w.WriteBit(false)
	return w.Bytes()
}

func TestAuthoredCarryBatchDepositAcknowledgmentWinsOverDeath(t *testing.T) {
	t.Parallel()
	for _, acknowledgmentFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(acknowledgmentFirst), func(t *testing.T) {
			activity, _, spec, scenes := echoCarryTrial(t)
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.EchoChamberDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			send := func(kind string, data map[string]any) {
				t.Helper()
				state := runtime.Snapshot().State
				data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
				if err := runtime.Dispatch(t.Context(), game.Event{ID: kind + fmt.Sprint(runtime.Snapshot().Revision), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			send("activity.ready", map[string]any{})
			send("strike.scene.ready", map[string]any{"id": "campus"})
			for _, name := range []string{"sq_charge_guard[0]", "sq_charge_guard[1]"} {
				send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
					"sequence": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
			}
			activity.game = runtime
			recoveries := 0
			activity.policy = &activityDefinition{Adapter: &activityAdapter{Project: func(_ context.Context, _ *activityInstance, command game.Command, snapshot map[string]any) error {
				if command.Objective == "strike.carry.recover" {
					commands, err := activity.authoredStrikeCarryRecoveryCommands(snapshot, spec.Carries, scenes)
					if err != nil {
						return err
					}
					recoveries += len(commands)
				}
				return nil
			}}}
			session := activity.sockets[0]
			session.restorationSocket = 1
			session.resourceJoinGeneration = 3
			session.selectedCore.Role = SelectedAccountPrimaryStream
			session.towerBubble.current = &bubbleReference{Index: 168}
			core := session.selectedCore
			core.Senses = map[StorySensorKey]StorySenseRecord{}
			pickup := StorySensorKey{echoSouthern, 4, 122}
			var deposit StorySensorKey
			for key, binding := range scenes[168].bindings {
				if binding.ID == "southern_deposit_0" {
					deposit = key
				}
			}
			demand := core.MissionAuthority[deposit].(ObjectInitialState)
			demand.Enabled = true
			demand.Arguments[0].Filter.Field2 = 3
			core.MissionAuthority[deposit] = demand
			input := func(records ...StorySenseRecord) {
				t.Helper()
				body := carryRecoverySenseBatch(records...)
				decoded, err := DecodeStorySense(body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range decoded.Records {
					core.Senses[record.Sensor] = record
				}
				if err := activity.authoredStrikeInput(t.Context(), session, SelectedAccountRequest{Kind: SAKind06, Body: body}, scenes); err != nil {
					t.Fatal(err)
				}
			}
			input(StorySenseRecord{Sensor: pickup, State: 7, Enabled: true, Sequence: 1,
				Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}})
			death := StorySenseRecord{Sensor: pickup, State: 7, Sequence: 2,
				Values: []StoryValue{{Schema: 0x80800478, BoundEntity: &ObjectBoundEntitySenseState{}}}}
			ack := StorySenseRecord{Sensor: deposit, State: demand.Generation, Enabled: true, Sequence: 2,
				Values: []StoryValue{{Schema: 0x80802021, Bool: true, Integers: []int32{3}}}}
			if acknowledgmentFirst {
				input(ack, death)
			} else {
				input(death, ack)
			}
			state := runtime.Snapshot().State
			if state["southernGate"] != float64(1) || state["phase"] != "southern_charge" || recoveries != 0 {
				t.Fatal("same-packet earned deposit lost to recovery", state, recoveries)
			}
			if requests := state["carryRecoveryRequests"].(map[string]any); len(requests) != 0 {
				t.Fatal("completed deposit queued an old pickup recovery", requests)
			}
		})
	}
}
