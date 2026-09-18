package bap

// Tower bootstrap acknowledges the first two C25 reports for this launch.
// Their opaque player/content data varies after another activity, so equality
// with a captured character report is not an admission requirement. Scope the
// response to the authenticated account's explicit Tower selection and the
// known report extent; later reports use the normal world-state handler.
func (s *Session) towerBootstrapHeartbeat(req SelectedAccountRequest, ordinal int) string {
	if s.role != "activity" || req.Kind != SASendClientHeartbeat || len(req.Body) != 1311 || ordinal < 1 || ordinal > 2 || s.server == nil || s.server.Registry == nil {
		return ""
	}
	if _, _, joined := s.selectedAccountSetupPayloads(); !joined {
		return ""
	}
	for _, main := range s.server.Registry.sessionsForRole("main") {
		if !s.matchesActivityAccount(main) || main.closed.Load() {
			continue
		}
		main.mu.Lock()
		selected := main.towerSelected
		main.mu.Unlock()
		if selected {
			return selectedAccountFixtureNameFor(req.Kind, ordinal)
		}
	}
	return ""
}
