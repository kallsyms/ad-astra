package bap

import (
	"encoding/hex"
	"testing"
)

func TestWarmindPipeRoomNativeAdmission(t *testing.T) {
	bindings, err := warmindBindings()
	if err != nil {
		t.Fatal(err)
	}
	binding := bindings["pipe_room"]
	if binding.role != 1 || binding.key != (StorySensorKey{0x85639451, 1, 11}) {
		t.Fatal(binding)
	}
	// June16 primary C06 frames58476/401 and58514/421. The latter also
	// contains squad12, whose state3 must not be accepted as this gate.
	for _, tc := range []struct {
		body     string
		sequence uint32
		state    uint64
	}{
		{"0030ac728a20a002e0330000000340", 13, 4},
		{"0030ac728a20a002e1fe56000000096158e514414006405e810c00000000001300", 18, 2},
	} {
		body, _ := hex.DecodeString(tc.body)
		decoded, err := DecodeStorySense(body)
		if err != nil {
			t.Fatal(err)
		}
		matched := 0
		for _, record := range decoded.Records {
			event, ok := warmindPipeRoomEvent(1, "infiltrate_skywatch", binding, record)
			if !ok {
				continue
			}
			matched++
			if record.Sequence != tc.sequence || event.Data["state"] != tc.state {
				t.Fatal(record, event)
			}
			for _, bad := range []struct {
				role  int
				phase string
			}{{4, "infiltrate_skywatch"}, {1, "scan_amplifiers"}, {1, "defend_wave_1"}} {
				if _, ok := warmindPipeRoomEvent(bad.role, bad.phase, binding, record); ok {
					t.Fatal("accepted wrong role/phase", bad)
				}
			}
			for _, mutate := range []func(*StorySenseRecord){
				func(r *StorySenseRecord) { r.Sensor.Key++ }, func(r *StorySenseRecord) { r.Sensor.Index = 12 }, func(r *StorySenseRecord) { r.Sensor.Variant = 4 },
				func(r *StorySenseRecord) { r.Sequence = 0 }, func(r *StorySenseRecord) { r.NativeFields = nil }, func(r *StorySenseRecord) { r.NativeFields = map[int]uint64{7: 8} },
			} {
				copy := record
				mutate(&copy)
				if _, ok := warmindPipeRoomEvent(1, "infiltrate_skywatch", binding, copy); ok {
					t.Fatal("accepted unrelated record", copy)
				}
			}
		}
		if tc.state == 4 {
			record := decoded.Records[0]
			record.NativeFields = map[int]uint64{7: 3}
			if event, ok := warmindPipeRoomEvent(1, "infiltrate_skywatch", binding, record); !ok || event.Data["state"] != uint64(3) {
				t.Fatal("nonaction state must retain sequence", event)
			}
		}
		if matched != 1 {
			t.Fatal("native gate record missing", matched)
		}
	}
}

func TestWarmindPipeRoomNativeDoorProjection(t *testing.T) {
	rows := storyObjectiveRows["encounter.activate/warmind_pipe_room_door"]
	if len(rows) != 1 || rows[0] != (storyProjectionRow{1, 58520, 85}) {
		t.Fatal(rows)
	}
	parsed, err := parseSensorInitializationRecords(nativeInitialFrameForReplacement(t, 58520, 85))
	if err != nil {
		t.Fatal(err)
	}
	kept := 0
	for _, row := range parsed.Records {
		if !keepLiveMissionEffect(row.Key) {
			continue
		}
		kept++
		if row.Key != (StorySensorKey{0x85639451, 4, 0}) || row.Bits != 414 {
			t.Fatal(row.Key, row.Bits)
		}
		r := newBubbleReader(row.Data)
		reset, authority := r.bit(), r.bit()
		if !reset || !authority || r.u(32) != 0x80000001 || !r.bit() {
			t.Fatal("door generation/authority")
		}
		if r.u(32) != 0x811c9dc5 || r.u(7) != 0 || r.u(16) != 0x7fff {
			t.Fatal("door source reference")
		}
		if r.u(2) != 1 || !r.bit() || r.u(32) != 0x8080279a {
			t.Fatal("door dynamic argument")
		}
		for _, want := range []uint64{0x80000000, 0x80000000, 0x3f800000, 0x80000000, 0x80000000, 0, 0x80000001, 0x80000000, 0x3f800000} {
			if r.u(32) != want {
				t.Fatal("door raw argument differs from native")
			}
		}
		if r.bit() || r.err != nil || r.Position != row.Bits {
			t.Fatal("unexpected door schema tail", r.Position, row.Bits, r.err)
		}
	}
	if kept != 1 {
		t.Fatal("unexpected live effect record count", kept)
	}
}
