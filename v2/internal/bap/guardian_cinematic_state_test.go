package bap

import (
	"bytes"
	"encoding/hex"
	"math"
	"reflect"
	"testing"
)

func TestGuardianCinematicInitialRecordsCoverFilteredHardwareSensors(t *testing.T) {
	rows, err := loadGuardianRows()
	if err != nil {
		t.Fatal(err)
	}
	want := map[StorySensorKey]int{}
	_, _, err = filterSensorRecords(rows[guardianRow{3344, 624}].Body, func(k StorySensorKey) bool {
		if k.Key == 0x4786c0e0 && (k.Variant == 15 || k.Variant == 17 || k.Variant == 12 && k.Index != 5) {
			want[k]++
		}
		return true
	})
	if err != nil || len(want) != 17 {
		t.Fatalf("native initial records: %v %v", want, err)
	}
	bodies, err := guardianShipInitialRecordBodies(0x2000000012345678, missionStats{Kills: 9, Precision: 3, Deaths: 1})
	if err != nil {
		t.Fatal(err)
	}
	got := map[StorySensorKey]int{}
	for _, body := range bodies {
		if _, _, err := filterSensorRecords(body, func(k StorySensorKey) bool { got[k]++; return true }); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("initial state barrier: got %v want %v", got, want)
	}
}

func TestGuardianCinematicEmptySlotsMatchHardware(t *testing.T) {
	// May28 frame3344: all fifteen unassigned family12 records have this
	// identical initial authority. Remove only its optional sensed-state tail.
	native, _ := hex.DecodeString("dfffffffe04727714140000000000000000000000000010c17800ffffffff6ffffffff02393b8a0a00000000000000000000000000006000007fffffff00000000")
	want := append([]byte(nil), native[:31]...)
	setBit(want, 243, 0)
	for bit := 244; bit < 248; bit++ {
		setBit(want, bit, 0)
	}
	got, n := guardianEmptyPlayerRecord()
	if n != 244 || !bytes.Equal(got, want) {
		t.Fatalf("empty player %d %x, want %x", n, got, want)
	}
	want, _ = hex.DecodeString("c00000001ffffffff0000000100000001000000007f000000800000000")
	got, n = guardianInactiveTimerRecord()
	if n != 228 || !bytes.Equal(got, want) {
		t.Fatalf("inactive timer %d %x, want %x", n, got, want)
	}
}

func TestGuardianCinematicCommonStateUsesLiveIdentityAndCounters(t *testing.T) {
	const key = 0x2000000012345678
	body, n, err := guardianCommonPlayerRecord(key, missionStats{Kills: 9, Precision: 3, Deaths: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(body)
	if r.u(3) != 7 || r.u(5) != 1 || !r.bit() || r.u(64) != key {
		t.Fatal("missing initial player identity")
	}
	r.absent()
	if !r.bit() || r.u(7) != 23 {
		t.Fatal("missing initial statistics")
	}
	values := make([]float32, 23)
	for i := range values {
		if !r.bit() {
			t.Fatal("incomplete initial statistics")
		}
		values[i] = math.Float32frombits(uint32(r.u(32)))
	}
	if values[0] != 9 || values[18] != 3 || values[20] != 1 || values[22] != 1 || values[4] != float32(1.0/3) {
		t.Fatalf("wrong counters %v", values)
	}
	if !r.bit() || r.u(3) != 0 || !r.bit() || r.u(4) != 1 || !r.bit() || r.u(6) != 3 {
		t.Fatal("wrong reward/team initialization")
	}
	for range 6 {
		r.absent()
	}
	if r.BitOffset() != n || !r.padding() {
		t.Fatal("unexpected common-state tail")
	}
	if _, _, err := guardianCommonPlayerRecord(0, missionStats{}); err == nil {
		t.Fatal("accepted missing identity")
	}
}
