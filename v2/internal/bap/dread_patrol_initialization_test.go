package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type dreadPatrolSourceScene struct {
	MapBubble       int32                     `json:"map_bubble"`
	StateIndex      int32                     `json:"state_index"`
	Public          bool                      `json:"public"`
	ObjectGroups    [][]string                `json:"object_groups"`
	DeclaredSensors []SensorInitialDefinition `json:"declared_sensors"`
}

func dreadPatrolInitializationSource(t *testing.T) []dreadPatrolSourceScene {
	t.Helper()
	blob, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261014-dread-patrol-source/complete-private-initialization-roster.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Scenes []dreadPatrolSourceScene
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	return source.Scenes
}

// This roster retains every controller from the complete installed extraction,
// without selecting resource groups. Hull's native340 and Hold's native149
// independently establish that private primary ownership includes both group2
// and group1; encounter bindings must not narrow the initialization roster.
func TestDreadPatrolInitializesEveryDeclaredPrimarySceneController(t *testing.T) {
	t.Parallel()
	scenes := dreadPatrolInitializationSource(t)
	if len(scenes) != 19 {
		t.Fatal("complete installed private scene roster changed")
	}
	declaredTotal := 0
	for _, scene := range scenes {
		declaredTotal += len(scene.DeclaredSensors)
		index := scene.MapBubble*8 + scene.StateIndex
		t.Run(fmt.Sprintf("slice%d", index), func(t *testing.T) {
			if scene.Public || len(scene.ObjectGroups) != 3 {
				t.Fatal("source private scene resource declaration changed")
			}
			core := selectedAccountCore{
				Selection: dreadPatrolSelection, Catalog: "dread-patrol",
				Role: SelectedAccountPrimaryStream, Definition: dreadPatrolDefinition().Global,
				PlayerCharacterKey: 0x2000000012345678,
			}
			body, err := core.buildDestinationSensorSnapshot(index, true, true)
			if err != nil {
				t.Fatal(err)
			}
			records, err := readInitialSensorRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			if len(records) != len(scene.DeclaredSensors) {
				t.Fatalf("published %d controllers, source declares %d", len(records), len(scene.DeclaredSensors))
			}
			for _, definition := range scene.DeclaredSensors {
				for _, group := range definition.ResourceGroups {
					if int(group) >= len(scene.ObjectGroups) || len(scene.ObjectGroups[group]) == 0 {
						t.Fatal("controller lacks its declared source resource array", definition)
					}
				}
				key, err := definition.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				if !core.ownsSensorResource(definition) {
					t.Fatal("declared private controller lacks primary ownership", key)
				}
				record, exists := records[key]
				if !exists {
					t.Fatal("declared primary controller omitted from initialization", key)
				}
				if !newBubbleReader(record.Data).bit() {
					t.Fatal("newly loaded controller lacks authority reset", key)
				}
			}
		})
	}
	if declaredTotal != 1974 {
		t.Fatal("complete unfiltered installed scene roster changed", declaredTotal)
	}
}

func TestDreadPatrolHullInitializationCoversActualNativeWaitSet(t *testing.T) {
	t.Parallel()
	testDreadPatrolNativeInitialization(t,
		"../../../testdata/research/rpcs3/analysis/20261014-dread-patrol-native3-initialization-boundary/native-roster.json",
		8, 340, 294, 46)
}

func TestDreadPatrolHoldInitializationCoversActualNativeWaitSet(t *testing.T) {
	t.Parallel()
	testDreadPatrolNativeInitialization(t,
		"../../../testdata/research/rpcs3/analysis/20261014-dread-patrol-native5-hold-initialization-boundary/native-roster.json",
		96, 149, 106, 43)
}

func testDreadPatrolNativeInitialization(t *testing.T, path string, current int32, count, initialPending, updatePending int) {
	t.Helper()
	blob, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		Current int32
		Sensors []struct {
			SensorInitialDefinition
			InitialPending bool `json:"initial_pending"`
			UpdatePending  bool `json:"update_pending"`
		}
	}
	if err := json.Unmarshal(blob, &native); err != nil {
		t.Fatal(err)
	}
	if native.Current != current || len(native.Sensors) != count {
		t.Fatal("captured native current registry boundary changed")
	}
	core := selectedAccountCore{
		Selection: dreadPatrolSelection, Catalog: "dread-patrol",
		Role: SelectedAccountPrimaryStream, Definition: dreadPatrolDefinition().Global,
	}
	body, err := core.buildDestinationSensorSnapshot(current, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != len(native.Sensors) {
		t.Fatal("initialization differs from complete actual native registry")
	}
	pending, queued := 0, 0
	for _, sensor := range native.Sensors {
		key, err := sensor.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if _, exists := records[key]; !exists {
			t.Fatal("actual native controller still lacks initialization", key)
		}
		if sensor.InitialPending {
			pending++
		}
		if sensor.UpdatePending {
			queued++
		}
	}
	if pending != initialPending || queued != updatePending {
		t.Fatal("captured missing-versus-queued boundary changed", pending, queued)
	}
}
