package bap

import (
	"context"
	"encoding/binary"
	"reflect"
	"testing"
)

func guardianCoreForTest(t *testing.T) *selectedAccountCore {
	t.Helper()
	join := SelectedAccountJoin{ServiceToken: 0xdeadbeef01020304, Identity: SelectedAccountJoinIdentity{CharacterKey: 0xfedcba9876543210}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var token [8]byte
	binary.BigEndian.PutUint64(token[:], join.ServiceToken)
	session := &Session{role: "activity"}
	if _, err := session.admitSelectedAccountCore(context.Background(), NewSelectedAccountRequest(token, SAJoinRequest, body, 0), guardianActivity); err != nil {
		t.Fatal(err)
	}
	return session.selectedCore
}

func TestGuardianSceneReentryRetainsOwnedEncounterAndStatistics(t *testing.T) {
	t.Chdir(t.TempDir())
	core := guardianCoreForTest(t)
	for _, index := range []int32{113, 112, 24, 96, 104, 105} {
		if _, err := core.destinationSensorSnapshot(index, true); err != nil {
			t.Fatalf("scene %d: %v", index, err)
		}
		core.Published = true
	}
	key := StorySensorKey{0x062dd95d, 1, 8}
	before, ok := core.MissionAuthority[key].(SquadSensorState)
	if !ok {
		t.Fatal("missing Dock squad")
	}
	before.DesiredMemberCounts = resourcePointer([]int16{0, 0})
	core.MissionAuthority[key] = before
	board, err := missionScoreboard(core.Join.Identity.CharacterKey, missionStats{Kills: 17, Precision: 4, Primary: 8, Deaths: 2}, true)
	if err != nil {
		t.Fatal(err)
	}
	core.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}] = board
	for _, reset := range []bool{false, true} {
		body, err := core.destinationSensorSnapshot(104, reset)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(body)
		if err != nil {
			t.Fatal(err)
		}
		board, wasReset, err := parseActivityScoreboard(records[StorySensorKey{0x4786c0e0, 15, 0}])
		if err != nil {
			t.Fatal(err)
		}
		values := *(*board.Players)[0].Statistics
		if wasReset || *values[0] != 17 || *values[18] != 4 || *values[22] != 2 {
			t.Fatal("refresh lost live counters")
		}
		if !reflect.DeepEqual(core.MissionAuthority[key], before) {
			t.Fatal("reentry restarted squad")
		}
	}
	fresh := guardianCoreForTest(t)
	freshBoard, ok := fresh.MissionAuthority[StorySensorKey{0x4786c0e0, 15, 0}].(ActivityScoreboard)
	if !ok || freshBoard.Players == nil || len(*freshBoard.Players) != 1 {
		t.Fatal("new admission lacks its own scoreboard")
	}
	for _, value := range *(*freshBoard.Players)[0].Statistics {
		if value != nil && *value != 0 {
			t.Fatal("new admission inherited mission counters")
		}
	}
}

func TestGuardianCinematicsScopeSerialsToSensorAndAdmission(t *testing.T) {
	core := guardianCoreForTest(t)
	core.Published = true
	core.Load.GoalPhase = 0
	core.Senses = map[StorySensorKey]StorySenseRecord{{0x4786c0e0, 12, 5}: {PlayerState: &PlayerSensorState{Core: PlayerCore{ContentOrdinal: 14, Unknown08: true, Unknown09: true, Unknown0A: true}}}}
	if changed, err := core.advanceGuardianIntro(91); err != nil || !changed {
		t.Fatal("ready intro did not start", err)
	}
	key := core.Guardian.MovieKeys[0]
	event := CinematicIncident{SensorIncidentContext: SensorIncidentContext{Header: SensorIncidentHeader{Serial: 7, Subject: IncidentSubject{Kind: 1, Key: core.Join.Identity.CharacterKey}}, Player: SensorIncidentPlayer{CharacterKey: core.Join.Identity.CharacterKey}, Sensor: SensorReference{key.Key, int8(key.Variant), int16(key.Index)}}}
	if changed, _ := core.observeGuardianCinematic(IncidentCinematicRetired, event); changed {
		t.Fatal("retirement before observed start")
	}
	foreign := event
	foreign.Header.Subject.Key++
	core.observeGuardianCinematic(IncidentCinematicStarted, foreign)
	if core.Guardian.Started[key] {
		t.Fatal("foreign subject advanced mission")
	}
	core.observeGuardianCinematic(IncidentCinematicStarted, event)
	event.Header.Serial++
	if changed, err := core.observeGuardianCinematic(IncidentCinematicRetired, event); err != nil || !changed {
		t.Fatal(err)
	}
	if core.Guardian.Movie != 1 {
		t.Fatal("first movie did not retire")
	}
	if changed, _ := core.observeGuardianCinematic(IncidentCinematicRetired, event); changed {
		t.Fatal("previous sensor advanced next movie")
	}
	second := core.Guardian.MovieKeys[1]
	if core.guardianObservedState(second).(CinematicSensorState).Revision != cinematicInitialRevision {
		t.Fatal("retirement input started next movie before publication")
	}
	// This serial-ownership case resumes after the separate next-movie write.
	// Actual retirement receipts/replacement are exercised by writer tests.
	core.MissionAuthority[second] = CinematicSensorState{Revision: cinematicStartRevision, Unknown08: true, Source: nullSensorReference(), Team: -1}
	core.setCinematicLifecycle(second, cinematicPlaying)
	event.Sensor = SensorReference{second.Key, int8(second.Variant), int16(second.Index)}
	event.Header.Serial = 1
	core.observeGuardianCinematic(IncidentCinematicStarted, event)
	event.Header.Serial = 2
	core.observeGuardianCinematic(IncidentCinematicRetired, event)
	if !core.Guardian.PlayableRequested || core.Load.Goal.Index != 112 {
		t.Fatal("playable scene not requested")
	}
	fresh := guardianCoreForTest(t)
	if len(fresh.Guardian.LastIncident) != 0 {
		t.Fatal("fresh admission inherited incident serials")
	}
}

func TestNewUserExperienceRefreshPreservesObservedProgress(t *testing.T) {
	// Decode the authority with the shared schema walker, then check the separate
	// sensed-state envelope. Updates must leave that client-owned buffer absent.
	state := NewUserExperienceState{Entries: []*NewUserExperienceEntry{{Unknown10: 1, DefinitionHash: 123}}}
	for _, reset := range []struct{ authority, sense bool }{{true, true}, {true, false}, {false, false}} {
		record, err := state.recordWithSenseReset(reset.authority, reset.sense)
		if err != nil {
			t.Fatal(err)
		}
		r := newBubbleReader(record.Data)
		if r.bit() != reset.authority {
			t.Fatal("authority initialization differs from requested lifecycle")
		}
		r.bit()
		if _, err := scanSelectedSchemaState(r, 0x80802aef, -1, 0, true); err != nil {
			t.Fatal(err)
		}
		if sensed := r.bit(); sensed != reset.sense {
			t.Fatalf("reset=%+v sensed overwrite=%v", reset, sensed)
		}
	}
}
