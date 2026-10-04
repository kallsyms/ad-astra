package bap

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
)

// A lease is issued with the service-select response and claimed by C03. Its
// role belongs to the authenticated selection, not a later request's shape or
// connection identity value. Multiple auxiliary joins can therefore carry
// either zero or nonzero connection identities without replacing the primary.
type activityServiceLease struct {
	Session    *Session
	Generation uint64
	Token      [8]byte
	Role       SelectedAccountStreamRole
}

func (s *Session) issueActivityServiceLease() error {
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("activity service has no authenticated investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	main.mu.Lock()
	defer main.mu.Unlock()
	activity := main.resourceActivity
	if activity.Selection == (DirectorSelection{}) {
		return fmt.Errorf("activity service issued before selection")
	}
	if lease, exists := main.activityServiceLeases[s.id]; exists {
		if lease.Generation != activity.Generation {
			return fmt.Errorf("activity service belongs to a retired selection")
		}
		return nil
	}
	for id, lease := range main.activityServiceLeases {
		if lease.Generation != activity.Generation || lease.Session.closed.Load() {
			delete(main.activityServiceLeases, id)
		}
	}
	role := SelectedAccountPrimaryStream
	for _, lease := range main.activityServiceLeases {
		if lease.Generation == activity.Generation && lease.Role == SelectedAccountPrimaryStream && !lease.Session.closed.Load() {
			role = SelectedAccountCurrentWorldStream
			break
		}
	}
	lease := activityServiceLease{Session: s, Generation: activity.Generation, Role: role}
	entropy := main.activityServiceEntropy
	if entropy == nil {
		entropy = rand.Reader
	}
	for binary.BigEndian.Uint64(lease.Token[:]) == 0 {
		if _, err := io.ReadFull(entropy, lease.Token[:]); err != nil {
			return err
		}
	}
	if main.activityServiceLeases == nil {
		main.activityServiceLeases = map[string]activityServiceLease{}
	}
	main.activityServiceLeases[s.id] = lease
	s.mu.Lock()
	s.serviceToken = lease.Token
	s.resourceServiceOwned = true
	s.resourceJoinRole = role
	s.resourceJoinGeneration = activity.Generation
	s.mu.Unlock()
	return nil
}

// Validate before admission changes the investment binding. A request on an
// old socket cannot claim the new selection's service by supplying its token.
func (s *Session) validateActivityServiceLease(join SelectedAccountJoin) error {
	s.mu.Lock()
	owned := s.resourceServiceOwned
	s.mu.Unlock()
	if !owned {
		return nil // Mission families retain their owner until their migration.
	}
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("activity admission lost investment owner")
	}
	main.mu.Lock()
	defer main.mu.Unlock()
	lease, exists := main.activityServiceLeases[s.id]
	if !exists || lease.Generation != main.resourceActivity.Generation || binary.BigEndian.Uint64(lease.Token[:]) != join.ServiceToken {
		return fmt.Errorf("activity admission does not claim its live service lease")
	}
	return nil
}
