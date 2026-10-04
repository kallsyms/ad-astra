package stun

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func (s *Server) servePeerPump(ctx context.Context, conn *net.UDPConn) {
	ticker := time.NewTicker(peerprofile.InitialChannelSendFloor)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.bddtlsMu.Lock()
			s.pruneBDDTLSSessionsLocked(time.Now())
			sessions := make([]*demonwareBDDTLSSession, 0, len(s.bddtlsSessions))
			for _, session := range s.bddtlsSessions {
				sessions = append(sessions, session)
			}
			s.bddtlsMu.Unlock()
			now := int64(s.peerConnections.NowMillis())
			for _, session := range sessions {
				session.mu.Lock()
				err := session.pumpPeer(now, func(packet []byte) error {
					_, err := s.writePacket(conn, packet, session.remote)
					return err
				})
				session.mu.Unlock()
				if err != nil {
					slog.Debug("peer startup pump", "err", err)
				}
			}
		}
	}
}

// pumpPeer runs under the session lock. Encryption consumes its datagram sequence
// even when the write fails; only the application/channel preparation is discarded.
func (s *demonwareBDDTLSSession) pumpPeer(now int64, write func([]byte) error) error {
	if !s.currentAdmission() || s.handshakeState != bddtlsEstablished || s.peerAttempt == nil {
		return nil
	}
	a := s.peerAttempt
	a.expireEstablishment(now)
	send := func(body []byte, commit func()) error {
		if len(body) == 0 {
			return nil
		}
		packet, err := s.encryptData(body)
		if err != nil {
			return err
		}
		if err = write(packet); err != nil {
			return err
		}
		commit()
		return nil
	}
	if a.closePending != nil {
		return send(worldwire.MarshalPeerControlPacket(*a.closePending), func() { a.closePending = nil })
	}
	if a.phase == peerClosed {
		return nil
	}
	if body, commit := a.prepareRequestRetry(now); len(body) != 0 {
		if err := send(body, commit); err != nil {
			return err
		}
	}
	if !a.accepted() || now-a.lastChannelSend < peerprofile.InitialChannelSendFloor.Milliseconds() {
		return nil
	}
	if !a.establishmentPending && !a.channel.WantsSend() {
		return nil
	}
	body, commit, err := a.prepareInitialChannel(now)
	if err != nil {
		return err
	}
	return send(body, commit)
}

// receivePeerData selects the native outer discriminator only after bdDTLS
// authentication. Unsupported attached-world data never falls back to control.
func (s *Server) receivePeerData(session *demonwareBDDTLSSession, body []byte, now int64) ([][]byte, error) {
	a := session.peerAttempt
	if a == nil || !session.currentAdmission() {
		return nil, nil
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("empty peer packet")
	}
	if body[0]&0x80 == 0 {
		return nil, a.receiveInitialChannel(body, now)
	}
	messages, err := worldwire.ParsePeerControlPacket(body)
	if err != nil {
		return nil, err
	}
	if a.phase == peerClosed {
		// 008998c0 reopens the current authenticated peer at owner level. The
		// retired instance remains inert; a new slot generation owns all new state.
		if len(messages) != 1 {
			return nil, nil
		}
		request, ok := messages[0].(worldwire.ConnectRequest)
		if !ok {
			return nil, nil
		}
		destination := a.admittedDestination
		if destination == nil && a.remoteConnection != nil {
			destination = &a.remoteConnection.Address
		}
		if destination != nil && request.Address != *destination {
			return nil, nil
		}
		fresh := &peerConnectionAttempt{
			connection:          s.peerConnections.NextAt(uint64(now), &session.peerGenerationCounter, a.connection.Address),
			admittedDestination: destination,
		}
		session.peerAttempt = fresh
		a = fresh
	}
	return a.handleControlMessages(messages, now), nil
}
