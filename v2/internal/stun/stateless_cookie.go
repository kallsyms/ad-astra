package stun

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/stunwire"
)

// Native 00b56b10/00b54c6c reflects the complete InitAck opaquely. The MAC
// algorithm is our admission policy, not an assertion about the retail MAC.
// A per-listener secret and the admitted world key bind the entire envelope.
func (s *Server) bddtlsCookieLocked(ack stunwire.InitAck, key []byte) [16]byte {
	ack.Cookie = [16]byte{}
	mac := hmac.New(sha256.New, s.cookieSecret[:])
	mac.Write([]byte("ad-astra/bddtls-cookie/v1\x00"))
	mac.Write(key)
	mac.Write(ack.Marshal())
	return [16]byte(mac.Sum(nil)[:16])
}

func (s *Server) issueStatelessBDDTLSChallenge(remote *net.UDPAddr, init stunwire.Init, key []byte, now time.Time) ([]byte, bool) {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	if s.cookieSecret == ([32]byte{}) {
		if _, err := rand.Read(s.cookieSecret[:]); err != nil {
			return nil, false
		}
	}
	ack := stunwire.InitAck{ReplyTag: init.InitTag, PeerTag: init.InitTag,
		SecurityID: init.SecurityID, TimestampSeconds: uint32(now.Unix()), ObservedPort: uint16(remote.Port)}
	copy(ack.ObservedIP[:], remote.IP.To4())
	for ack.LocalTag == ([2]byte{}) || ack.LocalTag == ack.PeerTag {
		if _, err := rand.Read(ack.LocalTag[:]); err != nil {
			return nil, false
		}
	}
	ack.InitTag = ack.LocalTag
	ack.Cookie = s.bddtlsCookieLocked(ack, key)
	return ack.Marshal(), true
}

func (s *Server) validateStatelessBDDTLSChallenge(remote *net.UDPAddr, fields stunwire.CookieEchoFields, key []byte, now time.Time) bool {
	s.bddtlsMu.Lock()
	defer s.bddtlsMu.Unlock()
	return s.validateStatelessBDDTLSChallengeLocked(remote, fields, key, now)
}

func (s *Server) validateStatelessBDDTLSChallengeLocked(remote *net.UDPAddr, fields stunwire.CookieEchoFields, key []byte, now time.Time) bool {
	ack := fields.InitAck
	age := now.Sub(time.Unix(int64(ack.TimestampSeconds), 0))
	if remote == nil || len(key) != 16 || s.cookieSecret == ([32]byte{}) ||
		age < 0 || age >= bddtlsCookieLifetime || fields.HeaderSequence != 0 ||
		ack.LocalTag == ([2]byte{}) || ack.LocalTag == ack.PeerTag ||
		fields.ReplyTag != ack.InitTag || fields.SecurityID != ack.SecurityID ||
		!bytes.Equal(remote.IP.To4(), ack.ObservedIP[:]) || remote.Port != int(ack.ObservedPort) {
		return false
	}
	expected := s.bddtlsCookieLocked(ack, key)
	return hmac.Equal(ack.Cookie[:], expected[:])
}
