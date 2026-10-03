//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"
)

func TestOfflineCityFinalRetirementFromPriorState(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		name := "immediate"
		if explicit {
			name = "supplied-dispatch"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath(cityArrivalSource)
				if err != nil {
					t.Fatal(err)
				}
				prior := readStartupAuditPrior(t, path, 2, 3718)
				var generated []SelectedAccountResponse
				var s *Session
				s, _, ctx := startupSessionWithJoin(t, cityArrivalActivity, prior.token, prior.join, func(batch outboundBatch) {
					rows := feedbackBatchRows(t, batch)
					generated = append(generated, rows...)
					if explicit && len(generated) == 1 {
						s.mu.Lock()
						s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 242, Frame: 242, At: time.Now()})
						s.mu.Unlock()
					}
				})
				a := &activityInstance{kind: "city-arrival"}
				a.sockets[0] = s
				s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
				defer s.retireSelectedAccountCore()
				restoreCityPhaseAuditPrior(t, s, path, prior, 3718)
				// Earlier admission/preparation owns this heartbeat's investment
				// counterpart. It is already prepared, so C25 owes no new resource.
				registry := NewRegistry()
				main := &Session{id: "prior-city-main", role: "main"}
				if _, err := main.resourceActivity.selectActivity(cityArrivalActivity); err != nil {
					t.Fatal(err)
				}
				generation := main.resourceActivity.Generation
				main.resourceActivity.admit(generation, prior.join.ServiceToken, prior.join.Identity.ConnectionIdentity)
				main.resourceActivity.prepare(generation, prior.join.ServiceToken)
				registry.register(main)
				s.server = &Server{Registry: registry}
				s.resourceJoin, s.resourceJoinGeneration = &prior.join, generation
				dispatch := prior.sequence
				if explicit {
					dispatch = 237
				}
				s.towerBubble.restoreSensorClock(sensorClockState{Sequence: dispatch, Frame: dispatch, At: time.Now()})
				for _, request := range guardianChronologyRequests(t, path, 2, 3718) {
					if err := s.handleSelectedAccount(ctx, request); err != nil {
						t.Fatal(err)
					}
				}
				// The final retirement owns no new load. The subsequent withdrawal
				// still carries the previous applied Goal0/26 in hardware3736.
				if s.selectedCore.Load.GoalPhase != 0 || s.selectedCore.Load.Goal.Index != 26 {
					t.Fatal("final retirement invented another load")
				}
				var expected []SelectedAccountResponse
				for _, frame := range startupAuditConnectionFrames(t, path, 2, 3721) {
					if frame.Order <= 3718 || frame.ID != MsgSelectedAccountResp {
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
				if len(generated) != len(expected) || len(expected) != 3 {
					t.Fatal("final retirement row count", len(generated), len(expected))
				}
				exact := 0
				for index, row := range generated {
					want := expected[index]
					equal := row.Context == want.Context && bytes.Equal(row.Marshal(), want.Marshal())
					if equal {
						exact++
					}
					t.Logf("row%d context%d/%d bytes%d/%d equal%v", index, row.Context, want.Context, len(row.Body), len(want.Body), equal)
					if explicit && !equal {
						gotRecords, _, _, _ := admissionStreamForTest(t, row.Body)
						wantRecords, _, _, _ := admissionStreamForTest(t, want.Body)
						for recordIndex, record := range gotRecords.Records {
							if recordIndex >= len(wantRecords.Records) {
								break
							}
							if record.Key.Variant == 17 {
								gotTimer, _ := readActivityTimerRecord(record.initialSensorRecord)
								wantTimer, _ := readActivityTimerRecord(wantRecords.Records[recordIndex].initialSensorRecord)
								t.Logf("timer got%+v want%+v", gotTimer, wantTimer)
							} else if record.Key.Variant == 16 {
								gotLife, _ := readActivityLifetimeRecord(record.initialSensorRecord)
								wantLife, _ := readActivityLifetimeRecord(wantRecords.Records[recordIndex].initialSensorRecord)
								t.Logf("life got%+v want%+v", gotLife, wantLife)
							}
						}
						t.Errorf("complete final-retirement row%d differs", index)
					}
				}
				t.Logf("complete final-retirement selected window%d/%d explicitDispatch%v; subsequentC15/C20 remains separate", exact, len(expected), explicit)
				generated = nil
				for _, order := range []int{3726, 3728, 3732} {
					for _, plain := range guardianChronologyRequests(t, path, 2, order) {
						request, err := ParseSelectedAccountRequest(plain.Payload)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("unload input frame%d C%02x context%d", order, request.Kind, plain.Context)
						if request.Kind == SAClientAuthoritativeDataUpdate {
							authority, ok := decodeWorldAuthority(request.Body)
							if !ok {
								t.Fatal("withdrawal authority")
							}
							t.Logf("withdrawal Current%+v Requested%+v", authority.Current, authority.Requested)
						}
						// The simulation dispatch boundary is an explicit input to this
						// conditional oracle, not inferred from packet arrival time.
						if explicit && request.Kind == 0x20 {
							s.towerBubble.restoreSensorClock(sensorClockState{Sequence: 250, Frame: 250, At: time.Now()})
						}
						beforeRows := len(generated)
						if err := s.handleSelectedAccount(ctx, plain); err != nil {
							t.Fatal("unload input", order, err)
						}
						pendingGlobals := 0
						if core := s.selectedCore; core != nil {
							pendingGlobals = len(core.Publication.pending.globals)
						}
						t.Logf("after C%02x emitted%d pendingGlobals%d coreRetired%v", request.Kind, len(generated)-beforeRows, pendingGlobals, s.selectedCore == nil)
					}
				}
				if core := s.selectedCore; core != nil {
					if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
						t.Fatal("unload coordinator", err)
					}
				}
				for _, row := range generated {
					t.Logf("unload generated kind%02x context%d bytes%d", row.RowKind, row.Context, len(row.Body))
				}
				unloadExpected, unloadExact := 0, 0
				for _, frame := range startupAuditConnectionFrames(t, path, 2, 3740) {
					if frame.Order <= 3721 || frame.ID != MsgSelectedAccountResp {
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
					t.Logf("unload expected kind%02x context%d bytes%d", row.RowKind, frame.Context, len(row.Body))
					if unloadExpected < len(generated) && generated[unloadExpected].Context == frame.Context && bytes.Equal(generated[unloadExpected].Marshal(), row.Marshal()) {
						unloadExact++
					}
					for generatedIndex, candidate := range generated {
						if candidate.RowKind != row.RowKind {
							continue
						}
						t.Logf("unload same-kind %02x generatedIndex%d bodyEqual%v context%d/%d", row.RowKind, generatedIndex, bytes.Equal(candidate.Body, row.Body), candidate.Context, frame.Context)
						if row.RowKind == SASensorAuthUpdate {
							var gotMap, wantMap towerBubbleState
							gotMap.observe(candidate)
							wantMap.observe(row)
							t.Logf("withdrawal sensor sequence%d/%d epoch%d/%d ownersEqual%v", gotMap.sensorSequence, wantMap.sensorSequence, gotMap.sensorEpoch, wantMap.sensorEpoch, gotMap.sensorOwners == wantMap.sensorOwners)
						}
						if row.RowKind == 0x17 {
							t.Logf("claim epoch%d/%d maskEqual%v enumPaddingEqual%v", candidate.Body[0], row.Body[0], bytes.Equal(candidate.Body[1:1537], row.Body[1:1537]), candidate.Body[1537] == row.Body[1537])
						}
					}
					unloadExpected++
				}
				if unloadExpected != 5 || len(generated) == 0 {
					t.Fatal("missing unload diagnostic window", len(generated), unloadExpected)
				}
				if explicit && (len(generated) != unloadExpected || unloadExact != unloadExpected) {
					t.Errorf("conditional unload window generated%d expected%d exact%d", len(generated), unloadExpected, unloadExact)
				}
				t.Logf("unload diagnostic generated%d expected%d ordered complete matches%d; full original loader window through3740; earlier3736-only scope excluded legitimate claim/globals", len(generated), unloadExpected, unloadExact)
			})
		})
	}
}

