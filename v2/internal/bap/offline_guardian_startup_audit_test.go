//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"
)

// A selected-response stage oracle, not a complete C06 window: the C06-derived
// movie command is pending after the independently retained startup/object
// stages. Their last row supplies the clock/context; the movie target is never
// used to establish an origin, activation time, identity, or command value.
func TestOfflineGuardianMovieStageFromPriorStartup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, err := resolveRepoRelativePath("captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl")
		if err != nil {
			t.Fatal(err)
		}
		prior := readStartupAuditPrior(t, path, 1, 603)
		var generated []SelectedAccountResponse
		s, req, ctx := startupSessionWithJoin(t, guardianActivity, prior.token, prior.join, func(batch outboundBatch) {
			generated = append(generated, feedbackBatchRows(t, batch)...)
		})
		a := &activityInstance{kind: "guardian-intro"}
		a.sockets[0] = s
		s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
		core := s.selectedCore
		lifeKey := StorySensorKey{0x4786c0e0, 16, 3}
		core.MissionAuthority[lifeKey] = prior.lifetime
		for key, state := range prior.retained {
			core.MissionAuthority[key] = state
		}
		core.Load.GoalPhase = 0
		if _, err := s.destinationCoreSensorFeedback(prior.request); err != nil {
			t.Fatal(err)
		}
		if changed, err := core.advanceGuardianIntro(prior.sequence); !changed || err != nil {
			t.Fatal("earlier C06 did not prepare intro movie", err)
		}
		prefix := startupAuditConnectionPrefix(t, path, 1, 606, resourcePointer(uint32(42)))
		for _, frame := range prefix {
			if frame.Order != 606 || frame.ID != MsgSelectedAccountResp {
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
			stream, _, sequence, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key == lifeKey {
					life, err := readActivityLifetimeRecord(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					core.MissionAuthority[lifeKey] = life
					delete(core.Guardian.observed, lifeKey)
				}
			}
			s.towerBubble.responseContext = frame.Context
			s.towerBubble.restoreSensorClock(sensorClockState{Sequence: sequence, Frame: sequence, At: time.Now()})
		}
		if len(prefix) == 0 || prefix[len(prefix)-1].Context != 42 || len(core.Guardian.observed) != 1 {
			t.Fatal("prior applied startup boundary missing")
		}
		if err := s.sendGuardianOwnedState(ctx, req, false); err != nil {
			t.Fatal(err)
		}
		var expected []SelectedAccountResponse
		for _, frame := range startupAuditConnectionFrames(t, path, 1, 606) {
			if frame.Order != 606 || frame.Context != 43 || frame.ID != MsgSelectedAccountResp {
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
			expected = append(expected, row)
		}
		if len(generated) != 1 || len(expected) != 1 {
			t.Fatal("movie stage row count", len(generated), len(expected))
		}
		if generated[0].Context != expected[0].Context || !bytes.Equal(generated[0].Marshal(), expected[0].Marshal()) {
			t.Fatal("complete selected movie response differs")
		}
		clock, _ := core.publicationGameplayClock()
		if clock.started {
			t.Fatal("intro movie started gameplay clock")
		}
		t.Log("prior606/context42 plus C06-derived pending movie: complete selected response606/context43 exact; no cipher or whole-window claim")
	})
}

// The earlier admitted roster/lifetime/movie state and actual C06 are inputs.
// The clock is explicitly immediate at the preceding publication floor, not
// reconstructed from the target or network arrival. Ordered handshake records
// are compared exactly; remaining complete-response differences are logged.
func TestOfflineGuardianStartupFromPriorState(t *testing.T) {
	for _, sample := range []struct {
		name          string
		input, target int
	}{
		{"ready", 598, 600},
		{"cinematic", 603, 606},
	} {
		t.Run(sample.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath("captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl")
				if err != nil {
					t.Fatal(err)
				}
				prior := readStartupAuditPrior(t, path, 1, sample.input)
				var generated []SelectedAccountResponse
				s, _, ctx := startupSessionWithJoin(t, guardianActivity, prior.token, prior.join, func(batch outboundBatch) {
					generated = append(generated, feedbackBatchRows(t, batch)...)
				})
				a := &activityInstance{kind: "guardian-intro"}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
				core := s.selectedCore
				core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
				for key, state := range prior.retained {
					core.MissionAuthority[key] = state
				}
				// Both cutoffs follow the intro's completed load. The separate
				// membership/load windows are intentionally not replayed here.
				core.Load.GoalPhase = 0
				s.towerBubble.responseContext = prior.responseContext
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: prior.sequence, Frame: prior.sequence, At: time.Now()})
				if err := guardianStartupFeedback(s, ctx, prior.request); err != nil {
					t.Fatal(err)
				}
				// Comparison targets become accessible only after actual handler
				// generation and whole-write completion.
				var expected []SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 1, sample.target) {
					if frame.Order != sample.target || frame.ID != MsgSelectedAccountResp {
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
					expected = append(expected, row)
				}
				if len(generated) == 0 || len(expected) == 0 {
					t.Fatal("missing generated or expected startup rows")
				}
				actual, _, _, _ := admissionStreamForTest(t, generated[0].Body)
				want, _, _, _ := admissionStreamForTest(t, expected[0].Body)
				if len(actual.Records) != len(want.Records) {
					t.Fatalf("handshake record count%d/%d", len(actual.Records), len(want.Records))
				}
				for index, record := range actual.Records {
					target := want.Records[index]
					if record.Key != target.Key || record.Bits != target.Bits || !bytes.Equal(record.Data, target.Data) {
						t.Errorf("ordered handshake record%d %v/%v differs bits%d/%d", index, record.Key, target.Key, record.Bits, target.Bits)
					}
				}
				if sample.name == "cinematic" {
					if len(generated) < 2 || len(expected) < 2 {
						t.Fatal("missing phase-entry dependency stage")
					}
					gotObject, _, _, _ := admissionStreamForTest(t, generated[1].Body)
					wantObject, _, _, _ := admissionStreamForTest(t, expected[1].Body)
					if len(gotObject.Records) != 1 || len(wantObject.Records) != 1 || gotObject.Records[0].Key != wantObject.Records[0].Key || gotObject.Records[0].Bits != wantObject.Records[0].Bits || !bytes.Equal(gotObject.Records[0].Data, wantObject.Records[0].Data) {
						t.Fatal("phase-entry object full record differs")
					}
					t.Log("phase-entry dependency: complete93-bit object record exact")
				}
				for _, group := range []struct {
					name string
					rows []SelectedAccountResponse
				}{{"generated", generated}, {"expected", expected}} {
					for index, row := range group.rows {
						var keys []StorySensorKey
						var sequence uint32
						if row.RowKind == SASensorAuthUpdate {
							stream, _, seq, _ := admissionStreamForTest(t, row.Body)
							sequence = seq
							for _, record := range stream.Records {
								keys = append(keys, record.Key)
								if record.Key == (StorySensorKey{0x992bb471, 4, 0}) {
									r := newBubbleReader(record.Data)
									r.u(2)
									t.Logf("intro authored skeleton record bits%d generation%d enabled%v bytes%x", record.Bits, int32(uint32(r.u(32))^0x80000000), r.bit(), record.Data)
								}
							}
						}
						t.Logf("%s row%d kind%d context%d sequence%d keys%v", group.name, index, row.RowKind, row.Context, sequence, keys)
					}
				}
				t.Logf("input%d target%d handshake%d/%d complete row counts%d/%d declared prior floor%d", sample.input, sample.target, len(actual.Records), len(want.Records), len(generated), len(expected), prior.sequence)
			})
		})
	}
}
