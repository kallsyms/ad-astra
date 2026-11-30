package bap

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bitstream"
)

// Actual006 frame114 requests native activity1, checkpoint−1 through variant3.
// Reuse the independently captured host prefix, changing only its activity ID;
// opaque host suffixes and service names do not authorize the lease.
func towerServiceRequestForTest(t *testing.T) []byte {
	t.Helper()
	body := capturedServiceSelectForTest(t, 3, -1)
	bitstream.WriteUintAt(body[0x205:], 41, 16, 0x8001)
	return body
}

func requestTowerServiceForTest(t *testing.T, s *Session) {
	t.Helper()
	if err := s.handleEncrypted(t.Context(), Plaintext{ID: MsgServiceSelectRequest, Context: 1, Payload: towerServiceRequestForTest(t)}); err != nil {
		t.Fatal(err)
	}
	if len(s.outbound) != 1 {
		t.Fatal("Tower service selection did not publish exactly one status")
	}
	batch := <-s.outbound
	if len(batch.messages) != 1 || batch.messages[0].msgID != MsgServiceSelectStatus {
		t.Fatal("Tower service selection emitted another message kind")
	}
	payload := batch.messages[0].payload
	token := s.currentServiceToken()
	if len(payload) != 139 || binary.BigEndian.Uint16(payload) != StatusOK ||
		!bytes.Equal(payload[3:11], token[:]) || token == ([8]byte{}) || !s.resourceServiceOwned {
		t.Fatal("Tower status did not carry its issued owned service token")
	}
	if err := s.writeMessages(batch.messages); err != nil {
		t.Fatal(err)
	}
}

func nativeTowerServiceTrial(t *testing.T) (*Session, *Session, *towerInstance) {
	t.Helper()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "native-Tower-service")
	if _, err := main.resourceActivity.selectActivity(towerActivity); err != nil {
		t.Fatal(err)
	}
	main.server.SharedTower = true
	room := &towerInstance{host: main, members: map[*Session]bool{main: true}}
	main.sharedTower, main.sharedTowerMain = room, main
	main.server.Registry.towers = []*towerInstance{room}
	account, _, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	initialToken, err := parseHexUint64(account.ServiceTokenHex)
	if err != nil {
		t.Fatal(err)
	}
	s := &Session{id: "native-Tower-activity", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, outbound: make(chan outboundBatch, 32),
		conn: &storyPartialWriteConn{}, lifetime: t.Context(), cryptoReady: true,
		crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	binary.BigEndian.PutUint64(s.serviceToken[:], initialToken)
	main.server.Registry.register(s)
	t.Cleanup(func() {
		s.mu.Lock()
		s.stopSensorIdle()
		if s.selectedCore != nil {
			s.selectedCore.Publication.stop()
		}
		s.mu.Unlock()
	})
	return main, s, room
}

func TestNativeTowerServiceSelectOwnsActualC03AdmissionAndRetry(t *testing.T) {
	t.Parallel()
	main, s, room := nativeTowerServiceTrial(t)
	if s.resourceServiceOwned || len(main.activityServiceLeases) != 0 {
		t.Fatal("fixture fabricated a service lease before Msg06")
	}
	requestTowerServiceForTest(t, s)
	lease := main.activityServiceLeases[s.id]
	if lease.Session != s || lease.Generation != main.resourceActivity.Generation || lease.Role != SelectedAccountPrimaryStream ||
		lease.Token != s.currentServiceToken() || s.sharedTower != room || s.sharedTowerMain != main {
		t.Fatal("Msg06 lost its account generation, stream role or Tower binding")
	}
	requestTowerServiceForTest(t, s)
	if main.activityServiceLeases[s.id] != lease {
		t.Fatal("service retry changed the admitted lease")
	}
	account, character, err := main.accountProjectionState(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	accountKey, _ := parseHexUint64(account.ParentKeyHex)
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	join := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(lease.Token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 33}}
	body, err := join.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clearedDepartureOuterRequest(t, s, NewSelectedAccountRequest(lease.Token, SAJoinRequest, body, 0)); err != nil {
		t.Fatal(err)
	}
	if s.selectedCore == nil || s.selectedCore.Role != SelectedAccountPrimaryStream || s.selectedCore.Join != join ||
		s.resourceJoinGeneration != lease.Generation || main.activityServiceLeases[s.id] != lease {
		t.Fatal("actual C03 did not retain the service-select ownership")
	}
}

func TestNativeTowerServiceSelectRejectsMalformedForeignAndRetiredIntent(t *testing.T) {
	t.Parallel()
	for _, change := range []string{"truncated", "foreign-activity", "invalid-checkpoint", "retired-generation"} {
		t.Run(change, func(t *testing.T) {
			main, s, _ := nativeTowerServiceTrial(t)
			body := towerServiceRequestForTest(t)
			switch change {
			case "truncated":
				body = body[:len(body)-1]
			case "foreign-activity":
				bitstream.WriteUintAt(body[0x205:], 41, 16, 0x8002)
			case "invalid-checkpoint":
				bitstream.WriteUintAt(body[0x205:], 57, 8, 0x7e) // Native signed−2.
			case "retired-generation":
				requestTowerServiceForTest(t, s)
				main.resourceActivity.Generation++
			}
			before := main.activityServiceLeases[s.id]
			if err := s.handleEncrypted(t.Context(), Plaintext{ID: MsgServiceSelectRequest, Context: 2, Payload: body}); err == nil || len(s.outbound) != 0 {
				t.Fatal("invalid Tower service request was admitted or published")
			}
			if main.activityServiceLeases[s.id] != before {
				t.Fatal("rejected request replaced service ownership")
			}
		})
	}
}
