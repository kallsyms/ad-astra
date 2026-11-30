package bap

import (
	"encoding/hex"
	"testing"
)

func TestWarmindPipeRoomNativeAdmission(t *testing.T) {
	t.Parallel()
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
