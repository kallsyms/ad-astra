package bap

import "time"

// Legacy pre-publication fallback. Once the common writer owns the admitted
// stream, sensorIdlePublication supplies liveness independent of client traffic.
// These historical watchdog intervals are local policy, not wire values.
const (
	introStatusInterval           = 2 * time.Second
	admittedMissionStatusInterval = time.Second
)

// claimSenseStatus schedules a response for an admitted, live sensed-traffic
// stream. Callers hold Session.mu and the lock protecting last, and establish
// ownership/admission using their lifecycle model before calling.
func (s *Session) claimSenseStatus(req SelectedAccountRequest, now time.Time, interval time.Duration, last *time.Time, admitted bool) bool {
	if s.ownsSensorIdle(s.sensorIdle) || !admitted || s.closed.Load() || req.Kind != SAKind06 || now.Sub(*last) < interval {
		return false
	}
	*last = now
	return true
}

// Caller holds Session.mu. A nil payload is an empty status, not an echo or
// acceptance of the client's sensed fields.
func (s *Session) senseStatusResponse(req SelectedAccountRequest, body []byte) SelectedAccountResponse {
	if body == nil {
		body = newSelectedAccountMinimalStatusResponse(req).Body
	}
	return s.restorationWire().sensorResponse(req.ServiceToken, body)
}
