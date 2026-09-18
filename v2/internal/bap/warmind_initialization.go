package bap

import "fmt"

// Diagnostic first-visit experiment, not retained mission-state reconstruction.
// Public-area primary snapshots do not own all local sensors. Require complete
// local coverage before replacing anything, preserving every other record.
func generateLocalSceneInitial(scene packageSceneDefinition, source []byte, annotations []namedSensorInitialState) ([]byte, int, error) {
	original, err := parseSensorInitializationRecords(source)
	if err != nil {
		return nil, 0, err
	}
	owned := make(map[StorySensorKey]bool, len(original.Records))
	for _, record := range original.Records {
		owned[record.Key] = true
	}
	local := scene
	local.Sensors = nil
	for _, def := range scene.Sensors {
		if def.Global {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, 0, err
		}
		if !owned[key] {
			return nil, 0, fmt.Errorf("scene %s local sensor %+v is not owned by this snapshot", scene.StateHash, key)
		}
		local.Sensors = append(local.Sensors, def)
	}
	if len(local.Sensors) == 0 {
		return nil, 0, fmt.Errorf("scene %s has no local sensors", scene.StateHash)
	}
	generated, err := buildNamedPackageSceneInitial(local, annotations, nil)
	if err != nil {
		return nil, 0, err
	}
	replacements, err := readInitialSensorRecords(generated)
	if err != nil {
		return nil, 0, err
	}
	body, err := replaceInitialSensorRecords(source, original, replacements)
	return body, len(local.Sensors), err
}

func generatedWarmindTerrestrialInitial(source []byte, mode string) ([]byte, int, error) {
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		return nil, 0, err
	}
	var annotations []namedSensorInitialState
	switch mode {
	case "constructor":
	case "triggers":
		for _, name := range []string{"pt_fallen_guards_spawn01", "pt_fallen_guards_spawn02"} {
			annotations = append(annotations, namedSensorInitialState{Registry: "85639451", Name: name, Family: 29, State: SensorInitialState{Trigger: &TriggerInitialState{Enabled: true}}})
		}
	default:
		return nil, 0, fmt.Errorf("unknown Warmind local initialization mode %q", mode)
	}
	return generateLocalSceneInitial(scene, source, annotations)
}
