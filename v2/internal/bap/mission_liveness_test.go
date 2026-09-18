package bap

import (
	"fmt"
	"testing"
	"time"
)

func TestMissionContinuousSenseKeepsStreamAlive(t *testing.T) {
	for _, kind := range []string{"dark-within", "restoration", "warmind"} {
		s := &Session{activity: &activityInstance{kind: kind}}
		for _, role := range []int{1, s.privateTransitionSpec().SourceRole} {
			t.Run(fmt.Sprintf("%s/role%d", kind, role), func(t *testing.T) {
				testMissionContinuousSenseKeepsStreamAlive(t, kind, role)
			})
		}
	}
}

func testMissionContinuousSenseKeepsStreamAlive(t *testing.T, kind string, role int) {
	a := &activityInstance{kind: kind}
	s := &Session{activity: a, restorationSocket: role, selectedAccountLiveSetup: []byte{1}}
	a.sockets[role-1] = s
	if _, ok := a.senseStatus(s, SelectedAccountRequest{Kind: SAKind06}, time.Now()); ok {
		t.Fatal("status injected before private scene admission")
	}
	s.lunarTransition.crossed = true
	a.streams[role-1].sensorEpoch = 7
	req := SelectedAccountRequest{Kind: SAKind06, ServiceToken: [8]byte{1, 2, 3}}
	now := time.Now()
	count := 0
	for i := 0; i < 301; i++ {
		row, ok := a.senseStatus(s, req, now.Add(time.Duration(i)*100*time.Millisecond))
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
	if _, ok := a.senseStatus(s, req, now.Add(time.Hour)); ok {
		t.Fatal("retired stream answered")
	}
}

func TestMissionSenseStatusRequiresLiveOwnedPrivateAdmission(t *testing.T) {
	for _, guard := range []string{"unknown-activity", "wrong-request", "closed", "replaced", "missing-setup"} {
		t.Run(guard, func(t *testing.T) {
			a := &activityInstance{kind: "restoration"}
			s := &Session{activity: a, restorationSocket: 1, selectedAccountLiveSetup: []byte{1}}
			a.sockets[0] = s
			s.lunarTransition.crossed = true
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
				s.selectedAccountLiveSetup = nil
			}
			if _, ok := a.senseStatus(s, req, time.Now()); ok {
				t.Fatal("status sent without a live admitted owning stream")
			}
		})
	}
}

func TestSensorClockAdvancesBetweenSparseResponses(t *testing.T) {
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
	legacy := towerBubbleState{sensorSequence: 23}
	legacy.advanceSensorClock(now.Add(time.Hour))
	if legacy.sensorSequence != 23 {
		t.Fatal("enabled wall clock on an unconfigured stream")
	}
}