// Read-only chronology inventory. It does not seed a generator or assert that
// network arrival timestamps recover server dispatch scheduling.
func TestOfflineWithdrawalInputInventory(t *testing.T) {
	for _, test := range []struct {
		source                  string
		connection, first, last int
	}{
		{cityArrivalSource, 2, 3725, 3740},
		{"captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 4, 14258, 14277},
	} {
		path, err := resolveRepoRelativePath(test.source)
		if err != nil {
			t.Fatal(err)
		}
		var prior towerBubbleState
		count := 0
		for _, frame := range startupAuditConnectionFrames(t, path, test.connection, test.last) {
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == MsgSelectedAccountResp {
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				row.Context = frame.Context
				prior.observe(row)
				continue
			}
			if frame.ID != MsgSelectedAccountReq || frame.Order < test.first {
				continue
			}
			req, err := ParseSelectedAccountRequest(payload)
			if err != nil {
				t.Fatal(err)
			}
			count++
			t.Logf("source%s frame%d C%02x context%d priorPublishedCurrent%+v", test.source, frame.Order, req.Kind, frame.Context, prior.current)
			switch req.Kind {
			case SAClientAuthoritativeDataUpdate:
				value, ok := decodeWorldAuthority(req.Body)
				if !ok {
					t.Fatal("authority", frame.Order)
				}
				var state any
				if value.State != nil {
					state = *value.State
				}
				t.Logf("input Current%+v Requested%+v State%v", value.Current, value.Requested, state)
			case 0x19, 0x20:
				mask, err := parseEntityAuthorityMask(req.Body, req.Kind == 0x19)
				if err != nil {
					t.Fatal(err)
				}
				nonempty := mask.Entities != ([entityMaskBytes]byte{})
				t.Logf("release source%d nonempty%v priorOwner%+v localOwner%x", mask.SourceMapSlot, nonempty, prior.sensorOwners[mask.SourceMapSlot], prior.sensorOwner)
			}
		}
		if count == 0 {
			t.Fatal("missing withdrawal input window", test.source)
		}
	}
}
