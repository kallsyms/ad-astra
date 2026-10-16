package stun

import (
	"encoding/binary"
	"net"
	"time"
)

// Incoming allocation and P-224 work happen only after a cookie round trip.
// Bound authenticated return paths too, including one IP rotating source ports.
const (
	maxBDDTLSSessions                = 1024
	maxBDDTLSHostSessions            = 32
	maxBDDTLSHandshakesPerSecond     = 64
	maxBDDTLSHostHandshakesPerSecond = 32
	pendingBDDTLSLifetime            = 30 * time.Second
	idleBDDTLSLifetime               = 5 * time.Minute
)

// The server mutex owns indexes and admission limits; take a session mutex only
// inside it, never acquire the server mutex while holding a session mutex.
func (s *Server) admitBDDTLSHandshakeLocked(remote *net.UDPAddr, now time.Time) bool {
	if len(s.bddtlsSessions) >= maxBDDTLSSessions {
		s.Metrics.Error("bddtls", "admission_capacity")
		return false
	}
	host := remote.IP.String()
	count := 0
	for _, session := range s.bddtlsSessions {
		if session.remote.IP.Equal(remote.IP) {
			count++
		}
	}
	if count >= maxBDDTLSHostSessions {
		s.Metrics.Error("bddtls", "admission_host_capacity")
		return false
	}
	if now.Sub(s.handshakeWindow) >= time.Second {
		s.handshakeWindow = now
		s.handshakeCount = 0
		s.handshakeHosts = make(map[string]int)
	}
	if s.handshakeCount >= maxBDDTLSHandshakesPerSecond {
		s.Metrics.Error("bddtls", "admission_rate")
		return false
	}
	if s.handshakeHosts[host] >= maxBDDTLSHostHandshakesPerSecond {
		s.Metrics.Error("bddtls", "admission_host_rate")
		return false
	}
	s.handshakeCount++
	s.handshakeHosts[host]++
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
