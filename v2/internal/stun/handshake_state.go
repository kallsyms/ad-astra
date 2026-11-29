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

// bddtlsPendingTransport stages replacement restart keys and tags until the
// peer proves knowledge of SecurityKey with a valid MAC-authenticated bdDTLSData.
type bddtlsPendingTransport struct {
	challenge         *bddtlsChallenge
	serverTag         []byte
	clientTag         []byte
	privateKey        []byte
	publicKey         []byte
	keys              *stunwire.BDDTLSKeys
	acceptedPublicKey []byte
}

// bddtlsReplayWindow tracks a 64-packet sliding anti-replay window for incoming
// bdDTLS data sequence numbers.
type bddtlsReplayWindow struct {
	initialized bool
	maxSeq      uint32
	bitmap      uint64
}

func (w *bddtlsReplayWindow) allow(seq uint32) bool {
	if !w.initialized || seq > w.maxSeq {
		return true
	}
	diff := w.maxSeq - seq
	if diff >= 64 {
		return false
	}
	return w.bitmap&(uint64(1)<<diff) == 0
}

func (w *bddtlsReplayWindow) accept(seq uint32) {
	if !w.initialized {
		w.initialized = true
		w.maxSeq = seq
		w.bitmap = 1
		return
	}
	if seq > w.maxSeq {
		delta := seq - w.maxSeq
		if delta >= 64 {
			w.bitmap = 1
		} else {
			w.bitmap = (w.bitmap << delta) | 1
		}
		w.maxSeq = seq
		return
	}
	diff := w.maxSeq - seq
	if diff < 64 {
		w.bitmap |= uint64(1) << diff
	}
}

func (c *bddtlsChallenge) current(now time.Time) bool {
	age := now.Sub(c.issued)
	return age >= 0 && age < bddtlsCookieLifetime
}

// Caller holds s.bddtlsMu and session.mu.
func (s *Server) chooseUnusedBDDTLSTagLocked(remote *net.UDPAddr, session *demonwareBDDTLSSession, peerTag [2]byte) ([2]byte, bool) {
	tags := s.bddtlsTags[remote.String()]
	for range 128 {
		var candidate [2]byte
		if _, err := rand.Read(candidate[:]); err != nil {
			return [2]byte{}, false
		}
		if candidate == ([2]byte{}) || candidate == peerTag {
			continue
		}
		if tags[binary.BigEndian.Uint16(candidate[:])] != nil {
			continue
		}
		if bytes.Equal(session.serverTag, candidate[:]) ||
			(session.challenge != nil && session.challenge.ack.LocalTag == candidate) ||
			(session.pending != nil && bytes.Equal(session.pending.serverTag, candidate[:])) {
			continue
		}
		used := false
		for _, existing := range s.bddtlsSessions {
			if existing == session {
				continue
			}
			existing.mu.Lock()
			inUse := bytes.Equal(existing.serverTag, candidate[:]) ||
				(existing.challenge != nil && existing.challenge.ack.LocalTag == candidate) ||
				(existing.pending != nil && bytes.Equal(existing.pending.serverTag, candidate[:]))
			existing.mu.Unlock()
			if inUse {
				used = true
				break
			}
		}
		if !used {
			return candidate, true
		}
	}
	return [2]byte{}, false
}

