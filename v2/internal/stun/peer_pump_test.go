package stun

import (
	"bytes"
	"context"
	"errors"
	"net"
	"testing"

	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func startupPumpSession(t *testing.T) (*Server, *demonwareBDDTLSSession, worldwire.ConnectResponse) {
	t.Helper()
	server := &Server{}
	var slot uint32
	connection := server.peerConnections.NextAt(5000, &slot, worldwire.PeerAddress{})
	attempt := &peerConnectionAttempt{connection: connection, requestPublished: true, lastRequestTime: 5000}
	session := &demonwareBDDTLSSession{
		peerAttempt: attempt, peerGenerationCounter: slot, handshakeState: bddtlsEstablished, clientTag: []byte{1, 2},
		keys: &stunwire.BDDTLSKeys{CipherKey: bytes.Repeat([]byte{3}, 16), HMACKey: bytes.Repeat([]byte{4}, 24)},
	}
	response := worldwire.ConnectResponse{RecipientGeneration: connection.Generation, RecipientInitialSequence: connection.InitialSequence, SenderGeneration: 20, SenderInitialSequence: 200}
	if _, err := server.receivePeerData(session, worldwire.MarshalPeerControlPacket(response), 5000); err != nil {
		t.Fatal(err)
	}
	return server, session, response
}

func pumpPlaintexts(t *testing.T, s *demonwareBDDTLSSession, now int64) [][]byte {
	t.Helper()
	var outputs [][]byte
	if err := s.pumpPeer(now, func(packet []byte) error {
		body, err := stunwire.DecodeBDDTLSData(packet, s.keys.CipherKey, s.keys.HMACKey)
		if err != nil {
			return err
		}
		outputs = append(outputs, body)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return outputs
}

func TestPeerPumpWriteFailureAckRetirementAndSettledIdle(t *testing.T) {
	server, s, _ := startupPumpSession(t)
	a := s.peerAttempt
	writeErr := errors.New("failed UDP write")
	if err := s.pumpPeer(5010, func([]byte) error { return writeErr }); !errors.Is(err, writeErr) {
		t.Fatal(err)
	}
	if s.sendSeq != 1 || !a.establishmentPending || a.establishmentCarrier != nil {
		t.Fatal("failed write consumed application state or reused transport sequence")
	}
	outputs := pumpPlaintexts(t, s, 5020)
	if len(outputs) != 1 || s.sendSeq != 2 || a.establishmentCarrier == nil {
		t.Fatal("retry did not publish first carrier")
	}
	first, err := worldwire.ParseChannelPacket(outputs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !first.Header.Sequenced || len(first.Streams[0]) != 1 {
		t.Fatal("first publication lost reliable establishment")
	}
	if len(pumpPlaintexts(t, s, 5029)) != 0 {
		t.Fatal("ignored native send floor")
	}
	// An ACK for an unsent future carrier must not establish the connection.
	ack := worldwire.ChannelPacket{Header: worldwire.ChannelHeader{GenerationLow: 0, SequenceLow: 200, Ack: worldwire.ChannelAck{Encoding: worldwire.ChannelAckAggregate, SequenceLow: uint8((a.channel.SendSequence() + 1) & 127), Flag: true, DelayCode: 1023}}}
	body, err := ack.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = server.receivePeerData(s, body, 5030); err != nil {
		t.Fatal(err)
	}
	if a.phase != peerEstablishing {
		t.Fatal("unsent carrier ACK established channel")
	}
	ack.Header.Ack.SequenceLow = uint8(a.channel.SendSequence() & 127)
	body, err = ack.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = server.receivePeerData(s, body, 5040); err != nil {
		t.Fatal(err)
	}
	if a.phase != peerEstablished || a.establishmentCarrier != nil {
		t.Fatal("real ACK failed to retire first record")
	}
	if _, err = server.receivePeerData(s, worldwire.MarshalPeerControlPacket(worldwire.ConnectRefuse{Generation: a.connection.Generation, InitialSequence: a.connection.InitialSequence, Reason: 4}), 5041); err != nil {
		t.Fatal(err)
	}
	if a.phase != peerEstablished {
		t.Fatal("late refusal closed established native channel")
	}
	outputs = pumpPlaintexts(t, s, 5050)
	if len(outputs) != 1 {
		t.Fatal("missing final empty-window agreement")
	}
	settled, err := worldwire.ParseChannelPacket(outputs[0])
	if err != nil {
		t.Fatal(err)
	}
	if settled.Header.Sequenced || settled.Header.SendSpan != 0 {
		t.Fatal("ACKed startup carrier remains in send window")
	}
	for _, now := range []int64{5060, 5100, 5500, 12001} {
		if _, err = server.receivePeerData(s, body, now); err != nil {
			t.Fatal(err)
		}
		if len(pumpPlaintexts(t, s, now)) != 0 {
			t.Fatal("settled ACK-only exchange emitted a stream")
		}
	}
}

func TestPeerPumpEstablishmentTimeoutAndSameAdmissionReopen(t *testing.T) {
	server, s, response := startupPumpSession(t)
	old := s.peerAttempt
	pumpPlaintexts(t, s, 5010)
	pumpPlaintexts(t, s, 12000)
	if old.phase != peerEstablishing {
		t.Fatal("closed at inclusive timeout boundary")
	}
	outputs := pumpPlaintexts(t, s, 12001)
	if len(outputs) != 1 || old.phase != peerClosed {
		t.Fatal("did not close before9999ms initial loss timeout")
	}
	messages, err := worldwire.ParsePeerControlPacket(outputs[0])
	if err != nil {
		t.Fatal(err)
	}
	closed, ok := messages[0].(worldwire.ConnectClosed)
	if !ok || closed.Reason != 5 || closed.RecipientGeneration != 20 || closed.SenderGeneration != old.connection.Generation {
		t.Fatal("wrong native timeout notification")
	}
	if _, err = server.receivePeerData(s, worldwire.MarshalPeerControlPacket(response), 13000); err != nil {
		t.Fatal(err)
	}
	if old.phase != peerClosed || len(pumpPlaintexts(t, s, 15000)) != 0 {
		t.Fatal("late response resurrected timeout attempt")
	}
	request := worldwire.ConnectRequest{Generation: 24, InitialSequence: 300, Address: response.Address}
	replies, err := server.receivePeerData(s, worldwire.MarshalPeerControlPacket(request), 15010)
	if err != nil || len(replies) != 2 || s.peerAttempt == old || s.peerAttempt.connection.Generation == old.connection.Generation {
		t.Fatalf("same admission failed fresh generation reopen: %v", err)
	}
	if old.phase != peerClosed {
		t.Fatal("retired instance mutated")
	}
	// Incoming native close checks recipient generation, and never echoes close.
	fresh := s.peerAttempt
	for _, recipient := range []uint32{fresh.connection.Generation + 4, fresh.connection.Generation} {
		closeBody := worldwire.MarshalPeerControlPacket(worldwire.ConnectClosed{RecipientGeneration: recipient, SenderGeneration: 0xffffffff, Reason: 6})
		if _, err = server.receivePeerData(s, closeBody, 15020); err != nil {
			t.Fatal(err)
		}
		if (fresh.phase == peerClosed) != (recipient == fresh.connection.Generation) {
			t.Fatal("wrong native close correlation")
		}
	}
	if len(pumpPlaintexts(t, s, 15030)) != 0 {
		t.Fatal("echoed peer close")
	}
	_, live, _ := startupPumpSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	live.admissionContext = ctx
	cancel()
	if !live.peerAttempt.establishmentPending || len(pumpPlaintexts(t, live, 5010)) != 0 {
		t.Fatal("retired admission sent retry")
	}
}

func TestPeerPumpReopensRefusalBeforeRemoteTransactionKnown(t *testing.T) {
	server := &Server{}
	var slot uint32
	destination := worldwire.PeerAddress{Private: worldwire.SockAddr{IP: [4]byte{127, 0, 0, 2}, PortLE: 3074}}
	old := &peerConnectionAttempt{connection: server.peerConnections.NextAt(5000, &slot, worldwire.PeerAddress{}), admittedDestination: &destination}
	s := &demonwareBDDTLSSession{peerAttempt: old, peerGenerationCounter: slot}
	old.handleControl(worldwire.MarshalPeerControlPacket(worldwire.ConnectRefuse{Generation: old.connection.Generation, InitialSequence: old.connection.InitialSequence, Reason: 4}), 5001)
	request := worldwire.ConnectRequest{Generation: 20, InitialSequence: 200, Address: destination}
	replies, err := server.receivePeerData(s, worldwire.MarshalPeerControlPacket(request), 5010)
	if err != nil || len(replies) != 2 || s.peerAttempt == old {
		t.Fatal("terminal refusal required unrelated admission replacement", err)
	}
}

func TestPeerAdmissionReplacementCannotBeRetiredByOldContext(t *testing.T) {
	server := &Server{}
	endpoint := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3074}
	firstContext, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()
	secondContext, cancelSecond := context.WithCancel(context.Background())
	defer cancelSecond()
	securityID := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	securityKey := bytes.Repeat([]byte{9}, 16)
	first := server.ensureBDDTLSSessionWithKey(endpoint, securityID, securityKey, firstContext)
	second := server.ensureBDDTLSSessionWithKey(endpoint, securityID, securityKey, secondContext)
	if first == nil || second == nil || first == second {
		t.Fatal("different current owner reused transport")
	}
	cancelFirst()
	first.mu.Lock()
	retired := !first.currentAdmission()
	first.mu.Unlock()
	second.mu.Lock()
	current := second.currentAdmission()
	second.mu.Unlock()
	if !retired || !current {
		t.Fatal("old owner cancellation affected replacement")
	}
}
