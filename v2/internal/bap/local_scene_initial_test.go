package bap

import "fmt"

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
