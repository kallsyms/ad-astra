package bap

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Independently follow the native schema prefix through field5, including
// optional arrays that the generated initializer intentionally leaves absent.
func squadMemberPrefix(t *testing.T, data []byte) (*[]int16, *uint32, int) {
	t.Helper()
	r := newBubbleReader(data)
	reset, authority := r.bit(), r.bit()
	if !reset || !authority {
		t.Fatal("missing reset or authority")
	}
	for range 2 { // fields0/1 references
		if r.bit() {
			r.u(32)
			r.u(7)
			r.u(16)
		}
	}
	if r.bit() { // field2: counted signed32 arguments
		for count := r.u(3); count > 0; count-- {
			r.u(32)
		}
	}
	var counts *[]int16
	if r.bit() {
		values := make([]int16, int(r.u(4)))
		for i := range values {
			values[i] = int16(uint16(r.u(16)) ^ 0x8000)
		}
		counts = &values
	}
	if r.bit() { // field4: four mandatory enum values
		r.u(2)
		r.u(2)
		r.u(2)
		r.u(3)
	}
	var field5 *uint32
	if r.bit() {
		value := uint32(r.u(31))
		field5 = &value
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	return counts, field5, r.Position
}

func TestSquadMemberDemandMatchesNativeDock(t *testing.T) {
	t.Parallel()
	parsed, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, 3640, 0))
	if err != nil {
		t.Fatal(err)
	}
	native := make(map[StorySensorKey]initialSensorRecord)
	for _, row := range parsed.Records {
		native[row.Key] = row.initialSensorRecord
	}
	scene, err := packageScene("restoration", "d3ee6535")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		index  int
		counts []int16
	}{{5, []int16{3, 2}}, {6, []int16{2, 2}}} {
		key := StorySensorKey{0x7556a7bb, 1, tc.index}
		var def SensorInitialDefinition
		for _, candidate := range scene.Sensors {
			k, _ := candidate.sensorKey()
			if k == key {
				def = candidate
			}
		}
		one := uint32(1)
		state := SensorInitialState{Squad: &SquadInitialState{
			AIObjective: StorySensorKey{0x7556a7bb, 3, 0}, DesiredMemberCounts: &tc.counts, Generation: &one,
		}}
		data, bits, err := encodeSensorInitial(def, state)
		if err != nil {
			t.Fatal(err)
		}
		counts, field5, end := squadMemberPrefix(t, data)
		wantCounts, wantField5, _ := squadMemberPrefix(t, native[key].Data)
		if counts == nil || field5 == nil || !reflect.DeepEqual(*counts, tc.counts) || *field5 != 1 ||
			!reflect.DeepEqual(counts, wantCounts) || !reflect.DeepEqual(field5, wantField5) {
			t.Fatalf("%v member demand differs from native", key)
		}
		r := newBubbleReader(data)
		r.Position = end
		if r.u(9) != 0 || r.u(2) != 1 || r.u(3) != 1 || r.bit() || r.bit() || r.err != nil || r.Position != bits {
			t.Fatal("opaque fields or sensed state were not left absent")
		}
	}
}

func TestSquadMemberDemandOptionalAndBounds(t *testing.T) {
	t.Parallel()
	auth, sense := "8080071e", "80800357"
	def := SensorInitialDefinition{Name: "squad", AuthSchema: &auth, SenseSchema: &sense}
	ref := StorySensorKey{1, 3, 0}
	for _, tc := range []struct {
		name   string
		counts *[]int16
		field5 *uint32
	}{
		{"omitted", nil, nil},
		{"explicit-empty-and-zero", &[]int16{}, new(uint32)},
		{"maximum-counts", &[]int16{32767, 0, 1, 2, 3, 4, 5, 6}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := SensorInitialState{Squad: &SquadInitialState{AIObjective: ref, DesiredMemberCounts: tc.counts, Generation: tc.field5}}
			raw, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			var decoded SensorInitialState
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatal(err)
			}
			data, bits, err := encodeSensorInitial(def, decoded)
			if err != nil {
				t.Fatal(err)
			}
			counts, field5, _ := squadMemberPrefix(t, data)
			if !reflect.DeepEqual(counts, tc.counts) || !reflect.DeepEqual(field5, tc.field5) {
				t.Fatal("absence/explicit zero changed")
			}
			if tc.name == "omitted" && bits != 79 {
				t.Fatal("existing binding-only wire changed")
			}
		})
	}
	overflow := uint32(0x80000000)
	for _, state := range []*SquadInitialState{
		{AIObjective: ref, DesiredMemberCounts: &[]int16{-1}},
		{AIObjective: ref, DesiredMemberCounts: &[]int16{0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{AIObjective: ref, Generation: &overflow},
	} {
		if _, _, err := encodeSensorInitial(def, SensorInitialState{Squad: state}); err == nil {
			t.Fatal("invalid member annotation accepted")
		}
	}
}
