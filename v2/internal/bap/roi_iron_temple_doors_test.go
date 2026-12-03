package bap

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestROITempleDoorPairRetainsFrozenWholeWriteRetry(t *testing.T) {
	_, primary := templeUseFixture(t)
	activity := primary.activity
	const id = "temple-door-pair-publication-test"
	commands := roiTempleDoorInitialCommands()
	failed, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
		return activity.projectStoryCommands(ctx, id, commands)
	}, true)
	if err == nil || len(failed) == 0 || activity.storyApplied[id] {
		t.Fatal("failed pair write became a delivered publication", err)
	}
	// A caller's changed request cannot retarget an already frozen plan.
	changed := roiTempleDoorInitialCommands()
	for index := range changed {
		changed[index].State = DeviceControllerState{}
	}
	retry, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
		return activity.projectStoryCommands(ctx, id, changed)
	}, false)
	if err != nil || !activity.storyApplied[id] || len(retry) != len(failed) {
		t.Fatal("ordinary pair retry did not complete", err)
	}
	for index := range failed {
		if !reflect.DeepEqual(failed[index].messages, retry[index].messages) {
			t.Fatal("retry changed the frozen pair payload")
		}
	}
	duplicate, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
		return activity.projectStoryCommands(ctx, id, changed)
	}, false)
	if err != nil || len(duplicate) != 0 {
		t.Fatal("completed pair was published twice", err)
	}
}

func TestROITempleDoorsBindOnlyTheInstalledNormalPair(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-iron-temple-door-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Build   int `json:"build"`
		Devices []struct {
			Slot     int      `json:"slot"`
			Name     string   `json:"name"`
			Identity string   `json:"placement_identity"`
			Schemas  []string `json:"component_definitions"`
		} `json:"devices"`
	}
	if err := json.Unmarshal(data, &source); err != nil || source.Build != 56578 || len(source.Devices) != 3 {
		t.Fatal("independent door contract", err)
	}
	_, primary, _ := roiFilmTrial(t, roiIronTempleSelection)
	core := primary.selectedCore
	if _, err := core.buildDestinationSensorSnapshot(8, true, true); err != nil {
		t.Fatal(err)
	}
	identities := []string{"95332c7e10895b62", "4895be47836147a4"}
	for index, device := range source.Devices[:2] {
		if device.Slot != 58+index || device.Identity != identities[index] {
			t.Fatal("source pair changed", device)
		}
		for _, schema := range device.Schemas {
			if schema == "8080298a" || schema == "80802b43" {
				t.Fatal("door acquired an interaction that needs separate policy", device)
			}
		}
		state, ok := core.MissionAuthority[StorySensorKey{roiTempleTorchRegistry, 22, device.Slot}].(DeviceControllerState)
		if !ok || state.Channels[0] != (DeviceControllerChannel{Target: 1, Revision: 1}) ||
			state.Channels[1] != (DeviceControllerChannel{}) || state.Channels[2] != (DeviceControllerChannel{}) {
			t.Fatal("normal door motion initialization", device, state)
		}
	}
	if _, exists := core.MissionAuthority[StorySensorKey{roiTempleTorchRegistry, 22, 60}]; exists {
		t.Fatal("normal hub initialization touched the separate Isenfyre gate")
	}
}

func TestROITempleDoorsPreserveRetainedIndependentRevisions(t *testing.T) {
	_, primary, _ := roiFilmTrial(t, roiIronTempleSelection)
	core := primary.selectedCore
	scene, err := destinationPackageScene(roiIronTempleCatalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeROIIronTempleScene(core, scene); err != nil {
		t.Fatal(err)
	}
	left := StorySensorKey{roiTempleTorchRegistry, 22, 58}
	right := StorySensorKey{roiTempleTorchRegistry, 22, 59}
	retained := DeviceControllerState{Channels: [3]DeviceControllerChannel{
		{Target: 0.75, Revision: 8}, {Target: 0.25, Revision: 4, Immediate: true}, {},
	}}
	core.MissionAuthority[left] = retained
	rightBefore := core.MissionAuthority[right]
	if err := initializeROIIronTempleScene(core, scene); err != nil {
		t.Fatal(err)
	}
	if core.MissionAuthority[left] != retained || !reflect.DeepEqual(core.MissionAuthority[right], rightBefore) {
		t.Fatal("refresh reset one door or borrowed the other door's revision")
	}
	for _, change := range []func(*selectedAccountCore, *packageSceneDefinition){
		func(core *selectedAccountCore, _ *packageSceneDefinition) { core.Catalog = "tower" },
		func(core *selectedAccountCore, _ *packageSceneDefinition) {
			core.Role = SelectedAccountCurrentWorldStream
		},
		func(_ *selectedAccountCore, scene *packageSceneDefinition) { scene.MapBubble = 2 },
		func(_ *selectedAccountCore, scene *packageSceneDefinition) { scene.StateIndex = 1 },
	} {
		copy := *core
		copy.MissionAuthority = nil
		copy.SensorAuthority = nil
		other := scene
		change(&copy, &other)
		if err := initializeROIIronTempleScene(&copy, other); err != nil || len(copy.MissionAuthority) != 0 {
			t.Fatal("unrelated catalog/role/scene received hub door policy", err)
		}
	}
}
