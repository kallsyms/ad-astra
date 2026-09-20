package bap

import "fmt"

const devilsBlastDoorName = "phase04.o_cosmo_strike01_door01"

// This is an empirical opening candidate, not a recovered retail script:
// native Blast22 is generation1/enabled with the third8080279a triplet[1,0,0];
// native Warmind58520 opens its door with[1,0,1]. After the owned Walker clear
// we preserve all other fields and send[2,0,1]. Live verification is pending.
func devilsLairWalkerDoor(command string) ([]byte, bool, error) {
	if command != "objective.complete/devils_lair_walker" {
		return nil, false, nil
	}
	scene, err := packageScene("devils-lair", "e54193d4")
	if err != nil {
		return nil, true, err
	}
	def, err := scene.sensorNamed("3c3ec728", devilsBlastDoorName, 4)
	if err != nil {
		return nil, true, err
	}
	r, err := buildDevilsBlastDoor(def, true)
	if err != nil {
		return nil, true, err
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x3c3ec728, 4, 22}, r.Data, r.Bits)
	return body, true, err
}

func buildDevilsBlastDoor(def SensorInitialDefinition, opening bool) (initialSensorRecord, error) {
	key, err := def.sensorKey()
	if err != nil {
		return initialSensorRecord{}, err
	}
	if def.Name != devilsBlastDoorName || key != (StorySensorKey{0x3c3ec728, 4, 22}) || def.Global || def.AuthSchema == nil || *def.AuthSchema != "808007d9" || def.SenseSchema == nil || *def.SenseSchema != "80800387" {
		return initialSensorRecord{}, fmt.Errorf("unsupported authored Blast door binding")
	}
	fields := &ObjectArgumentFields{Field2: 1, Field6: 1}
	if opening {
		fields.Field6, fields.Field8 = 2, 1
	}
	data, bits, err := encodeSensorInitial(def, SensorInitialState{Object: &ObjectInitialState{
		Generation: 1, Enabled: true, Arguments: []ObjectInitialArgument{{Fields: fields}},
	}})
	if err != nil {
		return initialSensorRecord{}, err
	}
	if bits != 414 {
		return initialSensorRecord{}, fmt.Errorf("unsupported Blast door authority extent: %d", bits)
	}
	return initialSensorRecord{Data: data, Bits: bits}, nil
}
