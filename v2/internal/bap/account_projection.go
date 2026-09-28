package bap

// Assigned before registration; no DB queries or mutable selection lookup is
// needed while inspecting other sessions under the registry lock.
func (s *Session) registryAccountID() string {
	if s.authenticatedAccountID != "" {
		return s.authenticatedAccountID
	}
	return s.metricsAccountID
}
