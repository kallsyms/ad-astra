package stun

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"testing"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestInvalidLaterCloseCannotMutateCurrentPeer(t *testing.T) {
	// Native-valid reason0 addresses this peer first. A later reason14 is
	// outside native's enum domain; the entire linked packet must be refused.
	body, err := hex.DecodeString("c8000c1020304050607080048000c1020304050607080700")
	if err != nil {
		t.Fatal(err)
	}
	carrier := uint32(123)
	a := &peerConnectionAttempt{
		connection:           peerprofile.ConnectionAttempt{Generation: 0x10203040},
		phase:                peerEstablished,
		establishmentPending: true,
		establishmentCarrier: &carrier,
	}
	if responses := a.handleControl(body, 0); len(responses) != 0 {
		t.Fatal("invalid linked packet produced a response")
	}
	if a.phase != peerEstablished || !a.establishmentPending || a.establishmentCarrier != &carrier || carrier != 123 {
		t.Fatal("earlier valid close mutated the peer before later-message validation")
	}
}

func TestPeerAttemptUsesCurrentSenderAndDoesNotInventWorldJoin(t *testing.T) {
	host, err := worldhost.NewIdentity(worldwire.SockAddr{IP: [4]byte{10, 0, 0, 1}, PortLE: 30000})
	if err != nil {
		t.Fatal(err)
	}
	advertisement, _ := peerprofile.EmptyAdvertisement(1234, 6, 3)
	if err := host.PublishAdvertisement(advertisement); err != nil {
		t.Fatal(err)
	}
	var previous *peerConnectionAttempt
	var allocator peerprofile.ConnectionAllocator
	for n := byte(1); n <= 2; n++ {
		var slotCounter uint32
		destination := worldwire.PeerRecord{SecurityID: [8]byte{n, 2, 3, 4, 5, 6, 7, 8}, SecurityKey: [16]byte{n}, Address: worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{10, 0, 0, 2}, PortLE: 30001}}}
		attempt, err := newPeerConnectionAttempt(host, destination, &allocator, &slotCounter)
		if err != nil {
			t.Fatal(err)
		}
		payloads, err := attempt.initialPayloads(0)
		if err != nil || len(payloads) != 1 {
			t.Fatalf("initial packets: %v", err)
		}
		connect, err := worldwire.ParsePeerControlPacket(payloads[0])
		if err != nil {
			t.Fatal(err)
		}
		control := connect[0].(worldwire.ConnectRequest)
		if control.Address != host.Record.Address || *attempt.admittedDestination != destination.Address {
			t.Fatal("sender or admission target inherited the other endpoint")
		}
		if control.InitialSequence > 0x3fffffff {
			t.Fatal("initial sequence exceeds native clock-derived range")
		}
		if previous != nil && previous.connection.Generation == attempt.connection.Generation {
			t.Fatal("separate peers share generation")
		}
		previous = attempt
	}
}

func TestPeerControlRepliesRequireCurrentTransactionAndNeverReplayOrdinal(t *testing.T) {
	a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{InitialSequence: 17}}
	other := worldwire.MarshalPeerControlPacket(worldwire.ConnectRefuse{InitialSequence: 18, Reason: 2}, worldwire.JoinRefuse{SessionID: 101, JoinID: 200, Reason: 4})
	if responses := a.handleControl(other, 0); len(responses) != 0 || a.connectRefused != nil {
		t.Fatal("another attempt changed current handshake")
	}
	valid := worldwire.MarshalPeerControlPacket(worldwire.ConnectRefuse{InitialSequence: 17, Reason: 4}, worldwire.JoinRefuse{SessionID: 100, JoinID: 200, Reason: 4})
	for _, sequence := range []uint32{25, 2, 1, 2} {
		if len(a.handleControl(valid, int64(sequence))) != 0 || a.connectRefused == nil || *a.connectRefused != 4 {
			t.Fatal("refusal was not terminal and idempotent")
		}
	}
	late := worldwire.MarshalPeerControlPacket(worldwire.ConnectResponse{RecipientInitialSequence: 17}, worldwire.JoinComplete{SessionID: 100, JoinID: 200})
	a.handleControl(late, 30)
	if a.accepted() {
		t.Fatal("late completion resurrected refused attempt")
	}
	fresh := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{InitialSequence: 17}}
	foreignCompletion := worldwire.MarshalPeerControlPacket(worldwire.ConnectResponse{RecipientInitialSequence: 18}, worldwire.JoinComplete{SessionID: 100, JoinID: 201})
	fresh.handleControl(foreignCompletion, 0)
	if fresh.accepted() {
		t.Fatal("foreign completion accepted current attempt")
	}
	malformed := append([]byte(nil), valid...)
	malformed[len(malformed)-1] |= 1
	fresh.handleControl(malformed, 0)
	if fresh.connectRefused != nil {
		t.Fatal("partially parsed packet mutated attempt")
	}
	wrongEnvelope := bytes.Clone(valid)
	wrongEnvelope[0] &^= 0x80
	fresh.handleControl(wrongEnvelope, 0)
	if fresh.connectRefused != nil {
		t.Fatal("connected-channel discriminator entered control state machine")
	}
}

