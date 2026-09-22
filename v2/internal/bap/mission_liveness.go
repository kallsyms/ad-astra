package bap

import "time"

// Caller holds activityInstance.mu. This is transport liveness, not an
// acknowledgement that the server accepted any particular sensed field.
func (a *activityInstance) senseStatus(s *Session, req SelectedAccountRequest, now time.Time) (SelectedAccountResponse, bool) {
	n := s.restorationSocket - 1
	if a.retired || n < 0 || n >= len(a.sockets) || a.sockets[n] != s || s.closed.Load() || req.Kind != SAKind06 {
		return SelectedAccountResponse{}, false
	}
	// Initial admission and cross-host handoffs have their own sensor-map
	// ordering. Only enable this after the private scene has been published.
	s.mu.Lock()
	strikeReady := a.kind == "devils-lair" && (s.restorationSent["restoration-handoff"] || s.restorationSent["restoration-secondary-init"])
	s.mu.Unlock()
	privateReady := s.privateTransitionSpec().Kind != "" && s.lunarTransition.crossed
	if !strikeReady && !privateReady {
		return SelectedAccountResponse{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.claimSenseStatus(req, now, admittedMissionStatusInterval, &a.lastSenseStatus[n], len(s.selectedAccountLiveSetup) != 0) {
		return SelectedAccountResponse{}, false
	}
	var body []byte
	if n == 0 {
		body = a.missionClockStatusBody(now)
	}
	return s.senseStatusResponse(req, body), true
}

// Mission time is optional content of a status response, independent of the
// transport's admission and response cadence. Caller holds activityInstance.mu.
func (a *activityInstance) missionClockStatusBody(now time.Time) []byte {
	if a.gameplayStartedAt.IsZero() {
		return nil
	}
	sample := now
	if !a.gameplayCompletedAt.IsZero() {
		sample = a.gameplayCompletedAt
	}
	ticks := max(time.Duration(0), sample.Sub(a.gameplayStartedAt)) / (100 * time.Millisecond)
	if ticks > 0x7fffffff {
		return nil
	}
	record, bits, err := buildMissionClockRecord(int32(ticks))
	if err != nil {
		return nil
	}
	body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 15, 0}, record, bits)
	if err != nil {
		return nil
	}
	return body
}
