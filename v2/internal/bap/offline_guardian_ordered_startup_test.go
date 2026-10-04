//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// All ordered selected-account inputs in the Ready input frame are delivered.
// Earlier publications supply membership/load/global state. This first audit
// declares immediate dispatch at the prior clock floor and an explicit pending
// membership flush after the inputs; it does not fit network arrival latency.
func TestOfflineGuardianOrderedReadyWindow(t *testing.T) {
	for _, sample := range []struct {
		name, path              string
		input, target, requests int
		dispatch                uint32
	}{
		{"may", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 598, 600, 3, 90},
		{"july30", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 2831, 2834, 2, 91},
	} {
		for _, externalClock := range []bool{false, true} {
			mode := "immediate"
			if externalClock {
				mode = "supplied-simulation-clock"
			}
			t.Run(sample.name+"/"+mode, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					path, err := resolveRepoRelativePath(sample.path)
					if err != nil {
						t.Fatal(err)
					}
					input, target := sample.input, sample.target
					prior := readStartupAuditPrior(t, path, 1, input)
					frames := startupAuditConnectionFrames(t, path, 1, input)
					var generated []SelectedAccountResponse
					s, _, ctx := startupSessionWithJoin(t, guardianActivity, prior.token, prior.join, func(batch outboundBatch) {
						generated = append(generated, feedbackBatchRows(t, batch)...)
					})
					runtime, err := game.Open(ctx, "ordered-ready", "declared-prior-owner", "guardian-intro", game.GuardianScript, nil)
					if err != nil {
						t.Fatal(err)
					}
					a := &activityInstance{kind: "guardian-intro", game: runtime}
					a.sockets[0] = s
					s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
					core := s.selectedCore
					core.MissionAuthority[StorySensorKey{0x4786c0e0, 16, 3}] = prior.lifetime
					for key, state := range prior.retained {
						core.MissionAuthority[key] = state
					}
					core.Membership = towerMembership{}
					var requests []Plaintext
					for _, frame := range frames {
						payload, err := hex.DecodeString(frame.PayloadHex)
						if err != nil {
							t.Fatal(err)
						}
						if frame.ID == MsgSelectedAccountReq && frame.Order == input {
							request, err := ParseSelectedAccountRequest(payload)
							if err != nil {
								t.Fatal(err)
							}
							requests = append(requests, Plaintext{Payload: request.Marshal(), Context: frame.Context})
						}
						if frame.ID == MsgSelectedAccountReq && frame.Order < input {
							request, err := ParseSelectedAccountRequest(payload)
							if err != nil {
								t.Fatal(err)
							}
							if request.Kind == SAMembershipAcknowledgement && len(request.Body) == 4 {
								core.MembershipAcknowledged = binary.BigEndian.Uint32(request.Body)
							}
						}
						if frame.ID != MsgSelectedAccountResp || frame.Order >= input {
							continue
						}
						row, err := ParseSelectedAccountResponse(payload)
						if err != nil {
							t.Fatal(err)
						}
						s.towerBubble.observe(row)
						switch row.RowKind {
						case SASensorAuthUpdate:
							stream, err := parseSensorInitializationRecords(row.Body)
							if err != nil {
								t.Fatal(err)
							}
							if bitAt(row.Body, stream.HeaderBits-1) != 0 {
								if group, ok := core.localMembershipGroup(); ok {
									if authority := core.Membership.Slots[group].Authority; authority != nil && authority.Current != nil && authority.Current.Index >= 0 {
										core.ClientSceneInitialized = true
										core.VisitedScenes[authority.Current.Index] = true
										t.Logf("prior stream initialization frame%d scene%d", frame.Order, authority.Current.Index)
									}
								}
							}
						case SAReplicateMembership:
							membership, ok := decodeTowerMembership(row.Body)
							if !ok {
								t.Fatal("prior membership decode", frame.Order)
							}
							core.mergeMembership(membership)
						case SAGlobalActivityState:
							core.Globals, err = ParseGlobalActivityState(row.Body)
						case 2:
							core.World, err = ParseWorldGlobalsState(row.Body)
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					core.Load, err = ParseMembershipLoadState(core.Membership.Load)
					if err != nil {
						t.Fatal(err)
					}
					group, ok := core.localMembershipGroup()
					if !ok {
						t.Fatal("prior membership has no admitted owner")
					}
					b := &s.towerBubble
					b.active = core.ClientSceneInitialized
					b.members = append([]bubbleMember(nil), core.Membership.Members...)
					b.revision, b.localGroup = core.Membership.Revision, group
					if authority := core.Membership.Slots[group].Authority; authority != nil {
						if authority.Current != nil {
							value := authority.Current.bubbleReference
							b.current = &value
						}
						if authority.Requested != nil {
							value := authority.Requested.bubbleReference
							b.requested = &value
						}
						if authority.Flags != nil {
							b.memberVersion = *authority.Flags
						}
					}
					b.global, err = core.Globals.Marshal()
					if err != nil {
						t.Fatal(err)
					}
					b.world = core.World.Marshal()
					b.responseContext = prior.responseContext
					b.restoreSensorClock(sensorClockState{Sequence: prior.sequence, Frame: prior.sequence, At: time.Now()})
					t.Logf("prior context%d sequence%d membership%d load%+v current%+v requested%+v", prior.responseContext, prior.sequence, core.Membership.Revision, core.Load, b.current, b.requested)
					if externalClock {
						// Exogenous simulation input: conditional state+dispatch parity.
						// This is not inferred from packet arrival, an origin, or a
						// production delay. The immediate-boundary case above remains
						// separate so this declared input cannot hide that limitation.
						if sample.dispatch < prior.sequence {
							t.Fatal("supplied clock precedes retained floor")
						}
						b.restoreSensorClock(sensorClockState{Sequence: sample.dispatch, Frame: sample.dispatch, At: time.Now()})
						t.Logf("external simulation clock input%d", sample.dispatch)
					}
					if len(requests) != sample.requests {
						t.Fatal("ordered input inventory changed", len(requests))
					}
					for _, plain := range requests {
						request, err := ParseSelectedAccountRequest(plain.Payload)
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("input C%02x body%x", request.Kind, request.Body)
						if err := s.handleSelectedAccount(ctx, plain); err != nil {
							t.Fatal(err)
						}
					}
					if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
						t.Fatal(err)
					}
					// No comparison response is opened until all declared inputs and flush
					// have completed their actual writer receipts.
					var expected []SelectedAccountResponse
					for _, frame := range startupAuditConnectionFrames(t, path, 1, target) {
						if frame.Order != target || frame.ID != MsgSelectedAccountResp {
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
						t.Fatal("empty window")
					}
					if len(generated) != len(expected) {
						t.Fatalf("ordered row count got%d want%d", len(generated), len(expected))
					}
					exact, sensorRecords := 0, 0
					for i := 0; i < max(len(generated), len(expected)); i++ {
						if i < len(generated) {
							row := generated[i]
							t.Logf("generated%d kind%02x context%d bytes%d prefix%x", i, row.RowKind, row.Context, len(row.Body), row.Body[:min(32, len(row.Body))])
						}
						if i < len(expected) {
							row := expected[i]
							t.Logf("expected%d kind%02x context%d bytes%d prefix%x", i, row.RowKind, row.Context, len(row.Body), row.Body[:min(32, len(row.Body))])
						}
						if i < len(generated) && i < len(expected) {
							got, want := generated[i], expected[i]
							if got.Context != want.Context || got.RowKind != want.RowKind || got.Variant != want.Variant || got.ServiceToken != want.ServiceToken {
								t.Fatalf("ordered envelope mismatch at row%d", i)
							}
							equal := bytes.Equal(got.Marshal(), want.Marshal())
							if equal {
								exact++
							}
							if got.RowKind != SASensorAuthUpdate {
								if !equal {
									t.Fatalf("non-sensor response mismatch row%d", i)
								}
								continue
							}
							gotStream, _, gotSequence, _ := admissionStreamForTest(t, got.Body)
							wantStream, _, wantSequence, _ := admissionStreamForTest(t, want.Body)
							if len(gotStream.Records) != len(wantStream.Records) {
								t.Fatal("startup record count mismatch")
							}
							for j, record := range gotStream.Records {
								expectedRecord := wantStream.Records[j]
								if record.Key != expectedRecord.Key || record.Bits != expectedRecord.Bits || !bytes.Equal(record.Data, expectedRecord.Data) {
									t.Fatalf("startup record mismatch row%d record%d", i, j)
								}
								sensorRecords++
							}
							t.Logf("sensor row%d generated sequence%d target%d; exact ordered records%d", i, gotSequence, wantSequence, len(gotStream.Records))
						}
					}
					if externalClock && exact != len(expected) {
						t.Fatalf("state+supplied-dispatch window mismatch: exact%d/%d", exact, len(expected))
					}
					t.Logf("complete ordered Ready diagnostic: rows%d/%d exact%d, exact sensor records%d; mode%s plus declared final membership flush", len(generated), len(expected), exact, sensorRecords, mode)
				})
			})
		}
	}
}

