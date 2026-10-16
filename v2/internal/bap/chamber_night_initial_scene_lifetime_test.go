package bap

import (
	"fmt"
	"testing"
)

func TestChamberNightInitialLifetimeUsesDeclaredSceneMap(t *testing.T) {
	chamberNightRegisterForTest(t)
	definition := chamberNightDefinition()
	scenes, err := chamberNightSpec().resolve()
	if err != nil || len(scenes) != 14 {
		t.Fatal("finite declared scene resolution", len(scenes), err)
	}
	for index := range scenes {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			scene, err := destinationPackageScene(definition.Catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{
				Catalog: definition.Catalog, Selection: chamberNightSelection,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream,
			}
			// A cold scene has no earlier native player or startup observation
			// from which to repair its constructor's lifetime map.
			if err := definition.Mission.InitializeScene(core, scene); err != nil {
				t.Fatal("actual scene constructor", err)
			}
			body, err := core.destinationSensorSnapshot(index, true)
			if err != nil {
				t.Fatal("actual scene publication", err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			key := StorySensorKey{storyCommonRegistry, 16, 3}
			count := 0
			for _, record := range stream.Records {
				if record.Key != key {
					continue
				}
				count++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				if life.MapBubble != scene.MapBubble || life.Phase != ActivityLifetimeInitial ||
					life.PhaseIndex != 0 || life.PhaseHash != chamberNightPhases[0] ||
					life.SpawnOverrideSlice != -1 || life.SpawnPointName != EmptyDefinitionHash {
					t.Fatalf("cold slice%d published another map or advanced admission: %+v", index, life)
				}
			}
			if count != 1 {
				t.Fatal("cold publication requires one declared lifetime", count)
			}
		})
	}
}
