//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// An earlier countdown is legitimate retained world state. The explicit
// elapsed-countdown event uses the retained timer with a declared clock origin.
// The preceding successful S05 also establishes the idle-status deadline.
// This does not reconstruct combat, awards, transport grouping or crypto state.
func TestOfflineStoryResultsFromEarlierLifetime(t *testing.T) {
	for _, test := range []struct {
		kind               string
		selection          DirectorSelection
		connection, target int
	}{
		{"restoration", restorationActivity, 2, 5478},
		{"dark-within", darkWithinActivity, 9, 53386},
		{"warmind", warmindActivity, 13, 60901},
	} {
		t.Run(test.kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath(restorationFixtureSource)
				if err != nil {
					t.Fatal(err)
				}
				file, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				scanner := bufio.NewScanner(file)
				scanner.Buffer(make([]byte, 65536), 16<<20)
				connection := -1
				var prior *ActivityLifetimeState
				var priorTimer *ActivityTimerState
				var priorClock *ActivityClockReference
				var priorFrame int
				var priorSequence, priorContext uint32
				var priorSensor SelectedAccountResponse
				var token [8]byte
				var expected []SelectedAccountResponse
				key := StorySensorKey{0x4786c0e0, 16, 3}
				for scanner.Scan() {
					var frame auditInputFrame
					if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
						t.Fatal(err)
					}
					if frame.Kind == "bap_connection" {
						connection++
					}
					if connection != test.connection || frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountResp || frame.Order > test.target {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					row.Context = frame.Context
					if frame.Order == test.target {
						expected = append(expected, row)
						continue
					}
					priorContext = frame.Context
					token = row.ServiceToken
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
					priorSequence = max(priorSequence, sequence)
					priorSensor = row
					for _, record := range stream.Records {
						if record.Key == (StorySensorKey{0x4786c0e0, 15, 0}) {
							board, _, err := parseActivityScoreboard(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							if board.ClockReference != nil {
								if priorClock != nil && board.ClockReference.WorldID == nil {
									board.ClockReference.WorldID = priorClock.WorldID
								}
								priorClock = board.ClockReference
							}
						}
						if record.Key == missionCountdownKey && record.Bits == 228 {
							timer, err := readActivityTimerRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							priorTimer = &timer
							t.Logf("prior timer frame%d remaining%d sample%d header%d records%d", frame.Order, timer.MaxElapsedTicks, timer.SampleTick, sequence, len(stream.Records))
						}
						if record.Key != key {
							continue
						}
						if record.Bits < 2 || readMSBUintBits(record.Data, 1, 1) == 0 {
							continue
						}
						state, err := readActivityLifetimeRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatalf("prior frame%d: %v", frame.Order, err)
						}
						t.Logf("prior lifetime frame%d phase%d reset%d", frame.Order, state.Phase, readMSBUintBits(record.Data, 0, 1))
						prior = &state
						priorFrame = frame.Order
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatal(err)
				}
				if priorClock == nil || priorTimer == nil || prior == nil || prior.Phase != ActivityLifetimeCountdown || len(expected) == 0 {
					t.Fatalf("incomplete earlier countdown: frame%d prior%+v targets%d", priorFrame, prior, len(expected))
				}
				for _, row := range expected {
					t.Logf("retail target row kind%02x context%d bytes%d", row.RowKind, row.Context, len(row.Body))
				}
				main := newPeerPublicationSession(t, NewRegistry(), nil, test.kind+"-results-causal")
				_, _ = main.resourceActivity.selectActivity(test.selection)
				main.activityServiceEntropy = bytes.NewReader(token[:])
				mission := &activityInstance{kind: test.kind, id: t.Name()}
				definition, ok := game.BuiltinDefinition(test.kind)
				if test.kind == "warmind" {
					definition, ok = game.WarmindDefinition(), true
				}
				if !ok {
					t.Fatal("missing built-in mission")
				}
				fresh, err := game.OpenDefinition(context.Background(), mission.id, main.id, definition, nil)
				if err != nil {
					t.Fatal(err)
				}
				cutoff := fresh.Snapshot()
				cutoff.Revision = 1
				// The independently observed Countdown phase establishes the
				// adapter's already-completed mission state at this cutoff.
				cutoff.State["phase"] = map[string]string{"restoration": "fallen_cleared", "dark-within": "hive_cleared", "warmind": "mission_complete"}[test.kind]
				stateBytes, err := json.Marshal(cutoff)
				if err != nil {
					t.Fatal(err)
				}
				if err := main.server.Store.CommitGameState(context.Background(), mission.id, 0, stateBytes, []byte(`{"type":"audit.prior-countdown"}`)); err != nil {
					t.Fatal(err)
				}
				mission.game, err = game.OpenDefinition(context.Background(), mission.id, main.id, definition, main.server.Store)
				if err != nil {
					t.Fatal(err)
				}
				main.activity = mission
				s, _ := admitGeneratedMissionForTest(t, main, "primary", test.selection)
				if err := s.attachGeneratedMission(test.kind); err != nil {
					t.Fatal(err)
				}
				if s.serviceToken != token {
					t.Fatal("prior credential issuance changed token")
				}
				s.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: *prior, missionCountdownKey: missionTimerState{*priorTimer}, StorySensorKey{0x4786c0e0, 15, 0}: ActivityScoreboard{ClockReference: priorClock}}
				// Earlier Countdown plus the last published scoreboard establishes a
				// completed, frozen gameplay clock. Its earlier published ticks are
				// already in the retained board. Completion precedes this cutoff;
				// no unobserved Playing origin is reconstructed from a target row.
				mission.gameplayCompletedAt = time.Now().Add(-time.Second)
				t.Logf("prior completed gameplay clock%d ticks; declared completion before cutoff", priorClock.Ticks)
				s.towerBubble.responseContext = priorContext
				// A declared clock origin at the last preceding output floor.
				// Deadline and remaining delay come only from the prior timer.
				// This origin is not claimed to recover retail dispatch time.
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: priorSequence, At: time.Now(), Frame: priorSequence})
				s.outbound = make(chan outboundBatch, 4)
				s.conn = &missionLevelWriteConn{}
				s.crypto, s.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				s.lifetime = ctx
				defer s.retireSelectedAccountCore()
				// The cutoff includes this earlier successful S05 receipt. Its
				// declared write time is virtual now, matching the clock origin.
				// No target row or target timestamp supplies scheduler state.
				receipt := s.captureSensorWrite(selectedAccountResponseBatch([]SelectedAccountResponse{priorSensor}))
				s.finishSensorWrite(receipt, true)
				var generated []SelectedAccountResponse
				done := make(chan struct{})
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
								row.Context = message.context
								generated = append(generated, row)
							}
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				defer func() { cancel(); <-done }()
				terminal, err := terminalMissionCountdown(*priorTimer)
				if err != nil {
					t.Fatal(err)
				}
				delay := time.Duration(max(int64(0), int64(terminal.SampleTick)-int64(priorSequence))) * 100 * time.Millisecond
				mission.scheduleMissionResults(ctx, s, delay, func(delay time.Duration, callback func()) { time.AfterFunc(delay, callback) }, mission.drain)
				time.Sleep(delay + time.Nanosecond)
				synctest.Wait()
				state := mission.game.Snapshot()
				if state.State["phase"] != "postgame" || len(state.Pending) != 0 {
					t.Fatalf("elapsed event did not deliver results: %+v", state)
				}
				t.Logf("declared timer dispatch after %v from earlier sequence%d, retained deadline%d", delay, priorSequence, terminal.SampleTick)
				cancel()
				<-done
				if len(generated) != len(expected) {
					t.Fatalf("generated rows%d", len(generated))
				}
				for i, row := range generated {
					if row.Context != expected[i].Context || !bytes.Equal(row.Marshal(), expected[i].Marshal()) {
						t.Fatalf("whole output row%d differs: context%d/%d bytes%d/%d", i, row.Context, expected[i].Context, len(row.Body), len(expected[i].Body))
					}
				}
				actual, _, sequence, _ := admissionStreamForTest(t, generated[len(generated)-1].Body)
				want, _, wantSequence, _ := admissionStreamForTest(t, expected[len(expected)-1].Body)
				if len(actual.Records) != 2 {
					t.Fatal("generated results extent")
				}
				a := actual.Records[1]
				var b initialSensorRecord
				found := false
				for _, record := range want.Records {
					t.Logf("retail results record %v bits%d", record.Key, record.Bits)
					if record.Key == missionCountdownKey {
						timer, err := readActivityTimerRecord(record.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("retail terminal timer%+v; generated exact record=%v", timer, record.Bits == actual.Records[0].Bits && bytes.Equal(record.Data, actual.Records[0].Data))
					}
					if record.Key == key {
						b = record.initialSensorRecord
						found = true
					}
				}
				if !found {
					t.Fatal("target lacks lifetime")
				}
				generatedLifetime, err := readActivityLifetimeRecord(a.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				targetLifetime, err := readActivityLifetimeRecord(b)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("lifetime +4c4 prior%d generated%d target%d", prior.Unknown4C4, generatedLifetime.Unknown4C4, targetLifetime.Unknown4C4)
				t.Logf("lifetime reset generated%d target%d; typed generated%+v target%+v", readMSBUintBits(a.Data, 0, 1), readMSBUintBits(b.Data, 0, 1), generatedLifetime, targetLifetime)
				t.Logf("complete selected-account window rows generated%d retail%d; body/order/context equality asserted; retail TCP grouping and cipher state not reconstructed", len(generated), len(expected))
				t.Logf("complete selected-account payload equal=%v (context is compared separately)", bytes.Equal(generated[len(generated)-1].Marshal(), expected[len(expected)-1].Marshal()))
				if !bytes.Equal(generated[len(generated)-1].Marshal(), expected[len(expected)-1].Marshal()) {
					t.Error("declared elapsed event differs from complete coupled results payload")
				}

				t.Logf("prior lifetime frame%d phase%d -> target%d: complete record equal=%v bits%d/%d; whole selected row equal=%v contexts%d/%d clocks%d/%d", priorFrame, prior.Phase, test.target, a.Key == key && a.Bits == b.Bits && bytes.Equal(a.Data, b.Data), a.Bits, b.Bits, generated[len(generated)-1].Context == expected[len(expected)-1].Context && bytes.Equal(generated[len(generated)-1].Marshal(), expected[len(expected)-1].Marshal()), generated[len(generated)-1].Context, expected[len(expected)-1].Context, sequence, wantSequence)
			})
		})
	}
}
