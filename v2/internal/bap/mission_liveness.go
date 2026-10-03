package bap

import "time"

// Caller holds activityInstance.mu. This is transport liveness, not an
// acknowledgement that the server accepted any particular sensed field.
func (a *activityInstance) senseStatus(s *Session, req SelectedAccountRequest, now time.Time) (SelectedAccountResponse, bool, error) {
	n := s.restorationSocket - 1
	if a.retired || n < 0 || n >= len(a.sockets) || a.sockets[n] != s || s.closed.Load() || req.Kind != SAKind06 {
		return SelectedAccountResponse{}, false, nil
	}
	// Initial admission and cross-host handoffs have their own sensor-map
	// ordering. Only enable this after the private scene has been published.
	s.mu.Lock()
	defer s.mu.Unlock()
	core := s.selectedCore
	admitted := core != nil && core.Story != nil && core.Story.Kind == a.kind && core.Published
	if !s.claimSenseStatus(req, now, admittedMissionStatusInterval, &a.lastSenseStatus[n], admitted) {
		return SelectedAccountResponse{}, false, nil
	}
	if n == 0 && a.gameplayCompletedAt.IsZero() {
		row, err := s.gameplayStatusResponse(req.ServiceToken, true)
		return row, err == nil, err
	}
	return s.senseStatusResponse(req, nil), true, nil
}
