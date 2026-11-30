package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Exercise C03, real lease issuance, and normal write receipts: auxiliary
// clients in four independent retail runs wait for globals without sending C25.
func TestAuxiliaryAdmissionPublishesWithoutHeartbeat(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		main := newPeerPublicationSession(t, NewRegistry(), nil, "auxiliary-publication")
		_, _ = admitGeneratedMissionForTest(t, main, "primary", venusIshtarActivity)
		token := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
		main.activityServiceEntropy = bytes.NewReader(token[:])
		aux := &Session{id: "auxiliary", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID}
		main.server.Registry.register(aux)
		if err := aux.issueActivityServiceLease(nil); err != nil {
			t.Fatal(err)
		}
		if aux.serviceToken != token || aux.resourceJoinRole != SelectedAccountCurrentWorldStream {
			t.Fatal("issuer lost owned entropy or role")
		}
		account, character, err := main.accountProjectionState(ctx)
		if err != nil {
			t.Fatal(err)
		}
		accountKey, _ := parseHexUint64(account.ParentKeyHex)
		characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
		join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
			AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{8, 7, 6, 5, 4, 3, 2, 1},
		}}
		body, err := join.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		req := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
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
		joinAgain := func() {
			t.Helper()
			if err := aux.handleSelectedAccount(ctx, Plaintext{Payload: req.Marshal()}); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		joinAgain()
		emitted := snapshot()
		if len(emitted) != 4 || emitted[0].RowKind != 4 || emitted[3].RowKind != SAReplicateMembership {
			t.Fatalf("admission rows=%v", emitted)
		}
		_, _, initialSequence, _ := admissionStreamForTest(t, emitted[1].Body)
		joinAgain()
		time.Sleep(selectedAccountPublicationInterval)
		synctest.Wait()
		emitted = snapshot()
		publications := 0
		for i, row := range emitted {
			if row.RowKind != SAGlobalActivityState {
				continue
			}
			publications++
			if i+2 >= len(emitted) || emitted[i+1].RowKind != 2 || emitted[i+2].RowKind != SASensorAuthUpdate {
				t.Fatal("missing coupled globals/ownership publication")
			}
			stream, count, sequence, start := admissionStreamForTest(t, emitted[i+2].Body)
			if count != nil || start || sequence <= initialSequence || len(stream.Records) != 0 {
				t.Fatal("acquisition changed count, rewound clock, reset stream, or emitted scene records")
			}
			owners := 0
			for _, owner := range aux.towerBubble.sensorOwners {
				if owner.enabled {
					owners++
					if owner.owner != binary.BigEndian.Uint64(join.Identity.HardwareID[:]) {
						t.Fatal("foreign sensor owner")
					}
				}
			}
			if owners != 30 {
				t.Fatalf("acquired %d owners, want 30", owners)
			}
		}
		if publications != 1 {
			t.Fatalf("publication count=%d", publications)
		}
		joinAgain()
		afterDuplicate := len(snapshot())
		time.Sleep(2 * selectedAccountPublicationInterval)
		synctest.Wait()
		if len(snapshot()) != afterDuplicate {
			t.Fatal("duplicate C03 restarted initialization")
		}
		aux.retireSelectedAccountCore()
		joinAgain()
		if !aux.selectedCore.Publication.initial {
			t.Fatal("new admission lacks pending initialization")
		}
		aux.retireSelectedAccountCore()
		afterRetirement := len(snapshot())
		time.Sleep(2 * selectedAccountPublicationInterval)
		synctest.Wait()
		if len(snapshot()) != afterRetirement {
			t.Fatal("retired pending admission published")
		}
	})
}
