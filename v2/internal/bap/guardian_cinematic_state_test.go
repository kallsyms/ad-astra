package bap

import (
	"math"
	"testing"
)

func TestGuardianCinematicCommonStateUsesLiveIdentityAndCounters(t *testing.T) {
	t.Parallel()
	const key = 0x2000000012345678
	body, n, err := initialMissionScoreboardRecord(key, missionStats{Kills: 9, Precision: 3, Deaths: 1})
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
	for range 5 {
		r.absent()
	}
	if r.BitOffset() != n || !r.padding() {
		t.Fatal("unexpected common-state tail")
	}
	if _, _, err := initialMissionScoreboardRecord(0, missionStats{}); err == nil {
		t.Fatal("accepted missing identity")
	}
}
