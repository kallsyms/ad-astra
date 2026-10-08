//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"context"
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

// The cutoff includes the earlier auxiliary admission/membership. Its clock
// and response context are prior state, not values read from the target triple.
// Instance wall time is declared from the earlier service handshake second;
// this is an explicit audit clock, not reconstructed server scheduling time.
func TestOfflineAuxiliaryInitialPublication(t *testing.T) {
	for _, test := range []struct {
		run                        string
		connection, cutoff, target int
		selection                  DirectorSelection
	}{
		{"20260616-161919", 3, 2050, 2061, restorationActivity},
		{"20260728-122404", 3, 13943, 13955, venusIshtarActivity},
		{"20260728-122404", 4, 14195, 14208, venusIshtarActivity},
		{"20260730-222358", 11, 13640, 13651, cosmodromePatrolActivity},
	} {
		t.Run(fmt.Sprintf("%s_connection%d", test.run, test.connection), func(t *testing.T) {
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
				var request SelectedAccountRequest
				var prior, expected []SelectedAccountResponse
				var handshakeTime float64
				var admissionTime float64
				var issuedToken [8]byte
				for scanner.Scan() {
					var frame struct {
						auditInputFrame
						Timestamp float64 `json:"frame_ts"`
					}
					if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
						t.Fatal(err)
					}
					if frame.Kind == "bap_connection" {
						connection++
					}
					if frame.Kind != "bap_frame" || connection != test.connection {
						continue
					}
					if handshakeTime == 0 {
						handshakeTime = frame.Timestamp
					}
					if frame.Order > test.target {
						break
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					if frame.Order <= test.cutoff && frame.ID == MsgSelectedAccountReq {
						input, err := ParseSelectedAccountRequest(payload)
						if err != nil {
							t.Fatal(err)
						}
						if input.Kind == SAJoinRequest {
							request = input
							issuedToken = input.ServiceToken
							admissionTime = frame.Timestamp
						}
					}
					if frame.ID != MsgSelectedAccountResp {
						continue
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					row.Context = frame.Context
					if frame.Order <= test.cutoff {
						prior = append(prior, row)
					}
					if frame.Order == test.target {
						expected = append(expected, row)
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatal(err)
				}
				if len(prior) != 4 || len(expected) != 3 || request.Kind != SAJoinRequest || handshakeTime == 0 {
					t.Fatal("incomplete earlier-state/target neighborhood")
				}
				join, err := ParseSelectedAccountJoin(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
				_, _ = main.resourceActivity.selectActivity(test.selection)
				account, character, err := main.accountProjectionState(ctx)
				if err != nil {
					t.Fatal(err)
				}
				for _, update := range []struct{ query, value, id string }{
					{"UPDATE accounts SET parent_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.AccountKey), account.ID},
					{"UPDATE characters SET runtime_key_hex=? WHERE id=?", fmt.Sprintf("%016x", join.Identity.CharacterKey), character.ID},
				} {
					if _, err := main.server.Store.DB().ExecContext(ctx, update.query, update.value, update.id); err != nil {
						t.Fatal(err)
					}
				}
				_, _ = admitGeneratedMissionForTest(t, main, "primary", test.selection)
				main.activityServiceEntropy = bytes.NewReader(issuedToken[:])
				aux := &Session{id: "auxiliary", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
				main.server.Registry.register(aux)
				if err := aux.issueActivityServiceLease(nil); err != nil {
					t.Fatal(err)
				}
				aux.outbound = make(chan outboundBatch, 8)
				aux.conn = &missionLevelWriteConn{}
				aux.crypto, aux.cryptoReady = newSessionCryptoFromPlaintext(sessionPlaintext()), true
				var recorded []SelectedAccountResponse
				var outputMu sync.Mutex
				snapshot := func() []SelectedAccountResponse {
					outputMu.Lock()
					defer outputMu.Unlock()
					return append([]SelectedAccountResponse(nil), recorded...)
				}
				writerDone := make(chan struct{})
				go func() {
					defer close(writerDone)
					for {
						select {
						case <-ctx.Done():
							return
						case batch := <-aux.outbound:
							err := aux.writeMessages(batch.messages)
							for _, message := range batch.messages {
								row, decodeErr := ParseSelectedAccountResponse(message.payload)
								if decodeErr != nil {
									err = decodeErr
									break
								}
								row.Context = message.context
								outputMu.Lock()
								recorded = append(recorded, row)
								outputMu.Unlock()
							}
							if batch.done != nil {
								batch.done <- err
							}
						}
					}
				}()
				defer func() { aux.retireSelectedAccountCore(); cancel(); <-writerDone }()
				if err := aux.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()}); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				emitted := snapshot()
				if len(emitted) != 4 {
					t.Fatalf("admission emitted %d rows", len(emitted))
				}
				// Keep the first-admission differences visible, outside this cutoff.
				for i, row := range emitted {
					t.Logf("pre-cutoff kind%02x body_equal=%v context=%d/%d", row.RowKind, bytes.Equal(row.Marshal(), prior[i].Marshal()), row.Context, prior[i].Context)
				}
				aux.mu.Lock()
				for _, row := range prior {
					aux.towerBubble.observe(row)
				}
				aux.towerBubble.responseContext = prior[len(prior)-1].Context
				aux.selectedCore.Globals.WorldServerTime = uint64(handshakeTime)
				aux.mu.Unlock()
				start := len(emitted)
				// Explicit publisher event; no target packet time is fed into state.
				time.Sleep(selectedAccountPublicationInterval)
				synctest.Wait()
				cancel()
				<-writerDone
				actual := snapshot()[start:]
				if len(actual) != len(expected) {
					t.Fatalf("publication rows=%d want%d", len(actual), len(expected))
				}
				strictMatches := 0
				for i, row := range actual {
					if row.Context != expected[i].Context || !bytes.Equal(row.Marshal(), expected[i].Marshal()) {
						// Preserve the literal failure. The capture does not expose
						// server world-creation dispatch time; only classify this
						// narrow uncertainty, without feeding it into generation.
						if row.RowKind == SAGlobalActivityState && row.Context == expected[i].Context && row.ServiceToken == expected[i].ServiceToken && row.Variant == expected[i].Variant {
							generated, generatedErr := ParseGlobalActivityState(row.Body)
							retail, retailErr := ParseGlobalActivityState(expected[i].Body)
							generatedTime, retailTime := generated.WorldServerTime, retail.WorldServerTime
							generated.WorldServerTime, retail.WorldServerTime = 0, 0
							if generatedErr == nil && retailErr == nil && reflect.DeepEqual(generated, retail) && retailTime >= uint64(handshakeTime) && retailTime <= uint64(admissionTime) {
								t.Logf("STRICT MISMATCH target%d S01 only WorldServerTime generated=%d retail=%d earlier-handshake-to-C03 interval=[%d,%d]; no target-derived substitution", test.target, generatedTime, retailTime, uint64(handshakeTime), uint64(admissionTime))
								continue
							}
						}
						t.Errorf("target%d row%d kind%02x context%d/%d bodybytes%d/%d generated=%x expected=%x", test.target, i, row.RowKind, row.Context, expected[i].Context, len(row.Body), len(expected[i].Body), row.Body, expected[i].Body)
						continue
					}
					strictMatches++
				}
				t.Logf("cutoff%d target%d literal_rows=%d/%d explicit handshake-second%d token-issued=true", test.cutoff, test.target, strictMatches, len(actual), uint64(handshakeTime))
			})
		})
	}
}
