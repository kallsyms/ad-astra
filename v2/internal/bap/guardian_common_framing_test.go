package bap

import "testing"

// Native schema808008d0 (root011fe8b8, six optional roots) has no sensed
// schema. Follow the schema's actual consumed position, as client1df644 does;
// seeking by the advertised record length would hide an extra trailer bit.
func TestGuardianCommonRecordDoesNotTerminateFollowingTimer(t *testing.T) {
	t.Parallel()
	const owner = 0x20000000abcdef01
	common, n, err := initialMissionScoreboardRecord(owner, missionStats{Kills: 7, Primary: 3, Deaths: 1})
	if err != nil {
		t.Fatal(err)
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 15, 0}, common, n)
	if err != nil {
		t.Fatal(err)
	}
	timer, nt := inactivePlayerTimerRecord()
	body, err = checkpointAppendPlayers(checkpointTestAdmission(), body, []orderedInitialSensorRecord{{StorySensorKey{0x4786c0e0, 17, 2}, initialSensorRecord{timer, nt}}})
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(body)
	r.u(8)
	r.absent()
	r.u(32)
	r.bit()
	next := func(family, index, bits int) {
		t.Helper()
		if !r.bit() || r.u(32) != 0x4786c0e0 || r.u(7) != uint64(family+1) || r.u(16) != uint64(index+32768) || r.u(32) != uint64(bits) {
			t.Fatalf("record%d:%d was not reached at schema boundary, bit%d error%v", family, index, r.BitOffset(), r.err)
		}
	}
	next(15, 0, n)
	start := r.BitOffset()
	if r.u(2) != 3 || !r.bit() || r.u(5) != 1 || !r.bit() || r.u(64) != owner {
		t.Fatal("owned scoreboard header")
	}
	r.bit() // player boolean
	if !r.bit() {
		t.Fatal("missing statistics")
	}
	count := r.u(7)
	if count != 23 {
		t.Fatal("counter count", count)
	}
	for range count {
		if r.bit() {
			r.u(32)
		}
	}
	if !r.bit() || r.u(3) != 0 {
		t.Fatal("empty reward vector")
	}
	if !r.bit() || r.u(4) != 1 || !r.bit() || r.u(6) != 3 {
		t.Fatal("solo team vector")
	}
	r.absent() // team statistics
	for range 4 {
		r.absent()
	} // scoreboard roots2..5; NO sensed presence flag
	if consumed := r.BitOffset() - start; consumed != 862 || consumed != n {
		t.Fatalf("native schema consumed%d bits; advertised%d", consumed, n)
	}
	next(17, 2, 228)
	start = r.BitOffset()
	if r.u(2) != 3 {
		t.Fatal("timer reset/auth")
	}
	r.bit()
	for range 6 {
		r.u(32)
	}
	r.bit()
	r.u(32)
	if r.BitOffset()-start != nt || r.bit() || !r.padding() {
		t.Fatal("timer or stream tail malformed", r.err)
	}
}
