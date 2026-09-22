package bap

import "testing"

func TestNamedSquadAndAIObjectiveInitialFieldsMatchHardware(t *testing.T) {
	f, ok, err := LoadSelectedAccountBurstFixture("warmind-terrestrial-primary-scene")
	if err != nil || !ok {
		t.Fatal("native scene", err)
	}
	var source []byte
	for _, row := range f.Responses {
		if row.RowKind == SASensorAuthUpdate && len(row.Body) > len(source) {
			source = row.Body
		}
	}
	native, err := readInitialSensorRecords(source)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := packageScene("warmind", "bec55037")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		index, objective int
	}{{11, 1}, {20, 2}} {
		key := StorySensorKey{0x85639451, 1, tc.index}
		var def SensorInitialDefinition
		for _, candidate := range scene.Sensors {
			k, _ := candidate.sensorKey()
			if k == key {
				def = candidate
			}
		}
		data, bits, err := encodeSensorInitial(def, SensorInitialState{Squad: &SquadInitialState{
			AIObjective: StorySensorKey{0x85639451, 3, tc.objective},
		}})
		if err != nil || bits != 79 {
			t.Fatal("squad encoding", bits, err)
		}
		// Reset, auth presence, field0 presence and the complete authored
		// reference must match the independently captured initial state.
		for bit := range 58 {
			if bitAt(data, bit) != bitAt(native[key].Data, bit) {
				t.Fatalf("squad %v reference mismatch at bit%d", key, bit)
			}
		}
		r := newBubbleReader(data)
		r.Position = 58
		if r.u(14) != 0 || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != bits {
			t.Fatal("squad defaults or sensed absence malformed")
		}
	}
	for _, name := range []string{"obj_fallen_dome_c_m2_piperoom", "obj_fallen_dome_c_m2_guards"} {
		def, err := scene.sensorNamed("85639451", name, 3)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := def.sensorKey()
		data, bits, err := encodeSensorInitial(def, SensorInitialState{AIObjective: &AIObjectiveInitialState{}})
		if err != nil || bits != 228 {
			t.Fatal("AI objective encoding", bits, err)
		}
		for bit := range bits - 1 {
			if bitAt(data, bit) != bitAt(native[key].Data, bit) {
				t.Fatalf("AI objective %s mismatch at bit%d", name, bit)
			}
		}
		if bitAt(data, bits-1) != 0 {
			t.Fatal("AI objective replayed sensed state")
		}
	}
}

func TestSquadAndAIObjectiveInitialValidation(t *testing.T) {
	squadSchema, objectiveSchema := "8080071e", "808004fa"
	squad := SensorInitialDefinition{Name: "squad", AuthSchema: &squadSchema}
	objective := SensorInitialDefinition{Name: "objective", AuthSchema: &objectiveSchema}
	for _, ref := range []StorySensorKey{{1, 4, 0}, {1, 3, -1}, {1, 3, 32768}} {
		if _, _, err := encodeSensorInitial(squad, SensorInitialState{Squad: &SquadInitialState{AIObjective: ref}}); err == nil {
			t.Fatal("invalid objective reference accepted", ref)
		}
	}
	state := SensorInitialState{AIObjective: &AIObjectiveInitialState{Field1: 0x80000000}}
	if _, _, err := encodeSensorInitial(objective, state); err == nil {
		t.Fatal("overflowing AI objective field accepted")
	}
	state.AIObjective.Field1 = 0
	if _, _, err := encodeSensorInitial(squad, state); err == nil {
		t.Fatal("AI objective annotation accepted on squad schema")
	}
	state.Squad = &SquadInitialState{AIObjective: StorySensorKey{1, 3, 0}}
	if _, _, err := encodeSensorInitial(objective, state); err == nil {
		t.Fatal("conflicting annotations accepted")
	}
}
