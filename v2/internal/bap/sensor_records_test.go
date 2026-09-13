package bap

import (
	"bytes"
	"strings"
	"testing"
)

func TestDarkWithinEffectsCannotReplayReferencePlayerStats(t *testing.T) {
	rows, err := loadStoryProjection()
	if err != nil {
		t.Fatal(err)
	}
	removed := 0
	for name, defs := range storyObjectiveRows {
		if !strings.Contains(name, "/dark_") {
			continue
		}
		for _, def := range defs {
			original := rows[def].Body
			filtered, _, err := filterSensorRecords(original, keepLiveMissionEffect)
			if err != nil {
				t.Fatalf("%s/%d: %v", name, def.frame, err)
			}
			_, n, err := filterSensorRecords(original, func(k StorySensorKey) bool { return !keepLiveMissionEffect(k) })
			if err != nil {
				t.Fatal(err)
			}
			removed += n
			replayed := 0
			_, _, err = filterSensorRecords(filtered, func(k StorySensorKey) bool {
				if !keepLiveMissionEffect(k) {
					replayed++
				}
				return true
			})
			if err != nil || replayed != 0 {
				t.Fatalf("reference stats retained: %s %v", name, err)
			}
			// Every other resource record, including unknown payloads, retains
			// its exact bits and its original order.
			again, _, err := filterSensorRecords(filtered, keepLiveMissionEffect)
			if err != nil || !bytes.Equal(filtered, again) {
				t.Fatal("unstable opaque records")
			}
			if n == 0 && !bytes.Equal(original, filtered) {
				t.Fatal("changed unrelated packet")
			}
		}
	}
	if removed == 0 {
		t.Fatal("reference fixture no longer exercises stats removal")
	}
}

func TestSensorFilterPreservesOpaqueRecordsAndRejectsMalformed(t *testing.T) {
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