// Both locks are held when publishing/changing a routing tag. The lock order
// matches ensureBDDTLSSessionWithKey and leaves established keys untouched until
// a replacement transport is authenticated.
func (s *Server) issueBDDTLSChallenge(session *demonwareBDDTLSSession, remote *net.UDPAddr, clientTag []byte, now time.Time) ([]byte, bool) {
	if remote == nil || remote.IP.To4() == nil || len(clientTag) != 2 {
		return nil, false
	}
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return nil, false
	}
	if session.challenge != nil && session.challenge.current(now) {
		if bytes.Equal(session.challenge.ack.PeerTag[:], clientTag) {
			return session.challenge.ack.Marshal(), true
		}
		if !session.challenge.accepted {
			// Do not let an unauthenticated Init clobber an active in-flight challenge.
			return nil, false
		}
	}
	if !s.admitBDDTLSRateLocked(remote, now) {
		return nil, false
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
		tag, ok := s.chooseUnusedBDDTLSTagLocked(remote, session, ack.PeerTag)
		if !ok {
			return nil, false
		}
		ack.LocalTag = tag
	} else if ack.LocalTag == ([2]byte{}) || ack.LocalTag == ack.PeerTag {
		tag, ok := s.chooseUnusedBDDTLSTagLocked(remote, session, ack.PeerTag)
		if !ok {
			return nil, false
		}
		tags := s.bddtlsTags[remote.String()]
		if tags != nil && len(session.serverTag) == 2 {
			delete(tags, binary.BigEndian.Uint16(session.serverTag))
		}
		session.serverTag = append(session.serverTag[:0], tag[:]...)
		if tags != nil {
			tags[binary.BigEndian.Uint16(tag[:])] = session
		}
		ack.LocalTag = tag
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
	if remote == nil || remote.IP.To4() == nil {
		return nil, false
	}

	// Phase 1: validate challenge and snapshot crypto inputs under locks.
	s.bddtlsMu.Lock()
	session.mu.Lock()
	if !session.currentAdmission() {
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return nil, false
	}
	challenge := session.challenge
	statelessChallenge := false
	if challenge == nil && session.keys == nil && !session.initiator {
		if !s.validateStatelessBDDTLSChallengeLocked(remote, fields, session.securityKey, now) {
			session.mu.Unlock()
			s.bddtlsMu.Unlock()
			return nil, false
		}
		challenge = &bddtlsChallenge{ack: fields.InitAck, issued: time.Unix(int64(fields.InitAck.TimestampSeconds), 0)}
		statelessChallenge = true
	}
	if challenge == nil || !challenge.current(now) {
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return nil, false
	}
	ack := challenge.ack
	if ack.LocalTag == ([2]byte{}) || ack.LocalTag == ack.PeerTag ||
		!hmac.Equal(fields.InitAck.Cookie[:], ack.Cookie[:]) || fields.InitAck != ack || fields.ReplyTag != ack.InitTag ||
		fields.SecurityID != ack.SecurityID || !bytes.Equal(remote.IP.To4(), ack.ObservedIP[:]) || remote.Port != int(ack.ObservedPort) || fields.HeaderSequence != 0 {
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return nil, false
	}
	if challenge.accepted {
		// Retransmission repeats the same ACK without resetting ciphers or sequence.
		acceptedKey := session.acceptedPublicKey
		replyPublicKey := session.publicKey
		if session.pending != nil && session.pending.challenge == challenge {
			acceptedKey = session.pending.acceptedPublicKey
			replyPublicKey = session.pending.publicKey
		}
		if !bytes.Equal(acceptedKey, fields.PublicKey[:]) {
			session.mu.Unlock()
			s.bddtlsMu.Unlock()
			return nil, false
		}
		response := stunwire.CookieAck(fields, replyPublicKey)
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return response, true
	}
	localTagU16 := binary.BigEndian.Uint16(ack.LocalTag[:])
	tags := s.bddtlsTags[remote.String()]
	if occupant := tags[localTagU16]; occupant != nil && occupant != session {
		// Concurrent stateless challenges can choose the same tag. Retry the
		// handshake rather than overwrite another association's routing.
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return nil, false
	}
	isRestart := session.keys != nil
	if isRestart && !s.admitBDDTLSRateLocked(remote, now) {
		session.mu.Unlock()
		s.bddtlsMu.Unlock()
		return nil, false
	}
	securityID := append([]byte(nil), session.securityID...)
	securityKey := append([]byte(nil), session.securityKey...)
	var privateKey, publicKey []byte
	if !isRestart {
		privateKey = append([]byte(nil), session.privateKey...)
		publicKey = append([]byte(nil), session.publicKey...)
	}
	session.mu.Unlock()
	s.bddtlsMu.Unlock()

	// Phase 2: perform P-224 key generation and ECDH outside s.bddtlsMu and session.mu.
	var err error
	if isRestart {
		privateKey, publicKey, err = generateBDDTLSKeyPair()
		if err != nil {
			return nil, false
		}
	}
	keys, err := deriveBDDTLSKeys(securityID, securityKey, privateKey, fields.PublicKey[:])
	if err != nil {
		return nil, false
	}

	// Phase 3: re-validate and install (initial) or stage (restart) under locks.
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.currentAdmission() {
		return nil, false
	}
	if statelessChallenge {
		if session.challenge != nil {
			if session.challenge.accepted && session.challenge.ack == ack && bytes.Equal(session.acceptedPublicKey, fields.PublicKey[:]) {
				return stunwire.CookieAck(fields, session.publicKey), true
			}
			return nil, false
		}
	} else if session.challenge != challenge {
		return nil, false
	}
	if challenge.accepted {
		acceptedKey := session.acceptedPublicKey
		replyPublicKey := session.publicKey
		if session.pending != nil && session.pending.challenge == challenge {
			acceptedKey = session.pending.acceptedPublicKey
			replyPublicKey = session.pending.publicKey
		}
		if !bytes.Equal(acceptedKey, fields.PublicKey[:]) {
			return nil, false
		}
		return stunwire.CookieAck(fields, replyPublicKey), true
	}
	if !isRestart && session.keys != nil {
		// Session was established concurrently; do not reuse initial privateKey.
		return nil, false
	}
	if s.bddtlsTags == nil {
		s.bddtlsTags = make(map[string]map[uint16]*demonwareBDDTLSSession)
	}
	tags = s.bddtlsTags[remote.String()]
	if tags == nil {
		tags = make(map[uint16]*demonwareBDDTLSSession)
		s.bddtlsTags[remote.String()] = tags
	}
	if occupant := tags[localTagU16]; occupant != nil && occupant != session {
		return nil, false
	}

	if isRestart {
		// Preserve live keys, routing tag, and sendSeq until the peer sends a
		// valid MAC-authenticated bdDTLSData packet under the staged transport.
		if session.pending != nil && len(session.pending.serverTag) == 2 && !bytes.Equal(session.pending.serverTag, session.serverTag) {
			delete(tags, binary.BigEndian.Uint16(session.pending.serverTag))
		}
		session.pending = &bddtlsPendingTransport{
			challenge:         challenge,
			serverTag:         append([]byte(nil), ack.LocalTag[:]...),
			clientTag:         append([]byte(nil), ack.PeerTag[:]...),
			privateKey:        privateKey,
			publicKey:         publicKey,
			keys:              keys,
			acceptedPublicKey: append([]byte(nil), fields.PublicKey[:]...),
		}
		tags[localTagU16] = session
		challenge.accepted = true
		session.challenge = challenge
		return stunwire.CookieAck(fields, publicKey), true
	}

	if len(session.serverTag) == 2 {
		delete(tags, binary.BigEndian.Uint16(session.serverTag))
	}
	session.serverTag = append(session.serverTag[:0], ack.LocalTag[:]...)
	tags[localTagU16] = session
	session.clientTag = append(session.clientTag[:0], ack.PeerTag[:]...)
	session.keys = keys
	session.acceptedPublicKey = append(session.acceptedPublicKey[:0], fields.PublicKey[:]...)
	session.sendSeq = 0
	session.recvWindow = bddtlsReplayWindow{}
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
