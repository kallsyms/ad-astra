package bap

type patrolControllerDefinition struct {
	Registry string
	Name     string
}

// Patrol's authored controller has a lifetime independent of the common
// activity lifetime. The former is already Playing at admission (July30
// 13498/13700), while the latter remains Initial. Constructor-only authority
// installs the sensor but does not establish this controller state.
func (core *selectedAccountCore) initializePatrolScene(scene packageSceneDefinition) error {
	controller := activityDefinitions[core.Selection].PatrolController
	if controller == nil || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	for _, binding := range []struct {
		name  string
		phase ActivityLifetimePhase
	}{
		{controller.Name + "._lifetime", ActivityLifetimePlaying},
		{controller.Name + "._lifetime_since_last", ActivityLifetimeInitial},
	} {
		def, err := scene.sensorNamed(controller.Registry, binding.name, 16)
		if err != nil {
			return err
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if _, exists := core.MissionAuthority[key]; exists {
			continue
		}
		core.retainMissionSensorState(key, initialActivityLifetimeState(binding.phase))
	}
	return core.initializePatrolTerminals(scene)
}
