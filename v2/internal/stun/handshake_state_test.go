package stun

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
)

func TestCookieChallengeBindingFreshnessAndDuplicate(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}
	id, key := []byte{1, 2, 3, 4, 5, 6, 7, 8}, bytes.Repeat([]byte{0x49}, 16)
	session := server.ensureBDDTLSSessionWithKey(remote, id, key, nil)
	peer := newBDDTLSSessionWithKey(id, key)
	now := time.Unix(1000, 0)
	wire, ok := server.issueBDDTLSChallenge(session, remote, peer.serverTag, now)
	if !ok {
		t.Fatal("challenge not issued")
	}
	ack, err := stunwire.ParseInitAck(wire)
	if err != nil {
		t.Fatal(err)
	}
	if ack.TimestampSeconds != 1000 || ack.Cookie == ([16]byte{}) || ack.LocalTieTag != ([2]byte{}) || ack.PeerTieTag != ([2]byte{}) {
		t.Fatal("incorrect initial challenge")
	}
	echo := stunwire.MarshalCookieEcho(ack, peer.commonAddress, peer.publicKey)
	fields, ok := stunwire.ParseCookieEcho(echo)
	if !ok {
		t.Fatal("echo decode")
	}
	for _, offset := range []int{2, 4, 10, 16, 20, 36, 38, 40, 42, 44, 46, 50, 52, 91, 100} {
		bad := append([]byte(nil), echo...)
		bad[offset] ^= 1
		badFields, parsed := stunwire.ParseCookieEcho(bad)
		if !parsed {
			continue
		}
		if _, accepted := server.acceptBDDTLSChallenge(session, remote, badFields, now); accepted {
			t.Fatalf("tampered echo byte%d accepted", offset)
		}
	}
	// Exercise freshness on the issued clock rather than wall-clock fixture age.
	for _, when := range []time.Time{now.Add(-time.Nanosecond), now.Add(60 * time.Second)} {
		if _, accepted := server.acceptBDDTLSChallenge(session, remote, fields, when); accepted {
			t.Fatal("expired/future cookie accepted")
		}
	}
	other := *remote
	other.Port++
	if _, accepted := server.acceptBDDTLSChallenge(session, &other, fields, now); accepted {
		t.Fatal("wrong endpoint accepted")
	}
	if session.keys != nil {
		t.Fatal("invalid echo installed keys")
	}
	response, accepted := server.acceptBDDTLSChallenge(session, remote, fields, now.Add(59*time.Second))
	if !accepted || len(response) != 116 {
		t.Fatal("valid cookie rejected")
	}
	oldPacket, err := stunwire.EncryptBDDTLSData(session.keys.CipherKey, session.keys.HMACKey, session.serverTag, 1, []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	session.sendSeq = 7
	previousKeys := session.keys
	retry, accepted := server.acceptBDDTLSChallenge(session, remote, fields, now.Add(59*time.Second))
	if !accepted || !bytes.Equal(retry, response) || session.keys != previousKeys || session.sendSeq != 7 {
		t.Fatal("duplicate echo reset established session")
	}
	// A fresh Init challenges a replacement but does not destroy the old traffic.
	replacement := newBDDTLSSessionWithKey(id, key)
	next, ok := server.issueBDDTLSChallenge(session, remote, replacement.serverTag, now.Add(59*time.Second))
	if !ok {
		t.Fatal("restart challenge")
	}
	restart, err := stunwire.ParseInitAck(next)
	if err != nil {
		t.Fatal(err)
	}
	if restart.LocalTag == ack.LocalTag || restart.LocalTieTag != ack.LocalTag || restart.PeerTieTag != ack.PeerTag || session.keys != previousKeys || session.sendSeq != 7 {
		t.Fatal("restart changed live state before validation")
	}
	if server.findBDDTLSSession(remote, ack.LocalTag[:]) != session || server.findBDDTLSSession(remote, restart.LocalTag[:]) != nil {
		t.Fatal("unvalidated restart changed routing")
	}
	restartFields, _ := stunwire.ParseCookieEcho(stunwire.MarshalCookieEcho(restart, replacement.commonAddress, replacement.publicKey))
	restartAckWire, accepted := server.acceptBDDTLSChallenge(session, remote, restartFields, now.Add(59*time.Second))
	if !accepted || len(restartAckWire) != 116 {
		t.Fatal("valid restart rejected")
	}
	restartAck, err := stunwire.ParseCookieAck(restartAckWire)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(restartAck.PublicKey[:], session.publicKey) {
		t.Fatal("restart reused server ephemeral P-224 key")
	}
	// Before the replacement peer authenticates with bdDTLSData, live keys and
	// routing remain intact while the pending restart tag is also routable.
	if server.findBDDTLSSession(remote, ack.LocalTag[:]) != session || server.findBDDTLSSession(remote, restart.LocalTag[:]) != session {
		t.Fatal("staged restart did not keep live tag and add pending tag")
	}
	if session.keys != previousKeys || session.sendSeq != 7 || !bytes.Equal(session.serverTag, ack.LocalTag[:]) {
		t.Fatal("unauthenticated CookieEcho clobbered live transport")
	}
	// A forged packet on the pending tag must not promote or disturb the live session.
	forged, err := stunwire.EncryptBDDTLSData(bytes.Repeat([]byte{0xee}, 16), bytes.Repeat([]byte{0xdd}, 24), restart.LocalTag[:], 1, []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	if handled, err := server.handleDemonwareBDDTLSData(nil, remote, forged); !handled || err == nil {
		t.Fatalf("forged restart data accepted: handled=%v err=%v", handled, err)
	}
	if session.keys != previousKeys || session.sendSeq != 7 || !bytes.Equal(session.serverTag, ack.LocalTag[:]) {
		t.Fatal("forged restart data promoted or disturbed live transport")
	}
	// Idempotent restart CookieEcho retry returns the same pending CookieAck.
	restartRetry, accepted := server.acceptBDDTLSChallenge(session, remote, restartFields, now.Add(59*time.Second))
	if !accepted || !bytes.Equal(restartRetry, restartAckWire) {
		t.Fatal("duplicate restart echo failed")
	}
	// The first MAC-authenticated bdDTLSData under the staged restart keys promotes it.
	if err := replacement.deriveKeys(restartAck.PublicKey[:]); err != nil {
		t.Fatal(err)
	}
	replacementPacket, err := stunwire.EncryptBDDTLSData(replacement.keys.CipherKey, replacement.keys.HMACKey, restart.LocalTag[:], 1, []byte{0x42})
	if err != nil {
		t.Fatal(err)
	}
	if handled, err := server.handleDemonwareBDDTLSData(nil, remote, replacementPacket); !handled || err != nil {
		t.Fatalf("authenticated restart data failed: handled=%v err=%v", handled, err)
	}
	if server.findBDDTLSSession(remote, restart.LocalTag[:]) != session || server.findBDDTLSSession(remote, ack.LocalTag[:]) != nil {
		t.Fatal("promoted restart did not replace routing")
	}
	if session.keys == previousKeys || session.sendSeq != 0 || !bytes.Equal(session.serverTag, restart.LocalTag[:]) {
		t.Fatal("promoted restart did not install new transport")
	}
	if _, accepted = server.acceptBDDTLSChallenge(session, remote, fields, now.Add(59*time.Second)); accepted {
		t.Fatal("old echo restored prior transport")
	}
	if _, err := session.decryptData(oldPacket); err == nil {
		t.Fatal("old encrypted packet accepted after rekey")
	}
	server.bddtlsMu.Lock()
	for key := range server.bddtlsSessions {
		server.removeBDDTLSSessionLocked(key, session)
	}
	server.bddtlsMu.Unlock()
	if len(server.bddtlsTags) != 0 {
		t.Fatal("retired rekey retains routing")
	}
}

func TestSessionPrivateKeysAndChallengesAreFresh(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}
	first := server.ensureBDDTLSSessionWithKey(remote, []byte{1, 2, 3, 4, 5, 6, 7, 8}, bytes.Repeat([]byte{0x49}, 16), nil)
	second := server.ensureBDDTLSSessionWithKey(remote, []byte{8, 7, 6, 5, 4, 3, 2, 1}, bytes.Repeat([]byte{0x49}, 16), nil)
	if bytes.Equal(first.publicKey, second.publicKey) || bytes.Equal(first.serverTag, second.serverTag) {
		t.Fatal("sessions share transport identity")
	}
	now := time.Unix(1000, 0)
	a, _ := server.issueBDDTLSChallenge(first, remote, []byte{1, 2}, now)
	b, _ := server.issueBDDTLSChallenge(second, remote, []byte{1, 2}, now)
	if bytes.Equal(a[12:28], b[12:28]) {
		t.Fatal("sessions share cookie")
	}
	repeat, _ := server.issueBDDTLSChallenge(first, remote, []byte{1, 2}, now.Add(time.Second))
	if !bytes.Equal(a, repeat) {
		t.Fatal("Init retry changed outstanding challenge")
	}
}
