package stun

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

func TestPeerAttemptSeparatesSenderDestinationAndTransaction(t *testing.T) {
	host, err := worldhost.NewIdentity(worldwire.SockAddr{IP: [4]byte{10, 0, 0, 1}, PortLE: 30000})
	if err != nil {
		t.Fatal(err)
	}
	advertisement, _ := peerprofile.EmptyAdvertisement(1234, 6, 3)
	if err := host.PublishAdvertisement(advertisement); err != nil {
		t.Fatal(err)
	}
	var previous *peerConnectionAttempt
	for n := byte(1); n <= 2; n++ {
		destination := worldwire.PeerRecord{SecurityID: [8]byte{n, 2, 3, 4, 5, 6, 7, 8}, SecurityKey: [16]byte{n}, Address: worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{10, 0, 0, 2}, PortLE: 30001}}}
		attempt, err := newPeerConnectionAttempt(host, destination)
		if err != nil {
			t.Fatal(err)
		}
		payloads, err := attempt.initialPayloads()
		if err != nil || len(payloads) != 2 {
			t.Fatalf("initial packets: %v", err)
		}
		connect, err := worldwire.ParsePeerControlPacket(payloads[0])
		if err != nil {
			t.Fatal(err)
		}
		join, err := worldwire.ParsePeerControlPacket(payloads[1])
		if err != nil {
			t.Fatal(err)
		}
		control := connect[0].(worldwire.ConnectRequest)
		request := join[0].(worldwire.JoinRequest)
		if control.Address != host.Record.Address || request.JoiningPeers[0].Address != host.Record.Address {
			t.Fatal("sender endpoint inherited destination/captured endpoint")
		}
		if request.SessionID != binary.BigEndian.Uint64(destination.SecurityID[:]) || request.SessionID == binary.BigEndian.Uint64(host.Record.SecurityID[:]) {
			t.Fatal("join targets wrong session owner")
		}
		if len(request.Players) != 0 || len(request.State.State.Players.Entries) != 0 || request.State.State.Unknown08 != 1234 {
			t.Fatal("headless host inherited historical player/activity")
		}
		if previous != nil && (previous.connection.ID == attempt.connection.ID || previous.join.ID == attempt.join.ID) {
			t.Fatal("separate peers share attempt IDs")
		}
		previous = attempt
	}
}

func TestPeerControlRepliesRequireCurrentTransactionAndNeverReplayOrdinal(t *testing.T) {
	a := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{ID: 17}, join: peerprofile.JoinAttempt{SessionID: 100, ID: 200}}
	s := &demonwareBDDTLSSession{venusInit: true, peerAttempt: a}
	other := worldwire.MarshalPeerPacket(true, worldwire.ConnectRefuse{Unknown04: 18, Reason: 2}, worldwire.JoinRefuse{SessionID: 101, JoinID: 200, Reason: 4})
	if responses := s.responsesForClientData(2, other); len(responses) != 0 || a.connectRefused != nil || a.joinRefused != nil {
		t.Fatal("another attempt changed current handshake")
	}
	valid := worldwire.MarshalPeerPacket(true, worldwire.ConnectRefuse{Unknown04: 17, Reason: 2}, worldwire.JoinRefuse{SessionID: 100, JoinID: 200, Reason: 4})
	for _, sequence := range []uint32{25, 2, 1, 2} {
		if len(s.responsesForClientData(sequence, valid)) != 0 || a.connectRefused == nil || *a.connectRefused != 2 || a.joinRefused == nil || *a.joinRefused != 4 {
			t.Fatal("refusal was not terminal and idempotent")
		}
	}
	late := worldwire.MarshalPeerPacket(true, worldwire.ConnectResponse{Unknown04: 17}, worldwire.JoinComplete{SessionID: 100, JoinID: 200})
	s.responsesForClientData(30, late)
	if a.connectAccepted || a.joinAccepted {
		t.Fatal("late completion resurrected refused attempt")
	}
	fresh := &peerConnectionAttempt{connection: peerprofile.ConnectionAttempt{ID: 17}, join: peerprofile.JoinAttempt{SessionID: 100, ID: 200}}
	foreignCompletion := worldwire.MarshalPeerPacket(true, worldwire.ConnectResponse{Unknown04: 18}, worldwire.JoinComplete{SessionID: 100, JoinID: 201})
	fresh.handleControl(foreignCompletion)
	if fresh.connectAccepted || fresh.joinAccepted {
		t.Fatal("foreign completion accepted current attempt")
	}
	malformed := append([]byte(nil), valid...)
	malformed[len(malformed)-1] |= 1
	fresh.handleControl(malformed)
	if fresh.connectRefused != nil || fresh.joinRefused != nil {
		t.Fatal("partially parsed packet mutated attempt")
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
	old := server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{1}, 16))
	old.pendingData = [][]byte{{1, 2, 3}}
	old.peerAttempt = &peerConnectionAttempt{}
	current := server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{2}, 16))
	if current == old || !old.retired || len(old.pendingData) != 0 || current.peerAttempt != nil || bytes.Equal(old.serverTag, current.serverTag) {
		t.Fatal("new credential reused retired peer state")
	}
	if server.findBDDTLSSession(remote, old.serverTag) != nil || server.findBDDTLSSession(remote, current.serverTag) != current {
		t.Fatal("retired tag still resolves")
	}
	if server.ensureBDDTLSSessionWithKey(remote, id, bytes.Repeat([]byte{2}, 16)) != current {
		t.Fatal("duplicate current admission reset transport")
	}
}
