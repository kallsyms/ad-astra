package bap

import "fmt"

const devilsLairHangarDoorName = "phase05.o_cosmo_strike01_hangar_door01"

// Empirical ready-entry candidate: the authored26 shares Blast22's prefab,
// while the authority below is exactly native Warmind58520's opening state.
// No complete retail Lair capture proves this timing or its local open effect.
// Reset is used for the guard-entry checkpoint; ordinary activation is a delta.
func buildDevilsLairHangarDoor(def SensorInitialDefinition, reset bool) (initialSensorRecord, error) {
	key, err := def.sensorKey()
	if err != nil {
		return initialSensorRecord{}, err
	}
	if def.Name != devilsLairHangarDoorName || key != (StorySensorKey{0x3c3ec728, 4, 26}) || def.Global || def.AuthSchema == nil || *def.AuthSchema != "808007d9" || def.SenseSchema == nil || *def.SenseSchema != "80800387" {
		return initialSensorRecord{}, fmt.Errorf("unsupported authored Lair hangar door binding")
	}
	data, bits, err := encodeSensorInitial(def, SensorInitialState{Object: &ObjectInitialState{Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Field2: 1, Field6: 1, Field8: 1}}}}})
	if err != nil {
		return initialSensorRecord{}, err
	}
	if bits != 414 {
		return initialSensorRecord{}, fmt.Errorf("unsupported Lair door authority extent: %d", bits)
	}
	if !reset {
		data[0] &^= 0x80
	}
	return initialSensorRecord{Data: data, Bits: bits}, nil
}

func devilsLairHangarDoor(scene packageSceneDefinition, reset bool) (SensorInitialDefinition, initialSensorRecord, error) {
	def, err := scene.sensorNamed("3c3ec728", devilsLairHangarDoorName, 4)
	if err != nil {
		return def, initialSensorRecord{}, err
	}
	r, err := buildDevilsLairHangarDoor(def, reset)
	return def, r, err
}
