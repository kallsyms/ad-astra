package bap

import (
	"testing"
	"time"
)

func TestMissionContinuousSenseKeepsStreamAlive(t *testing.T) {
	a := &activityInstance{kind: "dark-within"}
	s := &Session{activity: a, restorationSocket: 1, selectedAccountLiveSetup: []byte{1}}
	a.sockets[0] = s
	if _, ok := a.senseStatus(s, SelectedAccountRequest{Kind: SAKind06}, time.Now()); ok {
		t.Fatal("status injected before private scene admission")
	}
	s.lunarTransition.crossed = true
	a.streams[0].sensorEpoch = 7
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
