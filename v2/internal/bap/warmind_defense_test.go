package bap

import (
	"encoding/hex"
	"testing"
)

func TestWarmindArrayNativeDestruction(t *testing.T) {
	t.Parallel()
	// June16 primary60744 (destruction),60752 (server-acknowledged state).
	for _, tc := range []struct {
		body string
		want bool
	}{
		{"0030ac728a21600c300000002800000000000000100000000000000010", true},
		{"0030ac728a21600c300000004800000000000000100000000000000014", false},
	} {
		b, _ := hex.DecodeString(tc.body)
		d, e := DecodeStorySense(b)
		if e != nil || len(d.Records) != 1 {
			t.Fatalf("native array: %+v %v", d, e)
		}
		if _, ok := warmindDefenseEvent(d.Records[0]); ok != tc.want {
			t.Fatalf("wrong event for %+v", d.Records[0])
		}
		for n := range len(b) {
			if _, e := DecodeStorySense(b[:n]); e == nil {
				t.Fatalf("accepted truncated array %d", n)
			}
		}
		if tc.want {
			original := d.Records[0]
			for _, mutate := range []func(*StorySenseRecord){
				func(r *StorySenseRecord) { r.Sensor.Key++ }, func(r *StorySenseRecord) { r.Sensor.Index = 47 },
				func(r *StorySenseRecord) { r.Sequence = 0 }, func(r *StorySenseRecord) { r.Enabled = true },
				func(r *StorySenseRecord) { r.Words[0] = 2 }, func(r *StorySenseRecord) { r.Values = []StoryValue{{Schema: 0xffffffff}} },
			} {
				r := original
				mutate(&r)
				if _, ok := warmindDefenseEvent(r); ok {
					t.Fatalf("accepted unrelated array state %+v", r)
				}
			}
		}
	}
}

func TestWarmindDefenseSquadScope(t *testing.T) {
	t.Parallel()
	for _, index := range []int{30, 31, 32, 33, 35, 37, 38, 39, 40, 42} {
		for state := uint64(0); state < 8; state++ {
			r := StorySenseRecord{Sensor: StorySensorKey{0x85639451, 1, index}, Sequence: 3, NativeFields: map[int]uint64{7: state}}
			e, ok := warmindDefenseEvent(r)
			if !ok || e.Type != "warmind.squad.state" || e.Data["index"] != index || e.Data["state"] != state {
				t.Fatalf("squad %+v: %+v %v", r, e, ok)
			}
		}
	}
	for _, index := range []int{20, 26, 34, 36, 44, 48} {
		r := StorySenseRecord{Sensor: StorySensorKey{0x85639451, 1, index}, Sequence: 3, NativeFields: map[int]uint64{7: 2}}
		if _, ok := warmindDefenseEvent(r); ok {
			t.Fatalf("unrelated squad %d", index)
		}
	}
	r := StorySenseRecord{Sensor: StorySensorKey{0x85639451, 1, 30}, Sequence: 3}
	if _, ok := warmindDefenseEvent(r); ok {
		t.Fatal("absent scalar treated as clear")
	}
	r.NativeFields = map[int]uint64{7: 8}
	if _, ok := warmindDefenseEvent(r); ok {
		t.Fatal("out-of-range squad state accepted")
	}
}
