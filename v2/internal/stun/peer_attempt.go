package stun

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

// peerConnectionAttempt is guarded by its containing bdDTLS session's mutex.
// Neither transport packet sequence nor another peer's refusal can advance it.
type peerConnectionAttempt struct {
	connection      peerprofile.ConnectionAttempt
	join            peerprofile.JoinAttempt
	connectAccepted bool
	joinAccepted    bool
	connectRefused  *uint8
	joinRefused     *uint8
}

func newPeerConnectionAttempt(host *worldhost.Identity, destination worldwire.PeerRecord) (*peerConnectionAttempt, error) {
	if host == nil {
		return nil, fmt.Errorf("peer initiation requires the advertised local host")
	}
	if destination.SecurityID == ([8]byte{}) || destination.SecurityKey == ([16]byte{}) {
		return nil, fmt.Errorf("peer initiation requires live destination credentials")
	}
	var ids [12]byte
	if _, err := rand.Read(ids[:]); err != nil {
		return nil, fmt.Errorf("peer attempt identity: %w", err)
	}
	return &peerConnectionAttempt{
		connection: peerprofile.ConnectionAttempt{ID: binary.BigEndian.Uint32(ids[:4]), Address: host.Record.Address},
		join:       peerprofile.JoinAttempt{SessionID: binary.BigEndian.Uint64(destination.SecurityID[:]), ID: binary.BigEndian.Uint64(ids[4:]), Sender: host.Record.Address, Advertisement: host.Advertisement()},
	}, nil
}

func (a *peerConnectionAttempt) initialPayloads() ([][]byte, error) {
	if a == nil {
		return nil, fmt.Errorf("peer handshake has no owned application attempt")
	}
	return [][]byte{worldwire.MarshalPeerPacket(true, a.connection.Request()), worldwire.MarshalPeerPacket(true, a.join.Request())}, nil
}

func (a *peerConnectionAttempt) handleControl(body []byte) [][]byte {
	messages, err := worldwire.ParsePeerControlPacket(body)
	if err != nil {
		slog.Debug("unhandled peer control packet", "err", err)
		return nil
	}
	for _, message := range messages {
		switch message := message.(type) {
		case worldwire.ConnectRefuse:
			if message.Unknown00 != a.connection.Unknown00 || message.Unknown04 != a.connection.ID {
				continue
			}
			if a.connectRefused == nil {
				reason := message.Reason
				a.connectRefused = &reason
				slog.Info("peer connection refused", "reason", reason)
			}
			a.connectAccepted = false
		case worldwire.JoinRefuse:
			if message.SessionID != a.join.SessionID || message.JoinID != a.join.ID {
				continue
			}
			if a.joinRefused == nil {
				reason := message.Reason
				a.joinRefused = &reason
				slog.Info("peer join refused", "reason", reason)
			}
			a.joinAccepted = false
		case worldwire.ConnectResponse:
			if a.connectRefused == nil && message.Unknown00 == a.connection.Unknown00 && message.Unknown04 == a.connection.ID {
				a.connectAccepted = true
			}
		case worldwire.JoinComplete:
			if a.joinRefused == nil && message.SessionID == a.join.SessionID && message.JoinID == a.join.ID {
				a.joinAccepted = true
			}
		}
	}
	// The application replication protocol is not implemented by this diagnostic
	// initiator. A control reply does not justify replaying a connection request,
	// and acceptance here is not exposed as world/gameplay readiness.
	return nil
}
