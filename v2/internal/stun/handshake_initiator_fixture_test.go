package stun

// Test peer used to exercise the serving responder over real UDP. There is no
// production server-originated dialing mode.
import (
	"context"
	"fmt"
	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/stunwire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
	"net"
	"time"
)

// Native pump 00b56d7c retries after1s (0188f790=1.0f). Send functions
// 00b56048/00b5686c allow counters0..5 (0188f72c=5.0f), then close.
func (s *Server) runBDDTLSHandshake(ctx context.Context, conn *net.UDPConn, remote *net.UDPAddr, session *demonwareBDDTLSSession, init []byte) (result error) {
	session.mu.Lock()
	if !session.currentAdmission() || ctx.Err() != nil {
		session.mu.Unlock()
		return context.Canceled
	}
	if session.handshakeRunning || session.handshakeState == bddtlsEstablished {
		session.mu.Unlock()
		return nil
	}
	session.handshakeRunning = true
	session.transportEpoch++
	epoch := session.transportEpoch
	session.handshakeProgress = make(chan struct{}, 1)
	progress := session.handshakeProgress
	session.handshakeState = bddtlsInitSent
	session.handshakePacket = append([]byte(nil), init...)
	_, err := s.writePacket(conn, init, remote)
	session.mu.Unlock()
	defer func() {
		session.mu.Lock()
		defer session.mu.Unlock()
		if session.transportEpoch == epoch {
			session.handshakeRunning = false
			if result != nil && session.handshakeState != bddtlsEstablished {
				session.handshakeState = bddtlsClosed
				session.handshakePacket = nil
			}
		}
	}()
	if err != nil {
		return err
	}
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	state, sends := bddtlsInitSent, 1
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-progress:
			session.mu.Lock()
			if session.transportEpoch != epoch || !session.currentAdmission() {
				session.mu.Unlock()
				return context.Canceled
			}
			next := session.handshakeState
			session.mu.Unlock()
			if next == bddtlsEstablished {
				return nil
			}
			if next != state {
				state = next
				sends = 1
				timer.Reset(time.Second)
			}
		case <-timer.C:
			session.mu.Lock()
			if session.transportEpoch != epoch || !session.currentAdmission() || ctx.Err() != nil {
				session.mu.Unlock()
				return context.Canceled
			}
			if session.handshakeState == bddtlsEstablished {
				session.mu.Unlock()
				return nil
			}
			if session.handshakeState != state {
				// InitAck may win the session lock before its notification wins
				// this select. The old Init deadline must not resend the new Echo.
				state = session.handshakeState
				sends = 1
				session.mu.Unlock()
				timer.Reset(time.Second)
				continue
			}
			if sends >= 6 {
				session.handshakeState = bddtlsClosed
				session.mu.Unlock()
				return fmt.Errorf("bdDTLS handshake retry limit")
			}
			_, err := s.writePacket(conn, session.handshakePacket, remote)
			session.mu.Unlock()
			if err != nil {
				return err
			}
			sends++
			timer.Reset(time.Second)
		}
	}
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

func demonwareBDDTLSInitRequest(tag, securityID []byte) []byte {
	if len(tag) != 2 || len(securityID) != 8 {
		return nil
	}
	request := stunwire.Init{}
	copy(request.InitTag[:], tag)
	copy(request.SecurityID[:], securityID)
	return request.Marshal()
}
