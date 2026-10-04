package bap

import "fmt"

// W first entry loaded nine encounter-global resources, but the old builder
// supplied only filter38. Missing seq_soulfx_a..h left the whole Lair initial
// application pending. These globals also occur in native checkpoint9799/9839.
func devilsLairSepiksGlobalRecords(scene packageSceneDefinition) ([]byte, error) {
	filter, err := scene.sensorNamed(devilsLairSepiksRegistry, "of_ultra_servitor", 33)
	if err != nil {
		return nil, err
	}
	if !filter.Global || filter.AuthSchema == nil || *filter.AuthSchema != "80800750" || filter.SenseSchema != nil {
		return nil, fmt.Errorf("unsupported sepiks global filter")
	}
	selected := scene
	selected.Sensors = []SensorInitialDefinition{filter}
	retained := map[StorySensorKey]initialSensorRecord{}
	for suffix := 'a'; suffix <= 'h'; suffix++ {
		def, err := scene.sensorNamed(devilsLairSepiksRegistry, fmt.Sprintf("seq_soulfx_%c", suffix), 5)
		if err != nil {
			return nil, err
		}
		record, err := devilsLairSepiksNeutralSequence(def)
		if err != nil {
			return nil, err
		}
		key, err := def.sensorKey()
		if err != nil {
			return nil, err
		}
		selected.Sensors = append(selected.Sensors, def)
		retained[key] = record
	}
	return buildPackageSceneInitial(selected, nil, retained)
}

func devilsLairSepiksNeutralSequence(def SensorInitialDefinition) (initialSensorRecord, error) {
	if !def.Global || def.Variant != 5 || def.AuthSchema == nil || *def.AuthSchema != "808029a1" || def.SenseSchema != nil {
		return initialSensorRecord{}, fmt.Errorf("unsupported sepiks global sequence %q", def.Name)
	}
	return (SequenceSensorState{StartTick: -1, Marker: 255, Source: nullSensorReference()}).record(true)
}
