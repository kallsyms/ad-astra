package bap

import (
	"fmt"

	"testing"
)

func TestBlackGardenEveryColdConstructorPublishesDeclaredMapAndNoFutureMechanic(t *testing.T) {
	t.Parallel()
	definition := blackGardenDefinition()
	for _, declared := range blackGardenSpec().Scenes {
		t.Run(fmt.Sprint(declared.Index), func(t *testing.T) {
			scene, err := destinationPackageScene("black-garden", declared.Index)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: "black-garden", Selection: marsBlackGardenActivity,
				Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal("actual cold constructor", err)
			}
			body, err := core.destinationSensorSnapshot(declared.Index, true)
			if err != nil {
				t.Fatal("whole cold S05 publication", err)
			}
			stream, err := parseSensorInitializationRecords(body)
			if err != nil {
				t.Fatal(err)
			}
			lifetimes := 0
			for _, record := range stream.Records {
				if record.Key.Variant != 16 {
					continue
				}
				lifetimes++
				life, err := readActivityLifetimeRecord(record.initialSensorRecord)
				if err != nil || life.Phase != ActivityLifetimeInitial || life.MapBubble != scene.MapBubble || life.PhaseIndex != 0 ||
					life.SpawnOverrideSlice != -1 || life.SpawnGroupName != EmptyDefinitionHash {
					t.Fatal("cold constructor borrowed the future objective map or gameplay lifetime", life, err)
				}
			}
			if lifetimes != 1 || core.Story != nil && (core.Story.Ready || core.Story.Started) {
				t.Fatal("cold constructor lost its lifetime or manufactured readiness")
			}
			for key, state := range core.MissionAuthority {
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold constructor allocated an unearned fixed actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("cold constructor armed a future trigger", key)
				}
				if key == (StorySensorKey{blackGardenLower, 4, 65}) && state.(ObjectInitialState).Enabled {
					t.Fatal("cold constructor exposed the unearned Eye scan")
				}
			}
		})
	}
}
