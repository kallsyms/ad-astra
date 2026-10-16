package stun

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"encoding/binary"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
)

const bddtlsCookieLifetime = 60 * time.Second

// Retain an accepted challenge for idempotent Echo retries and a pending
// restart for an existing association. Initial incoming challenges are stateless.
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

	return ack.Marshal(), true
}

func (s *Server) acceptBDDTLSChallenge(session *demonwareBDDTLSSession, remote *net.UDPAddr, fields stunwire.CookieEchoFields, now time.Time) ([]byte, bool) {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	challenge := session.challenge
	if !session.currentAdmission() {
		return nil, false
	}
	if challenge == nil && session.keys == nil && !session.initiator {
		if !s.validateStatelessBDDTLSChallengeLocked(remote, fields, session.securityKey, now) {
			return nil, false
		}
		challenge = &bddtlsChallenge{ack: fields.InitAck, issued: time.Unix(int64(fields.InitAck.TimestampSeconds), 0)}
	}
	if challenge == nil || !challenge.current(now) {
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
	tags := s.bddtlsTags[remote.String()]
	if occupant := tags[binary.BigEndian.Uint16(ack.LocalTag[:])]; occupant != nil && occupant != session {
		// Concurrent stateless challenges can choose the same tag. Retry the
		// handshake rather than overwrite another association's routing.
		return nil, false
	}
	if err := session.deriveKeys(fields.PublicKey[:]); err != nil {
		return nil, false
	}
	delete(tags, binary.BigEndian.Uint16(session.serverTag))
	session.serverTag = append(session.serverTag[:0], ack.LocalTag[:]...)
	tags[binary.BigEndian.Uint16(session.serverTag)] = session
	session.clientTag = append(session.clientTag[:0], ack.PeerTag[:]...)
	session.acceptedPublicKey = append(session.acceptedPublicKey[:0], fields.PublicKey[:]...)
	session.sendSeq = 0
	session.transportEpoch++
	session.handshakeRunning = false
	session.handshakeState = bddtlsEstablished
	session.lastActivity = time.Now()
	session.notifyHandshakeProgress()
	// Game application transaction IDs survive a transport rekey. No encrypted
	// packet queue/timer survives; all sends are serialized by the session lock.
	challenge.accepted = true
	session.challenge = challenge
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
