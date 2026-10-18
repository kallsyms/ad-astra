package bap

import (
	"context"
	"fmt"
)

func (s *Session) handleGeneratedCheckpointControl(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	return s.handleMissionCheckpointControl(ctx, req, true)
}

// An armed reset owns its release before ordinary group crossing. A manager
// without that operation must retain the group crossing/epoch publication path.
func (s *Session) handleGeneratedArmedCheckpointRelease(ctx context.Context, req SelectedAccountRequest) (bool, error) {
	if req.Kind != 0x20 && req.Kind != 0x19 {
		return false, nil
	}
	return s.handleMissionCheckpointControl(ctx, req, false)
}

// Caller holds the activity lock. Classification must not retry a pending
// write/cancellation: unrelated entity traffic still belongs to group crossing.
func (c *checkpointSession) ownsEntityRelease(a *activityInstance, s *Session, req SelectedAccountRequest) bool {
	if c.state == nil || s != a.sockets[0] || s.restorationSocket != 1 || s.closed.Load() ||
		(req.Kind != 0x19 && req.Kind != 0x20) {
		return false
	}
	// UnknownHeader is an opaque native sender bitmask, not authorization.
	_, body, valid := selectedAccountSchemaBody(req)
	if !valid {
		return false
	}
	mask, err := parseEntityAuthorityMask(body, req.Kind == 0x19)
	if err != nil || mask.SourceMapSlot != byte(c.state.current.Index>>3) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return c.admissionCore != nil && s.selectedCore == c.admissionCore && s.resourceJoinGeneration == c.admissionGeneration
}

func (s *Session) handleMissionCheckpointControl(ctx context.Context, req SelectedAccountRequest, ordinaryRelease bool) (bool, error) {
	a := s.missionInstance()
	if a.checkpointPolicy() == nil {
		return false, nil
	}
	entityRelease := req.Kind == 0x20 || req.Kind == 0x19 || req.Kind == 0x1a
	if entityRelease {
		// Admission already orders bubbleMu before investment/activity locks.
		s.bubbleMu.Lock()
		defer s.bubbleMu.Unlock()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.retired {
		return true, fmt.Errorf("mission admission retired")
	}
	if !ordinaryRelease && !a.checkpoint.ownsEntityRelease(a, s, req) {
		return false, nil
	}
	if a.group != nil && a.group.checkpointAttempt != nil && a.group.checkpointAttempt.cancelEvent != nil {
		return true, a.group.checkpointAttempt.cancelForRevive(ctx)
	}
	if handled, err := a.checkpoint.handle(ctx, a, s, req); handled || err != nil {
		return handled, err
	}
	// Keep release prepare/queue/commit in the same activity lifecycle as
	// checkpoint reconstruction. A reset must not overtake an old-scene claim.
	if entityRelease && ordinaryRelease {
		return s.handlePrivateBubbleLocked(ctx, req, req.Body, func(bubbleReference) ([]byte, error) { return nil, nil })
	}
	return false, nil
}

// Core handlers publish outside the mission lock. Keep checkpoint mission responses
// ordered with checkpoint reconstruction and entity release; callers already
// holding that lock use sendSelectedAccountResponsesAndWait directly.
func (s *Session) sendGeneratedAccountResponses(ctx context.Context, rows []SelectedAccountResponse) error {
	mission := s.missionInstance()
	if mission.checkpointPolicy() != nil {
		mission.mu.Lock()
		defer mission.mu.Unlock()
	}
	return s.sendSelectedAccountResponsesAndWait(ctx, rows)
}
