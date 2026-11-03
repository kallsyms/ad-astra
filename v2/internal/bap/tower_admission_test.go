package bap

import (
	"math"
	"testing"
)

func TestTowerAdmissionUsesOwnedPlayersWithoutCaptureFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	characters := [20]uint64{0x2000000099999901, 0, 0x20000000abcdef02}
	body, err := towerBubbleSensorSnapshot(24, characters)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for slot := range 30 {
		record, ok := records[StorySensorKey{0x40aebf90, 12, slot + 4}]
		if !ok {
			t.Fatalf("missing player initializer%d", slot)
		}
		p, err := parsePlayerSensorRecord(record)
		if err != nil {
			t.Fatal(err)
		}
		var want uint64
		if slot < len(characters) {
			want = characters[slot]
		}
		if p.Authority == nil || p.Authority.CharacterKey != want || p.Sense == nil || p.Sense.State == nil || p.Sense.State.CharacterKey != 0 || p.Sense.Sequence != 0 {
			t.Fatalf("incorrect owned/reset state for slot%d: %+v", slot, p)
		}
	}
	board, _, err := parseActivityScoreboard(records[StorySensorKey{0x40aebf90, 15, 0}])
	if err != nil {
		t.Fatal(err)
	}
	if board.Players == nil || len(*board.Players) != 2 || *(*board.Players)[0].CharacterKey != characters[0] || *(*board.Players)[1].CharacterKey != characters[2] {
		t.Fatal("scoreboard did not use owned roster")
	}
	if board.ClockReference != nil {
		t.Fatal("unowned captured reference was initialized")
	}
}

func TestPlayerAdmissionRejectsMalformedAndOverCapacityState(t *testing.T) {
	state := initialPlayerSensorState(123)
	for _, mutate := range []func(*PlayerSensorState){func(p *PlayerSensorState) { p.Adjustments = make([]PlayerAdjustment, 5) }, func(p *PlayerSensorState) { p.ObjectTokens = make([]uint32, 9) }, func(p *PlayerSensorState) { p.Team = 61 }, func(p *PlayerSensorState) { p.Core.Unknown0B = 7 }} {
		p := state
		mutate(&p)
		if _, err := (PlayerSensorRecord{Authority: &p}).marshal(); err == nil {
			t.Fatal("accepted invalid native value")
		}
	}
	record, err := (PlayerSensorRecord{Reset: true, Authority: &state}).marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []initialSensorRecord{{record.Data[:len(record.Data)-1], record.Bits}, {append(append([]byte(nil), record.Data...), 0), record.Bits + 8}, {record.Data, record.Bits - 1}} {
		if _, err := parsePlayerSensorRecord(bad); err == nil {
			t.Fatal("accepted invalid record extent")
		}
	}
}

func TestScoreboardPlayerProjectionPreservesOwnedStatistics(t *testing.T) {
	owner, removed, newcomer := uint64(100), uint64(200), uint64(300)
	oldPlayers := []ActivityScoreboardPlayer{{CharacterKey: &owner, Statistics: zeroScoreboardStatistics(23)}, {CharacterKey: &removed, Statistics: zeroScoreboardStatistics(23)}}
	*(*oldPlayers[0].Statistics)[0] = 7
	*(*oldPlayers[1].Statistics)[0] = 99
	totals := zeroScoreboardStatistics(20)
	*(*totals)[0] = 106
	record, err := (ActivityScoreboard{Players: &oldPlayers, Unknown43D4: totals}).marshal(true)
	if err != nil {
		t.Fatal(err)
	}
	data, bits, err := towerCommonPlayers(record.Data, record.Bits, [20]uint64{newcomer, owner}, false)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := parseActivityScoreboard(initialSensorRecord{data, bits})
	if err != nil {
		t.Fatal(err)
	}
	players := *out.Players
	if len(players) != 2 || *players[0].CharacterKey != newcomer || *(*players[0].Statistics)[0] != 0 || *players[1].CharacterKey != owner || *(*players[1].Statistics)[0] != 7 || out.Unknown43D4 == nil || *(*out.Unknown43D4)[0] != 106 {
		t.Fatal("player projection leaked another player's stats or lost current state")
	}
}

func TestScoreboardTeamVectorsKeepAllEntries(t *testing.T) {
	a, b := int8(0), int8(1)
	stats := zeroScoreboardStatistics(12)
	*(*stats)[11] = 42
	teams := []ActivityScoreboardTeam{{Team: &a, Statistics: stats}, {Team: &b, Statistics: zeroScoreboardStatistics(0)}}
	record, err := (ActivityScoreboard{Teams: &teams}).marshal(true)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _, err := parseActivityScoreboard(record)
	if err != nil {
		t.Fatal(err)
	}
	if len(*parsed.Teams) != 2 || len(*(*parsed.Teams)[0].Statistics) != 12 || *(*(*parsed.Teams)[0].Statistics)[11] != 42 || *(*parsed.Teams)[1].Team != 1 {
		t.Fatal("team array lost a later element")
	}
	tooMany := zeroScoreboardStatistics(13)
	teams[0].Statistics = tooMany
	if _, err := (ActivityScoreboard{Teams: &teams}).marshal(true); err == nil {
		t.Fatal("accepted oversized team statistics")
	}
}

func TestAdmissionControllerBounds(t *testing.T) {
	if _, err := (CinematicSensorState{Unknown18: make([]uint64, 17)}).record(true); err == nil {
		t.Fatal("cinematic participant overflow")
	}
	if _, err := (ActivityLifetimeState{SpawnOverrideSlice: 1023}).record(true); err == nil {
		t.Fatal("lifetime index overflow")
	}
	if _, err := (NewUserExperienceState{Entries: make([]*NewUserExperienceEntry, 33)}).record(true); err == nil {
		t.Fatal("NUX entry overflow")
	}
	if _, err := (NewUserExperienceState{Unknown284: make([]*uint32, 17)}).record(true); err == nil {
		t.Fatal("NUX scalar overflow")
	}
	// Exercise later sparse entries and the independent sensed framing against
	// native schema metadata, including the previously missing32/16 cardinalities.
	nux := NewUserExperienceState{Entries: make([]*NewUserExperienceEntry, 32), Unknown284: make([]*uint32, 16)}
	nux.Entries[31] = &NewUserExperienceEntry{Unknown00: 2, Unknown01: 3, DefinitionHash: 123, Unknown10: 1}
	value := uint32(math.MaxUint32)
	nux.Unknown284[15] = &value
	record, err := nux.record(true)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(record.Data)
	r.u(2)
	if _, err := scanSelectedSchema(r, 0x80802aef, -1, 0); err != nil {
		t.Fatal(err)
	}
	if r.Position != record.Bits-41 {
		t.Fatal("native NUX vectors did not consume all entries", r.Position, record.Bits)
	}
}
