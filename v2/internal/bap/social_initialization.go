package bap

// Ordinary residents use named content defaults, independently of the client's
// sensed state. Retained authority survives refreshes and scene re-entry.
func (core *selectedAccountCore) initializeSocialScene(scene packageSceneDefinition) error {
	if core.Catalog != "reef" || core.Role != SelectedAccountPrimaryStream {
		return nil
	}
	defaults, err := loadReefSensorDefaults()
	if err != nil {
		return err
	}
	if core.SensorAuthority == nil {
		core.SensorAuthority = make(map[StorySensorKey]SensorInitialState)
	}
	for _, def := range scene.Sensors {
		state, exists := defaults[def.Key+":"+def.Name]
		if !exists || !core.ownsSensorResource(def) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return err
		}
		if _, retained := core.SensorAuthority[key]; !retained {
			core.SensorAuthority[key] = state
		}
	}
	return nil
}
