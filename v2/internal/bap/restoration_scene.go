package bap

import "fmt"

// The Dock13 resource roster is selected by its authored scenario state. The
// entry trigger is an explicit mission annotation; all other local resources
// begin at their schema constructor defaults unless the activity already owns
// a current value. This is a candidate initialization path pending live A/B
// validation; capture-backed private admission remains the baseline.
func buildRestorationDockInitial(retained map[StorySensorKey]initialSensorRecord) ([]byte, error) {
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		return nil, err
	}
	// A previously resident global resource can outlive its source bubble.
	// Add only actual retained globals declared by this scenario, never every
	// neighboring area's placements or another mission's activation state.
	known := map[StorySensorKey]bool{}
	for _, def := range scene.Sensors {
		key, _ := def.sensorKey()
		known[key] = true
	}
	all, err := loadPackageScenes()
	if err != nil {
		return nil, err
	}
	scene.Sensors = append([]SensorInitialDefinition(nil), scene.Sensors...)
	for _, resident := range all["restoration"] {
		for _, def := range resident.Sensors {
			key, _ := def.sensorKey()
			if _, owned := retained[key]; owned && def.Global && !known[key] {
				scene.Sensors = append(scene.Sensors, def)
				known[key] = true
			}
		}
	}
	for key := range retained {
		if !known[key] {
			return nil, fmt.Errorf("retained Restoration sensor %v has no scoped global definition", key)
		}
	}
	return buildNamedPackageSceneInitial(scene, []namedSensorInitialState{{
		Registry: "7556a7bb", Name: "pt_final_fallback", Family: 29,
		State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}},
	}}, retained)
}