func TestPeerConnectionRefusalRecovery(t *testing.T) {
	for reason := uint8(0); reason <= 6; reason++ {
		t.Run(fmt.Sprint(reason), func(t *testing.T) {
			a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{Generation: 136, InitialSequence: 29112}}
			refuse := worldwire.ConnectRefuse{Generation: 136, InitialSequence: 29112, Reason: reason}
			for range 2 {
				if got := a.handleControl(worldwire.MarshalPeerControlPacket(refuse), 0); len(got) != 0 {
					t.Fatal("refusal triggered an immediate retransmission")
				}
			}
			a.handleControl(worldwire.MarshalPeerControlPacket(worldwire.ConnectResponse{
				RecipientGeneration: 136, RecipientInitialSequence: 29112, SenderGeneration: 148, SenderInitialSequence: 144748,
			}), 0)
			wantAccepted := reason == 1 || reason == 2 || reason == 3 || reason == 6
			if a.accepted() != wantAccepted {
				t.Fatalf("accepted=%t after native refusal reason %d", a.accepted(), reason)
			}
			// A recoverable notification cannot revive a transaction already
			// closed by a terminal reason.
			refuse.Reason = 2
			a.handleControl(worldwire.MarshalPeerControlPacket(refuse), 0)
			if a.accepted() != wantAccepted {
				t.Fatal("duplicate recovery changed terminal/established state")
			}
			remote := worldwire.ConnectRequest{Generation: 148, InitialSequence: 144748}
			replies := a.handleControl(worldwire.MarshalPeerControlPacket(remote), 0)
			if !wantAccepted && len(replies) != 0 {
				t.Fatal("closed attempt answered with its retired channel generation")
			}
		})
	}
	a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{InitialSequence: 17}}
	a.handleControl(worldwire.MarshalPeerControlPacket(worldwire.ConnectRefuse{InitialSequence: 17, Reason: 7}), 0)
	if a.connectRefused != nil || a.accepted() {
		t.Fatal("unused refusal enum changed connection state")
	}
}

func TestPeerProbeReflectsCurrentOwnedAdvertisement(t *testing.T) {
	host, err := worldhost.NewIdentity(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{WorldHost: host}
	probe := stunwire.PeerProbe{Nonce: 99, Sequence: 5, LongResponse: true}
	copy(probe.SecurityIDPrefix[:], host.Record.SecurityID[:4])
	for _, activity := range []uint32{0x12345678, 0x87654321} {
		advertisement, _ := peerprofile.EmptyAdvertisement(activity, 3, 3)
		if err := host.PublishAdvertisement(advertisement); err != nil {
			t.Fatal(err)
		}
		response, ok := server.demonwarePeerProbeResponse(probe.Marshal())
		if !ok {
			t.Fatal("owned probe rejected")
		}
		decoded, err := worldwire.ParseProbeReplySuffix(response[14:])
		if err != nil {
			t.Fatal(err)
		}
		if decoded.Data.State.Unknown08 != activity || decoded.Data.State.AvailablePlayerSlots != 3 || decoded.Data.State.OccupiedPlayerSlots != 0 {
			t.Fatal("probe did not publish current host state")
		}
		if binary.LittleEndian.Uint32(response[1:5]) != probe.Sequence || binary.LittleEndian.Uint32(response[5:9]) != probe.Nonce {
			t.Fatal("probe lost request correlation")
		}
	}
	probe.LongResponse = false
	if response, ok := server.demonwarePeerProbeResponse(probe.Marshal()); !ok || len(response) != 27 {
		t.Fatal("short probe includes advertisement")
	}
	probe.SecurityIDPrefix[0] ^= 1
	if _, ok := server.demonwarePeerProbeResponse(probe.Marshal()); ok {
		t.Fatal("foreign host prefix received owned advertisement")
	}
	probe.LongResponse = true
	if response, ok := (&Server{}).demonwarePeerProbeResponse(probe.Marshal()); !ok || len(response) != 27 {
		t.Fatal("unowned listener invented a captured advertisement")
	}
}

func TestPeerReconnectRetiresOldCredentialAndPendingPackets(t *testing.T) {
	server := &Server{}
	remote := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}
	id := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	old := server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{1}, 16), nil)
	old.handshakePacket = []byte{1, 2, 3}
	old.peerAttempt = &peerConnectionAttempt{}
	current := server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{2}, 16), nil)
	if current == old || !old.retired || current.peerAttempt != nil || bytes.Equal(old.serverTag, current.serverTag) {
		t.Fatal("new credential reused retired peer state")
	}
	if server.findBDDTLSSession(remote, old.serverTag) != nil || server.findBDDTLSSession(remote, current.serverTag) != current {
		t.Fatal("retired tag still resolves")
	}
	if server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{2}, 16), nil) != current {
		t.Fatal("duplicate current admission reset transport")
	}
}

