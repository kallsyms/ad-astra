package bap

import (
	"encoding/binary"
	"fmt"
)

// The selected activity's +0x18 edge asks the client to resolve an authored
// successor. Captures keep it false through readiness and set it on completion.
// A receipt belongs to the exact primary admission that earned that completion.
type activityCompletionReceipt struct {
	primary    *Session
	mission    *activityInstance
	core       *selectedAccountCore
	generation uint64
	token      uint64
	connection uint64
}

func (s *Session) captureActivityCompletion(primary *Session, mission *activityInstance) (*activityCompletionReceipt, error) {
	// Resource admission already uses this lock order: main, then primary.
	s.mu.LockOrdered("0:" + sessionLockOrderKey(s))
	defer s.mu.Unlock()
	primary.mu.LockOrdered("1:" + sessionLockOrderKey(primary))
	defer primary.mu.Unlock()
	r := &activityCompletionReceipt{
		primary: primary, mission: mission, core: primary.selectedCore,
		generation: primary.resourceJoinGeneration,
		token:      binary.BigEndian.Uint64(primary.serviceToken[:]),
		connection: s.resourceActivity.AdmissionConnection,
	}
	if !s.activityCompletionOwnedLocked(r) {
		return nil, fmt.Errorf("%w: completion has no current resource admission", errStoryStreamPending)
	}
	return r, nil
}

// Caller holds both the investment session and receipt.primary mutexes.
func (s *Session) activityCompletionOwnedLocked(r *activityCompletionReceipt) bool {
	a := &s.resourceActivity
	return !s.closed.Load() && !r.primary.closed.Load() && r.core != nil &&
		r.mission != nil && s.activity == r.mission && r.primary.activity == r.mission &&
		r.primary.selectedCore == r.core && r.core.Role == SelectedAccountPrimaryStream &&
		r.primary.resourceJoinGeneration == r.generation && a.Generation == r.generation &&
		a.Prepared && a.AdmissionToken == r.token && a.Activity.ServiceToken == r.token &&
		a.AdmissionConnection == r.connection && r.core.Join.ServiceToken == r.token &&
		r.core.Join.Identity.ConnectionIdentity == r.connection
}

func (s *Session) validateActivityCompletion(r *activityCompletionReceipt) error {
	if r == nil {
		return nil
	}
	s.mu.LockOrdered("0:" + sessionLockOrderKey(s))
	defer s.mu.Unlock()
	r.primary.mu.LockOrdered("1:" + sessionLockOrderKey(r.primary))
	defer r.primary.mu.Unlock()
	if !s.activityCompletionOwnedLocked(r) {
		return fmt.Errorf("%w: completion resource admission changed", errStoryStreamPending)
	}
	return nil
}

// Called only after the entire transport batch was written, including when the
// caller stopped waiting. It takes no activity lock and cannot mark a new core.
func (s *Session) commitActivityCompletion(r *activityCompletionReceipt) {
	if r == nil {
		return
	}
	s.mu.LockOrdered("0:" + sessionLockOrderKey(s))
	defer s.mu.Unlock()
	r.primary.mu.LockOrdered("1:" + sessionLockOrderKey(r.primary))
	defer r.primary.mu.Unlock()
	if s.activityCompletionOwnedLocked(r) {
		s.resourceActivity.Activity.Activated = true
	}
}
