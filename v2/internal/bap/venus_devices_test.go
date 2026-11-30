package bap

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestVenusEncounterDevicesCanReopenAfterCheckpointRetry(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		catalog string
		initial storySensorCommand
		change  func(bool) storySensorCommand
	}{
		{"nexus", nexusDoorInitial(), nexusDoor},
		{"winters-run", wintersRunDeviceInitial(wintersMission, "phase_dock_defend.o_fallen_door"), wintersRunDoor},
		{"winters-run", wintersRunDeviceInitial(wintersArena, "soul_coffin_prefab.o_soul_coffin"), wintersRunCoffin},
	} {
		t.Run(trial.catalog+"/"+trial.initial.Name, func(t *testing.T) {
			key, err := trial.initial.sensorKey(trial.catalog)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: trial.catalog}
			if _, _, err := core.applyMissionSensorCommand(key, trial.initial.State, false, 1); err != nil {
				t.Fatal(err)
			}
			original := core.MissionAuthority[key].(ObjectInitialState)
			activity := &activityInstance{kind: trial.catalog}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			for step, open := range []bool{true, false, true, true} {
				done := make(chan error, 1)
				go func() {
					done <- activity.projectStoryCommands(ctx, fmt.Sprintf("door-%d", step), []storySensorCommand{trial.change(open)})
				}()
				select {
				case batch := <-session.outbound:
					batch.done <- nil
				case <-ctx.Done():
					t.Fatal("device change was not published")
				}
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			}
			final := core.MissionAuthority[key].(ObjectInitialState)
			fields := final.Arguments[0].Fields
			if !final.Enabled || final.Generation != original.Generation || fields.Channel2Target != 1 ||
				fields.Channel2Revision != 4 || fields.Channel0Revision != 1 || fields.Channel0Target != 1 {
				t.Fatalf("mission retry reset device authority or lost reopening: %+v", final)
			}
		})
	}
}

func TestVenusDeviceControllersMoveChannelZeroAndPreserveRetryRevisions(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		catalog    string
		mapIndex   int32
		registry   uint32
		name       string
		initialize func(packageSceneDefinition) ([]namedSensorInitialState, []storySensorCommand, error)
		change     func(uint32, string, bool) storySensorCommand
	}{
		{"sunless-cell", 136, sunlessAsylum, "pandora_cell_door_device", sunlessCellInitialize, deviceControllerMotion},
		{"shield-brothers", 96, shieldHoldDoors, "deck_door_device", shieldBrothersInitialize, deviceControllerMotion},
		{"echo-chamber", 168, echoSouthern, "d_door[0]", echoChamberInitialize, deviceControllerMotion},
	} {
		t.Run(trial.catalog, func(t *testing.T) {
			scene, err := destinationPackageScene(trial.catalog, trial.mapIndex)
			if err != nil {
				t.Fatal(err)
			}
			annotations, commands, err := trial.initialize(scene)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: trial.catalog, Role: SelectedAccountPrimaryStream}
			if err := core.initializeMissionScene(scene, annotations, commands); err != nil {
				t.Fatal(err)
			}
			key, err := trial.change(trial.registry, trial.name, false).sensorKey(trial.catalog)
			if err != nil {
				t.Fatal(err)
			}
			initial := core.MissionAuthority[key].(DeviceControllerState)
			if initial.Channels[0].Target != 0 || initial.Channels[0].Revision != 1 ||
				initial.Channels[1].Target != 1 || initial.Channels[1].Revision != 1 ||
				initial.Channels[2] != (DeviceControllerChannel{}) {
				t.Fatalf("initial door channels do not match the native controller mapping: %+v", initial)
			}
			activity := &activityInstance{kind: trial.catalog}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			for step, open := range []bool{true, false, true, true} {
				done := make(chan error, 1)
				go func() {
					command := trial.change(trial.registry, trial.name, open)
					done <- activity.projectStoryCommands(ctx, fmt.Sprintf("door-%d", step), []storySensorCommand{command})
				}()
				select {
				case batch := <-session.outbound:
					batch.done <- nil
				case <-ctx.Done():
					t.Fatal("device change was not published")
				}
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			}
			final := core.MissionAuthority[key].(DeviceControllerState)
			if final.Channels[0].Target != 1 || final.Channels[0].Revision != 4 ||
				final.Channels[1] != initial.Channels[1] || final.Channels[2] != initial.Channels[2] {
				t.Fatalf("reopening did not preserve the independent controller channels: %+v", final)
			}
		})
	}
}
