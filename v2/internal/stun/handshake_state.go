package stun

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"fmt"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
)

const bddtlsCookieLifetime = 60 * time.Second

// The native responder signs a stateless cookie. This server already retains
// per-endpoint admission state, so it uses a random opaque challenge instead.
// Native clients only echo the issued cookie (00b56b10/00b54c6c). Exact challenge
// comparison binds all header/address/security fields without a guessed MAC.
type bddtlsChallenge struct {
	ack      stunwire.InitAck
	issued   time.Time
	accepted bool
}

func (c *bddtlsChallenge) current(now time.Time) bool {
	age := now.Sub(c.issued)
	return age >= 0 && age < bddtlsCookieLifetime
}

// Both locks are held when publishing/changing a routing tag. The lock order
// matches ensureBDDTLSSessionWithKey and leaves established keys untouched until
// a replacement challenge is validated.
func (s *Server) issueBDDTLSChallenge(session *demonwareBDDTLSSession, remote *net.UDPAddr, clientTag []byte, now time.Time) ([]byte, bool) {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return nil, false
	}
	if session.challenge != nil && session.challenge.current(now) && bytes.Equal(session.challenge.ack.PeerTag[:], clientTag) {
		return session.challenge.ack.Marshal(), true
	}
	ack := stunwire.InitAck{TimestampSeconds: uint32(now.Unix()), ObservedPort: uint16(remote.Port)}
	copy(ack.ReplyTag[:], clientTag)
	copy(ack.PeerTag[:], clientTag)
	copy(ack.LocalTag[:], session.serverTag)
	if session.keys != nil {
		copy(ack.LocalTieTag[:], session.serverTag)
		copy(ack.PeerTieTag[:], session.clientTag)
		// The established native association issues a new random local tag while
		// retaining the old tags as ties (00b58cfc). Do not replace live keys yet.
		for {
			if _, err := rand.Read(ack.LocalTag[:]); err != nil {
				return nil, false
			}
			if ack.LocalTag == ([2]byte{}) {
				continue
			}
			used := false
			for _, existing := range s.bddtlsSessions {
				if bytes.Equal(existing.serverTag, ack.LocalTag[:]) || (existing.challenge != nil && existing.challenge.ack.LocalTag == ack.LocalTag) {
					used = true
					break
				}
			}
			if !used {
				break
			}
		}
	}
	ack.InitTag = ack.LocalTag
	copy(ack.ObservedIP[:], remote.IP.To4())
	copy(ack.SecurityID[:], session.securityID)
	if _, err := rand.Read(ack.Cookie[:]); err != nil {
		return nil, false
	}
	session.challenge = &bddtlsChallenge{ack: ack, issued: now}
	if s.RemoteHostJoinProfile {
		session.remoteHost = true
	}
	return ack.Marshal(), true
}

func (s *Server) acceptBDDTLSChallenge(session *demonwareBDDTLSSession, remote *net.UDPAddr, fields stunwire.CookieEchoFields, now time.Time) ([]byte, bool) {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	challenge := session.challenge
	if !session.currentAdmission() || challenge == nil || !challenge.current(now) {
		return nil, false
	}
	ack := challenge.ack
	if !hmac.Equal(fields.InitAck.Cookie[:], ack.Cookie[:]) || fields.InitAck != ack || fields.ReplyTag != ack.InitTag ||
		fields.SecurityID != ack.SecurityID || !bytes.Equal(remote.IP.To4(), ack.ObservedIP[:]) || remote.Port != int(ack.ObservedPort) || fields.HeaderSequence != 0 {
		return nil, false
	}
	if challenge.accepted {
		// Retransmission repeats the same ACK without resetting ciphers or sequence.
		if !bytes.Equal(session.acceptedPublicKey, fields.PublicKey[:]) {
			return nil, false
		}
		return stunwire.CookieAck(fields, session.publicKey), true
	}
	if err := session.deriveKeys(fields.PublicKey[:]); err != nil {
		return nil, false
	}
	session.serverTag = append(session.serverTag[:0], ack.LocalTag[:]...)
	session.clientTag = append(session.clientTag[:0], ack.PeerTag[:]...)
	session.acceptedPublicKey = append(session.acceptedPublicKey[:0], fields.PublicKey[:]...)
	session.sendSeq = 0
	session.transportEpoch++
	session.handshakeRunning = false
	session.handshakeState = bddtlsEstablished
	session.notifyHandshakeProgress()
	// Game application transaction IDs survive a transport rekey. No encrypted
	// packet queue/timer survives; all sends are serialized by the session lock.
	challenge.accepted = true
	return stunwire.CookieAck(fields, session.publicKey), true
}

// Values match native association +0x123c: closed, Init sent, CookieEcho sent,
// established (00b56b10/00b563bc/00b56d7c).
type bddtlsHandshakeState uint8

const (
	bddtlsClosed bddtlsHandshakeState = iota
	bddtlsInitSent
	bddtlsEchoSent
	bddtlsEstablished
)

func (s *demonwareBDDTLSSession) notifyHandshakeProgress() {
	select {
	case s.handshakeProgress <- struct{}{}:
	default:
	}
}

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
