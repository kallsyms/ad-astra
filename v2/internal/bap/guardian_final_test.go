package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"math"
	"testing"
)

func TestGuardianShipRefreshUsesC11NotMembershipAck(t *testing.T) {
	s := &Session{restorationSent: map[string]bool{"guardian-effect/ship-ready": true}}
	// Live N frame8910: C11 carries membership revision60 and content13.
	body, _ := hex.DecodeString("0000003c8000000d")
	handled, err := s.handleGuardianFinalLoad(context.Background(), SelectedAccountRequest{Kind: SAActivityClientRequestRefresh}, body)
	if err != nil || !handled || s.guardianShipContentOrdinal == nil || *s.guardianShipContentOrdinal != 13 {
		t.Fatalf("C11 admission: handled=%v ordinal=%v error=%v", handled, s.guardianShipContentOrdinal, err)
	}
	other, _ := hex.DecodeString("0000003d8000000e")
	handled, err = s.handleGuardianFinalLoad(context.Background(), SelectedAccountRequest{Kind: SAMembershipAcknowledgement}, other)
	if err != nil || handled || *s.guardianShipContentOrdinal != 13 {
		t.Fatalf("C24 changed content ordinal: %v %v", handled, err)
	}
	// An unload refresh invalidates the previous content ordinal.
	unload, _ := hex.DecodeString("000000387fffffff")
	_, err = s.handleGuardianFinalLoad(context.Background(), SelectedAccountRequest{Kind: SAActivityClientRequestRefresh}, unload)
	if err != nil || s.guardianShipContentOrdinal != nil {
		t.Fatalf("unload retained content ordinal: %v", err)
	}
}

func TestGuardianShipAdmissionWaitsForIndependentInputs(t *testing.T) {
	ordinal := int32(13)
	for _, s := range []*Session{
		{},
		{guardianShipContentOrdinal: &ordinal},
		{guardianPlayerCore: make([]byte, 9)},
	} {
		if err := s.sendGuardianShipPlayer(context.Background(), SelectedAccountRequest{}); err != nil {
			t.Fatalf("incomplete admission closed session: %v", err)
		}
	}
	// Snapshot before C11, still awaiting C06: C11 must be accepted without
	// consulting the database or emitting a partially initialized player.
	s := &Session{restorationSent: map[string]bool{"guardian-effect/ship-ready": true, "guardian-ship-snapshot": true}}
	body, _ := hex.DecodeString("0000003c8000000d")
	if _, err := s.handleGuardianFinalLoad(context.Background(), SelectedAccountRequest{Kind: SAActivityClientRequestRefresh}, body); err != nil {
		t.Fatal(err)
	}
}

func TestGuardianShipPlayerMatchesNativeAdmissionWithoutBorrowingIdentity(t *testing.T) {
	// May28 activity3361/629, family12:5; auth only, without its clock record.
	want, _ := hex.DecodeString("e00000036047277172420026b650200000000ef35ec8010c17801000000000")
	r := newBubbleReader(want)
	r.u(2)
	core := readOpaqueBits(r, 72)
	got, n, err := buildGuardianShipPlayer(core, 13, 0x200000000ef35ec8, math.Float32frombits(0x4004d6ca))
	if err != nil || n != 244 || !bytes.Equal(got, want) {
		t.Fatalf("native admission: %x %d %v", got, n, err)
	}
	got, _, err = buildGuardianShipPlayer(core, 17, 0x20000000abcdef01, 1.25)
	if err != nil || readMSBUintBits(got, 2, 32) != 0x80000011 || readMSBUintBits(got, 112, 64) != 0x20000000abcdef01 || readMSBUintBits(got, 77, 32) != uint64(math.Float32bits(1.25)) {
		t.Fatalf("live projection: %x %v", got, err)
	}
}

func TestGuardianShipCinematicRebasesCaptureStartToLiveClock(t *testing.T) {
	rows, err := loadGuardianRows()
	if err != nil {
		t.Fatal(err)
	}
	body := append([]byte(nil), rows[guardianRow{3373, 636}].Body...)
	writeMSBUintBits(body, 9, 32, 90000)
	got, err := guardianCinematicStartClock(body)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(got)
	r.u(8)
	r.bit()
	r.u(32)
	r.bit()
	found := false
	for r.bit() && r.err == nil {
		key, family, index, n := r.u(32), r.u(7), r.u(16), r.u(32)
		if key == 0x992bb471 && family == 7 && index == 32797 {
			found = true
			if readMSBUintBits(got, r.BitOffset()+2, 32) != uint64(89999^0x80000000) {
				t.Fatal("stale cinematic start")
			}
		}
		readOpaqueBits(r, int(n))
	}
	if !found || !r.padding() {
		t.Fatal("missing cinematic")
	}
	for i := range len(body) {
		if _, err := guardianCinematicStartClock(body[:i]); err == nil {
			t.Fatalf("accepted truncation%d", i)
		}
	}
}

func TestGuardianShipLoadMatchesHardware(t *testing.T) {
	// May28 frames3291,3295,3355,3365: requested, loading, loaded, idle.
	for _, tc := range []struct {
		state int8
		body  string
	}{
		{1, "0030000000080c6a811c9dc5"},
		{2, "00300000000c0c6a811c9dc5"},
		{3, "0030000000100c6a811c9dc5"},
		{0, "0030000000040c6a811c9dc5"},
	} {
		want, err := hex.DecodeString(tc.body)
		if err != nil {
			t.Fatal(err)
		}
		if got := guardianShipLoad(tc.state); !bytes.Equal(got, want) {
			t.Fatalf("phase %d: got %x want %x", tc.state, got, want)
		}
	}
}

func TestGuardianShipClientGoalPhases(t *testing.T) {
	// May28 client3313/1781,3343/1791,3359/1794.
	for _, tc := range []struct {
		body  string
		phase int8
	}{
		{"60635408e4ee2c0001fca0", 2}, {"80635408e4ee2c0001fca0", 3}, {"20635408e4ee2c0001fca0", 0},
	} {
		data, _ := hex.DecodeString(tc.body)
		got, err := decodeGuardianShipGoal(data)
		if err != nil || got != tc.phase {
			t.Fatalf("goal %s: %d %v", tc.body, got, err)
		}
		for n := range len(data) {
			if _, err := decodeGuardianShipGoal(data[:n]); err == nil {
				t.Fatalf("accepted truncated goal at %d", n)
			}
		}
		data[3] ^= 1
		if _, err := decodeGuardianShipGoal(data); err == nil {
			t.Fatal("accepted foreign scene hash")
		}
	}
}
