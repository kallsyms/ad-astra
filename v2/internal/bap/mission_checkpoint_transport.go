package bap

import (
	"context"
	"fmt"
)

func (s *Session) handleGeneratedCheckpointControl(ctx context.Context, req SelectedAccountRequest) (bool, error) {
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
	if handled, err := a.checkpoint.handle(ctx, a, s, req); handled || err != nil {
		return handled, err
	}
	// Keep release prepare/queue/commit in the same activity lifecycle as
	// checkpoint reconstruction. A reset must not overtake an old-scene claim.
	if entityRelease {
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
