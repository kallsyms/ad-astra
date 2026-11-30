package bap

import (
	"fmt"
	"testing"
	"time"
)

func TestMissionContinuousSenseKeepsStreamAlive(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"dark-within", "restoration", "warmind"} {
		for _, role := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/role%d", kind, role), func(t *testing.T) {
				testMissionContinuousSenseKeepsStreamAlive(t, kind, role)
			})
		}
	}
}

func testMissionContinuousSenseKeepsStreamAlive(t *testing.T, kind string, role int) {
	a := &activityInstance{kind: kind}
	s := &Session{activity: a, restorationSocket: role}
	a.sockets[role-1] = s
	if _, ok, err := a.senseStatus(s, SelectedAccountRequest{Kind: SAKind06}, time.Now()); ok || err != nil {
		t.Fatal("status injected before private scene admission")
	}
	s.selectedCore = &selectedAccountCore{Published: true, Story: &storyMissionState{Kind: kind}}
	a.streams[role-1].sensorEpoch = 7
	req := SelectedAccountRequest{Kind: SAKind06, ServiceToken: [8]byte{1, 2, 3}}
	now := time.Now()
	count := 0
	for i := 0; i < 301; i++ {
		row, ok, err := a.senseStatus(s, req, now.Add(time.Duration(i)*100*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			continue
		}
		count++
		if row.RowKind != SASensorAuthUpdate || row.ServiceToken != req.ServiceToken || row.Body[0] != 7 {
			t.Fatalf("incorrect live envelope: %+v", row)
		}
	}
	if count != 31 {
		t.Fatalf("status cadence: %d", count)
	}
	a.retired = true
	if _, ok, err := a.senseStatus(s, req, now.Add(time.Hour)); ok || err != nil {
		t.Fatal("retired stream answered")
	}
}

func TestMissionSenseStatusRequiresLiveOwnedPrivateAdmission(t *testing.T) {
	t.Parallel()
	for _, guard := range []string{"unknown-activity", "wrong-request", "closed", "replaced", "missing-setup"} {
		t.Run(guard, func(t *testing.T) {
			a := &activityInstance{kind: "restoration"}
			s := &Session{activity: a, restorationSocket: 1}
			a.sockets[0] = s
			s.selectedCore = &selectedAccountCore{Published: true, Story: &storyMissionState{Kind: "restoration"}}
			req := SelectedAccountRequest{Kind: SAKind06}
			switch guard {
			case "unknown-activity":
				a.kind = "unsupported"
			case "wrong-request":
				req.Kind = SAIncident
			case "closed":
				s.closed.Store(true)
			case "replaced":
				a.sockets[0] = &Session{}
			case "missing-setup":
				s.selectedCore = nil
			}
			if _, ok, err := a.senseStatus(s, req, time.Now()); ok || err != nil {
				t.Fatal("status sent without a live admitted owning stream")
			}
		})
	}
}

func TestSensorClockAdvancesBetweenSparseResponses(t *testing.T) {
	t.Parallel()
	now := time.Unix(1000, 0)
	b := towerBubbleState{sensorSequence: 1796, sensorClockFrame: 1796, sensorClockAt: now}
	b.advanceSensorClock(now.Add(30 * time.Second))
	if b.sensorSequence != 2096 {
		t.Fatalf("sparse sensor clock %d", b.sensorSequence)
	}
	b.advanceSensorClock(now.Add(time.Second))
	if b.sensorSequence != 2096 {
		t.Fatal("clock regressed")
	}
	retained := b.sensorClock()
	retained.retain(sensorClockState{Sequence: 2200})
	if retained.Sequence != 2200 || retained.At != now || retained.Frame != 1796 {
		t.Fatal("restored high-water tick erased the running clock origin")
	}
	retained.retain(sensorClockState{})
	retained.advance(now.Add(60 * time.Second))
	if retained.Sequence != 2396 {
		t.Fatal("retained world clock lost elapsed-time progression")
	}
	legacy := towerBubbleState{sensorSequence: 23}
	legacy.advanceSensorClock(now.Add(time.Hour))
	if legacy.sensorSequence != 23 {
		t.Fatal("enabled wall clock on an unconfigured stream")
	}
}

func TestGameplayClockRetainsReferenceAndFreezesThroughReset(t *testing.T) {
	t.Parallel()
	key := activityScoreboardKey
	core := &selectedAccountCore{
		Definition: ActivityGlobalDefinition{HasGameplayStatistics: true, GameplayClockInitiallyPaused: true},
		Join:       SelectedAccountJoin{ServiceToken: 700, Identity: SelectedAccountJoinIdentity{CharacterKey: 900}},
	}
	core.admissionScoreboard(key)
	s := &Session{selectedCore: core, restorationSocket: 1, conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	row, err := s.gameplayStatusResponse([8]byte{}, false)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(row.Body)
	if err != nil || len(records) != 0 {
		t.Fatal("unstarted gameplay clock emitted a running update", err)
	}
	// A preceding successful Playing publication established this world origin.
	clock, err := newGameplayClock(700, 40)
	if err != nil {
		t.Fatal(err)
	}
	core.commitGameplayClock(clock)
	s.towerBubble.sensorSequence = 42
	row, err = s.gameplayStatusResponse([8]byte{}, false)
	if err != nil {
		t.Fatal(err)
	}
	records, err = readInitialSensorRecords(row.Body)
	if err != nil || len(records) != 1 {
		t.Fatal("invalid sampled clock", err)
	}
	delta, reset, err := parseActivityScoreboard(records[key])
	if err != nil || reset || delta.ClockReference == nil || delta.ClockReference.Ticks != 2 || delta.ClockReference.WorldID != nil {
		t.Fatal("clock lost sparse retained-reference semantics", err)
	}
	if retained, _ := core.publicationGameplayClock(); retained.ticks != 0 {
		t.Fatal("prepared sample committed before write")
	}
	if err := s.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})); err != nil {
		t.Fatal(err)
	}
	stage, err := gameplayClockStage(activityScoreboardKey, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	s.towerBubble.sensorSequence = 49
	clock, _ = core.publicationGameplayClock()
	row, candidate, err := stage.responseWithGameplayClock(&s.towerBubble, [8]byte{}, clock, 700)
	if err != nil {
		t.Fatal(err)
	}
	row.missionPublication = &missionPublicationReceipt{core: core, clock: candidate}
	if err := s.writeMessages(selectedAccountResponseBatch([]SelectedAccountResponse{row})); err != nil {
		t.Fatal(err)
	}
	replacement := &selectedAccountCore{ResumedMission: true, Join: SelectedAccountJoin{ServiceToken: 701}, MissionAuthority: core.MissionAuthority}
	record, err := replacement.admissionScoreboard(key).record(true)
	if err != nil {
		t.Fatal(err)
	}
	retained, reset, err := parseActivityScoreboard(record)
	if err != nil || !reset || retained.ClockReference == nil || retained.ClockReference.Ticks != 9 || retained.ClockReference.WorldID == nil || *retained.ClockReference.WorldID != 700 {
		t.Fatal("replacement/reset lost terminal time or substituted joining identity", err)
	}
}
