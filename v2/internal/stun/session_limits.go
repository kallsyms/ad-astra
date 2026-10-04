package stun

import (
	"encoding/binary"
	"time"
)

// Init is unauthenticated and source addresses can be spoofed. Both allocation
// and P-224 work are bounded independently of how many source addresses arrive.
const (
	maxBDDTLSSessions            = 1024
	maxBDDTLSRemoteSessions      = 32
	maxBDDTLSHandshakesPerSecond = 64
	pendingBDDTLSLifetime        = 30 * time.Second
	idleBDDTLSLifetime           = 5 * time.Minute
)

// The server mutex owns indexes and admission limits; take a session mutex only
// inside it, never acquire the server mutex while holding a session mutex.
func (s *Server) admitBDDTLSHandshakeLocked(remote string, now time.Time) bool {
	if len(s.bddtlsSessions) >= maxBDDTLSSessions || len(s.bddtlsTags[remote]) >= maxBDDTLSRemoteSessions {
		return false
	}
	if now.Sub(s.handshakeWindow) >= time.Second {
		s.handshakeWindow = now
		s.handshakeCount = 0
	}
	if s.handshakeCount >= maxBDDTLSHandshakesPerSecond {
		return false
	}
	s.handshakeCount++
	return true
}

func (s *Server) removeBDDTLSSessionLocked(key string, session *demonwareBDDTLSSession) {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.retired = true
	session.notifyHandshakeProgress()
	if session.stopRetirement != nil {
		session.stopRetirement()
	}
	delete(s.bddtlsSessions, key)
	remote := session.remote.String()
	tags := s.bddtlsTags[remote]
	delete(tags, binary.BigEndian.Uint16(session.serverTag))
	if len(tags) == 0 {
		delete(s.bddtlsTags, remote)
	}
}

func (s *Server) pruneBDDTLSSessionsLocked(now time.Time) {
	if now.Sub(s.lastPrune) < time.Second {
		return
	}
	s.lastPrune = now
	for key, session := range s.bddtlsSessions {
		session.mu.Lock()
		lifetime := pendingBDDTLSLifetime
		if session.handshakeState == bddtlsEstablished {
			lifetime = idleBDDTLSLifetime
		}
		expired := !session.currentAdmission() || now.Sub(session.lastActivity) >= lifetime
		session.mu.Unlock()
		if expired {
			s.removeBDDTLSSessionLocked(key, session)
		}
	}
}