// Observational inventory only: no decoded response feeds a generator here.
func TestOfflineStartupReadinessLoadSurvey(t *testing.T) {
	for _, sample := range []struct {
		name, path         string
		connection, cutoff int
	}{
		{"guardian-may", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 1, 606},
		{"guardian-may-encounter", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 1, 739},
		{"guardian-july30", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 1, 2837},
		{"venus-july28", "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 2, 14081},
		{"dark-june16", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", 9, 45006},
	} {
		t.Run(sample.name, func(t *testing.T) {
			path, err := resolveRepoRelativePath(sample.path)
			if err != nil {
				t.Fatal(err)
			}
			var load MembershipLoadState
			var membership towerMembership
			ready := 0
			for _, frame := range startupAuditConnectionFrames(t, path, sample.connection, sample.cutoff) {
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				if frame.ID == MsgSelectedAccountReq {
					request, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					if frame.Order < sample.cutoff-100 {
						continue
					}
					switch request.Kind {
					case SAMembershipAcknowledgement:
						if len(request.Body) == 4 {
							t.Logf("C24 frame%d ack%d retainedMembership%d serverGoal%d", frame.Order, binary.BigEndian.Uint32(request.Body), membership.Revision, load.GoalPhase)
						}
					case SAClientAuthoritativeDataUpdate:
						authority, ok := decodeWorldAuthority(request.Body)
						if !ok {
							t.Fatal("C15 decode", frame.Order)
						}
						var state any = "absent"
						if authority.State != nil {
							state = *authority.State
						}
						t.Logf("C15 frame%d authority current%+v requested%+v state%v", frame.Order, authority.Current, authority.Requested, state)
						if authority.SliceTransitionState != nil {
							goal, err := ParseWorldSliceTransitionState(authority.SliceTransitionState)
							if err != nil {
								t.Fatal(err)
							}
							t.Logf("C15 frame%d priorServerGoal%d reported%+v state%v current%+v", frame.Order, load.GoalPhase, goal, state, authority.Current)
						}
					case SAKind06:
						sense, err := DecodeStorySense(request.Body)
						if err != nil {
							t.Fatal("C06 decode", frame.Order, err)
						}
						for _, record := range sense.Records {
							if record.PlayerState != nil {
								t.Logf("C06 frame%d priorServerGoal%d playerReady%v started%v", frame.Order, load.GoalPhase, record.PlayerState.Core.Ready(), record.PlayerState.Core.Started())
							}
						}
					}
				}
				if frame.ID != MsgSelectedAccountResp {
					continue
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind == SAReplicateMembership {
					delta, ok := decodeTowerMembership(row.Body)
					if !ok {
						t.Fatal("S0b decode", frame.Order)
					}
					mergeTowerMembership(&membership, delta)
					if len(membership.Load) > 0 {
						load, err = ParseMembershipLoadState(membership.Load)
						if err != nil {
							t.Fatal(err)
						}
					}
					if frame.Order >= sample.cutoff-100 {
						var reported *WorldSliceTransitionState
						for _, slot := range delta.Slots {
							if slot.Authority != nil && slot.Authority.SliceTransitionState != nil {
								goal, err := ParseWorldSliceTransitionState(slot.Authority.SliceTransitionState)
								if err != nil {
									t.Fatal(err)
								}
								reported = &goal
							}
						}
						t.Logf("S0b frame%d context%d revision%d members%v load%v retainedGoal%d echoed%+v", frame.Order, frame.Context, delta.Revision, delta.Members != nil, delta.Load != nil, load.GoalPhase, reported)
					}
				}
				if row.RowKind == SASensorAuthUpdate {
					stream, err := parseSensorInitializationRecords(row.Body)
					if err != nil {
						t.Fatal(frame.Order, err)
					}
					for _, record := range stream.Records {
						if record.Key == (StorySensorKey{0x4786c0e0, 16, 3}) {
							life, err := readActivityLifetimeRecord(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							if life.Phase == ActivityLifetimeReady {
								ready++
							}
							if frame.Order >= sample.cutoff-100 {
								t.Logf("lifetime frame%d context%d phase%d precedingServerGoal%d", frame.Order, frame.Context, life.Phase, load.GoalPhase)
							}
						}
					}
				}
			}
			if ready == 0 {
				t.Fatal("no Ready observation in survey source")
			}
		})
	}
}
