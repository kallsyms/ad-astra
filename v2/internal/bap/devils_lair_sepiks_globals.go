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
	// Schema808029a1: mandatory int32 clock, byte marker, capacity-three
	// uint32 arguments, sensor reference. Native neutral state is clock-1,
	// marker255, empty arguments and invalid reference, with reset=true.
	var w SchemaBitWriter
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(0x7fffffff, 32)
	w.WriteUint(255, 8)
	w.WriteUint(0, 2)
	w.WriteUint(0x811c9dc5, 32)
	w.WriteUint(0, 7)
	w.WriteUint(0x7fff, 16)
	return initialSensorRecord{Data: w.Bytes(), Bits: w.BitLen()}, nil
}
