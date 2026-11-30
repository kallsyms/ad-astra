package bap

import (
	"math"
	"testing"
)

func TestObjectRestartRetiresDisabledManagedLifetime(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0x8e24a7e8, 4, 122}
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{
		key: ObjectInitialState{Generation: 1, Enabled: true},
	}}
	// Ordinary withdrawal must preserve a managed entity's lifetime. Explicit
	// retirement after an earned deposit must advance it even while disabled.
	steps := []struct {
		name       string
		enabled    bool
		restart    bool
		generation int32
	}{
		{"withdraw", false, false, 1},
		{"consume", false, true, 2},
		{"retain-disabled", false, false, 2},
		{"republish-enabled", true, true, 3},
		{"retain-enabled", true, false, 3},
		{"replace-enabled", true, true, 4},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			_, application, err := core.applyMissionSensorCommand(key, ObjectInitialState{Enabled: step.enabled}, step.restart, 1)
			if err != nil {
				t.Fatal(err)
			}
			for _, value := range []missionSensorState{application.Retained, application.Publication, core.MissionAuthority[key]} {
				object, ok := value.(ObjectInitialState)
				if !ok || object.Enabled != step.enabled || object.Generation != step.generation {
					t.Fatalf("managed lifetime differs from native retirement contract: %+v", value)
				}
			}
		})
	}
}

func TestObjectGenerationCannotWrapIntoNativeSignedRange(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0x8e24a7e8, 4, 122}
	for _, generation := range []int32{-1, math.MaxInt32} {
		old := ObjectInitialState{Generation: generation, Enabled: true}
		core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: old}}
		if _, _, err := core.applyMissionSensorCommand(key, ObjectInitialState{}, true, 1); err == nil {
			t.Fatalf("retirement accepted invalid generation %d", generation)
		}
		if retained := core.MissionAuthority[key].(ObjectInitialState); retained.Generation != generation || !retained.Enabled {
			t.Fatal("rejected retirement changed authority", retained)
		}
	}
	core := selectedAccountCore{}
	_, application, err := core.applyMissionSensorCommand(key, ObjectInitialState{Enabled: true}, true, 1)
	if err != nil {
		t.Fatal(err)
	}
	if application.Retained.(ObjectInitialState).Generation != 1 {
		t.Fatal("first activation and explicit restart double-incremented the generation")
	}
}
