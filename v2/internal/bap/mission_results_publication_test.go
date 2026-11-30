package bap

import (
	"context"
	"math"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
)

func TestResultsApplicationRetainsDeadlineAcrossDelayedPublication(t *testing.T) {
	t.Parallel()
	for _, catalog := range []string{"restoration", "crotas-end"} {
		t.Run(catalog, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				registry := uint32(0x4786c0e0)
				if catalog == "crotas-end" {
					registry = 0x24c67333
				}
				lifetimeKey := StorySensorKey{registry, 16, 3}
				countdownKey := StorySensorKey{registry, 17, 2}
				prior := initialActivityLifetimeState(ActivityLifetimeCountdown)
				prior.Unknown4C4 = 713
				core := &selectedAccountCore{Catalog: catalog, Admission: &ActivityAdmissionLayout{Registry: registry, Lifetime: 3, Timer: 2, ExperienceIndex: -1}, MissionAuthority: map[StorySensorKey]missionSensorState{lifetimeKey: prior, countdownKey: missionTimerState{missionCountdownState(100, 100)}}}
				a := &activityInstance{kind: catalog}
				s := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: &missionLevelWriteConn{}, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), cryptoReady: true}
				a.sockets[0] = s
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 100, At: time.Now().Add(-20 * time.Second), Frame: 100})
				ctx, cancel := context.WithCancel(context.Background())
				done := make(chan struct{})
				var rows []SelectedAccountResponse
				go func() {
					defer close(done)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-s.outbound:
							err := s.writeMessages(batch.messages)
							for _, message := range batch.messages {
								row, parseErr := ParseSelectedAccountResponse(message.payload)
								if parseErr != nil {
									err = parseErr
									break
								}
								rows = append(rows, row)
							}
							batch.done <- err
						}
					}
				}()
				defer func() { cancel(); <-done }()
				next := initialActivityLifetimeState(ActivityLifetimeResults)
				command := storySensorCommand{Role: 1, Registry: lifetimeKey.Key, Name: "lifetime", Family: 16, State: next}
				if err := a.projectStoryCommands(ctx, "terminal", []storySensorCommand{command}); err != nil {
					t.Fatal(err)
				}
				if err := a.projectStoryCommands(ctx, "terminal-republished", []storySensorCommand{command}); err != nil {
					t.Fatal(err)
				}
				cancel()
				<-done
				if len(rows) != 2 {
					t.Fatalf("terminal and explicit re-publication produced %d rows", len(rows))
				}
				stream, _, sequence, _ := admissionStreamForTest(t, rows[0].Body)
				if len(stream.Records) != 2 || stream.Records[0].Key != countdownKey || stream.Records[1].Key != lifetimeKey {
					t.Fatal("timer and results did not share one ordered application")
				}
				timer := core.MissionAuthority[countdownKey].(missionTimerState)
				if sequence <= 100 || timer.SampleTick != 200 || timer.MaxElapsedTicks != 0 || timer.RemainingTicks != 0 {
					t.Fatal("late terminal publication moved the retained deadline")
				}
				decodedTimer, err := readActivityTimerRecord(stream.Records[0].initialSensorRecord)
				if err != nil || decodedTimer != timer.ActivityTimerState {
					t.Fatal("published timer differs from retained sample")
				}
				life, err := readActivityLifetimeRecord(stream.Records[1].initialSensorRecord)
				if err != nil || life.Phase != ActivityLifetimeResults || life.Unknown4C4 != prior.Unknown4C4 {
					t.Fatalf("results lost preceding lifetime: %+v %v", life, err)
				}
				republished, _, _, _ := admissionStreamForTest(t, rows[1].Body)
				repeatedLife, err := readActivityLifetimeRecord(republished.Records[1].initialSensorRecord)
				if err != nil || repeatedLife.Unknown4C4 != prior.Unknown4C4 {
					t.Fatal("explicit results re-publication lost retained field")
				}
				// A new Initial lifetime owns a new scalar rather than inheriting the
				// preceding completed mission's value.
				initial := initialActivityLifetimeState(ActivityLifetimeInitial)
				_, applied, err := core.applyMissionSensorCommand(lifetimeKey, initial, false, sequence+1)
				if err != nil || applied.Retained.(ActivityLifetimeState).Unknown4C4 != 0 {
					t.Fatal("new lifetime inherited the previous mission's scalar")
				}
			})
		})
	}
}

func TestResultsRejectsUnavailableOrOverflowedCountdownBeforeCommit(t *testing.T) {
	t.Parallel()
	for _, prior := range []*missionTimerState{nil, {missionCountdownState(1, math.MaxInt32)}} {
		a := &activityInstance{kind: "restoration"}
		core := &selectedAccountCore{Catalog: "restoration", MissionAuthority: map[StorySensorKey]missionSensorState{}}
		if prior != nil {
			core.MissionAuthority[missionCountdownKey] = *prior
		}
		s := &Session{selectedCore: core, selectedCoreOwned: true, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 1)}
		a.sockets[0] = s
		before := s.towerBubble
		expected := len(core.MissionAuthority)
		command := storySensorCommand{Role: 1, Registry: 0x4786c0e0, Name: "lifetime", Family: 16, State: initialActivityLifetimeState(ActivityLifetimeResults)}
		if err := a.projectStoryCommands(context.Background(), "invalid-terminal", []storySensorCommand{command}); err == nil {
			t.Fatal("invalid timer accepted")
		}
		if len(s.outbound) != 0 || len(core.MissionAuthority) != expected || !reflect.DeepEqual(before, s.towerBubble) || len(a.storyApplied) != 0 {
			t.Fatal("invalid terminal timer consumed publication/state")
		}
	}
}