func TestPeerConnectResponseUsesBothOwnedTransactions(t *testing.T) {
	local := worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{10, 0, 0, 1}, PortLE: 3074}}
	remote := worldwire.ConnectRequest{Generation: 148, InitialSequence: 144748, Address: worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{10, 0, 0, 2}, PortLE: 3075}}}
	for _, responseFirst := range []bool{false, true} {
		a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{Generation: 136, InitialSequence: 29112, Address: local}}
		response := worldwire.ConnectResponse{RecipientGeneration: 136, RecipientInitialSequence: 29112, SenderGeneration: remote.Generation, SenderInitialSequence: remote.InitialSequence, Address: remote.Address}
		if responseFirst {
			a.requestPublished = true
			a.handleControl(worldwire.MarshalPeerControlPacket(response), 0)
		}
		first := a.handleControl(worldwire.MarshalPeerControlPacket(remote), 0)
		want := 2
		if responseFirst {
			want = 1
		}
		if len(first) != want {
			t.Fatal("wrong connection exchange", len(first))
		}
		parsed, err := worldwire.ParsePeerControlPacket(first[len(first)-1])
		if err != nil {
			t.Fatal(err)
		}
		got := parsed[0].(worldwire.ConnectResponse)
		if len(first[len(first)-1]) != 56 || got.RecipientGeneration != 148 || got.RecipientInitialSequence != 144748 || got.SenderGeneration != 136 || got.SenderInitialSequence != 29112 || got.Address != local {
			t.Fatal("incorrect typed response", got)
		}
		duplicate := a.handleControl(worldwire.MarshalPeerControlPacket(remote), 0)
		if len(duplicate) != 1 || !bytes.Equal(duplicate[0], first[len(first)-1]) {
			t.Fatal("duplicate request changed response/resent local request")
		}
		foreign := response
		foreign.SenderInitialSequence++
		a.phase = peerOpening
		a.handleControl(worldwire.MarshalPeerControlPacket(foreign), 0)
		if a.accepted() {
			t.Fatal("foreign sender transaction accepted")
		}
		foreign = response
		foreign.RecipientInitialSequence++
		a.handleControl(worldwire.MarshalPeerControlPacket(foreign), 0)
		if a.accepted() {
			t.Fatal("foreign recipient transaction accepted")
		}
		foreign = response
		foreign.Address.Private.PortLE++
		a.handleControl(worldwire.MarshalPeerControlPacket(foreign), 0)
		if a.accepted() {
			t.Fatal("foreign sender address accepted")
		}
		a.handleControl(worldwire.MarshalPeerControlPacket(response), 0)
		if !a.accepted() {
			t.Fatal("matching response rejected")
		}
		remote.InitialSequence++
		if len(a.handleControl(worldwire.MarshalPeerControlPacket(remote), 0)) != 0 {
			t.Fatal("old association accepted replacement application identity")
		}
		remote.InitialSequence--
	}
}
