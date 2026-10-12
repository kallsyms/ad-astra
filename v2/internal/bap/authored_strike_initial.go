package bap

import "slices"

type authoredStrikeInitialPolicy struct {
	Registries     []uint32
	Lifetime       ActivityLifetimeState
	EnableTriggers bool
}

// authoredStrikeBaseline supplies the shared mission-controller constructor
// states. A mission explicitly selects its registries, phase metadata and
// trigger policy, then appends its own doors, objects and interaction filters.
// The initial lifetime is required even when native Ready and Started arrive
// together; the startup adapter advances it to Playing after player readiness.
func authoredStrikeBaseline(scene packageSceneDefinition, policy authoredStrikeInitialPolicy) ([]namedSensorInitialState, []storySensorCommand, error) {
	var annotations []namedSensorInitialState
	var commands []storySensorCommand
	policy.Lifetime.Phase = ActivityLifetimeInitial
	for _, controller := range scene.Sensors {
		key, err := controller.sensorKey()
		if err != nil {
			return nil, nil, err
		}
		if !slices.Contains(policy.Registries, key.Key) {
			continue
		}
		var state missionSensorState
		switch controller.Variant {
		case 3:
			annotations = append(annotations, namedSensorInitialState{Registry: controller.Key,
				Name: controller.Name, Family: 3, State: SensorInitialState{AIObjective: zeroAIObjectiveInitialState()}})
		case 5:
			state = SequenceSensorState{StartTick: -1, Marker: 255, Source: nullSensorReference()}
		case 16:
			state = policy.Lifetime
		case 29:
			state = TriggerInitialState{Enabled: policy.EnableTriggers}
		case 32:
			state = initialPlayerObjectiveState()
		case 34:
			state = idleHardWipeState(false)
		case 39:
			state = NewUserExperienceState{}
		}
		if state != nil {
			commands = append(commands, storySensorCommand{Role: 1, Registry: key.Key,
				Name: controller.Name, Family: controller.Variant, State: state})
		}
	}
	return annotations, commands, nil
}
