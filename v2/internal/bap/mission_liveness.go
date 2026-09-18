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
	if len(s.selectedAccountLiveSetup) == 0 || now.Sub(a.lastSenseStatus[n]) < time.Second {
		return SelectedAccountResponse{}, false
	}
	a.lastSenseStatus[n] = now
	if n == 0 && !a.gameplayStartedAt.IsZero() {
		sample := now
		if !a.gameplayCompletedAt.IsZero() {
			sample = a.gameplayCompletedAt
		}
		ticks := max(time.Duration(0), sample.Sub(a.gameplayStartedAt)) / (100 * time.Millisecond)
		if ticks <= 0x7fffffff {
			record, bits, err := buildMissionClockRecord(int32(ticks))
			if err == nil {
				body, err := buildMissionRecordBody(StorySensorKey{0x4786c0e0, 15, 0}, record, bits)
				if err == nil {
					return s.restorationWire().sensorResponse(req.ServiceToken, body), true
				}
			}
		}
	}
	return s.restorationWire().sensorResponse(req.ServiceToken, newSelectedAccountMinimalStatusResponse(req).Body), true
}
