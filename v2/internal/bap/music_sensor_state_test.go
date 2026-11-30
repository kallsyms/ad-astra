package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestMusicAuthorityMatchesIndependentNativeDescriptors(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/music-family11-schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		ELFSHA256 string `json:"elf_sha256"`
		Schemas   []struct {
			Handle string
			Fields []struct {
				TypeID       int    `json:"type_id"`
				HasPresence  bool   `json:"has_presence"`
				NestedHandle uint32 `json:"nested_handle"`
				Aux0         uint32 `json:"aux0"`
				BitWidth     int    `json:"bit_width"`
			}
			ArrayWrapper *struct {
				Capacity    int `json:"capacity"`
				ChildStride int `json:"child_stride"`
			} `json:"array_wrapper"`
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.ELFSHA256 != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8" || len(fixture.Schemas) != 3 {
		t.Fatal("independent original1.24 descriptor provenance missing")
	}
	authority, vector, elements := fixture.Schemas[0], fixture.Schemas[1], fixture.Schemas[2]
	if authority.Handle != "80803116" || len(authority.Fields) != 1 || authority.Fields[0].TypeID != 1 ||
		authority.Fields[0].HasPresence || authority.Fields[0].NestedHandle != 0x80805cf5 ||
		vector.Handle != "80805cf5" || len(vector.Fields) != 2 || vector.Fields[0].TypeID != 5 ||
		vector.Fields[0].HasPresence || vector.Fields[0].BitWidth != 2 || vector.Fields[1].HasPresence ||
		vector.Fields[1].NestedHandle != 0x80805c64 || vector.Fields[1].Aux0 != 0x01000000 ||
		elements.Handle != "80805c64" || len(elements.Fields) != 1 || elements.Fields[0].TypeID != 9 ||
		elements.Fields[0].HasPresence || elements.Fields[0].BitWidth != 32 || elements.ArrayWrapper == nil ||
		elements.ArrayWrapper.Capacity != 3 || elements.ArrayWrapper.ChildStride != 4 {
		t.Fatal("typed music layout differs from the independently exported descriptors")
	}
	for _, arguments := range [][]uint32{{0}, {1, 0xffffffff}, {0x7fffffff, 0x80000000, 0xffffffff}} {
		record, err := (MusicSensorState{Arguments: arguments}).record(false)
		if err != nil {
			t.Fatal(err)
		}
		// Decode with the independently exported widths. There is no optional
		// argument/entry bit, signed bias, clock or marker to consume.
		r := newBubbleReader(record.Data)
		if r.bit() || !r.bit() {
			t.Fatal("music authority lost its ordinary envelope")
		}
		count := int(r.u(vector.Fields[0].BitWidth))
		var decoded []uint32
		for range count {
			decoded = append(decoded, uint32(r.u(elements.Fields[0].BitWidth)))
		}
		if r.err != nil || r.Position != record.Bits || count != len(arguments) ||
			!slices.Equal(decoded, arguments) || !r.padding() {
			t.Fatal("music record disagrees with the native schema", arguments, decoded, record)
		}
	}
}

func TestMusicAuthorityCountAndUnsignedWireBoundaries(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		arguments []uint32
		bits      int
		hex       string
	}{
		{[]uint32{0x12345678}, 36, "5123456780"},
		{[]uint32{1, 0xffffffff}, 68, "600000001ffffffff0"},
		{[]uint32{0x7fffffff, 0x80000000, 0xffffffff}, 100, "77fffffff80000000ffffffff0"},
	} {
		record, err := (MusicSensorState{Arguments: test.arguments}).record(false)
		if err != nil || record.Bits != test.bits || hex.EncodeToString(record.Data) != test.hex {
			t.Fatal("music count/unsigned representation changed", test, record, err)
		}
		reset, err := (MusicSensorState{Arguments: test.arguments}).record(true)
		if err != nil || reset.Bits != record.Bits {
			t.Fatal(err)
		}
		reset.Data[0] ^= 0x80
		if !slices.Equal(record.Data, reset.Data) {
			t.Fatal("reset policy changed the mandatory music vector")
		}
	}
	for _, arguments := range [][]uint32{nil, {}, {0, 0, 0, 0}} {
		if _, err := (MusicSensorState{Arguments: arguments}).record(false); err == nil {
			t.Fatal("unsafe empty or oversized music vector accepted", arguments)
		}
	}

}

// readMusicSensorRecord also accepts a historical count-zero authority for
// inspection. Such a record does not establish cleared native argument slots
// and cannot be re-emitted through MusicSensorState.record as a stop.
func readMusicSensorRecord(record initialSensorRecord) (MusicSensorState, error) {
	r := newBubbleReader(record.Data)
	r.bit()
	if !r.bit() {
		return MusicSensorState{}, fmt.Errorf("music authority absent")
	}
	count := int(r.u(2))
	state := MusicSensorState{Arguments: make([]uint32, count)}
	for index := range state.Arguments {
		state.Arguments[index] = uint32(r.u(32))
	}
	if r.err != nil || r.Position != record.Bits || !r.padding() {
		return MusicSensorState{}, fmt.Errorf("invalid music authority extent")
	}
	return state, nil
}

func TestMusicCompleteCommandsResetSchemaWithoutInventingPlaybackState(t *testing.T) {
	t.Parallel()
	// The family-independent initial_pending branch at001df820 redirects a
	// non-reset first authority into throwaway storage. The September17 native
	// reset fixture pins this path in the same original ELF as the F11 schema.
	state := MusicSensorState{Arguments: []uint32{0}}
	record, err := missionCommandRecord(state, false)
	if err != nil || bitAt(record.Data, 0) != 1 {
		t.Fatal("complete music command lost the common full authority reset", record, err)
	}
	decoded, err := readMusicSensorRecord(record)
	if err != nil || !slices.Equal(decoded.Arguments, state.Arguments) {
		t.Fatal("schema reset changed the configured vector", decoded, err)
	}
	// Count zero can be inspected, but cannot masquerade as an explicit stop.
	empty, err := readMusicSensorRecord(initialSensorRecord{Data: []byte{0x40}, Bits: 4})
	if err != nil || len(empty.Arguments) != 0 {
		t.Fatal("historical zero count was misread as a lifecycle value", empty, err)
	}
	if _, err := empty.record(false); err == nil {
		t.Fatal("historical empty vector was reused as a reliable stop")
	}
}

func TestMusicInspectionRejectsAbsentTruncatedAndTrailingAuthority(t *testing.T) {
	t.Parallel()
	for _, record := range []initialSensorRecord{
		{Data: []byte{0}, Bits: 2},
		{Data: []byte{0x50}, Bits: 4},
		{Data: []byte{0x50, 0, 0, 0, 0}, Bits: 37},
		{Data: []byte{0x50, 0, 0, 0, 1}, Bits: 36},
	} {
		if _, err := readMusicSensorRecord(record); err == nil {
			t.Fatal("invalid music record accepted", record)
		}
	}
}
