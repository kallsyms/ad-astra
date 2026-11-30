package bap

import "testing"

func TestNamedSquadAndAIObjectiveInitialFieldsMatchHardware(t *testing.T) {
	t.Parallel()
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
		data, bits, err := encodeSensorInitial(def, SensorInitialState{AIObjective: zeroAIObjectiveInitialState()})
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
	t.Parallel()
	squadSchema, objectiveSchema := "8080071e", "808004fa"
	squad := SensorInitialDefinition{Name: "squad", AuthSchema: &squadSchema}
	objective := SensorInitialDefinition{Name: "objective", AuthSchema: &objectiveSchema}
	for _, ref := range []StorySensorKey{{1, 4, 0}, {1, 3, -1}, {1, 3, 32768}} {
		if _, _, err := encodeSensorInitial(squad, SensorInitialState{Squad: &SquadInitialState{AIObjective: ref}}); err == nil {
			t.Fatal("invalid objective reference accepted", ref)
		}
	}
	state := SensorInitialState{AIObjective: &AIObjectiveInitialState{TriggerRevision: 0x80000000}}
	if _, _, err := encodeSensorInitial(objective, state); err == nil {
		t.Fatal("overflowing AI objective field accepted")
	}
	state.AIObjective.TriggerRevision = 0
	if _, _, err := encodeSensorInitial(squad, state); err == nil {
		t.Fatal("AI objective annotation accepted on squad schema")
	}
	state.Squad = &SquadInitialState{AIObjective: StorySensorKey{1, 3, 0}}
	if _, _, err := encodeSensorInitial(objective, state); err == nil {
		t.Fatal("conflicting annotations accepted")
	}
}

// The independent808040b9 descriptor has24 optional seven-bit scalar entries.
// In native Z, the old zero-byte Lair entries consumed only29 of228 bits,
// terminating the scene before the following AI objectives and objects.
func assertCompleteAIObjectiveInitial(t *testing.T, record initialSensorRecord) {
	t.Helper()
	r := newBubbleReader(record.Data)
	reset, hasAuthority, hasVector := r.bit(), r.bit(), r.bit()
	if !reset || !hasAuthority || !hasVector {
		t.Fatal("AI objective lacks reset, authority or vector")
	}
	for i := range 24 {
		if !r.bit() || r.u(7) != 0 {
			t.Fatalf("AI objective entry%d is not present-zero", i)
		}
	}
	if !r.bit() || r.u(31) != 0 || r.bit() || r.err != nil || r.Position != record.Bits {
		t.Fatal("AI objective consumer cannot reach following record", r.Position, record.Bits, r.err)
	}
}

func TestLairCheckpointAIObjectiveRecordConsumption(t *testing.T) {
	t.Parallel()
	for _, scene := range []string{"aa58dac2", "e54193d4"} {
		body, err := generatedDevilsLairScene(scene)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for key, record := range records {
			if key.Variant == 3 {
				assertCompleteAIObjectiveInitial(t, record)
				found = true
			}
		}
		if !found {
			t.Fatal("checkpoint scene lacks AI objectives", scene)
		}
	}
}

func TestAIObjectiveOptionalScalarBounds(t *testing.T) {
	t.Parallel()
	auth, sense := "808004fa", "80800830"
	def := SensorInitialDefinition{Name: "objective", AuthSchema: &auth, SenseSchema: &sense}
	state := &AIObjectiveInitialState{}
	state.PolicyRevisions[1], state.PolicyRevisions[23] = resourcePointer(uint8(0)), resourcePointer(uint8(127))
	data, bits, err := encodeSensorInitial(def, SensorInitialState{AIObjective: state})
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(data)
	reset, hasAuthority, hasVector := r.bit(), r.bit(), r.bit()
	if !reset || !hasAuthority || !hasVector {
		t.Fatal("missing reset/authority/vector")
	}
	for i := range 24 {
		present := r.bit()
		if present != (i == 1 || i == 23) {
			t.Fatal("absent scalar changed presence", i)
		}
		if present {
			want := uint64(0)
			if i == 23 {
				want = 127
			}
			if got := r.u(7); got != want {
				t.Fatal("scalar value changed", i, got)
			}
		}
	}
	if !r.bit() || r.u(31) != 0 || r.bit() || r.err != nil || r.Position != bits {
		t.Fatal("optional scalar framing lost following fields")
	}
	state.PolicyRevisions[0] = resourcePointer(uint8(128))
	if _, _, err := encodeSensorInitial(def, SensorInitialState{AIObjective: state}); err == nil {
		t.Fatal("out-of-range seven-bit entry accepted")
	}
}
