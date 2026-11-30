package bap

import (
	"bytes"
	"testing"
)

func TestSensorFilterPreservesOpaqueRecordsAndRejectsMalformed(t *testing.T) {
	t.Parallel()
	f := loadSelectedAccountBurstFixtureForTest(t, "mothyards-primary-scene")
	var source []byte
	for _, r := range f.Responses {
		if r.RowKind == 5 && len(r.Body) == 4054 {
			source = r.Body
		}
	}
	if source == nil {
		t.Fatal("missing reference scene")
	}
	want := map[uint32]bool{0x4786c0e0: true}
	body, count, err := filterSensorRecordKeys(source, want)
	if err != nil || count != 21 {
		t.Fatalf("filter: %d %v", count, err)
	}
	same, n, err := filterSensorRecordKeys(body, want)
	if err != nil || n != 21 || !bytes.Equal(same, body) {
		t.Fatal("filter changed retained records")
	}
	// Compare each retained record's full serialized identifier and opaque bits
	// with the original by retaining all original resource families.
	all := map[uint32]bool{0x4786c0e0: true, 0x8bd80dbe: true, 0xff4a0c1a: true, 0x41d61614: true, 0xbdf3e29c: true, 0x51f665ba: true, 0x6071a5f0: true}
	same, n, err = filterSensorRecordKeys(source, all)
	if err != nil || n != 56 || !bytes.Equal(source, same) {
		t.Fatal("opaque serializer round trip differs")
	}
	for _, bad := range [][]byte{nil, source[:len(source)-1], append(append([]byte(nil), source...), 1)} {
		if _, _, err := filterSensorRecordKeys(bad, want); err == nil {
			t.Fatal("malformed scene accepted")
		}
	}
}

// The native countdown expires alongside controller state6 ->7. Timer zero
// alone leaves the client in-world, as the first live completion demonstrated.
func TestMissionResultsRetainControllerTransitionWithoutCapturedClock(t *testing.T) {
	t.Parallel()
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		frame, size int
		state       uint64
	}{
		{"results.prepare/dark_within", 51422, 68, 7},
		{"results.present/dark_within", 53386, 107, 8},
	} {
		body := rows[storyProjectionRow{1, tc.frame, tc.size}].Body
		filtered, _, err := filterSensorRecords(body, keepLiveMissionEffect)
		if err != nil {
			t.Fatal(err)
		}
		r := newBubbleReader(filtered)
		r.u(42)
		found := false
		for r.bit() {
			key, family, index, n := r.u(32), r.u(7)-1, r.u(16)-32768, r.u(32)
			start := r.BitOffset()
			if key == 0x4786c0e0 && family == 16 && index == 3 {
				if n != 407 || readMSBUintBits(filtered, start+2, 4) != tc.state {
					t.Fatalf("%s controller state", tc.name)
				}
				found = true
			}
			if key == 0x4786c0e0 && (family == 15 || family == 17) {
				t.Fatal("replayed mission clock/statistics")
			}
			for ; n > 0; n-- {
				r.bit()
			}
		}
		if !found {
			t.Fatal("missing results controller")
		}
	}
}

// Filtering removes records by identity without imposing initialization rules
// on opaque records. Preserve repeated identities and unknown/empty payloads.
func TestSensorFilterRetainsOpaqueFramingPolicy(t *testing.T) {
	t.Parallel()
	var source SchemaBitWriter
	source.WriteUint(7, 8)
	source.WriteBit(false)
	source.WriteUint(123, 32)
	source.WriteBit(false)
	for _, extent := range []int{0, 3} {
		source.WriteBit(true)
		source.WriteUint(0x12345678, 32)
		source.WriteUint(127, 7) // Unknown family, still valid opaque framing.
		source.WriteUint(0, 16)  // Biased negative index is not an initializer slot.
		source.WriteUint(uint64(extent), 32)
		if extent != 0 {
			source.WriteUint(5, extent)
		}
	}
	source.WriteBit(false)
	body := source.Bytes()
	got, count, err := filterSensorRecordKeys(body, map[uint32]bool{0x12345678: true})
	if err != nil || count != 2 || !bytes.Equal(got, body) {
		t.Fatalf("opaque records changed: count=%d err=%v", count, err)
	}
	if _, err := parseSensorInitializationRecords(body); err == nil {
		t.Fatal("initialization accepted opaque-only identities")
	}
	withOwnership, err := marshalSensorStream(SensorStreamHeader{Ownership: &SensorOwnershipDelta{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := filterSensorRecordKeys(withOwnership, nil); err == nil {
		t.Fatal("filter accepted inline ownership")
	}
}
