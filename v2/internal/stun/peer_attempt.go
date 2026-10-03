package stun

import (
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

type peerConnectionPhase uint8

const (
	peerOpening peerConnectionPhase = iota
	peerEstablishing
	peerEstablished
	peerClosed
)

// peerConnectionAttempt is guarded by its containing bdDTLS session's mutex.
// Neither transport packet sequence nor another peer's refusal can advance it.
type peerConnectionAttempt struct {
	connection                peerprofile.ConnectionAttempt
	remoteConnection          *worldwire.ConnectRequest
	admittedDestination       *worldwire.PeerAddress
	requestPublished          bool
	lastRequestTime           int64
	phase                     peerConnectionPhase
	establishingSince         int64
	lastChannelSend           int64
	connectRefused            *uint8
	channel                   *peerprofile.ChannelWindow
	establishmentPending      bool
	establishmentReceived     bool
	establishmentAcknowledged bool
	establishmentCarrier      *uint32
	closePending              *worldwire.ConnectClosed
}

func newPeerConnectionAttempt(host *worldhost.Identity, destination worldwire.PeerRecord, allocator *peerprofile.ConnectionAllocator, slotCounter *uint32) (*peerConnectionAttempt, error) {
	if host == nil {
		return nil, fmt.Errorf("peer initiation requires the advertised local host")
	}
	if destination.SecurityID == ([8]byte{}) || destination.SecurityKey == ([16]byte{}) {
		return nil, fmt.Errorf("peer initiation requires live destination credentials")
	}
	return &peerConnectionAttempt{
		admittedDestination: &destination.Address,
		connection:          allocator.Next(slotCounter, host.Record.Address),
	}, nil
}

func (a *peerConnectionAttempt) initialPayloads(now int64) ([][]byte, error) {
	if a == nil {
		return nil, fmt.Errorf("peer handshake has no owned application attempt")
	}
	a.requestPublished = true
	a.lastRequestTime = now
	// The owned server has no local participant operation to originate kind9.
	// Native00900a54 rejects the former playerless request with reason21.
	// Transport diagnostics stop at connection startup; membership-owned world
	// joining requires an actual native role, not a fabricated participant.
	return [][]byte{worldwire.MarshalPeerControlPacket(a.connection.Request())}, nil
}

func (a *peerConnectionAttempt) handleControl(body []byte, now int64) [][]byte {
	messages, err := worldwire.ParsePeerControlPacket(body)
	if err != nil {
		slog.Debug("unhandled peer control packet", "err", err)
		return nil
	}
	return a.handleControlMessages(messages, now)
}

func (a *peerConnectionAttempt) handleControlMessages(messages []worldwire.PeerMessage, now int64) [][]byte {
	var responses [][]byte
	for _, message := range messages {
		switch message := message.(type) {
		case worldwire.ConnectRequest:
			// Native close (00941624) invalidates both channel generations.
			// Reopening needs a new owned attempt; this closed attempt must
			// not answer with its retired generation and starting sequence.
			if a.phase == peerClosed {
				continue
			}
			if a.remoteConnection != nil && *a.remoteConnection != message {
				continue
			}
			remote := message
			a.remoteConnection = &remote
			if a.channel == nil {
				a.channel = peerprofile.NewChannelWindow(a.connection.Generation, a.connection.InitialSequence, remote.InitialSequence)
			}
			if !a.requestPublished {
				responses = append(responses, worldwire.MarshalPeerControlPacket(a.connection.Request()))
				a.requestPublished = true
				a.lastRequestTime = now
			}
			responses = append(responses, worldwire.MarshalPeerControlPacket(worldwire.ConnectResponse{
				RecipientGeneration: message.Generation, RecipientInitialSequence: message.InitialSequence,
				SenderGeneration: a.connection.Generation, SenderInitialSequence: a.connection.InitialSequence, Address: a.connection.Address,
			}))
		case worldwire.ConnectRefuse:
			if a.phase == peerClosed || a.phase == peerEstablished || message.Generation != a.connection.Generation || message.InitialSequence != a.connection.InitialSequence {
				continue
			}
			// The three-bit wire enum has one unused value. Native's switch
			// has no action for 7; it is neither a retry nor a close.
			if message.Reason == 7 {
				continue
			}
			if a.connectRefused == nil {
				reason := message.Reason
				a.connectRefused = &reason
				slog.Info("peer connection refused", "reason", reason)
			}
			// Native 0089a28c closes for 0/4/5, but 1/2/3/6 enter
			// recovery (00899f64). In particular, simultaneous opening can
			// receive reason 2 before the same transaction is accepted.
			// Recovery scheduling belongs to the connection transport; a
			// refusal does not itself justify an immediate retransmission.
			if connectRefusalCloses(message.Reason) {
				reason := message.Reason
				a.connectRefused = &reason
				a.close(3, true)
			}
		case worldwire.ConnectClosed:
			// 0089a43c validates the addressed local generation after peer lookup;
			// the sender-generation word is not used by this native consumer.
			if a.phase != peerClosed && message.RecipientGeneration == a.connection.Generation {
				a.phase = peerClosed
				a.establishmentPending = false
				a.establishmentCarrier = nil
			}
		case worldwire.ConnectResponse:
			if a.phase != peerClosed && message.RecipientGeneration == a.connection.Generation && message.RecipientInitialSequence == a.connection.InitialSequence {
				remote := worldwire.ConnectRequest{Generation: message.SenderGeneration, InitialSequence: message.SenderInitialSequence, Address: message.Address}
				if a.remoteConnection != nil && *a.remoteConnection != remote {
					continue
				}
				a.remoteConnection = &remote
				if !a.accepted() {
					if a.channel == nil {
						a.channel = peerprofile.NewChannelWindow(a.connection.Generation, a.connection.InitialSequence, remote.InitialSequence)
					}
					a.establishmentPending = true
				}
				a.accept(now)
			}

		}
	}
	// The application replication protocol is not implemented by this diagnostic
	// initiator. A control reply does not justify replaying a connection request,
	// and acceptance here is not exposed as world/gameplay readiness.
	return responses
}

// Native owner pump 00898124 retries by elapsed monotonic milliseconds. Soft
// refusal preserves eligibility; it does not itself send or reset this timer.
func (a *peerConnectionAttempt) prepareRequestRetry(now int64) ([]byte, func()) {
	if !a.requestPublished || a.phase == peerClosed {
		return nil, nil
	}
	interval := peerprofile.InitialConnectRetry.Milliseconds()
	if a.accepted() {
		interval = peerprofile.AcceptedConnectRetry.Milliseconds()
	}
	if now-a.lastRequestTime < interval {
		return nil, nil
	}
	return worldwire.MarshalPeerControlPacket(a.connection.Request()), func() { a.lastRequestTime = now }
}

// receiveInitialChannel handles the connection's initial, unattached world
// profile. Reliable application records beyond establishment require their own
// queue consumers; they are not silently acknowledged or interpreted as control.
func (a *peerConnectionAttempt) receiveInitialChannel(body []byte, now int64) error {
	if a.channel == nil || a.remoteConnection == nil || a.phase == peerClosed {
		return fmt.Errorf("channel has no current remote generation")
	}
	packet, err := worldwire.ParseInitialChannelPacket(body)
	if err != nil {
		return err
	}
	if packet.Header.GenerationLow != uint8(a.remoteConnection.Generation&3) {
		return fmt.Errorf("channel generation differs from current remote")
	}
	if packet.Application.Bits != 0 {
		return fmt.Errorf("initial channel cannot consume application data")
	}
	established := false
	for streamIndex, stream := range packet.Streams {
		for _, fragment := range stream {
			if streamIndex != 0 || fragment.SequenceLow != 1 || !fragment.Final || fragment.UnknownFinalFlag {
				return fmt.Errorf("initial channel needs complete first establishment record")
			}
			message, err := worldwire.ParseReliableEstablishment(fragment.Payload)
			if err != nil {
				return err
			}
			if message.RecipientGeneration != a.connection.Generation || message.SenderGeneration != a.remoteConnection.Generation {
				return fmt.Errorf("establishment generations differ from current connection")
			}
			established = true
		}
	}
	next, err := a.channel.PrepareReceive(packet.Header, now, !packet.DiscardedModuleTail)
	if err != nil {
		return err
	}
	a.channel = next
	if a.establishmentCarrier != nil && a.channel.Acknowledges(packet.Header.Ack, *a.establishmentCarrier) {
		a.establishmentAcknowledged = true
		a.phase = peerEstablished
		a.channel.RetireStartupCarrier()
		a.establishmentPending = false
		a.establishmentCarrier = nil
	}

	if established && !a.establishmentReceived {
		a.establishmentReceived = true
		if !a.accepted() {
			a.accept(now)
			a.establishmentPending = true
		}
	}
	return nil
}

// prepareInitialChannel is the channel writer boundary. The session mutex must
// remain held until commit or discard; failed encryption/writes must discard.
// Startup closes before the native loss timeout; later reliable records need
// a separate queue consumer and loss policy.
func (a *peerConnectionAttempt) prepareInitialChannel(now int64) ([]byte, func(), error) {
	if a.channel == nil || a.remoteConnection == nil || !a.accepted() {
		return nil, nil, nil
	}
	sequenced := a.establishmentPending
	header, next, err := a.channel.PrepareHeader(sequenced, now)
	if err != nil {
		return nil, nil, err
	}
	packet := worldwire.ChannelPacket{Header: header}
	if sequenced {
		packet.Streams[0] = []worldwire.ReliableFragment{{
			SequenceLow: 1,
			Final:       true,
			Payload: worldwire.MarshalReliablePeerMessage(worldwire.ConnectEstablish{
				RecipientGeneration: a.remoteConnection.Generation,
				SenderGeneration:    a.connection.Generation,
			}),
		}}
	}
	body, err := packet.Marshal()
	if err != nil {
		return nil, nil, err
	}
	return body, func() {
		a.channel = next
		a.lastChannelSend = now
		if sequenced {
			sequence := next.SendSequence()
			a.establishmentCarrier = &sequence
			a.establishmentPending = false
		}
	}, nil
}

func connectRefusalCloses(reason uint8) bool {
	return reason == 0 || reason == 4 || reason == 5
}

func (a *peerConnectionAttempt) accepted() bool {
	return a.phase == peerEstablishing || a.phase == peerEstablished
}

func (a *peerConnectionAttempt) accept(now int64) {
	if a.phase == peerOpening {
		a.phase = peerEstablishing
		a.establishingSince = now
	}
}

// expireEstablishment follows 0094292c before the channel send/loss pump.
// In the first-record profile no subsequent application traffic can establish
// the channel: its own carrier ACK must arrive before this seven-second close.
func (a *peerConnectionAttempt) expireEstablishment(now int64) {
	if a.phase != peerEstablishing || now-a.establishingSince <= peerprofile.EstablishmentTimeout.Milliseconds() {
		return
	}
	a.close(5, true)
}

func (a *peerConnectionAttempt) close(reason uint8, notify bool) {
	if notify {
		recipient := ^uint32(0)
		if a.remoteConnection != nil {
			recipient = a.remoteConnection.Generation
		}
		a.closePending = &worldwire.ConnectClosed{RecipientGeneration: recipient, SenderGeneration: a.connection.Generation, Reason: reason}
	}
	a.phase = peerClosed
	a.establishmentPending = false
	a.establishmentCarrier = nil
}
