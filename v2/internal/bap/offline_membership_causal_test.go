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
	"testing"
	"testing/synctest"
)

// Unlike the cold-start dispatch diagnostic, this oracle restores only earlier
// server membership history. The target is never used to initialize generation.
// July30's Gate Lord and Ishtar share the Venus scene registry; this checks the
// common membership transition, not Gate Lord mission/global-state generation.
func TestOfflineMembershipCausalTransitions(t *testing.T) {
	auditOfflineMembershipTransitions(t, false)
}

// This diagnostic compares complete selected-account target rows for declared
// prepare/flush events. Those events are audit inputs, not recovered retail
// dispatch timestamps; intervening windows and transport framing remain separate.
func TestOfflineMembershipTargetPackets(t *testing.T) {
	auditOfflineMembershipTransitions(t, true)
}

func auditOfflineMembershipTransitions(t *testing.T, completePacket bool) {
	for _, test := range []struct {
		name, run                 string
		connection, input, target int
		normalFlush               bool
	}{
		{"private_stage4", "20260730-222358", 14, 27878, 27879, false},
		{"public_stage3_july28", "20260728-122404", 2, 13901, 13902, false},
		{"public_stage3_july30", "20260730-222358", 14, 28049, 28050, false},
		{"sparse_peer_july28", "20260728-122404", 2, 13918, 13921, true},
		{"sparse_peer_july30", "20260730-222358", 14, 28063, 28068, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path := filepath.Join("../../../captures/ps3/traffic", test.run, "decrypted/decrypted_bap.jsonl")
				file, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				scanner := bufio.NewScanner(file)
				scanner.Buffer(make([]byte, 65536), 16<<20)
				connection := -1
				var preceding towerMembership
				var globalBody []byte
				var precedingGlobal GlobalActivityState
				var precedingWorld WorldGlobalsState
				var request SelectedAccountRequest
				var expected SelectedAccountResponse
				var targetRows []SelectedAccountResponse
				var join SelectedAccountJoin
				var priorFrames []int
				var priorResponses []SelectedAccountResponse
				priorCurrent := int32(-1)
				initializedScenes := map[int32]int{}
				visitedSensors := map[StorySensorKey]bool{}
				for scanner.Scan() {
					var frame auditInputFrame
					if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
						t.Fatal(err)
					}
					if frame.Kind == "bap_connection" {
						connection++
					}
					if frame.Kind != "bap_frame" || connection != test.connection {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					if frame.ID == MsgSelectedAccountReq && frame.Order <= test.input {
						input, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						if input.Kind == SAJoinRequest {
							join, err = ParseSelectedAccountJoin(input.Body)
							if err != nil {
								t.Fatal(err)
							}
						}
						if frame.Order == test.input && input.Kind == SAClientAuthoritativeDataUpdate {
							request = input
						}
						if frame.Order < test.input && input.Kind == SAClientAuthoritativeDataUpdate {
							authority, ok := decodeWorldAuthority(input.Body)
							if !ok {
								t.Fatal("invalid preceding authority", frame.Order)
							}
							if authority.Current != nil {
								priorCurrent = authority.Current.Index
							}
						}
					}
					if frame.ID != MsgSelectedAccountResp || frame.Order > test.target {
						continue
					}
					response, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					response.Context = frame.Context
					if frame.Order == test.target {
						targetRows = append(targetRows, response)
					}
					if frame.Order < test.input {
						priorResponses = append(priorResponses, response)
						if response.RowKind == SASensorAuthUpdate {
							records, err := parseSensorInitializationRecords(response.Body)
							if err != nil {
								t.Fatal(frame.Order, err)
							}
							for _, record := range records.Records {
								visitedSensors[record.Key] = true
							}
							if priorCurrent >= 0 && bitAt(response.Body, records.HeaderBits-1) != 0 && len(records.Records) > 0 {
								// A client Current followed by a scene stream-start predates
								// this target; server membership can echo Current later.
								initializedScenes[priorCurrent] = frame.Order
							}
						}
						switch response.RowKind {
						case SAGlobalActivityState:
							precedingGlobal, err = ParseGlobalActivityState(response.Body)
							globalBody = append([]byte(nil), response.Body...)
						case 2: // world_globals_state
							precedingWorld, err = ParseWorldGlobalsState(response.Body)
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					if response.RowKind != SAReplicateMembership {
						continue
					}
					if frame.Order < test.input {
						membership, ok := decodeTowerMembership(response.Body)
						if !ok {
							t.Fatal("invalid preceding membership", frame.Order)
						}
						mergeTowerMembership(&preceding, membership)
						priorFrames = append(priorFrames, frame.Order)
					} else if frame.Order == test.target {
						expected = response
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatal(err)
				}
				if len(priorFrames) == 0 || request.Kind != SAClientAuthoritativeDataUpdate || expected.Body == nil || join.Identity.CharacterKey == 0 {
					t.Fatal("incomplete independent input/history/target")
				}

				ctx := context.Background()
				main := newPeerPublicationSession(t, NewRegistry(), nil, test.name)
				account, character, err := main.accountProjectionState(ctx)
				if err != nil {
					t.Fatal(err)
				}
				for _, update := range []struct {
					query, key string
					id         string
				}{
					{"UPDATE accounts SET parent_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.AccountKey), account.ID},
					{"UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.CharacterKey), character.ID},
				} {
					if _, err := main.server.Store.DB().ExecContext(ctx, update.query, update.key, update.id); err != nil {
						t.Fatal(err)
					}
				}
				primary := &Session{id: "primary", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
				main.server.Registry.register(primary)
				if err := primary.issueActivityServiceLease(nil); err != nil {
					t.Fatal(err)
				}
				token := primary.currentServiceToken()
				admittedJoin := join // Earlier C03 identity; only the issued lease token is mapped.
				admittedJoin.ServiceToken = binary.BigEndian.Uint64(token[:])
				body, err := admittedJoin.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				admission := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
				if err := primary.observeResourceJoin(ctx, admission.Marshal()); err != nil {
					t.Fatal(err)
				}
				if _, err := primary.admitSelectedAccountCore(ctx, admission, venusIshtarActivity); err != nil {
					t.Fatal(err)
				}
				primary.outbound = make(chan outboundBatch, 16)
				primary.conn = &missionLevelWriteConn{}
				primary.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
				primary.cryptoReady = true
				var emitted []SelectedAccountResponse
				ctx, cancel := context.WithCancel(ctx)
				writerDone := make(chan struct{})
				defer func() { cancel(); <-writerDone }()
				go func() {
					defer close(writerDone)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-primary.outbound:
							err := primary.writeMessages(batch.messages)
							for _, message := range batch.messages {
								if message.msgID != MsgSelectedAccountResp {
									err = fmt.Errorf("unexpected message %d", message.msgID)
									break
								}
								response, decodeErr := ParseSelectedAccountResponse(message.payload)
								if decodeErr != nil {
									err = decodeErr
									break
								}
								response.Context = message.context
								emitted = append(emitted, response)
							}
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				core, bubble := primary.selectedCore, &primary.towerBubble
				for _, response := range priorResponses {
					bubble.observe(response)
				}
				for index, frame := range initializedScenes {
					core.VisitedScenes[index] = true
					t.Logf("earlier Current%d plus stream-start at %d initialized scene", index, frame)
				}
				core.VisitedSensors = visitedSensors
				core.ClientSceneInitialized = priorCurrent >= 0 && initializedScenes[priorCurrent] != 0
				bubble.active = core.ClientSceneInitialized
				core.Membership = preceding
				core.Published = globalBody != nil
				core.Globals, core.World = precedingGlobal, precedingWorld
				bubble.global = globalBody
				core.Load, err = ParseMembershipLoadState(preceding.Load)
				if err != nil {
					t.Fatal(err)
				}
				bubble.members = append([]bubbleMember(nil), preceding.Members...)
				bubble.revision = preceding.Revision
				authority := preceding.Slots[0].Authority
				if authority == nil {
					t.Fatal("missing preceding authority")
				}
				if authority.Current != nil {
					ref := authority.Current.bubbleReference
					bubble.current = &ref
				}
				if authority.Requested != nil {
					ref := authority.Requested.bubbleReference
					bubble.requested = &ref
				}
				if authority.Flags != nil {
					bubble.memberVersion = *authority.Flags
				}
				// Service tokens are exogenous lease credentials, mapped explicitly.
				request.ServiceToken = primary.currentServiceToken()
				if err := primary.handleSelectedAccount(ctx, Plaintext{ID: MsgSelectedAccountReq, Payload: request.Marshal()}); err != nil {
					t.Fatal(err)
				}
				if test.normalFlush {
					// Explicit scheduler input: freeze current normal demand, then enqueue.
					// It does not select fields, payloads, revisions or expected contexts.
					primary.mu.Lock()
					primary.prepareSelectedAccountPublicationLocked(core)
					primary.mu.Unlock()
					if err := primary.flushSelectedAccountPublication(ctx, core); err != nil {
						t.Fatal(err)
					}
				}
				// Stop and join the writer before reading its immutable output. Virtual
				// time keeps the normal timer from racing an explicitly declared flush.
				cancel()
				<-writerDone
				var membership *SelectedAccountResponse
				var kinds []SelectedAccountKind
				for i := range emitted {
					kinds = append(kinds, emitted[i].RowKind)
					if emitted[i].RowKind == SAGlobalActivityState {
						t.Logf("global publication equals preceding: %v", bytes.Equal(emitted[i].Body, globalBody))
					}
					if emitted[i].RowKind == 2 {
						t.Logf("world publication equals preceding: %v", bytes.Equal(emitted[i].Body, precedingWorld.Marshal()))
					}
					if emitted[i].RowKind == SAReplicateMembership {
						if membership != nil {
							t.Fatal("duplicate membership output")
						}
						membership = &emitted[i]
					}
				}
				t.Logf("complete generated output kinds: %v", kinds)
				if completePacket {
					if len(emitted) != len(targetRows) {
						t.Fatalf("generated %d rows, target packet has %d", len(emitted), len(targetRows))
					}
					for i, want := range targetRows {
						want.ServiceToken = primary.currentServiceToken() // Declared admission credential mapping only.
						if !bytes.Equal(emitted[i].Marshal(), want.Marshal()) {
							t.Fatalf("complete selected-account payload %d differs from target packet", i)
						}
						t.Logf("BAP context generated=%d captured=%d (prior contexts restored)", emitted[i].Context, want.Context)
					}
				}
				if membership == nil {
					t.Fatal("no membership output")
				}

				if !bytes.Equal(membership.Body, expected.Body) {
					t.Fatalf("input %d, earlier membership %v: generated %d-byte membership differs from target %d (%d bytes)\ngot %x\nwant %x", test.input, priorFrames, len(membership.Body), test.target, len(expected.Body), membership.Body, expected.Body)
				}
				t.Logf("earlier membership %v + C15 %d -> exact S0b body %d (%d bytes); issued service token mapped", priorFrames, test.input, test.target, len(expected.Body))
			})
		})
	}
}

// This diagnostic keeps periodic/global publications visible across the entire
// local neighborhood, independently of the narrower membership target oracle.
func TestOfflineGlobalPublicationHistory(t *testing.T) {
	for _, test := range []struct {
		run                     string
		connection, first, last int
	}{{"20260728-122404", 2, 13800, 13970}, {"20260730-222358", 14, 27800, 28100}} {
		file, err := os.Open(filepath.Join("../../../captures/ps3/traffic", test.run, "decrypted/decrypted_bap.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		connection := -1
		var previous map[string]json.RawMessage
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
			}
			if frame.Kind != "bap_frame" || connection != test.connection || frame.Order < test.first || frame.Order > test.last || frame.ID != MsgSelectedAccountResp {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			response, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if response.RowKind == SASensorAuthUpdate {
				records, err := parseSensorInitializationRecords(response.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, record := range records.Records {
					if record.Key.Variant != 15 {
						continue
					}
					board, reset, err := parseActivityScoreboard(record.initialSensorRecord)
					if err != nil {
						t.Fatal(err)
					}
					encoded, err := json.Marshal(board.ClockReference)
					if err != nil {
						t.Fatal(err)
					}
					t.Logf("%s scoreboard frame%d timestamp%.6f bits%d reset%v sequence%d reference=%s", test.run, frame.Order, frame.Timestamp, record.Bits, reset, readMSBUintBits(response.Body, records.HeaderBits-33, 32), encoded)
				}
			}
			if response.RowKind != SAGlobalActivityState {
				continue
			}
			global, err := ParseGlobalActivityState(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			blob, err := json.Marshal(global)
			if err != nil {
				t.Fatal(err)
			}
			var current map[string]json.RawMessage
			if err := json.Unmarshal(blob, &current); err != nil {
				t.Fatal(err)
			}
			changes := map[string]json.RawMessage{}
			if previous != nil {
				for key, value := range current {
					if !bytes.Equal(value, previous[key]) {
						changes[key] = value
					}
				}
			}
			encoded, err := json.Marshal(changes)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s S01 frame%d context%d timestamp%.6f changes=%s", test.run, frame.Order, frame.Context, frame.Timestamp, encoded)
			previous = current
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
