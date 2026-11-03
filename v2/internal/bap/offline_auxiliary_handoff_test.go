//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// This diagnostic reconstructs both auxiliary admissions and earlier state.
// Expected target records are read only by the comparison after dispatch.
// The audit declares capture arrival intervals as its event clock, anchored by
// the earlier S04 anchor and retaining the last S05 floor. This is an explicit
// replay schedule, not a claim that
// arrival times recover the original server sampling or publisher dispatch time.
func TestOfflineAuxiliaryHandoff(t *testing.T) {
	for _, test := range []struct {
		run                                     string
		primary, source, target, cutoff, output int
		selection                               DirectorSelection
		sourceIndex, targetIndex                int32
	}{
		{"20260728-122404", 2, 3, 4, 14208, 14213, venusIshtarActivity, 80, 224},
		{"20260728-122404", 2, 3, 4, 14258, 14277, venusIshtarActivity, 80, 224},
		{"20260730-222358", 10, 11, 12, 14339, 14355, cosmodromePatrolActivity, 56, 48},
	} {
		t.Run(fmt.Sprintf("%s_%d", test.run, test.output), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", test.run, "decrypted/decrypted_bap.jsonl"))
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				scanner := bufio.NewScanner(file)
				scanner.Buffer(make([]byte, 65536), 16<<20)
				joins := map[int]SelectedAccountRequest{}
				type priorEvent struct {
					request  *SelectedAccountRequest
					response *SelectedAccountResponse
					at       float64
				}
				prior := map[int][]priorEvent{}
				priorKinds := map[int]map[SelectedAccountKind]int{}
				type timedInput struct {
					request SelectedAccountRequest
					at      float64
				}
				var inputs []timedInput
				var cutoffTime float64
				var expected []SelectedAccountResponse
				var expectedWindow []SelectedAccountResponse
				connection := -1
				for scanner.Scan() {
					var frame auditInputFrame
					if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
						t.Fatal(err)
					}
					if frame.Kind == "bap_connection" {
						connection++
					}
					if frame.Kind != "bap_frame" || (connection != test.primary && connection != test.source && connection != test.target) || frame.Order > test.output {
						continue
					}
					if frame.Order <= test.cutoff {
						cutoffTime = max(cutoffTime, frame.Timestamp)
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					if frame.ID == MsgSelectedAccountReq {
						request, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						if frame.Order <= test.cutoff {
							if priorKinds[connection] == nil {
								priorKinds[connection] = map[SelectedAccountKind]int{}
							}
							priorKinds[connection][request.Kind]++
							switch request.Kind {
							case SAJoinRequest, SAClientAuthoritativeDataUpdate, SAKind06,
								SAClientIdentityUpdate, SAMembershipAcknowledgement,
								SAActivityClientRequestRefresh, SASendClientHeartbeat,
								SAActivityClientKeepaliveRequest, SARefreshInspirations,
								SAIncident, SARequestPeerReservation, 0x20, 0x19, 0x1a:
								// Known input kind, not a claim that its pending effects
								// are restored. Each limitation is logged below.
							default:
								t.Fatalf("unclassified prior input stream%d frame%d kind%02x", connection, frame.Order, request.Kind)
							}
							if request.Kind == SAJoinRequest {
								joins[connection] = request
							}
							if request.Kind == SAClientAuthoritativeDataUpdate || request.Kind == SAMembershipAcknowledgement || request.Kind == SAKind06 && test.selection == venusIshtarActivity {
								prior[connection] = append(prior[connection], priorEvent{request: &request, at: frame.Timestamp})
							}
						} else if connection == test.target {
							inputs = append(inputs, timedInput{request, frame.Timestamp})
							t.Logf("window input frame%d row%d kind%02x header%08x", frame.Order, frame.Index, request.Kind, request.UnknownHeader)
							if request.Kind == SAActivityClientRequestRefresh {
								t.Logf("refresh body=%x", request.Body)
							}
						}
					}
					if frame.ID == MsgSelectedAccountResp {
						row, err := ParseSelectedAccountResponse(payload)
						if err != nil {
							t.Fatal(err)
						}
						row.Context = frame.Context
						if frame.Order <= test.cutoff {
							prior[connection] = append(prior[connection], priorEvent{response: &row, at: frame.Timestamp})
						}
						if connection == test.target && frame.Order > test.cutoff {
							expectedWindow = append(expectedWindow, row)
							if row.RowKind == SAReplicateMembership {
								membership, ok := decodeTowerMembership(row.Body)
								if !ok {
									t.Fatal("window membership")
								}
								t.Logf("retail membership frame%d revision%d members_present=%v load_present=%v", frame.Order, membership.Revision, membership.Members != nil, membership.Load != nil)
								for slot, group := range membership.Slots {
									if group.Authority != nil {
										t.Logf("retail group%d identity_present=%v Current=%v Requested=%v State=%v", slot, group.Identity != nil, group.Authority.Current != nil, group.Authority.Requested != nil, group.Authority.State)
										if group.Authority.Current != nil {
											t.Logf("retail Current ordinal%d index%d hash%x", group.Authority.Current.Ordinal, group.Authority.Current.Index, group.Authority.Current.Hash)
										}
									}
								}
							}
							t.Logf("retail window frame%d row%d kind%02x context%d bytes%d", frame.Order, frame.Index, row.RowKind, row.Context, len(row.Body))
							if row.RowKind == SASensorAuthUpdate {
								stream, _, sequence, start := admissionStreamForTest(t, row.Body)
								t.Logf("retail window S05 frame%d epoch%d sequence%d start%v records%d header%x", frame.Order, row.Body[0], sequence, start, len(stream.Records), row.Body[:min(len(row.Body), 47)])
								if len(stream.Records) < 5 {
									for _, record := range stream.Records {
										t.Logf("retail window record %v %dbits", record.Key, record.Bits)
									}
								}
							}
						}
						if connection == test.target && frame.Order == test.output {
							expected = append(expected, row)
						}
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatal(err)
				}
				if len(joins) != 3 || len(inputs) == 0 || len(expected) != 1 || expected[0].RowKind != SASensorAuthUpdate {
					t.Fatal("incomplete handoff neighborhood")
				}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
				_, _ = main.resourceActivity.selectActivity(test.selection)
				if kind := generatedStoryKind(test.selection); kind != "" {
					main.activity = &activityInstance{kind: kind}
				}
				join, err := ParseSelectedAccountJoin(joins[test.target].Body)
				if err != nil {
					t.Fatal(err)
				}
				account, character, err := main.accountProjectionState(ctx)
				if err != nil {
					t.Fatal(err)
				}
				for _, update := range []struct{ query, key, id string }{
					{"UPDATE accounts SET parent_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.AccountKey), account.ID},
					{"UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.CharacterKey), character.ID},
				} {
					if _, err := main.server.Store.DB().ExecContext(ctx, update.query, update.key, update.id); err != nil {
						t.Fatal(err)
					}
				}
				sessions := map[int]*Session{}
				for _, connection := range []int{test.primary, test.source, test.target} {
					request := joins[connection]
					main.activityServiceEntropy = bytes.NewReader(request.ServiceToken[:])
					s := &Session{id: fmt.Sprintf("stream%d", connection), role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
					main.server.Registry.register(s)
					if err := s.issueActivityServiceLease(nil); err != nil {
						t.Fatal(err)
					}
					if err := s.observeResourceJoin(ctx, request.Marshal()); err != nil {
						t.Fatal(err)
					}
					if _, err := s.admitSelectedAccountCore(ctx, request, test.selection); err != nil {
						t.Fatal(err)
					}
					if connection == test.primary && main.activity != nil {
						if err := s.attachGeneratedMission(main.activity.kind); err != nil {
							t.Fatal(err)
						}
					}
					core := s.selectedCore
					var clockAnchorTime float64
					var clockAnchorTicks uint32
					// Replicated S05 buffers are separate from extracted C06
					// feedback. Fresh empty sensed initialization is not a live
					// observation to overlay onto retained player authority.
					replicatedSenses := map[StorySensorKey]PlayerSensorObservation{}
					// Keep each stream's actual input/output observation order.
					// Applying all input after all output would overwrite newer
					// membership with an older client authority report.
					for _, event := range prior[connection] {
						if event.request != nil {
							if event.request.Kind == SAMembershipAcknowledgement {
								if len(event.request.Body) != 4 {
									t.Fatal("prior membership acknowledgement")
								}
								core.MembershipAcknowledged = binary.BigEndian.Uint32(event.request.Body)
								continue
							}
							if event.request.Kind == SAKind06 {
								update, err := decodeSelectedSense(*event.request)
								if err != nil {
									t.Fatal(err)
								}
								if core.Senses == nil {
									core.Senses = map[StorySensorKey]StorySenseRecord{}
								}
								for _, record := range update.Records {
									if old, ok := core.Senses[record.Sensor]; ok && old.Sequence >= record.Sequence {
										continue
									}
									core.Senses[record.Sensor] = record
									if record.PlayerState != nil {
										if core.PlayerSenseOwners == nil {
											core.PlayerSenseOwners = map[StorySensorKey]uint64{}
										}
										core.PlayerSenseOwners[record.Sensor] = core.Join.Identity.CharacterKey
									}
								}
								continue
							}
							update, ok := decodeWorldAuthority(event.request.Body)
							if !ok {
								t.Fatal("prior authority")
							}
							slot, ok := core.localMembershipGroup()
							if !ok {
								t.Fatal("prior input has no unique admitted group")
							}
							if core.Membership.Slots[slot].Authority == nil {
								core.Membership.Slots[slot].Authority = &worldAuthority{}
							}
							mergeWorldAuthority(core.Membership.Slots[slot].Authority, update)
							if update.Current != nil {
								s.towerBubble.current = &update.Current.bubbleReference
							}
							if update.Requested != nil {
								s.towerBubble.requested = &update.Requested.bubbleReference
							}
							continue
						}
						row := *event.response
						s.observeSelectedAccountResponses([]SelectedAccountResponse{row})
						switch row.RowKind {
						case 4:
							result, parseErr := ParseSelectedAccountJoinResult(row.Body)
							if parseErr != nil || result.ClockAnchorTicks < 0 {
								t.Fatalf("prior S04 clock: %+v %v", result, parseErr)
							}
							clockAnchorTime, clockAnchorTicks = event.at, uint32(result.ClockAnchorTicks)
						case SAReplicateMembership:
							membership, ok := decodeTowerMembership(row.Body)
							if !ok {
								t.Fatal("prior membership")
							}
							mergeTowerMembership(&core.Membership, membership)
							if connection == test.target {
								for _, member := range membership.Members {
									if member.Index >= 0 {
										t.Logf("prior member index%d group%d unknown20%x ready%v", member.Index, member.Group, member.Unknown20, member.Ready)
									}
								}
							}
						case SAGlobalActivityState:
							core.Globals, err = ParseGlobalActivityState(row.Body)
							core.Published = true
						case 2:
							core.World, err = ParseWorldGlobalsState(row.Body)
						case SASensorAuthUpdate:
							stream, _, sequence, streamStart := admissionStreamForTest(t, row.Body)
							if streamStart && len(stream.Records) > 0 && core.Role != SelectedAccountPrimaryStream {
								if reference, committed := core.sceneReference(&s.towerBubble); reference != nil && reference.Index >= 0 {
									if err := s.claimPublicScene(core, reference.Index); err != nil {
										t.Fatal(err)
									}
									if core.VisitedScenes == nil {
										core.VisitedScenes = map[int32]bool{}
									}
									core.VisitedScenes[reference.Index] = true
									core.ClientSceneInitialized = committed
									s.towerBubble.active = committed
									s.towerBubble.snapshotSent = true
								}
							}
							s.towerBubble.sensorSequence = max(s.towerBubble.sensorSequence, sequence)
							for _, record := range stream.Records {
								if core.VisitedSensors == nil {
									core.VisitedSensors = map[StorySensorKey]bool{}
								}
								core.VisitedSensors[record.Key] = true
								if record.Key.Variant == 5 {
									state := sequenceAuthorityForAudit(t, record.initialSensorRecord)
									if state != nil {
										if core.MissionAuthority == nil {
											core.MissionAuthority = map[StorySensorKey]missionSensorState{}
										}
										core.MissionAuthority[record.Key] = *state
									}
								}
								if record.Key.Variant != 12 {
									continue
								}
								player, err := parsePlayerSensorRecord(record.initialSensorRecord)
								if err != nil {
									t.Fatal(err)
								}
								if core.MissionAuthority == nil {
									core.MissionAuthority = map[StorySensorKey]missionSensorState{}
								}
								if player.Authority != nil {
									core.MissionAuthority[record.Key] = missionPlayerState{*player.Authority}
								}
								if player.Sense != nil {
									replicatedSenses[record.Key] = *player.Sense
								}

							}
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					t.Logf("stream%d prior input kinds=%v; restoration is per-stream, not shared cross-stream replay", connection, priorKinds[connection])
					for kind := range priorKinds[connection] {
						switch kind {
						case SAJoinRequest:
							// Real prior credential issuance/admission above.
						case SAClientAuthoritativeDataUpdate, SAMembershipAcknowledgement:
							// Chronological typed state restoration above.
						case SAKind06:
							if test.selection != venusIshtarActivity {
								t.Logf("INCOMPLETE stream%d C06: Patrol header word2 remains undecoded; prior S05 authority only", connection)
							}
						case SAClientIdentityUpdate:
							t.Logf("INCOMPLETE stream%d C16: identity comes from prior S0b; pending identity publication is not reconstructed", connection)
						case SAActivityClientRequestRefresh, SASendClientHeartbeat, SAActivityClientKeepaliveRequest, SARefreshInspirations:
							t.Logf("INCOMPLETE stream%d kind%02x: earlier outputs restore state, outstanding publication demand is not reconstructed", connection, kind)
						case SAIncident:
							t.Logf("INCOMPLETE stream%d incident: prior replicated controller state only; incident side effects are not replayed", connection)
						case SARequestPeerReservation:
							t.Logf("INCOMPLETE stream%d reservation: prior descriptors only; reservation lease state is not restored", connection)
						case 0x20, 0x19, 0x1a:
							t.Logf("INCOMPLETE stream%d kind%02x: prior ownership snapshots only; pending release/write receipts are not restored", connection, kind)
						default:
							t.Fatalf("missing prior input restoration classification %02x", kind)
						}
					}
					t.Logf("stream%d retained S05 player buffers=%d (separate from %d C06 observations)", connection, len(replicatedSenses), len(core.Senses))
					clock := sensorClockState{Sequence: s.towerBubble.sensorSequence}
					if clockAnchorTime != 0 {
						clock.At = time.Now().Add(time.Duration((clockAnchorTime - cutoffTime) * float64(time.Second)))
						clock.Frame = clockAnchorTicks
					}
					s.towerBubble.restoreSensorClock(clock)
					t.Logf("declared clock stream%d earlier S04 anchor%d at%.6f cutoff%.6f retained S05 floor%d; arrival timestamp approximates sampling, not recovered dispatch", connection, clockAnchorTicks, clockAnchorTime, cutoffTime, clock.Sequence)
					sessions[connection] = s
				}
				source, target := sessions[test.source], sessions[test.target]
				if slot, ok := target.selectedCore.localMembershipGroup(); ok {
					state, _ := json.Marshal(target.selectedCore.Membership.Slots[slot].Authority)
					t.Logf("cutoff local group%d authority %s", slot, state)
				}
				if err := source.claimPublicScene(source.selectedCore, test.sourceIndex); err != nil {
					t.Fatal(err)
				}
				target.outbound = make(chan outboundBatch, 16)
				target.conn = &missionLevelWriteConn{}
				target.crypto, target.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
				var rows []SelectedAccountResponse
				var rowsMu sync.Mutex
				done := make(chan struct{})
				go func() {
					defer close(done)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-target.outbound:
							err := target.writeMessages(batch.messages)
							for _, message := range batch.messages {
								row, decodeErr := ParseSelectedAccountResponse(message.payload)
								if decodeErr != nil {
									err = decodeErr
									break
								}
								row.Context = message.context
								rowsMu.Lock()
								rows = append(rows, row)
								rowsMu.Unlock()
							}
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				defer func() { target.retireSelectedAccountCore(); cancel(); <-done }()
				if !target.selectedCore.Published {
					// Earlier successful C03 and no S01 leave the production
					// auxiliary initializer pending at this cutoff.
					target.mu.Lock()
					target.selectedCore.Publication.initial = true
					target.scheduleSelectedAccountPublication(ctx, target.selectedCore)
					target.mu.Unlock()
				}
				deliveredMembership := cloneMembershipDelta(target.selectedCore.Membership)
				previousInputTime := cutoffTime
				for _, event := range inputs {
					if event.at < previousInputTime {
						t.Fatal("nonmonotonic input arrival clock")
					}
					time.Sleep(time.Duration((event.at - previousInputTime) * float64(time.Second)))
					synctest.Wait()
					previousInputTime = event.at
					input := event.request
					if input.Kind == SAClientAuthoritativeDataUpdate {
						update, ok := decodeWorldAuthority(input.Body)
						if !ok {
							t.Fatal("window authority")
						}
						if update.Current != nil {
							t.Logf("input C15 Current ordinal%d index%d", update.Current.Ordinal, update.Current.Index)
						}
						if update.State != nil {
							t.Logf("input C15 State%d", *update.State)
						}
					}
					if input.Kind == SAClientIdentityUpdate {
						if slot, ok := target.selectedCore.localMembershipGroup(); ok {
							t.Logf("C16 matches prior admitted membership identity=%v", bytes.Equal(input.Body, target.selectedCore.Membership.Slots[slot].Identity))
						}
					}
					rowsMu.Lock()
					before := len(rows)
					rowsMu.Unlock()
					if err := target.handleSelectedAccount(ctx, Plaintext{Payload: input.Marshal()}); err != nil {
						t.Fatalf("input%02x: %v", input.Kind, err)
					}
					rowsMu.Lock()
					for _, row := range rows[before:] {
						t.Logf("input%02x immediate kind%02x context%d bytes%d", input.Kind, row.RowKind, row.Context, len(row.Body))
					}
					rowsMu.Unlock()
				}
				// Declared normal flush after the complete input bundle. This does
				// not claim the captured server used this dispatch ordering.
				time.Sleep(selectedAccountPublicationInterval)
				synctest.Wait()
				if source.selectedCore.PublicWorld.Owners[test.sourceIndex].session != source || source.selectedCore.PublicWorld.Owners[test.targetIndex].session != target {
					t.Fatal("handoff lost source/target owners")
				}
				target.retireSelectedAccountCore()
				cancel()
				<-done
				matches := 0
				for _, row := range rows {
					if row.RowKind == SAReplicateMembership {
						delta, ok := decodeTowerMembership(row.Body)
						if !ok {
							t.Fatal("generated membership")
						}
						mergeTowerMembership(&deliveredMembership, delta)
					}
					literal := row.Context == expected[0].Context && bytes.Equal(row.Marshal(), expected[0].Marshal())
					if literal {
						matches++
					}
					t.Logf("generated kind%02x context%d bytes%d target_literal=%v", row.RowKind, row.Context, len(row.Body), literal)
					if row.RowKind == SASensorAuthUpdate {
						generated, _, sequence, start := admissionStreamForTest(t, row.Body)
						retail, _, retailSequence, retailStart := admissionStreamForTest(t, expected[0].Body)
						t.Logf("scene records=%d/%d epoch=%d/%d sequence=%d/%d start=%v/%v", len(generated.Records), len(retail.Records), row.Body[0], expected[0].Body[0], sequence, retailSequence, start, retailStart)
						byKey := map[StorySensorKey]initialSensorRecord{}
						for _, record := range retail.Records {
							byKey[record.Key] = record.initialSensorRecord
						}
						extraFamilies := map[int]int{}
						for _, record := range generated.Records {
							if _, exists := byKey[record.Key]; !exists {
								extraFamilies[record.Key.Variant]++
							}
						}
						t.Logf("extra generated record families=%v", extraFamilies)
						equal := 0
						for _, record := range generated.Records {
							if other, ok := byKey[record.Key]; ok && record.Bits == other.Bits && bytes.Equal(record.Data, other.Data) {
								equal++
							} else if ok {
								t.Logf("different sensor %v bits%d/%d", record.Key, record.Bits, other.Bits)
								if record.Key.Variant == 5 {
									t.Logf("sequence bytes generated=%x retail=%x", record.Data, other.Data)
								}
							}
						}
						t.Logf("exact sensor records=%d/%d; target data never initializes generator", equal, len(retail.Records))
					}
				}
				// Byte grouping and serials are not the acceptance boundary. Check
				// that actual delivered membership retains the last owned inputs.
				for _, input := range inputs {
					if input.request.Kind == SAClientIdentityUpdate {
						found := false
						for _, group := range deliveredMembership.Slots {
							found = found || bytes.Equal(group.Identity, input.request.Body)
						}
						if !found {
							t.Fatal("handoff lost observed connection identity")
						}
					}
				}
				for i := len(inputs) - 1; i >= 0; i-- {
					if inputs[i].request.Kind != SAClientAuthoritativeDataUpdate {
						continue
					}
					update, ok := decodeWorldAuthority(inputs[i].request.Body)
					if !ok || update.Current == nil {
						continue
					}
					found := false
					for _, group := range deliveredMembership.Slots {
						if group.Authority != nil && group.Authority.Current != nil {
							found = found || group.Authority.Current.Index == update.Current.Index && group.Authority.Current.Ordinal == update.Current.Ordinal
						}
					}
					if !found {
						t.Fatal("handoff lost final observed Current")
					}
					t.Logf("BEHAVIOR final Current%d ordinal%d and observed identity delivered; independent source/target ownership preserved", update.Current.Index, update.Current.Ordinal)
					break
				}
				t.Logf("BOUNDED window diagnostic (incomplete shared checkpoint) cutoff%d target%d: literal target matches=%d/1 generated rows=%d retail rows=%d; differences remain diagnostic failures, not normalized equality", test.cutoff, test.output, matches, len(rows), len(expectedWindow))
			})
		})
	}
}

// Decode earlier, preload and committed player records separately. This is
// observational coverage, not generation or a target-derived initialization.
func TestOfflineAuxiliaryPlayerHistory(t *testing.T) {
	for _, test := range []struct {
		run                                        string
		firstConnection, lastConnection, lastFrame int
	}{
		{"20260728-122404", 3, 4, 14290},
		{"20260730-222358", 11, 12, 22192},
	} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", test.run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		connection := -1
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if connection < test.firstConnection || connection > test.lastConnection || frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountResp || frame.Order > test.lastFrame {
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
			if row.RowKind != SASensorAuthUpdate {
				if row.RowKind == SAReplicateMembership && connection == test.lastConnection {
					membership, ok := decodeTowerMembership(row.Body)
					if !ok {
						t.Fatal("membership")
					}
					if test.run == "20260730-222358" && frame.Order >= 19190 && frame.Order <= 19400 {
						value, err := json.Marshal(struct {
							Slots    []towerGroup
							Counters [3]*uint32
						}{membership.Slots[:2], membership.Counters})
						if err != nil {
							t.Fatal(err)
						}
						t.Logf("departure frame%d %s", frame.Order, value)
					}
					for slot, group := range membership.Slots {
						if len(group.Identity) == 40 {
							t.Logf("%s connection%d frame%d slot%d character%x", test.run, connection, frame.Order, slot, binary.BigEndian.Uint64(group.Identity[24:32]))
						}
					}
				}
				continue
			}
			stream, _, sequence, start := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key.Variant != 12 || record.Key.Index > 1 {
					continue
				}
				player, err := parsePlayerSensorRecord(record.initialSensorRecord)
				if err != nil {
					t.Fatal(err)
				}
				body, err := json.Marshal(player)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("%s connection%d frame%d clock%d start%v player%d bits%d %s", test.run, connection, frame.Order, sequence, start, record.Key.Index, record.Bits, body)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// Classification only: target key sets are never used by generation. Authored
// global placements and committed scene-local placements are separate scopes.
func TestOfflineAuxiliaryRegistrationHistory(t *testing.T) {
	for _, test := range []struct {
		run, catalog             string
		source, target           int
		sourceScene, targetScene int32
		lastFrame                int
	}{
		{"20260728-122404", "venus_world", 3, 4, 80, 224, 14500},
		{"20260730-222358", "patrol_world", 11, 12, 56, 48, 22192},
	} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", test.run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		connection := -1
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" || frame.Order > test.lastFrame || (connection != test.source && connection != test.target) {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == MsgSelectedAccountReq {
				request, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				if request.Kind == SAClientAuthoritativeDataUpdate {
					authority, ok := decodeWorldAuthority(request.Body)
					if !ok {
						t.Fatal("authority")
					}
					if authority.Current != nil || authority.Requested != nil {
						t.Logf("%s conn%d frame%d Current%+v Requested%+v", test.run, connection, frame.Order, authority.Current, authority.Requested)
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
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, _, start := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key.Variant == 5 && test.catalog == "venus_world" {
					r := newBubbleReader(record.Data)
					reset, present := r.bit(), r.bit()
					if !present {
						continue
					}
					tick := int32(uint32(r.u(32)) ^ 0x80000000)
					marker := r.u(8)
					count := r.u(2)
					for range count {
						r.u(32)
					}
					source := readSensorReference(r)
					if r.err != nil {
						t.Fatal(r.err)
					}
					t.Logf("%s conn%d frame%d sequence%v reset%v tick%d marker%d args%d source%+v", test.run, connection, frame.Order, record.Key, reset, tick, marker, count, source)
				}
			}
			if !start || len(stream.Records) == 0 {
				continue
			}
			index := test.targetScene
			if connection == test.source {
				index = test.sourceScene
			}
			scene, err := destinationPackageScene(test.catalog, index)
			if err != nil {
				t.Fatal(err)
			}
			all, globals := map[StorySensorKey]bool{}, map[StorySensorKey]bool{}
			for _, definition := range scene.Sensors {
				if definition.Key == "4786c0e0" || !sensorResourceScopeAllows(definition, SelectedAccountCurrentWorldStream) {
					continue
				}
				key, err := definition.sensorKey()
				if err != nil {
					t.Fatal(err)
				}
				all[key] = true
				if definition.Global {
					globals[key] = true
				}
			}
			actual := map[StorySensorKey]bool{}
			for _, record := range stream.Records {
				actual[record.Key] = true
			}
			t.Logf("%s conn%d frame%d scene%d keys%d global_equal%v all_equal%v", test.run, connection, frame.Order, index, len(actual), reflect.DeepEqual(actual, globals), reflect.DeepEqual(actual, all))
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// This is deliberately a row-level oracle: the connected-mask S0b row earlier in frame
// 19363 establish departure. It does not claim to generate those membership
// rows or the complete packet from the captured remote client's inputs.
func TestOfflineAmbientDepartureAfterMembership(t *testing.T) {
	file, err := os.Open("../../../captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	core := &selectedAccountCore{
		Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream,
		MissionAuthority:  map[StorySensorKey]missionSensorState{},
		Senses:            map[StorySensorKey]StorySenseRecord{},
		PlayerSenseOwners: map[StorySensorKey]uint64{},
	}
	key := StorySensorKey{0xeaaf16e2, 12, 0}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 16<<20)
	connection, priorSnapshots, departureRows := -1, 0, 0
	compared := false
	for scanner.Scan() {
		var frame auditInputFrame
		if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Kind == "bap_connection" {
			connection++
		}
		if connection != 12 || frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountResp || frame.Order > 19363 {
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
		if row.RowKind == SAReplicateMembership {
			membership, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("membership")
			}
			core.mergeMembership(membership)
			if frame.Order == 19363 {
				departureRows++
			}
			continue
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		if frame.Order == 19363 {
			// Freeze generation before parsing the expected target record.
			characters, err := core.ambientPlayerCharacters(16)
			if err != nil || characters[0] != 0 || priorSnapshots < 2 || departureRows != 1 {
				t.Fatalf("incomplete preceding departure state: %v snapshots=%d rows=%d %v", characters, priorSnapshots, departureRows, err)
			}
			generated, err := core.ambientPlayerRecord(key, characters[0], true, false).marshal()
			if err != nil {
				t.Fatal(err)
			}
			stream, _, _, _ := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				if record.Key != key {
					continue
				}
				if generated.Bits != record.Bits || !bytes.Equal(generated.Data, record.Data) {
					t.Fatalf("departure record differs: generated %d bits, retail %d", generated.Bits, record.Bits)
				}
				compared = true
				t.Logf("frame19363 row%d exact %d-bit empty player; prior snapshots=%d, preceding same-frame membership rows=%d", frame.Index, generated.Bits, priorSnapshots, departureRows)
			}
			continue
		}
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			if record.Key != key {
				continue
			}
			player, err := parsePlayerSensorRecord(record.initialSensorRecord)
			if err != nil {
				t.Fatal(err)
			}
			if player.Authority != nil {
				core.MissionAuthority[key] = missionPlayerState{*player.Authority}
			}
			if player.Sense != nil && player.Sense.State != nil {
				core.Senses[key] = StorySenseRecord{Sensor: key, PlayerState: player.Sense.State, Sequence: player.Sense.Sequence}
				if authority, ok := core.MissionAuthority[key].(missionPlayerState); ok {
					if core.PlayerSenseOwners == nil {
						core.PlayerSenseOwners = map[StorySensorKey]uint64{}
					}
					core.PlayerSenseOwners[key] = authority.CharacterKey
				}
				priorSnapshots++
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if !compared {
		t.Fatal("missing departure target")
	}
}

func TestOfflineAmbientObservationIdentity(t *testing.T) {
	for _, run := range []string{"20260728-122404", "20260730-222358"} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		var character uint64
		zero, matching, different := 0, 0, 0
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				character = 0
			}
			if frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountReq {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			request, err := ParseSelectedAccountRequest(payload)
			if err != nil {
				t.Fatal(err)
			}
			if request.Kind == SAJoinRequest {
				join, err := ParseSelectedAccountJoin(request.Body)
				if err == nil {
					character = join.Identity.CharacterKey
				}
			}
			if request.Kind != 6 {
				continue
			}
			update, err := decodeSelectedSense(request)
			if err != nil {
				continue // Other schema families are outside this bounded survey.
			}
			for _, record := range update.Records {
				if record.Sensor.Key != 0xeaaf16e2 || record.Sensor.Variant != 12 || record.PlayerState == nil {
					continue
				}
				switch record.PlayerState.CharacterKey {
				case 0:
					zero++
				case character:
					matching++
				default:
					different++
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s decoded ambient C06 player identity zero=%d matching=%d other=%d", run, zero, matching, different)
	}
}

// Read-only survey of independently authored ambient-music placements. These
// outputs classify startup state; none is used to initialize a compared target.
func TestOfflineAmbientSequenceHistory(t *testing.T) {
	names := map[StorySensorKey]string{}
	scenes, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	for _, catalog := range []string{"venus_world", "mars_world"} {
		for _, scene := range scenes[catalog] {
			for _, definition := range scene.Sensors {
				if definition.Variant == 5 && definition.Name == "seq_ambient_music" {
					key, err := definition.sensorKey()
					if err != nil {
						t.Fatal(err)
					}
					names[key] = catalog
				}
			}
		}
	}
	for _, run := range []string{"20260616-161919", "20260728-122404", "20260730-222358"} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		connection := -1
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" || frame.ID != MsgSelectedAccountResp {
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
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, sequence, start := admissionStreamForTest(t, row.Body)
			for _, record := range stream.Records {
				catalog, found := names[record.Key]
				if !found {
					continue
				}
				r := newBubbleReader(record.Data)
				reset, present := r.bit(), r.bit()
				if !present {
					continue
				}
				tick := int32(uint32(r.u(32)) ^ 0x80000000)
				marker, count := r.u(8), r.u(2)
				for range count {
					r.u(32)
				}
				source := readSensorReference(r)
				if r.err != nil {
					t.Fatal(r.err)
				}
				t.Logf("%s conn%d frame%d %s %v clock%d start%v reset%v tick%d marker%d args%d source%+v", run, connection, frame.Order, catalog, record.Key, sequence, start, reset, tick, marker, count, source)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func sequenceAuthorityForAudit(t *testing.T, record initialSensorRecord) *SequenceSensorState {
	t.Helper()
	r := newBubbleReader(record.Data)
	r.bit() // Reset applies to this publication, not retained command state.
	if !r.bit() {
		return nil
	}
	state := &SequenceSensorState{StartTick: int32(uint32(r.u(32)) ^ 0x80000000), Marker: uint8(r.u(8))}
	count := r.u(2)
	for range count {
		state.Arguments = append(state.Arguments, uint32(r.u(32)))
	}
	state.Source = readSensorReference(r)
	if r.err != nil || r.BitOffset() != record.Bits {
		t.Fatalf("invalid sequence authority extent: %v %d/%d", r.err, r.BitOffset(), record.Bits)
	}
	return state
}

// Observational publication survey only. It does not use later membership rows
// to initialize a generator or assume each identity update needs an immediate
// response on its source connection.
func TestOfflineClientIdentityPublicationHistory(t *testing.T) {
	for _, run := range []string{"20260609-154432", "20260728-122404", "20260730-222358"} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		type identityEvent struct {
			connection, frame int
			at                float64
			identity          []byte
			matched           bool
		}
		var events []*identityEvent
		connection := -1
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == MsgSelectedAccountReq {
				request, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				if request.Kind == SAClientIdentityUpdate {
					if _, err := ParseSelectedAccountJoinIdentity(request.Body); err != nil {
						t.Fatal(err)
					}
					events = append(events, &identityEvent{connection: connection, frame: frame.Order, at: frame.Timestamp, identity: bytes.Clone(request.Body)})
				}
			}
			if frame.ID != MsgSelectedAccountResp {
				continue
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != SAReplicateMembership {
				continue
			}
			membership, ok := decodeTowerMembership(row.Body)
			if !ok {
				t.Fatal("membership")
			}
			for _, event := range events {
				if event.matched {
					continue
				}
				for slot, group := range membership.Slots {
					if !bytes.Equal(group.Identity, event.identity) {
						continue
					}
					event.matched = true
					if run == "20260728-122404" && event.frame == 14269 {
						t.Logf("later identity membership revision%d Current=%v Requested=%v members=%v", membership.Revision, group.Authority != nil && group.Authority.Current != nil, group.Authority != nil && group.Authority.Requested != nil, membership.Members != nil)
					}
					t.Logf("%s C16 conn%d frame%d -> S0b conn%d frame%d slot%d elapsed%.6f bytes%d same_stream=%v", run, event.connection, event.frame, connection, frame.Order, slot, frame.Timestamp-event.at, len(row.Body), connection == event.connection)
					break
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		for _, event := range events {
			if !event.matched {
				t.Logf("%s C16 conn%d frame%d no later literal identity publication in this captured run", run, event.connection, event.frame)
			}
		}
	}
}
