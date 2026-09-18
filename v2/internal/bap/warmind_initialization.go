package bap

import "fmt"

// Diagnostic first-visit experiment, not retained mission-state reconstruction.
// Public-area primary snapshots do not own all local sensors. Require complete
// local coverage before replacing anything, preserving every other record.
func generateLocalSceneInitial(scene packageSceneDefinition, source []byte, annotations []namedSensorInitialState) ([]byte, int, error) {
	original, err := readInitialSensorRecords(source)
	if err != nil {
		return nil, 0, err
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
		if _, ok := original[key]; !ok {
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
	r := newBubbleReader(source)
	var w SchemaBitWriter
	// readInitialSensorRecords already validated the ownership-free header.
	copySchemaBits(&w, source, 0, 42)
	r.nbit = 42
	for r.bit() {
		key := StorySensorKey{uint32(r.u(32)), int(r.u(7)) - 1, int(r.u(16)) - 32768}
		n := int(r.u(32))
		data := readOpaqueBits(r, n)
		if replacement, ok := replacements[key]; ok {
			data, n = replacement.Data, replacement.Bits
		}
		w.WriteBit(true)
		w.WriteUint(uint64(key.Key), 32)
		w.WriteUint(uint64(key.Variant+1), 7)
		w.WriteUint(uint64(key.Index+32768), 16)
		w.WriteUint(uint64(n), 32)
		writeOpaqueBits(&w, data, n)
	}
	w.WriteBit(false)
	return w.Bytes(), len(local.Sensors), nil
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
