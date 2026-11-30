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
	Session               *Session
	Generation            uint64
	Token                 [8]byte
	Role                  SelectedAccountStreamRole
	RequestedActivity     *ActivityDescriptor
	MissionRoomKey        string // Exact native manager claimed by a reserved peer C03.
	MissionRoomGeneration uint32
}

func (s *Session) issueActivityServiceLease(request *ServiceSelectRequest) error {
	main := s.associatedMain()
	if main == nil {
		return fmt.Errorf("activity service has no authenticated investment owner")
	}
	main.resourcePublishMu.Lock()
	defer main.resourcePublishMu.Unlock()
	main.mu.Lock()
	activity := main.resourceActivity
	if activity.Selection == (DirectorSelection{}) {
		main.mu.Unlock()
		return fmt.Errorf("activity service issued before selection")
	}
	var descriptor *ActivityDescriptor
	if request != nil {
		value := request.HostRequest.Descriptor
		if value.ResolvedIndex != activity.Activity.ActivityIndex || value.CheckpointOrdinal < -1 {
			main.mu.Unlock()
			return fmt.Errorf("requested activity/checkpoint does not match selection")
		}
		descriptor = &value
	}
	if lease, exists := main.activityServiceLeases[s.id]; exists {
		if lease.Generation != activity.Generation {
			main.mu.Unlock()
			return fmt.Errorf("activity service belongs to a retired selection")
		}
		if descriptor != nil && (lease.RequestedActivity == nil || *lease.RequestedActivity != *descriptor) {
			main.mu.Unlock()
			return fmt.Errorf("service retry changes requested activity")
		}
		main.mu.Unlock()
		return nil
	}
	role := main.nextActivityServiceRoleLocked(activity.Generation)
	if role == SelectedAccountPrimaryStream && descriptor != nil && activity.RequestedActivity != nil && *activity.RequestedActivity != *descriptor {
		main.mu.Unlock()
		return fmt.Errorf("replacement service changes this selection's launch intent")
	}
	lease := activityServiceLease{Session: s, Generation: activity.Generation, Role: role, RequestedActivity: descriptor}
	entropy := main.activityServiceEntropy
	if entropy == nil {
		entropy = rand.Reader
	}
	for binary.BigEndian.Uint64(lease.Token[:]) == 0 {
		if _, err := io.ReadFull(entropy, lease.Token[:]); err != nil {
			main.mu.Unlock()
			return err
		}
	}
	if main.activityServiceLeases == nil {
		main.activityServiceLeases = map[string]activityServiceLease{}
	}
	main.activityServiceLeases[s.id] = lease
	if role == SelectedAccountPrimaryStream && descriptor != nil {
		value := *descriptor
		main.resourceActivity.RequestedActivity = &value
	}
	main.mu.Unlock()
	s.mu.Lock()
	s.serviceToken = lease.Token
	s.resourceServiceOwned = true
	s.resourceJoinRole = role
	s.resourceJoinGeneration = activity.Generation
	s.mu.Unlock()
	return nil
}

// Caller holds main.mu and its resource publication lock. Native manager
// identity is separate from this account's primary/auxiliary service role.
func (main *Session) nextActivityServiceRoleLocked(generation uint64) SelectedAccountStreamRole {
	role := SelectedAccountPrimaryStream
	for id, lease := range main.activityServiceLeases {
		if lease.Generation != generation || lease.Session == nil || lease.Session.closed.Load() {
			delete(main.activityServiceLeases, id)
			continue
		}
		if lease.Role == SelectedAccountPrimaryStream {
			role = SelectedAccountCurrentWorldStream
		}
	}
	return role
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

// A transport reconnect can repeat C03 with its old token without selecting a
// service again. Recover only a closed, admitted lease in the current selection;
// possession of a token must not displace a live stream or change its identity.
// The caller holds main.resourcePublishMu after validating account ownership.
func (s *Session) reclaimActivityServiceLease(main *Session, join SelectedAccountJoin) error {
	s.mu.Lock()
	owned := s.resourceServiceOwned
	s.mu.Unlock()
	if owned {
		return nil
	}
	main.mu.Lock()
	generation := main.resourceActivity.Generation
	var candidate *activityServiceLease
	for _, lease := range main.activityServiceLeases {
		if binary.BigEndian.Uint64(lease.Token[:]) != join.ServiceToken {
			continue
		}
		candidate = &lease
		break
	}
	main.mu.Unlock()
	if candidate == nil {
		// Unregister removes transport leases. The generated mission still
		// retains its primary admission for replacement and frozen delivery.
		// Recover from that exact owner rather than retaining closed sessions
		// indefinitely in the registry or admitting a token without provenance.
		candidate = main.retainedMissionServiceLease(join.ServiceToken)
	}
	if candidate == nil {
		return nil
	}
	previous := candidate.Session
	previous.mu.Lock()
	valid := previous.closed.Load() && candidate.Generation == generation &&
		previous.selectedCore != nil && previous.selectedCore.Join.Identity == join.Identity
	previous.mu.Unlock()
	if !valid {
		return fmt.Errorf("reconnected activity lease does not match closed admission")
	}
	lease := *candidate
	lease.Session = s
	main.mu.Lock()
	delete(main.activityServiceLeases, previous.id)
	if main.activityServiceLeases == nil {
		main.activityServiceLeases = make(map[string]activityServiceLease)
	}
	main.activityServiceLeases[s.id] = lease
	main.mu.Unlock()
	s.mu.Lock()
	s.serviceToken = lease.Token
	s.resourceServiceOwned = true
	s.resourceJoinRole = lease.Role
	s.resourceJoinGeneration = lease.Generation
	s.mu.Unlock()
	return nil
}

// The caller holds resourcePublishMu, so selection and primary admission
// cannot change while this transport-independent ownership is inspected.
func (main *Session) retainedMissionServiceLease(token uint64) *activityServiceLease {
	a := main.missionInstance()
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	previous := a.sockets[0]
	if a.retired || previous == nil {
		return nil
	}
	previous.mu.Lock()
	defer previous.mu.Unlock()
	if !previous.resourceServiceOwned || previous.resourceJoinRole != SelectedAccountPrimaryStream ||
		previous.selectedCore == nil || previous.selectedCore.Join.ServiceToken != token ||
		binary.BigEndian.Uint64(previous.serviceToken[:]) != token {
		return nil
	}
	return &activityServiceLease{Session: previous, Generation: previous.resourceJoinGeneration,
		Token: previous.serviceToken, Role: previous.resourceJoinRole, RequestedActivity: main.resourceActivity.RequestedActivity}
}
